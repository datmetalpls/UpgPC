//go:build windows

package main

import (
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"syscall"

	webview2 "github.com/jchv/go-webview2"
)

//go:embed gui/app.html
var guiHTML string

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procShowWindow       = user32.NewProc("ShowWindow")
	procGetConsoleWindow = kernel32.NewProc("GetConsoleWindow")
	procFreeConsole      = kernel32.NewProc("FreeConsole")
)

func showConsole(show bool) {
	h, _, _ := procGetConsoleWindow.Call()
	if h == 0 {
		return
	}
	mode := uintptr(0) // SW_HIDE
	if show {
		mode = 5 // SW_SHOW
	}
	procShowWindow.Call(h, mode)
}

// webviewDataDir: WebView2 necesita una carpeta de caché; la dejamos en
// %LOCALAPPDATA% en vez de junto al .exe (que puede estar en el Escritorio o en
// una carpeta de sólo lectura).
func webviewDataDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	return filepath.Join(base, "QueLeFaltaAMiPC", "WebView2")
}

// runGUI abre la ventana. Devuelve false si WebView2 no está disponible, para
// que el llamador use el asistente de consola.
func runGUI(hideConsole bool) bool {
	if hideConsole {
		showConsole(false)
	}
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  webviewDataDir(),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "Qué le falta a mi PC",
			Width:  1100,
			Height: 760,
			Center: true,
		},
	})
	if w == nil {
		if hideConsole {
			showConsole(true)
		}
		return false
	}
	defer w.Destroy()
	if hideConsole {
		// Soltar la consola la cierra también cuando la abre Windows Terminal,
		// donde ocultar la ventana no basta.
		procFreeConsole.Call()
	}
	w.SetSize(980, 680, webview2.HintMin)

	app := newGUIApp()
	must := func(err error) {
		if err != nil {
			panic(err)
		}
	}
	must(w.Bind("qlfInit", func() map[string]any {
		return map[string]any{"profiles": profilesForGUI()}
	}))
	must(w.Bind("qlfScan", func() {
		// El escaneo tarda varios segundos: fuera del hilo de la ventana para
		// que la barra y el contador sigan moviéndose.
		go func() {
			r := app.doScan()
			b, _ := json.Marshal(r)
			w.Dispatch(func() { w.Eval("window.onScan(" + string(b) + ")") })
		}()
	}))
	must(w.Bind("qlfOffers", app.loadOffers))
	must(w.Bind("qlfClearOffers", app.clearOffers))
	must(w.Bind("qlfEvaluate", app.evaluate))
	must(w.Bind("qlfSimulate", app.simulate))
	must(w.Bind("qlfOpenReport", func() {
		if p := app.lastReport(); p != "" {
			_ = openInBrowser(p)
		}
	}))
	must(w.Bind("qlfOpenFolder", func() {
		dir := app.outDir
		if p := app.lastReport(); p != "" {
			dir = filepath.Dir(p)
		}
		_ = openInBrowser(dir)
	}))
	w.SetHtml(guiHTML)
	w.Run()
	return true
}
