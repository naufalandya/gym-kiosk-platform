$ErrorActionPreference = "Stop"

$configPath = Join-Path $PSScriptRoot ".env.local"
if (-not (Test-Path -LiteralPath $configPath)) {
    throw "File .env.local belum ada. Salin .env.example lalu isi konfigurasi lokal."
}

foreach ($line in Get-Content -LiteralPath $configPath) {
    $trimmed = $line.Trim()
    if ($trimmed.Length -eq 0 -or $trimmed.StartsWith("#")) {
        continue
    }

    $separator = $trimmed.IndexOf("=")
    if ($separator -lt 1) {
        throw "Baris konfigurasi tidak valid di .env.local."
    }

    $name = $trimmed.Substring(0, $separator).Trim()
    $value = $trimmed.Substring($separator + 1)
    Set-Item -Path "Env:$name" -Value $value
}

go run ./cmd/api
