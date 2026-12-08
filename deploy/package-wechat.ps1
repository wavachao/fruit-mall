param(
    [Parameter(Mandatory)]
    [ValidatePattern('^wx[a-f0-9]{16}$')]
    [string]$AppId,

    [Parameter(Mandatory)]
    [uri]$ApiBase,

    [ValidateNotNullOrEmpty()]
    [string]$AppName = '鲜果集',

    [switch]$FullCommerce,

    [switch]$Demo
)

$ErrorActionPreference = 'Stop'
if (!$ApiBase.IsAbsoluteUri -or $ApiBase.Scheme -ne 'https' -or $ApiBase.UserInfo -or $ApiBase.Query -or $ApiBase.Fragment) {
    throw 'ApiBase must be an HTTPS URL with no credentials, query, or fragment.'
}

$root = Split-Path -Parent $PSScriptRoot
$output = Join-Path $root ('bin/wechat-release-' + [DateTime]::UtcNow.ToString('yyyyMMdd-HHmmss'))
New-Item -Path $output -ItemType Directory | Out-Null
Copy-Item -LiteralPath (Join-Path $root 'miniprogram') -Destination $output -Recurse

$project = Get-Content -LiteralPath (Join-Path $root 'project.config.json') -Raw | ConvertFrom-Json
$project.appid = $AppId
$project.projectname = $AppName
$project.description = "$AppName 微信小程序"
$project.setting.urlCheck = $true
$project | ConvertTo-Json -Depth 15 | Set-Content -LiteralPath (Join-Path $output 'project.config.json') -Encoding utf8

$clientConfig = @{
    baseURL     = $ApiBase.AbsoluteUri.TrimEnd('/')
    appName     = $AppName
    demo        = $Demo.IsPresent
    catalogOnly = !$FullCommerce.IsPresent
} | ConvertTo-Json -Compress
('module.exports = ' + $clientConfig) | Set-Content -LiteralPath (Join-Path $output 'miniprogram/config.js') -Encoding utf8

$appPath = Join-Path $output 'miniprogram/app.json'
$app = Get-Content -LiteralPath $appPath -Raw | ConvertFrom-Json
$app.window.navigationBarTitleText = $AppName
if (!$FullCommerce.IsPresent) {
    $app.PSObject.Properties.Remove('requiredPrivateInfos')
}
$app | ConvertTo-Json -Depth 10 | Set-Content -LiteralPath $appPath -Encoding utf8

$output
