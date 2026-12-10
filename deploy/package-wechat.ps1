param(
    [Parameter(Mandatory)]
    [ValidatePattern('^wx[a-f0-9]{16}$')]
    [string]$AppId,

    [Parameter(Mandatory)]
    [uri]$ApiBase,

    [ValidateSet('fresh_fruit', 'supermarket', 'general_retail')]
    [string]$Preset = 'fresh_fruit',

    [string]$AppName = '',

    [string]$OutputDir = '',

    [switch]$FullCommerce,

    [switch]$Demo
)

$ErrorActionPreference = 'Stop'
if (!$ApiBase.IsAbsoluteUri -or $ApiBase.Scheme -ne 'https' -or $ApiBase.UserInfo -or $ApiBase.Query -or $ApiBase.Fragment) {
    throw 'ApiBase must be an HTTPS URL with no credentials, query, or fragment.'
}

$presetAppNames = @{
    fresh_fruit    = '鲜果集'
    supermarket    = '优鲜生活超市'
    general_retail = '精选生活馆'
}

$presetThemes = @{
    fresh_fruit    = [ordered]@{
        light = [ordered]@{
            navBgColor     = '#f4f7f2'
            homeNavBgColor = '#d3efb6'
            navTxtStyle    = 'black'
            bgColor        = '#f4f7f2'
            bgTxtStyle     = 'dark'
            cardBgColor    = '#ffffff'
        }
        dark  = [ordered]@{
            navBgColor     = '#111914'
            homeNavBgColor = '#14241a'
            navTxtStyle    = 'white'
            bgColor        = '#0e1511'
            bgTxtStyle     = 'light'
            cardBgColor    = '#18221c'
        }
    }
    supermarket    = [ordered]@{
        light = [ordered]@{
            navBgColor     = '#f3f7fc'
            homeNavBgColor = '#d6ecff'
            navTxtStyle    = 'black'
            bgColor        = '#f3f7fc'
            bgTxtStyle     = 'dark'
            cardBgColor    = '#ffffff'
        }
        dark  = [ordered]@{
            navBgColor     = '#0e1624'
            homeNavBgColor = '#0f223a'
            navTxtStyle    = 'white'
            bgColor        = '#0b111c'
            bgTxtStyle     = 'light'
            cardBgColor    = '#152033'
        }
    }
    general_retail = [ordered]@{
        light = [ordered]@{
            navBgColor     = '#f5f6f8'
            homeNavBgColor = '#e2e8f0'
            navTxtStyle    = 'black'
            bgColor        = '#f5f6f8'
            bgTxtStyle     = 'dark'
            cardBgColor    = '#ffffff'
        }
        dark  = [ordered]@{
            navBgColor     = '#111520'
            homeNavBgColor = '#161e2e'
            navTxtStyle    = 'white'
            bgColor        = '#0d1018'
            bgTxtStyle     = 'light'
            cardBgColor    = '#181e2c'
        }
    }
}

if ([string]::IsNullOrWhiteSpace($AppName)) {
    $AppName = $presetAppNames[$Preset]
} else {
    $AppName = $AppName.Trim()
}

function Write-Utf8NoBom {
    param(
        [Parameter(Mandatory)][string]$Path,
        [Parameter(Mandatory)][string]$Content
    )
    $utf8NoBom = [System.Text.UTF8Encoding]::new($false)
    [System.IO.File]::WriteAllText($Path, $Content, $utf8NoBom)
}

$root = Split-Path -Parent $PSScriptRoot
if ([string]::IsNullOrWhiteSpace($OutputDir)) {
    $output = Join-Path $root ("bin/wechat-release-$Preset-" + [DateTime]::UtcNow.ToString('yyyyMMdd-HHmmss'))
} elseif ([System.IO.Path]::IsPathRooted($OutputDir)) {
    $output = $OutputDir
} else {
    $output = Join-Path $root $OutputDir
}

if (Test-Path -LiteralPath $output) {
    $existingMp = Join-Path $output 'miniprogram'
    if (Test-Path -LiteralPath $existingMp) {
        Remove-Item -LiteralPath $existingMp -Recurse -Force
    }
} else {
    New-Item -Path $output -ItemType Directory -Force | Out-Null
}

Copy-Item -LiteralPath (Join-Path $root 'miniprogram') -Destination $output -Recurse

$project = Get-Content -LiteralPath (Join-Path $root 'project.config.json') -Raw -Encoding utf8 | ConvertFrom-Json
$project.appid = $AppId
$project.projectname = $AppName
$project.description = "$AppName 微信小程序"
$project.setting.urlCheck = $true
Write-Utf8NoBom -Path (Join-Path $output 'project.config.json') -Content ($project | ConvertTo-Json -Depth 15)

$clientConfig = [ordered]@{
    baseURL     = $ApiBase.AbsoluteUri.TrimEnd('/')
    appName     = $AppName
    preset      = $Preset
    demo        = $Demo.IsPresent
    catalogOnly = !$FullCommerce.IsPresent
} | ConvertTo-Json -Compress
Write-Utf8NoBom -Path (Join-Path $output 'miniprogram/config.js') -Content ('module.exports = ' + $clientConfig + "`n")

$themePath = Join-Path $output 'miniprogram/theme.json'
$themeJson = $presetThemes[$Preset] | ConvertTo-Json -Depth 10
Write-Utf8NoBom -Path $themePath -Content ($themeJson + "`n")

$appPath = Join-Path $output 'miniprogram/app.json'
$app = Get-Content -LiteralPath $appPath -Raw -Encoding utf8 | ConvertFrom-Json
$app.window.navigationBarTitleText = $AppName
if (!$FullCommerce.IsPresent) {
    $app.PSObject.Properties.Remove('requiredPrivateInfos')
}
Write-Utf8NoBom -Path $appPath -Content (($app | ConvertTo-Json -Depth 10) + "`n")

$output
