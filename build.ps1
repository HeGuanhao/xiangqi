[CmdletBinding()]
param(
    [switch]$AutoUpdate,
    [switch]$SignUpdate,
    [switch]$GenerateResources
)

$ErrorActionPreference = 'Stop'
Push-Location -LiteralPath $PSScriptRoot
try {
    if ((go env GOOS) -ne 'windows' -or (go env GOARCH) -ne 'amd64') {
        throw '请在 Windows x64 环境构建便携版。'
    }
    if ($GenerateResources) {
        go generate .
        if ($LASTEXITCODE) { throw '生成程序资源失败，请检查 windres。' }
    }
    $flags = '-s -w -H=windowsgui'
    if ($AutoUpdate -or $SignUpdate) { $flags += ' -X main.channel=stable' }
    go build -buildvcs=false -trimpath -ldflags $flags -o 'dist/象棋.exe' .
    if ($LASTEXITCODE) { throw '构建失败。若程序正在使用，请退出后重试。' }
    $options = @('-dir', (Resolve-Path -LiteralPath 'dist').Path)
    if ($SignUpdate) { $options += '-sign' }
    go run ./tools/release @options
    if ($LASTEXITCODE) { throw '打包或签名失败，请检查上面的提示。' }
    & '.\dist\象棋.exe' -version | Out-Host
    if ($LASTEXITCODE) { throw '无法读取成品版本。' }
} finally {
    Pop-Location
}
