// Native Windows control crops for the D5 specimen sheet (docs/spec/ux-polish.md):
// WPF's own controls with the .NET 9 Fluent theme (ThemeMode; the .NET Framework
// Aero2 theme on PowerShell 5.1 was classic grey, not Fluent), in the crop sizes
// of app/specimen.ts, saved as <out>/native-<part>-<state>.png. Built and run by
// the refs CI job on windows-latest (CI only; not part of the app).
//
// Fluent theme and ThemeMode:
// https://learn.microsoft.com/en-us/dotnet/desktop/wpf/whats-new/net90
// Resource keys (ApplicationBackgroundBrush, AccentButtonStyle, and the accent
// that AccentButtonStyle takes from the Windows accent colour):
// https://github.com/dotnet/wpf/blob/main/src/Microsoft.DotNet.Wpf/src/Themes/PresentationFramework.Fluent/Resources/Theme/Light.xaml
// https://github.com/dotnet/wpf/blob/main/src/Microsoft.DotNet.Wpf/src/Themes/PresentationFramework.Fluent/Styles/Button.xaml
//
// States: rest, focus (Keyboard.Focus in a shown window; WPF draws the focus
// visual only after keyboard input or with the system "keyboard cues" setting
// on, KeyboardNavigation.cs AlwaysShowFocusVisual = SystemParameters.KeyboardCues,
// so Main turns that user setting on for this session with SPI_SETKEYBOARDCUES), disabled (IsEnabled = false), selected (ToggleButton.IsChecked,
// ListBoxItem.IsSelected). Hover is not captured: WPF styles read IsMouseOver
// from a real pointer, which cannot be set from code. The sheet has no native
// sample either. specimen.html lists those as missing.
//
// Window: the part's crop size plus Margin on each side, cropped back to the
// crop size in the centre, so no window edge is in the crop (same rule as
// app/specimen.ts and the other OS samples).
using System;
using System.Runtime.InteropServices;
using System.IO;
using System.Windows;
using System.Windows.Controls;
using System.Windows.Controls.Primitives;
using System.Windows.Documents;
using System.Windows.Input;
using System.Windows.Media;
using System.Windows.Media.Imaging;
using System.Windows.Threading;

namespace WinControls;

static class Program
{
    // app/specimen.ts SPECIMEN_MARGIN: extra pixels on each side of the part.
    const int Margin = 24;

    sealed record Part(string Name, string[] States, int W, int H);

    static readonly Part[] Parts =
    [
        new("button-primary", ["rest", "focus", "disabled"], 180, 72),
        new("button-secondary", ["rest", "focus", "disabled"], 180, 72),
        new("button-plain", ["rest", "focus", "disabled"], 180, 72),
        new("chip-on", ["rest", "focus", "disabled"], 140, 72),
        new("chip-off", ["rest", "focus", "disabled"], 140, 72),
        new("field-empty", ["rest", "focus"], 260, 96),
        new("field-filled", ["rest", "focus", "disabled"], 260, 96),
        new("row", ["rest", "selected", "disabled"], 260, 76),
        new("page-header", ["rest"], 260, 80),
        new("numpad-key", ["rest", "focus"], 96, 80),
    ];

    [DllImport("user32.dll", SetLastError = true)]
    static extern bool SystemParametersInfo(uint action, uint param, IntPtr value, uint winIni);
    const uint SPI_SETKEYBOARDCUES = 0x100B;

    [STAThread]
    static int Main(string[] args)
    {
        // Before any WPF type reads SystemParameters.KeyboardCues (see the header).
        SystemParametersInfo(SPI_SETKEYBOARDCUES, 0, (IntPtr)1, 0);
        string scheme = "light", outDir = "";
        for (int i = 0; i + 1 < args.Length; i++)
        {
            if (args[i] == "-Scheme" || args[i] == "--scheme") scheme = args[++i];
            else if (args[i] == "-Out" || args[i] == "--out") outDir = args[++i];
        }
        if (outDir.Length == 0)
        {
            Console.Error.WriteLine("usage: win-controls -Scheme light|dark -Out <dir>");
            return 2;
        }
        Directory.CreateDirectory(outDir);
        var app = new Application { ShutdownMode = ShutdownMode.OnExplicitShutdown };
        app.ThemeMode = scheme == "dark" ? ThemeMode.Dark : ThemeMode.Light;
        foreach (var p in Parts)
        {
            foreach (var state in p.States)
            {
                Capture(p, state, outDir);
            }
        }
        app.Shutdown();
        Console.WriteLine($"win-controls: wrote {outDir} ({scheme})");
        return 0;
    }

    static void Capture(Part p, string state, string outDir)
    {
        int winW = p.W + 2 * Margin, winH = p.H + 2 * Margin;
        var page = new Grid { Width = winW, Height = winH };
        // The Fluent theme's page background shows behind the control.
        page.SetResourceReference(Panel.BackgroundProperty, "ApplicationBackgroundBrush");
        var c = MakeControl(p.Name, state);
        c.HorizontalAlignment = HorizontalAlignment.Center;
        c.VerticalAlignment = VerticalAlignment.Center;
        page.Children.Add(c);

        // AdornerDecorator holds the focus visual of the shown window, so the
        // render of root includes it.
        var root = new AdornerDecorator { Child = page, Width = winW, Height = winH };
        var win = new Window
        {
            WindowStyle = WindowStyle.None,
            ResizeMode = ResizeMode.NoResize,
            ShowInTaskbar = false,
            SizeToContent = SizeToContent.WidthAndHeight,
            WindowStartupLocation = WindowStartupLocation.Manual,
            Left = 0,
            Top = 0,
            Content = root,
        };
        win.Show();
        win.Activate();
        win.UpdateLayout();
        if (state == "focus")
        {
            _ = c.Focus();
            _ = Keyboard.Focus(c);
            win.UpdateLayout();
        }
        DoEvents();

        var rtb = new RenderTargetBitmap(winW, winH, 96, 96, PixelFormats.Pbgra32);
        rtb.Render(root);
        var crop = new CroppedBitmap(rtb, new Int32Rect(Margin, Margin, p.W, p.H));
        var enc = new PngBitmapEncoder();
        enc.Frames.Add(BitmapFrame.Create(crop));
        var path = Path.Combine(outDir, $"native-{p.Name}-{state}.png");
        using (var fs = File.Create(path))
        {
            enc.Save(fs);
        }
        win.Close();
        DoEvents();
    }

    static FrameworkElement MakeControl(string part, string state)
    {
        FrameworkElement c;
        switch (part)
        {
            case "button-primary":
                var accent = new Button { Content = "Save" };
                // Fluent's accent button: AccentButtonBackground is the Windows
                // accent (AccentFillColorDefault).
                accent.SetResourceReference(FrameworkElement.StyleProperty, "AccentButtonStyle");
                c = accent;
                break;
            case "button-secondary":
                c = new Button { Content = "Cancel" };
                break;
            case "button-plain":
                c = new Button
                {
                    Content = "More",
                    Background = Brushes.Transparent,
                    BorderBrush = Brushes.Transparent,
                };
                break;
            case "chip-on":
                c = new ToggleButton { Content = "All", IsChecked = true };
                break;
            case "chip-off":
                c = new ToggleButton { Content = "All", IsChecked = false };
                break;
            case "field-empty":
                // WPF's Fluent TextBox has no placeholder property or template
                // part (DefaultTextBoxControlTemplate in Fluent.xaml, and
                // TextBox has no PlaceholderText), so field-empty is an empty box.
                c = new TextBox { Width = 220, Text = "" };
                break;
            case "field-filled":
                c = new TextBox { Width = 220, Text = "Ada" };
                break;
            case "row":
                var item = new ListBoxItem { Content = "Item one", Width = 220 };
                if (state == "selected") item.IsSelected = true;
                c = item;
                break;
            case "page-header":
                c = new TextBlock { Text = "Settings", FontSize = 28 };
                break;
            case "numpad-key":
                c = new Button { Content = "7", Width = 84, Height = 46 };
                break;
            default:
                throw new ArgumentException("unknown part " + part);
        }
        if (state == "disabled") c.IsEnabled = false;
        return c;
    }

    static void DoEvents()
    {
        var frame = new DispatcherFrame();
        Dispatcher.CurrentDispatcher.BeginInvoke(DispatcherPriority.Background, new Action(() => frame.Continue = false));
        Dispatcher.PushFrame(frame);
    }
}
