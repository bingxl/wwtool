#Requires -Version 5.1
<#
.SYNOPSIS
  Android 打包脚本：产出 build/android/ 下的 .apk 与 .aab。

.DESCRIPTION
  调用 mygo CLI（ui-mygo/go.mod 里声明的 tool 依赖）打包 Android：

    1. 首次运行时用 keytool 生成上传签名密钥 build/signing/android.jks，
       随机密码写入 build/signing/android-password.txt（与 Windows 自签名
       PFX 一起放在已 gitignore 的 build/signing/ 下）
    2. 从密码文件导出 MYGO_ANDROID_KEYSTORE_PASSWORD / MYGO_ANDROID_KEY_PASSWORD
    3. 在 ui-mygo/ 下执行 go tool mygo build -platform android
       - Go 代码按 ABI 交叉编译成 CGO 共享库（NDK clang）
       - Gradle 宿主工程生成于 ui-mygo/.mygo/android，产物落到 ../build/android

  前置条件（task android:doctor 检查）：
    - Android SDK（ANDROID_HOME 或 %LOCALAPPDATA%\Android\Sdk）
    - Android NDK（SDK 内最新版，或 ANDROID_NDK_HOME）
    - JDK（JAVA_HOME 或 PATH 中的 java/keytool）

  用法（一般通过 task 驱动：task android / task android:key）：
    pwsh -NoProfile -File scripts\android.ps1
    pwsh -NoProfile -File scripts\android.ps1 -Platform android/arm64   # 只打一个 ABI
    pwsh -NoProfile -File scripts\android.ps1 -Debug                    # debug 包，仅用于装机调试
#>
param(
  [string]$Platform = 'android',
  [switch]$Debug,
  [switch]$GenerateKey,
  [string]$Alias = 'wwtool'
)

$ErrorActionPreference = 'Stop'

$root    = Split-Path -Parent $PSScriptRoot
$appDir  = Join-Path $root 'ui-mygo'
$signDir = Join-Path $root 'build\signing'
$ksPath  = Join-Path $signDir 'android.jks'
$pwPath  = Join-Path $signDir 'android-password.txt'
$toolDir = Join-Path $root 'build\toolchain'
$localJdk = Join-Path $toolDir 'jdk-21'

# Gradle 8.14.3 只支持 JDK 8~24，跑在 JDK 25 上会以
# "Unsupported class file major version 69" 失败（AGP 又要求 17+）。
# 这里挑一个 17~24 的 JDK 给 Gradle 用；找不到就从清华镜像取 Temurin 21
# 到 build\toolchain（已 gitignore），不修改系统环境变量。
function Get-JdkMajor([string]$jdkHome) {
  $release = Join-Path $jdkHome 'release'
  if (-not (Test-Path $release)) { return 0 }
  $line = Select-String -Path $release -Pattern '^JAVA_VERSION="([0-9]+)' -ErrorAction SilentlyContinue |
    Select-Object -First 1
  if (-not $line) { return 0 }
  return [int]$line.Matches[0].Groups[1].Value
}

function Find-GradleJdk {
  $candidates = @()
  if ($env:JAVA_HOME) { $candidates += $env:JAVA_HOME }
  foreach ($base in @("$env:ProgramFiles\Java", "$env:ProgramFiles\Eclipse Adoptium",
      "$env:ProgramFiles\Microsoft", "$env:ProgramFiles\Android\Android Studio\jbr",
      "$env:LOCALAPPDATA\Programs\Eclipse Adoptium")) {
    if (-not (Test-Path $base)) { continue }
    if (Test-Path (Join-Path $base 'bin\java.exe')) { $candidates += $base; continue }
    $candidates += (Get-ChildItem $base -Directory -ErrorAction SilentlyContinue | ForEach-Object FullName)
  }
  $candidates += $localJdk

  foreach ($c in $candidates) {
    if (-not (Test-Path (Join-Path $c 'bin\java.exe'))) { continue }
    $v = Get-JdkMajor $c
    if ($v -ge 17 -and $v -le 24) { return $c }
  }
  return $null
}

function Install-GradleJdk {
  New-Item -ItemType Directory -Force -Path $toolDir | Out-Null
  $url = 'https://mirrors.tuna.tsinghua.edu.cn/Adoptium/21/jdk/x64/windows/OpenJDK21U-jdk_x64_windows_hotspot_21.0.13.1_2.zip'
  $zip = Join-Path $toolDir 'jdk21.zip'
  if (-not (Test-Path $zip)) {
    Write-Host "未找到 17~24 的 JDK，从清华镜像下载 Temurin 21（约 200MB）：$url"
    $old = $ProgressPreference
    $ProgressPreference = 'SilentlyContinue'   # 大文件进度条会显著拖慢下载
    try { Invoke-WebRequest -Uri $url -OutFile $zip } finally { $ProgressPreference = $old }
  }
  if (Test-Path $localJdk) { Remove-Item -Recurse -Force $localJdk }
  $tmp = Join-Path $toolDir 'jdk21-extract'
  if (Test-Path $tmp) { Remove-Item -Recurse -Force $tmp }
  Expand-Archive -Path $zip -DestinationPath $tmp
  $inner = Get-ChildItem $tmp -Directory | Select-Object -First 1
  if (-not $inner) { throw "JDK 压缩包结构异常：$zip" }
  Move-Item -Path $inner.FullName -Destination $localJdk
  Remove-Item -Recurse -Force $tmp
  Remove-Item -Force $zip
  Write-Host "JDK 已解压到：$localJdk"
  return $localJdk
}

# keytool: 优先 JAVA_HOME，其次 PATH（mygo 打包需要同一套 JDK）
function Find-Keytool {
  if ($env:JAVA_HOME) {
    $p = Join-Path $env:JAVA_HOME 'bin\keytool.exe'
    if (Test-Path $p) { return $p }
  }
  $cmd = Get-Command keytool.exe -ErrorAction SilentlyContinue
  if ($cmd) { return $cmd.Source }
  throw '找不到 keytool：请安装 JDK 并设置 JAVA_HOME'
}

# 生成上传签名密钥（幂等：已存在则跳过）
function New-AndroidKeystore {
  if (Test-Path $ksPath) {
    Write-Host "签名密钥已存在：$ksPath"
    return
  }
  New-Item -ItemType Directory -Force -Path $signDir | Out-Null

  if (Test-Path $pwPath) {
    $pw = (Get-Content -Raw $pwPath).Trim()
  } else {
    # 去掉易混淆字符，便于手工复制
    $alphabet = 'abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789'
    $bytes = New-Object 'byte[]' 24
    [System.Security.Cryptography.RandomNumberGenerator]::Fill($bytes)
    $sb = New-Object 'System.Text.StringBuilder'
    foreach ($b in $bytes) { [void]$sb.Append($alphabet[$b % $alphabet.Length]) }
    $pw = $sb.ToString()
    Set-Content -Path $pwPath -Value $pw -NoNewline -Encoding utf8
    Write-Host "已生成随机密钥口令：$pwPath"
  }

  $keytool = Find-Keytool
  Write-Host "生成签名密钥：$ksPath (alias=$Alias, 有效期 10000 天)"
  & $keytool -genkeypair -keystore $ksPath -alias $Alias `
    -keyalg RSA -keysize 3072 -validity 10000 `
    -storepass $pw -keypass $pw `
    -dname "CN=wwtool, O=wwtool, C=CN"
  if ($LASTEXITCODE -ne 0) { throw "keytool 退出码 $LASTEXITCODE" }

  Write-Host '注意：build/signing/ 是签名私钥备份，不要提交、不要外发；丢失后无法用同一身份更新已发布的应用。'
}

# mygo v0.10.0 的 Windows 分支调用宿主工程里的 gradlew.bat，但它内嵌的 Gradle
# 工程只带 gradlew（POSIX shell 脚本），打包会停在 Gradle 阶段并报
# "The system cannot find the file specified"。这里按 Gradle 官方 wrapper 的
# 最小形态预置一份 gradlew.bat：mygo 只写入它内嵌的文件，不会删除这个文件，
# 因此预先放好即可；升级 mygo 后若它自带 gradlew.bat，这里也会自动跳过。
function Ensure-GradleWrapper {
  $dir = Join-Path $appDir '.mygo\android'
  $bat = Join-Path $dir 'gradlew.bat'
  New-Item -ItemType Directory -Force -Path $dir | Out-Null
  if (Test-Path $bat) { return }
  $lines = @(
    '@echo off',
    'setlocal',
    'set DIRNAME=%~dp0',
    'set CLASSPATH=%DIRNAME%gradle\wrapper\gradle-wrapper.jar',
    'if defined JAVA_HOME (set JAVA_EXE=%JAVA_HOME%\bin\java.exe) else (set JAVA_EXE=java.exe)',
    '"%JAVA_EXE%" %DEFAULT_JVM_OPTS% %JAVA_OPTS% %GRADLE_OPTS% "-Dorg.gradle.appname=gradlew" -classpath "%CLASSPATH%" org.gradle.wrapper.GradleWrapperMain %*'
  )
  [System.IO.File]::WriteAllText($bat, ($lines -join "`r`n") + "`r`n", [System.Text.Encoding]::ASCII)
  Write-Host "已预置 Gradle wrapper：$bat"
}

if ($GenerateKey) {
  New-AndroidKeystore
  return
}

# Gradle 用的 JDK 先定下来，keytool 也从同一套 JDK 里取
$jdk = Find-GradleJdk
if (-not $jdk) { $jdk = Install-GradleJdk }
$env:JAVA_HOME = $jdk
Write-Host "Gradle JDK：$jdk（$(Get-JdkMajor $jdk)）"

# 即使 -Debug 也要有密钥口令：Gradle 工程里的 release signingConfig 始终引用它，
# mygo 看到 android.keystore 就会校验口令环境变量
New-AndroidKeystore
if (-not (Test-Path $pwPath)) { throw "缺少密钥口令文件：$pwPath" }
$pw = (Get-Content -Raw $pwPath).Trim()
$env:MYGO_ANDROID_KEYSTORE_PASSWORD = $pw
$env:MYGO_ANDROID_KEY_PASSWORD = $pw

Ensure-GradleWrapper

Push-Location $appDir
try {
  $mygoArgs = @('tool', 'mygo', 'build', '-platform', $Platform)
  if ($Debug) {
    # debug 包另放一个目录，避免覆盖 build/android/ 里的正式包
    $mygoArgs += @('-debug', '-o', '../build/android-debug')
  }
  Write-Host "go $($mygoArgs -join ' ')  (在 ui-mygo/)"
  & go @mygoArgs
  $code = $LASTEXITCODE
}
finally {
  Pop-Location
}

if ($code -ne 0) { throw "mygo build 失败，退出码 $code" }

$outDir = Join-Path $root 'build\android'
if ($Debug) { $outDir = Join-Path $root 'build\android-debug' }
if (Test-Path $outDir) {
  Write-Host '产物：'
  Get-ChildItem -Recurse $outDir -Include *.apk, *.aab |
    ForEach-Object { '  {0}  ({1:N1} MB)' -f $_.FullName, ($_.Length / 1MB) }
}
