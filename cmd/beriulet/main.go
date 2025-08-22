package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"github.com/gotk3/gotk3/glib"
	"github.com/gotk3/gotk3/gtk"
	webkit "github.com/sourcegraph/go-webkit2gtk/webkit2"
)

type Config struct {
	Homepage     string `json:"homepage"`
	SearchEngine string `json:"search_engine"`
	DarkUI       bool   `json:"dark_ui"`
}

func defaultConfig() Config {
	return Config{
		Homepage:     "https://www.google.com",
		SearchEngine: "https://duckduckgo.com/?q=%s",
		DarkUI:       true,
	}
}

func cfgPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "beriulet", "config.json")
}

func ensureConfig() Config {
	path := cfgPath()
	if _, err := os.Stat(path); os.IsNotExist(err) {
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		b, _ := json.MarshalIndent(defaultConfig(), "", "  ")
		_ = ioutil.WriteFile(path, b, 0o644)
		return defaultConfig()
	}
	b, err := ioutil.ReadFile(path)
	if err != nil {
		return defaultConfig()
	}
	var c Config
	if json.Unmarshal(b, &c) != nil {
		return defaultConfig()
	}
	return c
}

func saveConfig(c Config) {
	_ = os.MkdirAll(filepath.Dir(cfgPath()), 0o755)
	b, _ := json.MarshalIndent(c, "", "  ")
	_ = ioutil.WriteFile(cfgPath(), b, 0o644)
}

func makeWebView(incognito bool) *webkit.WebView {
	var ctx *webkit.WebContext
	if incognito {
		dm := webkit.NewWebsiteDataManagerEphemeral()
		ctx = webkit.NewWebContextWithWebsiteDataManager(dm)
	} else {
		ctx = webkit.NewWebContext()
	}
	wv := webkit.NewWebViewWithContext(ctx)
	s := webkit.NewSettings()
	s.SetEnableDeveloperExtras(true)
	s.SetEnableJavascript(true)
	wv.SetSettings(s)
	return wv
}

func isURL(s string) bool {
	return strings.HasPrefix(s, "http://") ||
		strings.HasPrefix(s, "https://") ||
		(strings.Contains(s, ".") && !strings.Contains(s, " "))
}

func urlize(s, engine string) string {
	t := strings.TrimSpace(s)
	if t == "" {
		return "about:blank"
	}
	if isURL(t) {
		if strings.HasPrefix(t, "http") {
			return t
		}
		return "https://" + t
	}
	repl := strings.NewReplacer(" ", "+", "#", "%23", "%", "%25", "&", "%26")
	return fmt.Sprintf(engine, repl.Replace(t))
}

func runWindow(cfg Config, incog bool) {
	gtk.Init(nil)
	win, _ := gtk.WindowNew(gtk.WINDOW_TOPLEVEL)
	title := "Beriulet"
	if incog {
		title += " (Inkognito)"
	}
	win.SetTitle(title)
	win.SetDefaultSize(1100, 720)
	win.Connect("destroy", func() { gtk.MainQuit() })

	root, _ := gtk.BoxNew(gtk.ORIENTATION_VERTICAL, 0)
	win.Add(root)

	toolbar, _ := gtk.BoxNew(gtk.ORIENTATION_HORIZONTAL, 6)
	toolbar.SetProperty("margin", 6)
	root.PackStart(toolbar, false, false, 0)

	btnBack, _ := gtk.ButtonNewFromIconName("go-previous", gtk.ICON_SIZE_BUTTON)
	btnFwd, _ := gtk.ButtonNewFromIconName("go-next", gtk.ICON_SIZE_BUTTON)
	btnReload, _ := gtk.ButtonNewFromIconName("view-refresh", gtk.ICON_SIZE_BUTTON)
	btnHome, _ := gtk.ButtonNewFromIconName("go-home", gtk.ICON_SIZE_BUTTON)
	entry, _ := gtk.EntryNew()
	entry.SetPlaceholderText("Zadaj URL alebo hľadaj…")
	entry.SetHexpand(true)
	btnSettings, _ := gtk.ButtonNewFromIconName("emblem-system", gtk.ICON_SIZE_BUTTON)
	btnIncog, _ := gtk.ButtonNewFromIconName("avatar-default", gtk.ICON_SIZE_BUTTON)

	for _, w := range []gtk.IWidget{btnBack, btnFwd, btnReload, btnHome} {
		toolbar.PackStart(w, false, false, 0)
	}
	toolbar.PackStart(entry, true, true, 0)
	toolbar.PackStart(btnSettings, false, false, 0)
	toolbar.PackStart(btnIncog, false, false, 0)

	view := makeWebView(incog)
	scroll, _ := gtk.ScrolledWindowNew(nil, nil)
	scroll.Add(view)
	root.PackStart(scroll, true, true, 0)

	btnBack.Connect("clicked", func() { if view.CanGoBack() { view.GoBack() } })
	btnFwd.Connect("clicked", func() { if view.CanGoForward() { view.GoForward() } })
	btnReload.Connect("clicked", func() { view.Reload() })
	btnHome.Connect("clicked", func() { view.LoadURI(cfg.Homepage) })
	entry.Connect("activate", func() {
		t, _ := entry.GetText()
		view.LoadURI(urlize(t, cfg.SearchEngine))
	})
	view.Connect("load-changed", func(v *webkit.WebView, ev webkit.LoadEvent) {
		if ev == webkit.LoadCommitted || ev == webkit.LoadFinished {
			u := v.GetURI()
			glib.IdleAdd(func() { if u != "" { entry.SetText(u) } })
		}
	})

	btnSettings.Connect("clicked", func() {
		dlg, _ := gtk.DialogNew()
		dlg.SetTitle("Settings")
		dlg.AddButton("Cancel", int(gtk.RESPONSE_CANCEL))
		dlg.AddButton("Save", int(gtk.RESPONSE_OK))
		content, _ := dlg.GetContentArea()
		grid, _ := gtk.GridNew()
		grid.SetRowSpacing(8)
		grid.SetColumnSpacing(8)
		grid.SetBorderWidth(12)
		content.Add(grid)

		lh, _ := gtk.LabelNew("Homepage:")
		eh, _ := gtk.EntryNew()
		eh.SetText(cfg.Homepage)
		ls, _ := gtk.LabelNew("Search engine (use %s):")
		es, _ := gtk.EntryNew()
		es.SetText(cfg.SearchEngine)
		ld, _ := gtk.LabelNew("Dark UI:")
		sw, _ := gtk.SwitchNew()
		sw.SetActive(cfg.DarkUI)

		grid.Attach(lh, 0, 0, 1, 1)
		grid.Attach(eh, 1, 0, 1, 1)
		grid.Attach(ls, 0, 1, 1, 1)
		grid.Attach(es, 1, 1, 1, 1)
		grid.Attach(ld, 0, 2, 1, 1)
		grid.Attach(sw, 1, 2, 1, 1)

		dlg.ShowAll()
		if dlg.Run() == int(gtk.RESPONSE_OK) {
			h, _ := eh.GetText()
			s, _ := es.GetText()
			cfg.Homepage = strings.TrimSpace(h)
			cfg.SearchEngine = strings.TrimSpace(s)
			cfg.DarkUI = sw.GetActive()
			saveConfig(cfg)
		}
		dlg.Destroy()
	})
	btnIncog.Connect("clicked", func() {
		go func() { runWindow(cfg, true) }()
	})

	if cfg.DarkUI {
		prov, _ := gtk.CssProviderNew()
		_ = prov.LoadFromData(`
			window, headerbar, box, entry { background: #1b1b1b; color: #e0e0e0; }
			entry { background: #2a2a2a; }
			button { background: #2b2b2b; }
		`)
		screen, _ := win.GetScreen()
		gtk.AddProviderForScreen(screen, prov, gtk.STYLE_PROVIDER_PRIORITY_APPLICATION)
	}

	win.ShowAll()
	view.LoadURI(cfg.Homepage)
	gtk.Main()
}

func main() {
	cfg := ensureConfig()
	runWindow(cfg, false)
}
