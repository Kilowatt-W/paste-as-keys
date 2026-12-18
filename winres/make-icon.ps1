# Erzeugt winres\icon.ico (16-256 px) und winres\icon.png (256 px, Vorschau).
# Motiv: Tastenkappe mit Klemmbrett-Clip und Konsolen-Prompt ">_" auf Blau-Indigo-Verlauf.
# Aufruf: pwsh -File winres\make-icon.ps1   (danach go-winres make)
Add-Type -AssemblyName System.Drawing

function New-RoundRect([single]$x, [single]$y, [single]$w, [single]$h, [single]$r) {
    $p = [System.Drawing.Drawing2D.GraphicsPath]::new()
    $d = 2 * $r
    $p.AddArc($x, $y, $d, $d, 180, 90)
    $p.AddArc($x + $w - $d, $y, $d, $d, 270, 90)
    $p.AddArc($x + $w - $d, $y + $h - $d, $d, $d, 0, 90)
    $p.AddArc($x, $y + $h - $d, $d, $d, 90, 90)
    $p.CloseFigure()
    return $p
}

function Get-IconPng([int]$s) {
    $bmp = [System.Drawing.Bitmap]::new($s, $s, [System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
    $g = [System.Drawing.Graphics]::FromImage($bmp)
    $g.SmoothingMode = 'AntiAlias'
    $g.PixelOffsetMode = 'HighQuality'
    $g.Clear([System.Drawing.Color]::Transparent)
    $k = $s / 256.0
    $g.ScaleTransform($k, $k)
    $small = $s -le 24

    # Hintergrund: abgerundetes Quadrat, Verlauf Himmelblau -> Indigo
    $bg = New-RoundRect 4 4 248 248 56
    $grad = [System.Drawing.Drawing2D.LinearGradientBrush]::new(
        [System.Drawing.PointF]::new(0, 0), [System.Drawing.PointF]::new(256, 256),
        [System.Drawing.Color]::FromArgb(255, 14, 165, 233), [System.Drawing.Color]::FromArgb(255, 67, 56, 202))
    $g.FillPath($grad, $bg)

    # Tastenkappe: Unterseite (Schatten/Flanke) + Oberseite
    $capX = 36; $capW = 184
    if ($small) { $capX = 28; $capW = 200 }
    $g.FillPath([System.Drawing.SolidBrush]::new([System.Drawing.Color]::FromArgb(90, 15, 23, 42)), (New-RoundRect ($capX + 4) 74 $capW 162 30))
    $g.FillPath([System.Drawing.SolidBrush]::new([System.Drawing.Color]::FromArgb(255, 148, 163, 184)), (New-RoundRect $capX 66 $capW 162 30))
    $topGrad = [System.Drawing.Drawing2D.LinearGradientBrush]::new(
        [System.Drawing.PointF]::new(0, 60), [System.Drawing.PointF]::new(0, 210),
        [System.Drawing.Color]::FromArgb(255, 255, 255, 255), [System.Drawing.Color]::FromArgb(255, 226, 232, 240))
    $g.FillPath($topGrad, (New-RoundRect $capX 60 $capW 146 28))

    # Klemmbrett-Clip oben mittig
    $clip = [System.Drawing.SolidBrush]::new([System.Drawing.Color]::FromArgb(255, 30, 41, 59))
    if ($small) {
        $g.FillPath($clip, (New-RoundRect 88 34 80 44 12))
    } else {
        $g.FillPath($clip, (New-RoundRect 92 36 72 42 12))
        $g.FillEllipse([System.Drawing.SolidBrush]::new([System.Drawing.Color]::FromArgb(255, 14, 165, 233)), 118, 44, 20, 16)
    }

    # Prompt ">_" als Linien (skaliert sauber, keine Schriftabhaengigkeit)
    $w = 22; if ($small) { $w = 30 }
    $pen = [System.Drawing.Pen]::new([System.Drawing.Color]::FromArgb(255, 67, 56, 202), $w)
    $pen.StartCap = 'Round'; $pen.EndCap = 'Round'; $pen.LineJoin = 'Round'
    $g.DrawLines($pen, [System.Drawing.PointF[]]@(
        [System.Drawing.PointF]::new(76, 104), [System.Drawing.PointF]::new(118, 136), [System.Drawing.PointF]::new(76, 168)))
    $pen.Color = [System.Drawing.Color]::FromArgb(255, 14, 165, 233)
    $g.DrawLine($pen, 136, 170, 184, 170)

    $g.Dispose()
    $ms = [System.IO.MemoryStream]::new()
    $bmp.Save($ms, [System.Drawing.Imaging.ImageFormat]::Png)
    $bmp.Dispose()
    return , $ms.ToArray()
}

$dir = $PSScriptRoot
$sizes = 16, 20, 24, 32, 40, 48, 64, 128, 256
$pngs = foreach ($s in $sizes) { , (Get-IconPng $s) }
[System.IO.File]::WriteAllBytes((Join-Path $dir 'icon.png'), $pngs[-1])

# ICO mit PNG-Eintraegen (ab Vista fuer alle Groessen zulaessig)
$out = [System.IO.MemoryStream]::new()
$bw = [System.IO.BinaryWriter]::new($out)
$bw.Write([uint16]0); $bw.Write([uint16]1); $bw.Write([uint16]$sizes.Count)
$offset = 6 + 16 * $sizes.Count
for ($i = 0; $i -lt $sizes.Count; $i++) {
    $s = $sizes[$i]; $len = $pngs[$i].Length
    $b = if ($s -ge 256) { 0 } else { $s }
    $bw.Write([byte]$b); $bw.Write([byte]$b); $bw.Write([byte]0); $bw.Write([byte]0)
    $bw.Write([uint16]1); $bw.Write([uint16]32); $bw.Write([uint32]$len); $bw.Write([uint32]$offset)
    $offset += $len
}
foreach ($p in $pngs) { $bw.Write($p) }
$bw.Flush()
[System.IO.File]::WriteAllBytes((Join-Path $dir 'icon.ico'), $out.ToArray())
"icon.ico: $($sizes -join ', ') px, $($out.Length) Bytes"
