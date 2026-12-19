# Native Windows control crops for the D5 specimen sheet (docs/spec/ux-polish.md):
# WPF's own Button, ToggleButton, TextBox, ListBoxItem, TextBlock and keypad
# Button in the crop sizes of app/specimen.ts, saved as
# <out>/<scheme>/native-<part>-<state>.png. Run by scripts/refs/windows.ps1 on
# the Windows runner with Windows PowerShell 5.1 (WPF lives in .NET Framework),
# CI only; not part of the app. WinUI 3 Gallery is not installed: it ships from
# the Store as an MSIX and its controls cannot be put in one state on demand.
#
# States: rest, focus (Keyboard.Focus), disabled (IsEnabled = false), selected
# (ToggleButton.IsChecked, ListBoxItem.IsSelected). Hover is not captured: WPF
# styles read IsMouseOver from a real pointer, which cannot be set from code.
# The sheet has no native sample either. specimen.html lists those as missing.
param([string]$Scheme = 'light', [string]$Out = 'scripts/refs/out/windows/light')
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName PresentationFramework, PresentationCore, WindowsBase

New-Item -ItemType Directory -Force -Path $Out | Out-Null
$parts = @(
  @{ name = 'button-primary'; states = @('rest','focus','disabled'); w = 180; h = 72 },
  @{ name = 'button-secondary'; states = @('rest','focus','disabled'); w = 180; h = 72 },
  @{ name = 'button-plain'; states = @('rest','focus','disabled'); w = 180; h = 72 },
  @{ name = 'chip-on'; states = @('rest','focus','disabled'); w = 140; h = 72 },
  @{ name = 'chip-off'; states = @('rest','focus','disabled'); w = 140; h = 72 },
  @{ name = 'field-empty'; states = @('rest','focus'); w = 260; h = 96 },
  @{ name = 'field-filled'; states = @('rest','focus','disabled'); w = 260; h = 96 },
  @{ name = 'row'; states = @('rest','selected','disabled'); w = 260; h = 76 },
  @{ name = 'page-header'; states = @('rest'); w = 260; h = 80 },
  @{ name = 'numpad-key'; states = @('rest','focus'); w = 96; h = 80 }
)

function New-Control($part, $state) {
  $c = $null
  switch ($part) {
    'button-primary' { $c = New-Object System.Windows.Controls.Button; $c.Content = 'Save' }
    'button-secondary' { $c = New-Object System.Windows.Controls.Button; $c.Content = 'Cancel' }
    'button-plain' {
      $c = New-Object System.Windows.Controls.Button; $c.Content = 'More'
      $c.Background = [System.Windows.Media.Brushes]::Transparent
      $c.BorderBrush = [System.Windows.Media.Brushes]::Transparent
    }
    'chip-on' {
      $c = New-Object System.Windows.Controls.Primitives.ToggleButton; $c.Content = 'All'; $c.IsChecked = $true
    }
    'chip-off' {
      $c = New-Object System.Windows.Controls.Primitives.ToggleButton; $c.Content = 'All'; $c.IsChecked = $false
    }
    'field-empty' {
      $c = New-Object System.Windows.Controls.TextBox; $c.Width = 220
      # WPF on .NET Framework (Windows PowerShell 5.1) has no placeholder property: an empty box.
      $c.Text = ''
    }
    'field-filled' {
      $c = New-Object System.Windows.Controls.TextBox; $c.Width = 220; $c.Text = 'Ada'
    }
    'row' {
      $c = New-Object System.Windows.Controls.ListBoxItem; $c.Content = 'Item one'; $c.Width = 220
      if ($state -eq 'selected') { $c.IsSelected = $true }
    }
    'page-header' {
      $c = New-Object System.Windows.Controls.TextBlock; $c.Text = 'Settings'; $c.FontSize = 28
    }
    'numpad-key' {
      $c = New-Object System.Windows.Controls.Button; $c.Content = '7'; $c.Width = 84; $c.Height = 46
    }
  }
  if ($state -eq 'disabled') { $c.IsEnabled = $false }
  return $c
}

foreach ($p in $parts) {
  foreach ($state in $p.states) {
    $page = New-Object System.Windows.Controls.Grid
    $page.Width = $p.w; $page.Height = $p.h
    # The window's theme background shows through, as the app's page does.
    $page.SetResourceReference([System.Windows.Controls.Panel]::BackgroundProperty, 'ThemeBackgroundBrush')
    $page.Background = if ($Scheme -eq 'dark') {
      [System.Windows.Media.BrushConverter]::new().ConvertFromString('#202020')
    } else {
      [System.Windows.Media.BrushConverter]::new().ConvertFromString('#F3F3F3')
    }
    $c = New-Control $p.name $state
    $c.HorizontalAlignment = 'Center'
    $c.VerticalAlignment = 'Center'
    $page.Children.Add($c) | Out-Null
    $page.Measure([System.Windows.Size]::new($p.w, $p.h))
    $page.Arrange([System.Windows.Rect]::new(0, 0, $p.w, $p.h))
    $page.UpdateLayout()
    if ($state -eq 'focus') { $c.Focus() | Out-Null; $page.UpdateLayout() }
    $rtb = New-Object System.Windows.Media.Imaging.RenderTargetBitmap($p.w, $p.h, 96, 96, [System.Windows.Media.PixelFormats]::Pbgra32)
    $rtb.Render($page)
    $enc = New-Object System.Windows.Media.Imaging.PngBitmapEncoder
    $enc.Frames.Add([System.Windows.Media.Imaging.BitmapFrame]::Create($rtb))
    $path = Join-Path $Out ("native-{0}-{1}.png" -f $p.name, $state)
    $fs = [System.IO.File]::Create($path)
    try { $enc.Save($fs) } finally { $fs.Close() }
  }
}
Get-ChildItem $Out
