# 一键编译 雾中书.exe（Windows PowerShell 7 / 5.1 均可）
# 需要先装 Go 1.21+（https://go.dev/dl/），装完重开终端。
$ErrorActionPreference = 'Stop'
$root = $PSScriptRoot
Push-Location (Join-Path $root 'src')
try {
    $env:CGO_ENABLED = '0'
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    go build -trimpath -ldflags '-s -w' -o (Join-Path $root '雾中书.exe') .
    if ($LASTEXITCODE -ne 0) { throw "go build 失败，退出码 $LASTEXITCODE" }
    $f = Get-Item -LiteralPath (Join-Path $root '雾中书.exe')
    "编译完成：{0}（{1:N1} MB）" -f $f.FullName, ($f.Length / 1MB)

    # 同步网页版目录（GitHub Pages 从 docs/ 发布）
    $docs = Join-Path $root 'docs'
    New-Item -ItemType Directory -Force -Path $docs | Out-Null
    Copy-Item -LiteralPath (Join-Path $root 'src\app.html') -Destination (Join-Path $docs 'index.html') -Force
    "网页版已同步：docs/index.html"
}
finally {
    Pop-Location
}