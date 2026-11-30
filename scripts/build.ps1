# Собирает Saturn Builder в bin\Saturn Builder.exe.
#
# Fyne требует CGO. Быстрее всего LLVM-MinGW (clang + lld), но подойдёт и
# MinGW-w64 gcc. Скрипт ищет clang, при отсутствии — gcc.
#
# Иконка и свойства файла берутся из rsrc_windows_amd64.syso. Если найден
# llvm-windres, ресурс пересобирается из app_windows.rc перед сборкой.
param(
    [string]$Output = "bin",
    [string]$ExeName = "Saturn Builder.exe"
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

# Ресурс с иконкой и описанием файла. Обновляем его, если есть windres:
# сначала llvm-windres из LLVM-MinGW, затем GNU windres из MinGW/MSYS2.
$windres = Get-Command llvm-windres -ErrorAction SilentlyContinue
if (-not $windres) {
    $clangPath = Find-Clang
    if ($clangPath) {
        $candidate = Join-Path (Split-Path $clangPath) "llvm-windres.exe"
        if (Test-Path $candidate) { $windres = Get-Item $candidate }
    }
    if (-not $windres) { $windres = Get-Command windres -ErrorAction SilentlyContinue }
}
if ($windres -and (Test-Path "app_windows.rc") -and (Test-Path "assets\logo.ico")) {
    & $windres --input-format=rc --output-format=coff --target=pe-x86-64 -i app_windows.rc -o rsrc_windows_amd64.syso
    if ($LASTEXITCODE -ne 0) {
        Write-Host "warning: не удалось пересобрать ресурс окна, используется готовый rsrc_windows_amd64.syso"
    } else {
        Write-Host "resources: app_windows.rc → rsrc_windows_amd64.syso"
    }
}

$exePath = Join-Path $Output $ExeName
Write-Host "go build -o $exePath"
go build -trimpath -ldflags "-s -w -H=windowsgui" -o $exePath .
if ($LASTEXITCODE -ne 0) {
    exit $LASTEXITCODE
}

Write-Host "Готово: $exePath"
