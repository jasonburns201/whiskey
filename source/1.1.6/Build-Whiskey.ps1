# Builds Whiskey 1.1.6 from its source package (GPL-3.0-or-later). Needs Rust 1.98.1 (MSVC), the Visual Studio C++ tools and the Windows SDK.
# Unpack source.zip (on GitHub: Whiskey-1.1.6-source.zip), then: powershell -File Build-Whiskey.ps1 -Source <that folder>
param([Parameter(Mandatory)][string]$Source)
$src = (Resolve-Path -LiteralPath $Source).Path; $out = Join-Path $src 'target'; $s = [string][char]31
$env:RUSTFLAGS = $null; $env:VODKA_BUILD_ID = 'dev'
function Build($where, $folder, $flags, [string[]]$what) {
    $env:CARGO_TARGET_DIR = Join-Path $out $folder; $env:CARGO_ENCODED_RUSTFLAGS = $flags
    Push-Location (Join-Path $src $where); & cargo @what; $code = $LASTEXITCODE; Pop-Location
    if ($code) { throw "Building $folder failed ($code)" }
}
# 1. The Native engine. 2. The launcher, which carries Native's three files. 3. The usual engine, tuned with the notes of a training run.
Build 'native' 'native' $null @('build', '--release', '-p', 'darner-native', '-p', 'darner-pack')
# (And once more for AMD's Zen 2, tuned with the notes of a training run. The launcher carries both and picks by the processor.)
$zen = @('-C', 'target-cpu=znver2', '-C', 'target-feature=-sse4a', '-C', "profile-use=$(Join-Path $src 'build-1.1.6\native.profdata')", '-C', 'llvm-args=-hot-callsite-threshold=750') -join $s
Build 'native' 'zen' $zen @('build', '--release', '-p', 'darner-native', '--lib', '--target', 'x86_64-pc-windows-msvc')
$env:WHISKEY_ZEN_KIT = Join-Path $out 'zen\x86_64-pc-windows-msvc\release'
$env:WHISKEY_NATIVE_KIT = Join-Path $out 'native\release'
Build 'launcher\src-tauri' 'launcher' $null @('build', '--release')
# (If the folder has a space in its name, dxc needs the small helper build-1.1.6\dxc_paths.rs: rustc it, and point DXC at it.)
$tuned = @('-C', 'target-cpu=x86-64-v3', '-C', "profile-use=$(Join-Path $src 'build-1.1.6\whiskey.profdata')", '-C', 'llvm-args=-hot-callsite-threshold=750') -join $s
Build '.' 'usual' $tuned @('rustc', '--release', '-p', 'larp', '--bin', 'vodka', '--', '-C', 'lto=thin')
Write-Host "Done: $out\launcher\release\larp-launcher.exe is Whiskey.exe, $out\usual\release\vodka.exe is the usual engine."
