<#
Run-server helper:
- reads API key from .apiConfig (if present) and sets OPENWEATHERMAP_API_KEY for the session
- starts the built executable if present, otherwise runs via `go run`
#>
$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $scriptDir

if (Test-Path .\.apiConfig) {
    try {
        $k = (Get-Content .\.apiConfig | ConvertFrom-Json).OpenWeatherMapApiKey
        if ($k) { $Env:OPENWEATHERMAP_API_KEY = $k; Write-Host "Loaded API key from .apiConfig" }
    } catch {
        Write-Warning "Could not read .apiConfig: $_"
    }
}

if (Test-Path .\firstProgram.exe) {
    Write-Host "Starting firstProgram.exe (press Ctrl+C to stop)"
    & .\firstProgram.exe
} else {
    Write-Host "Running with 'go run main.go' (press Ctrl+C to stop)"
    go run .\main.go
}
