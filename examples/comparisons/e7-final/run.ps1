param(
    [string]$OutputDirectory = '',
    [ValidateSet(32, 64)][int]$CPUQueue = 32,
    [int]$Repeats = 3,
    [string]$Case = ''
)

$ErrorActionPreference = 'Stop'
$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
if ($OutputDirectory -eq '') {
    $name = 'scenario-compare-' + [DateTime]::UtcNow.ToString('yyyyMMddTHHmmssZ') + '-' + [Guid]::NewGuid().ToString('N')
    $OutputDirectory = Join-Path $repoRoot ('.repo-backups\' + $name)
}
$outputPath = [IO.Path]::GetFullPath($OutputDirectory)
if (Test-Path -LiteralPath $outputPath) {
    throw "Refusing existing artifact destination '$outputPath'; choose a fresh directory."
}
$binaryPath = Join-Path $repoRoot '.repo-backups\scenario-compare.exe'
$env:GOCACHE = Join-Path $repoRoot '.repo-backups\scenario-compare-go-cache'

Push-Location (Join-Path $repoRoot 'simulator')
try {
    & go build -o $binaryPath ./cmd/scenario-compare
    if ($LASTEXITCODE -ne 0) { throw 'scenario-compare build failed' }
    $goEnvironment = & go env GOVERSION GOOS GOARCH GOAMD64
    if ($LASTEXITCODE -ne 0) { throw 'go env failed' }
}
finally {
    Pop-Location
}

$cpu = Get-CimInstance Win32_Processor | Select-Object -First 1
$computer = Get-CimInstance Win32_ComputerSystem
$operatingSystem = Get-CimInstance Win32_OperatingSystem
$powerPlan = (& powercfg /getactivescheme | Out-String).Trim()
$metadata = [ordered]@{
    os = $operatingSystem.Caption
    osVersion = $operatingSystem.Version
    osBuild = $operatingSystem.BuildNumber
    cpu = $cpu.Name.Trim()
    physicalCores = $cpu.NumberOfCores
    logicalProcessors = $cpu.NumberOfLogicalProcessors
    memoryBytes = [uint64]$computer.TotalPhysicalMemory
    powerPlan = $powerPlan
    goEnvironment = @($goEnvironment)
    buildCommand = 'go build -o .repo-backups/scenario-compare.exe ./cmd/scenario-compare'
    gomaxprocsEnvironment = $env:GOMAXPROCS
    gogcEnvironment = $env:GOGC
    gomemlimitEnvironment = $env:GOMEMLIMIT
    engineOwner = 'One goroutine per fresh serial worker; UI and pacing disabled.'
    isolation = 'No affinity or machine-wide isolation; local services and heavy frontend checks stopped.'
}
$environmentPath = Join-Path $repoRoot ('.repo-backups\scenario-compare-environment-' + [Guid]::NewGuid().ToString('N') + '.json')
$encoding = New-Object Text.UTF8Encoding($false)
try {
    [IO.File]::WriteAllText($environmentPath, ($metadata | ConvertTo-Json -Depth 5) + "`n", $encoding)
    $arguments = @('-repo-root', $repoRoot, '-output', $outputPath, '-cpu-queue', $CPUQueue,
        '-repeats', $Repeats, '-environment', $environmentPath)
    if ($Case -ne '') { $arguments += @('-case', $Case) }
    & $binaryPath @arguments
    if ($LASTEXITCODE -ne 0) { throw 'scenario-compare campaign failed' }
}
finally {
    Remove-Item -LiteralPath $environmentPath -ErrorAction SilentlyContinue
}
