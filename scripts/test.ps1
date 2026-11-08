#Requires -Version 5.1
<#
.SYNOPSIS
  运行全量测试（根模块 + ui-mygo）。

.DESCRIPTION
  `task build` 会生成 ui-mygo/resource.syso，其中嵌入了 app.manifest 的
  requireAdministrator 清单。syso 会被链接进该包的所有二进制，测试二进制
  也不例外，于是非管理员终端里 go test 会直接失败：
      fork/exec ...ui-mygo.test.exe: The requested operation requires elevation.

  这里在测试期间把 syso 临时挪到 build/（已 gitignore），结束后无论成败都复原，
  使 `task test` 在普通终端里也能跑。

  用法（一般通过 task 驱动）：
    powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test.ps1
#>
$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot
$syso = Join-Path $root 'ui-mygo\resource.syso'
$bak  = Join-Path $root 'build\resource.syso.bak'

Push-Location $root
try {
  # 上一次异常退出可能留下备份，先复原
  if (Test-Path $bak) { Move-Item -Force $bak $syso }

  if (Test-Path $syso) {
    New-Item -ItemType Directory -Force -Path (Join-Path $root 'build') | Out-Null
    Move-Item -Force $syso $bak
  }

  go test ./... wwtool/ui-mygo/...
  $code = $LASTEXITCODE
}
finally {
  if (Test-Path $bak) { Move-Item -Force $bak $syso }
  Pop-Location
}

exit $code
