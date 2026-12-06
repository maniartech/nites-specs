# Load variables from .env file
$envFile = Join-Path $PSScriptRoot "..\.env"
if (Test-Path $envFile) {
    Get-Content $envFile | Where-Object { $_ -match '=' -and $_ -notmatch '^#' } | ForEach-Object {
        $name, $value = $_.Split('=', 2)
        $name = $name.Trim()
        $value = $value.Trim().Trim('"').Trim("'")
        Set-Variable -Name $name -Value $value -Force
    }
} else {
    Write-Error ".env file not found at $envFile"
    exit 1
}

# Resolve variables
$currentDir = (Resolve-Path (Join-Path $PSScriptRoot "..\")).Path
$miscDir = Join-Path $currentDir $MISC_DIR
$buildDir = Join-Path $currentDir $BUILD_DIR
$modulesDir = Join-Path $currentDir $MODULES_DIR

# Handle OUTPUT_FILE_NAME variable interpolation
if ($OUTPUT_FILE_NAME -match '\$\{OUTPUT_FILE_PREFIX\}' -or $OUTPUT_FILE_NAME -match '\$OUTPUT_FILE_PREFIX') {
    $OUTPUT_FILE_NAME = $OUTPUT_FILE_NAME.Replace('${OUTPUT_FILE_PREFIX}', $OUTPUT_FILE_PREFIX).Replace('$OUTPUT_FILE_PREFIX', $OUTPUT_FILE_PREFIX)
}
if ($OUTPUT_FILE_NAME -match '\$\{PROJECT_VERSION\}' -or $OUTPUT_FILE_NAME -match '\$PROJECT_VERSION') {
    $OUTPUT_FILE_NAME = $OUTPUT_FILE_NAME.Replace('${PROJECT_VERSION}', $PROJECT_VERSION).Replace('$PROJECT_VERSION', $PROJECT_VERSION)
}

$tempMarkdown = Join-Path $buildDir "temp_combined.md"
$metadataFile = Join-Path $miscDir "metadata.md"

# Ensure build directory exists
if (-not (Test-Path $buildDir)) {
    New-Item -ItemType Directory -Path $buildDir | Out-Null
}

$utf8NoBom = New-Object System.Text.UTF8Encoding $false

Write-Host "Updating build date in metadata..."
$currentDateTime = Get-Date -Format "yyyy-MM-dd"
$metadataFileAbs = [System.IO.Path]::GetFullPath($metadataFile)
$metadataContent = [System.IO.File]::ReadAllText($metadataFileAbs)
$metadataContent = $metadataContent -replace '(?m)^date:.*', "date: $currentDateTime"
[System.IO.File]::WriteAllText($metadataFileAbs, $metadataContent, $utf8NoBom)

Write-Host "Preparing combined markdown..."
$combinedContent = New-Object System.Text.StringBuilder

# Add metadata
if (Test-Path $metadataFile) {
    $meta = [System.IO.File]::ReadAllText($metadataFileAbs)
    $null = $combinedContent.AppendLine($meta)
}

# Get list of folders in modules directory, sorted
$folders = Get-ChildItem -Path $modulesDir -Directory | Sort-Object Name

foreach ($folder in $folders) {
    Write-Host "Processing module: $($folder.Name)"
    
    # Append page break
    $null = $combinedContent.AppendLine("`n<div style='page-break-after: always;'></div>`n")
    
    # Check for intro files (0.intro.md or 0-intro.md)
    $introFile = Join-Path $folder.FullName "0.intro.md"
    if (-not (Test-Path $introFile)) {
        $introFile = Join-Path $folder.FullName "0-intro.md"
    }
    
    if (Test-Path $introFile) {
        $introContent = [System.IO.File]::ReadAllText($introFile)
        $null = $combinedContent.AppendLine($introContent)
    }
    
    # Append other chapter files, sorted
    $chapters = Get-ChildItem -Path $folder.FullName -Filter *.md | Sort-Object Name
    foreach ($chapter in $chapters) {
        if ($chapter.FullName -ne $introFile) {
            Write-Host "  Adding chapter: $($chapter.Name)"
            $null = $combinedContent.AppendLine("`n")
            $chapterContent = [System.IO.File]::ReadAllText($chapter.FullName)
            $null = $combinedContent.AppendLine($chapterContent)
        }
    }
}

$tempMarkdownAbs = [System.IO.Path]::GetFullPath($tempMarkdown)
[System.IO.File]::WriteAllText($tempMarkdownAbs, $combinedContent.ToString(), $utf8NoBom)

# Generate filenames
$outputDoc = Join-Path $buildDir "$OUTPUT_FILE_NAME.docx"
$outputLatex = Join-Path $buildDir "$OUTPUT_FILE_NAME.tex"

Write-Host "Generating LaTeX intermediate file..."
# Run pandoc to generate LaTeX
pandoc -s $tempMarkdown -o $outputLatex `
    --toc --toc-depth=2 `
    --from=markdown --to=latex `
    --lua-filter=./filters/add-page-breaks.lua `
    --lua-filter=./filters/adjust-headings.lua `
    --verbose

Write-Host "Generating Word document from LaTeX..."
# Use reference doc if available, preference given to template.odt or template.dotx
$refDoc = Join-Path $miscDir "template.odt"
if (-not (Test-Path $refDoc)) {
    $refDoc = Join-Path $miscDir "template.dotx"
}

# Straight from the markdown: going through the LaTeX file loses every table
# with wrapped columns (pandoc cannot read back its own p{} column specs) and
# the filters' Word page breaks.
pandoc -s $tempMarkdown -o $outputDoc `
    --toc --toc-depth=2 `
    --from=markdown --to=docx `
    --reference-doc=$refDoc `
    --lua-filter=./filters/add-page-breaks.lua `
    --lua-filter=./filters/adjust-headings.lua `
    --verbose

Write-Host "Word document generated at: $outputDoc"

# Copy generated word document to root
$rootDoc = Join-Path $currentDir "$OUTPUT_FILE_NAME.docx"
Copy-Item -Path $outputDoc -Destination $rootDoc -Force
Write-Host "Copied Word doc to root: $rootDoc"

# Convert to PDF
Write-Host "Converting Word document to PDF..."
$pdfScript = Join-Path $PSScriptRoot "generate-pdf.ps1"
powershell.exe -ExecutionPolicy Bypass -File $pdfScript $rootDoc

# README.md is hand-written and is not generated by the build.

Write-Host "Build completed successfully!"
