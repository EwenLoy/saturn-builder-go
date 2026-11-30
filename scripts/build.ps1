# Собирает Saturn Builder в bin\saturn.exe.
#
# Fyne требует CGO. Быстрее всего LLVM-MinGW (clang + lld), но подойдёт и
# MinGW-w64 gcc. Скрипт ищет clang, при отсутствии — gcc.
param(
    [string]$Output = "bin"
)

$ErrorActionPreference = "Stop"
$env:CGO_ENABLED = "1"

function Find-Clang {
    foreach ($pattern in @(
        (Join-Path $env:LOCALAPPDATA "llvm-mingw\*\bin\clang.exe"),
        "D:\llvm-mingw\*\bin\clang.exe",
        "C:\llvm-mingw\*\bin\clang.exe",
        "D:\llvm-mingw\bin\clang.exe",
        "C:\llvm-mingw\bin\clang.exe"
    )) {
        $found = Get-ChildItem -Path $pattern -ErrorAction SilentlyContinue | Select-Object -First 1
        if ($found) { return $found.FullName }
    }
    $onPath = Get-Command clang -ErrorAction SilentlyContinue
    if ($onPath) { return $onPath.Source }
    return $null
}

if (-not $env:CC) {
    $clang = Find-Clang
    if ($clang) {
        $env:CC = $clang
        $env:CXX = (Join-Path (Split-Path $clang) "clang++.exe")
        $env:PATH = "$(Split-Path $clang);$env:PATH"
        Write-Host "compiler: clang ($clang)"
    } else {
        $gcc = $null
        $onPath = Get-Command gcc -ErrorAction SilentlyContinue
        if ($onPath) { $gcc = $onPath.Source }
        if (-not $gcc) {
            foreach ($candidate in @(
                "C:\Qt\Tools\mingw1310_64\bin\gcc.exe",
                "C:\msys64\mingw64\bin\gcc.exe",
                "C:\mingw64\bin\gcc.exe"
            )) {
                if (Test-Path $candidate) { $gcc = $candidate; break }
            }
        }
        if (-not $gcc) {
            Write-Error "Не найден C-компилятор. Установите LLVM-MinGW или MinGW-w64 и задайте CC."
        }
        $env:CC = $gcc
        $env:CXX = (Join-Path (Split-Path $gcc) "g++.exe")
        $env:PATH = "$(Split-Path $gcc);$env:PATH"
        Write-Host "compiler: gcc ($gcc)"
    }
}

New-Item -ItemType Directory -Force -Path $Output | Out-Null

Write-Host "go build -o $Output\saturn.exe"
go build -trimpath -ldflags "-s -w -H=windowsgui" -o (Join-Path $Output "saturn.exe") .
if ($LASTEXITCODE -ne 0) {
    exit $LASTEXITCODE
}

Write-Host "Готово: $(Join-Path $Output 'saturn.exe')"
