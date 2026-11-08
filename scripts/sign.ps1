#Requires -Version 5.1
<#
.SYNOPSIS
  wwtool.exe 自签名脚本（不依赖 Windows SDK / signtool，纯 PowerShell）。

.DESCRIPTION
  用 PowerShell 的 Set-AuthenticodeSignature 给 exe 盖 Authenticode 签名：
    - 证书是本机生成的自签名代码签名证书（SHA-256，存于 Cert:\CurrentUser\My）
    - PFX 备份导出到 build/signing/（含随机密码），供 CI 或其他机器导入
    - -Trust 把证书装进"当前用户-受信任的根/受信任的人"，本机签名即视为有效，
      UAC/右键属性/SmartScreen 中的"发布者: 未知"随之消失
    - 无论是否加时间戳，均带时间戳签名；时间戳服务器不可达时自动降级为无时间戳

  重要改动：改 exe 内容（重新构建）会使签名失效，需重新签名。

  用法（一般通过 task 驱动：task cert / task sign / task trust）：
    powershell -NoProfile -ExecutionPolicy Bypass -File scripts\sign.ps1 -GenerateCert
    powershell -NoProfile -ExecutionPolicy Bypass -File scripts\sign.ps1              # 签名 build\wwtool.exe
    powershell -NoProfile -ExecutionPolicy Bypass -File scripts\sign.ps1 -Trust
#>
param(
  [switch]$GenerateCert,
  [switch]$Trust,
  [string]$ExePath = (Join-Path $PSScriptRoot '..\build\wwtool.exe'),
  [string]$SignDir = (Join-Path $PSScriptRoot '..\build\signing'),
  [string]$Publisher = 'wwtool',
  [string]$TimestampServer = 'http://timestamp.digicert.com'
)

$ErrorActionPreference = 'Stop'
$PfxPath  = Join-Path $SignDir 'wwtool.pfx'
$CerPath  = Join-Path $SignDir 'wwtool.cer'
$PassPath = Join-Path $SignDir 'password.txt'
$Subject   = "CN=$Publisher, O=self-signed"
$CodeSignOid = '1.3.6.1.5.5.7.3.3'  # Enhanced Key Usage: Code Signing

# 修复: 当从 pwsh/task/cmd 环境启动 Windows PowerShell 5.1 时, 继承的 PSModulePath
# 会指向 PowerShell 7 的模块目录, 导致内置的 Certificate 提供程序(Cert: 驱动器)加载失败
if (-not (Get-PSDrive -Name Cert -ErrorAction SilentlyContinue)) {
  $env:PSModulePath = [Environment]::GetEnvironmentVariable('PSModulePath', 'Machine')
  Import-Module Microsoft.PowerShell.Security -ErrorAction SilentlyContinue
  Import-Module Microsoft.PowerShell.Management -ErrorAction SilentlyContinue
  if (-not (Get-PSDrive -Name Cert -ErrorAction SilentlyContinue)) {
    Write-Warning "Cert: 证书提供程序不可用, 无法自签名(检查 PSModulePath 环境)"
    exit 4
  }
}

function Get-SignCert {
  # 在当前用户个人证书库里找已有的 signings 证书（按 Subject + 代码签名 EKU）
  Get-ChildItem Cert:\CurrentUser\My |
    Where-Object { $_.Subject -like "CN=$Publisher* O=self-signed*" -and $_.HasPrivateKey } |
    Where-Object { $_.EnhancedKeyUsageList.ObjectId -contains $CodeSignOid } |
    Sort-Object NotBefore -Descending |
    Select-Object -First 1
}

function Import-SignCert {
  # 证书库里没有时，从 PFX 备份导入（首次在另一台机器上使用时的路径）
  if (-not (Test-Path $PfxPath)) { return $null }
  $pass = if (Test-Path $PassPath) { (Get-Content $PassPath -Raw) }
          else { throw "缺少 $PassPath（PFX 密码与 PFX 一同生成）" }
  Write-Host "从 PFX 导入证书到 Cert:\CurrentUser\My ..."
  Import-PfxCertificate -FilePath $PfxPath -CertStoreLocation Cert:\CurrentUser\My `
    -Password (ConvertTo-SecureString $pass -AsPlainText -Force) |
    Select-Object -First 1
}

function Get-WorkingCert {
  $cert = Get-SignCert
  if (-not $cert) { $cert = Import-SignCert }
  if (-not $cert) {
    Write-Error "未找到签名证书。请先运行: task cert"
    exit 1
  }
  $cert
}

if ($GenerateCert) {
  # ---- 生成（或复用）自签名代码签名证书，并导出 PFX/CER 备份 ----
  New-Item -ItemType Directory -Force -Path $SignDir | Out-Null

  $cert = Get-SignCert
  if ($cert) {
    Write-Host "已存在签名证书，复用: $($cert.Thumbprint) (有效期至 $($cert.NotAfter))"
  } else {
    $cert = New-SelfSignedCertificate `
      -Type CodeSigningCert `
      -Subject $Subject `
      -CertStoreLocation Cert:\CurrentUser\My `
      -KeyUsage DigitalSignature `
      -KeyExportPolicy Exportable `
      -KeyAlgorithm RSA -KeyLength 2048 `
      -HashAlgorithm SHA256 `
      -NotAfter ((Get-Date).AddYears(5)) `
      -FriendlyName "$Publisher (self-signed code signing)"
    Write-Host "生成新证书: $($cert.Thumbprint) (有效期 5 年)"
  }

  # 随机 PFX 密码（存在 build/signing/password.txt，与 PFX 配套）
  $pass = if (Test-Path $PassPath) { (Get-Content $PassPath -Raw) }
          else {
            $chars = 'abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789'.ToCharArray()
            $rand = 1..24 | ForEach-Object { $chars | Get-Random }
            $p = -join $rand
            Set-Content -Path $PassPath -Value $p -NoNewline
            $p
          }

  Export-PfxCertificate -Cert $cert -FilePath $PfxPath -Force `
    -Password (ConvertTo-SecureString $pass -AsPlainText -Force) | Out-Null
  Export-Certificate  -Cert $cert -FilePath $CerPath -Force -Type CERT | Out-Null
  Set-Content -Path (Join-Path $SignDir 'thumbprint.txt') -Value $cert.Thumbprint

  Write-Host ""
  Write-Host "PFX 备份:  $PfxPath"
  Write-Host "公钥证书:  $CerPath"
  Write-Host "下一步: task build（构建后自动签名），再运行 task trust 让本机信任该签名"
  exit 0
}

if ($Trust) {
  # ---- 把证书装进"当前用户-受信任的根/受信任的人" ----
  $cert = Get-WorkingCert
  if (-not (Test-Path $CerPath)) {
    Export-Certificate -Cert $cert -FilePath $CerPath -Force -Type CERT | Out-Null
  }
  # 导入到当前用户"受信任的根证书颁发机构"（可能弹出系统确认框，请点"是"）
  Import-Certificate -FilePath $CerPath -CertStoreLocation Cert:\CurrentUser\Root | Out-Null
  Import-Certificate -FilePath $CerPath -CertStoreLocation Cert:\CurrentUser\TrustedPeople | Out-Null
  Write-Host ""
  Write-Host "证书已装入 当前用户-受信任的根/受信任的人:"
  Write-Host "  $($cert.Subject)  $($cert.Thumbprint)"
  Write-Host "本机签名 wwtool.exe 现在显示为有效签名；重新运行 task sign 后 exe 即生效"
  exit 0
}

# ---- 默认: 签名 exe ----
if (-not (Test-Path $ExePath)) {
  Write-Error "未找到 $ExePath，先 task build"
  exit 2
}

$cert = Get-WorkingCert
$common = @{ FilePath = $ExePath; Certificate = $cert; HashAlgorithm = 'SHA256' }

# 优先带 RFC3161 时间戳签名（时间戳让签名在证书过期后仍可被验证）
$result = $null
try {
  $result = Set-AuthenticodeSignature @common -TimeStampServer $TimestampServer
} catch { }

if (-not $result -or -not $result.SignerCertificate) {
  Write-Host "时间戳服务器不可达，降级为不带时间戳签名"
  $result = Set-AuthenticodeSignature @common
}

if (-not $result -or -not $result.SignerCertificate) {
  Write-Error "签名失败"
  exit 3
}

Write-Host ""
Write-Host ("签名完成: {0}" -f $ExePath)
Write-Host ("签名者:   {0}  ({1})" -f $result.SignerCertificate.Subject, $result.SignerCertificate.Thumbprint)
Write-Host ("状态:     {0}  ({1})" -f $result.Status, $result.StatusMessage)
if ($result.TimeStamperCertificate) {
  Write-Host ("时间戳:   {0}" -f $result.TimeStamperCertificate.Subject)
}
if ($result.Status -ne 'Valid') {
  Write-Host ""
  Write-Host "签名未受本机信任(自签名证书不在受信任的根里)，运行 task trust 后状态变为 Valid"
}
exit 0
