package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"quelefalta/internal/advisor"
	"quelefalta/internal/inventory"
	"quelefalta/internal/market"
	"quelefalta/internal/model"
	"quelefalta/internal/report"
	"quelefalta/internal/rules"
	"strings"
)

type list []string

func (l *list) String() string     { return strings.Join(*l, ",") }
func (l *list) Set(v string) error { *l = append(*l, v); return nil }
func writeJSON(path string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	if path == "" {
		fmt.Println(string(b))
		return nil
	}
	return os.WriteFile(path, append(b, '\n'), 0600)
}
func main() {
	if len(os.Args) == 1 && launchedByDoubleClick() {
		if !runGUI(true) {
			runWizard(true)
		}
		return
	}
	if e := run(os.Args[1:]); e != nil {
		if errors.Is(e, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "Error:", e)
		os.Exit(2)
	}
}
func run(args []string) error {
	if len(args) == 0 {
		help()
		return nil
	}
	f := flag.NewFlagSet(args[0], flag.ContinueOnError)
	switch args[0] {
	case "ayuda":
		help()
		return nil
	case "asistente":
		runWizard(false)
		return nil
	case "ventana":
		if !runGUI(false) {
			return fmt.Errorf("no se pudo abrir la ventana: falta Microsoft Edge WebView2; usa «quelefalta asistente»")
		}
		return nil
	case "manual":
		path := f.String("inventario", "", "ruta del inventario JSON")
		output := f.String("o", "manual.json", "ruta de salida de los datos manuales")
		var sets list
		f.Var(&sets, "set", "dato manual clave=valor; se puede repetir")
		if e := f.Parse(args[1:]); e != nil {
			return e
		}
		var m model.Manual
		if *path != "" {
			inv, e := inventory.LoadInventory(*path)
			if e != nil {
				return e
			}
			m = inv.Manual
		}
		if len(sets) == 0 {
			return fmt.Errorf("indica --set")
		}
		for _, s := range sets {
			if e := setManual(&m, s); e != nil {
				return e
			}
		}
		return writeJSON(*output, m)
	case "version":
		fmt.Println(advisor.AppVersion)
		return nil
	case "escanear":
		out := f.String("o", "", "ruta de salida del inventario JSON")
		metrics := f.Bool("metricas", false, "mostrar tiempo y memoria usados por el escaneo")
		private := f.Bool("incluir-privados", false, "incluir serie, nombre del equipo y usuario")
		manual := f.String("manual", "", "ruta del archivo de datos manuales")
		if e := f.Parse(args[1:]); e != nil {
			return e
		}
		inv, e := inventory.Scan(context.Background())
		if e != nil {
			return e
		}
		if *manual != "" {
			m, e := inventory.LoadManual(*manual)
			if e != nil {
				return e
			}
			inventory.ApplyManual(inv, m)
		}
		if !*private {
			inventory.Redact(inv)
		}
		if e = writeJSON(*out, inv); e != nil {
			return e
		}
		if *metrics {
			showMetrics(inv.Scanner.Metrics)
			for _, p := range inv.Scanner.Providers {
				if !p.OK {
					fmt.Printf("Falló %s: %s\n", p.Name, p.Error)
				}
			}
		}
		return nil
	case "comparar":
		html := f.String("html", "", "ruta del informe HTML de comparación")
		// flag deja de procesar opciones al encontrar el primer argumento posicional.
		var flags, paths []string
		for i := 1; i < len(args); i++ {
			if args[i] == "--html" || args[i] == "-html" {
				flags = append(flags, args[i])
				if i+1 >= len(args) {
					return fmt.Errorf("falta la ruta de --html")
				}
				i++
				flags = append(flags, args[i])
			} else if strings.HasPrefix(args[i], "--html=") || strings.HasPrefix(args[i], "-html=") || strings.HasPrefix(args[i], "-") {
				flags = append(flags, args[i])
			} else {
				paths = append(paths, args[i])
			}
		}
		if e := f.Parse(append(flags, paths...)); e != nil {
			return e
		}
		if f.NArg() != 2 {
			return fmt.Errorf("comparar requiere dos archivos")
		}
		a, e := inventory.LoadInventory(f.Arg(0))
		if e != nil {
			return e
		}
		b, e := inventory.LoadInventory(f.Arg(1))
		if e != nil {
			return e
		}
		diff := inventory.Diff(a, b)
		if len(diff.Changes) == 0 {
			fmt.Println("Sin cambios de componentes.")
		}
		for _, change := range diff.Changes {
			fmt.Printf("%s: %s → %s\n", change.Field, change.Before, change.After)
		}
		if *html != "" {
			inventory.Redact(b)
			r := advisor.Build(b, model.Request{}, nil, nil)
			r.Redacted = true
			r.Diff = &diff
			file, e := os.Create(*html)
			if e != nil {
				return e
			}
			e = report.WriteHTML(file, r, report.Options{})
			closeErr := file.Close()
			if e != nil {
				return e
			}
			if closeErr != nil {
				return closeErr
			}
			fmt.Println("Informe HTML:", *html)
		}
		return nil
	case "reglas":
		return writeJSON("", rules.Rules())
	case "rubrica":
		return writeJSON("", rules.Rubric())
	case "ofertas":
		var paths list
		f.Var(&paths, "ofertas", "ruta del CSV de ofertas; se puede repetir")
		if e := f.Parse(args[1:]); e != nil {
			return e
		}
		if len(paths) == 0 {
			return fmt.Errorf("indica --ofertas")
		}
		var all []model.Offer
		for _, p := range paths {
			o, e := (market.CSVAdapter{Path: p}).Load(context.Background())
			if e != nil {
				return e
			}
			fmt.Println("Fuente:", p)
			if len(o) > 0 && o[0].IsDemo {
				fmt.Println("DATOS DE DEMOSTRACIÓN")
			}
			all = append(all, o...)
		}
		for _, o := range market.Dedup(all) {
			price, transfer := o.BestPrice()
			method := "otros medios"
			if transfer {
				method = "transferencia"
			}
			shipping := "despacho desconocido"
			if o.ShippingCLP != nil {
				shipping = "despacho " + advisor.CLP(*o.ShippingCLP)
			}
			fmt.Printf("%s — %s; %s por %s; %s; stock: %s\n", o.Model, o.Store, advisor.CLP(price), method, shipping, o.Stock)
		}
		return nil
	case "evaluar", "simular":
		invPath := f.String("inventario", "", "ruta del inventario JSON")
		fixture := f.String("fixture", "", "nombre del inventario de ejemplo")
		manual := f.String("manual", "", "ruta del archivo de datos manuales")
		profiles := f.String("perfiles", "ofimatica", "usos separados por comas")
		priority := f.String("prioridad", "", "perfil de uso prioritario")
		budget := f.Int64("presupuesto", 0, "presupuesto en CLP, sin puntos")
		region := f.String("region", "", "región o comuna")
		condition := f.String("condicion", "cualquiera", "condición aceptada: nuevo, usado o cualquiera")
		continuity := f.Bool("continuidad", false, "priorizar continuidad operativa")
		labor := f.Int64("mano-obra", 0, "costo de instalación en CLP, sin puntos")
		migration := f.Int64("migracion", 0, "costo de migración en CLP, sin puntos")
		ai := f.String("ia-modelo", "", "nombre del modelo de IA local")
		params := f.Float64("ia-params", 0, "tamaño del modelo en miles de millones de parámetros")
		quant := f.String("ia-cuant", "", "cuantización del modelo de IA")
		ctx := f.Int("ia-contexto", 0, "contexto del modelo de IA en miles de tokens")
		html := f.String("html", "", "ruta de salida del informe HTML")
		jsonPath := f.String("json", "", "ruta de salida del informe JSON")
		hide := f.Bool("sin-apodos", false, "ocultar apodos del nivel general")
		private := f.Bool("incluir-privados", false, "incluir serie, nombre del equipo y usuario")
		piece := f.String("pieza", "", "pieza como lista de claves y valores separados por comas")
		var paths list
		f.Var(&paths, "ofertas", "ruta del CSV de ofertas; se puede repetir")
		if e := f.Parse(args[1:]); e != nil {
			return e
		}
		var inv *model.Inventory
		var e error
		if *invPath != "" {
			inv, e = inventory.LoadInventory(*invPath)
		} else if *fixture != "" {
			inv, e = inventory.LoadFixture(*fixture)
		} else {
			inv, e = inventory.Scan(context.Background())
		}
		if e != nil {
			return e
		}
		if *manual != "" {
			m, e := inventory.LoadManual(*manual)
			if e != nil {
				return e
			}
			inventory.ApplyManual(inv, m)
		}
		req := model.Request{Priority: model.ProfileID(*priority), BudgetCLP: *budget, Region: *region, Condition: *condition, ContinuityPriority: *continuity, LaborCLP: *labor, MigrationCLP: *migration}
		for _, p := range strings.Split(*profiles, ",") {
			req.Profiles = append(req.Profiles, model.ProfileID(strings.TrimSpace(p)))
		}
		if *ai != "" || *params != 0 {
			req.AIChat = &model.AIChatSpec{ModelName: *ai, ParamsB: *params, Quant: *quant, ContextK: *ctx}
		}
		var offers []model.Offer
		for _, p := range paths {
			o, e := (market.CSVAdapter{Path: p}).Load(context.Background())
			if e != nil {
				return e
			}
			offers = append(offers, o...)
		}
		if !*private {
			inventory.Redact(inv)
		}
		r := advisor.Build(inv, req, market.Dedup(offers), paths)
		r.Redacted = !*private
		if args[0] == "simular" {
			c, e := parsePiece(*piece)
			if e != nil {
				return e
			}
			compat, after := advisor.Simulate(inv, req, c)
			fmt.Println("Compatibilidad:", compat.Status, compat.Summary)
			for i, p := range r.Profiles {
				if i < len(after.Profiles) {
					fmt.Printf("%s: %s → %s\n", p.Label, p.Fit, after.Profiles[i].Fit)
				}
			}
			return nil
		}
		showReport(r, *hide)
		for _, path := range paths {
			fmt.Println("Fuente de ofertas:", path)
		}
		if *jsonPath != "" {
			if e = writeJSON(*jsonPath, r); e != nil {
				return e
			}
			fmt.Println("Informe JSON:", *jsonPath)
		}
		if *html != "" {
			file, e := os.Create(*html)
			if e != nil {
				return e
			}
			e = report.WriteHTML(file, r, report.Options{HideNicknames: *hide})
			closeErr := file.Close()
			if e != nil {
				return e
			}
			if closeErr != nil {
				return closeErr
			}
			fmt.Println("Informe HTML:", *html)
		}
		if *invPath == "" && *fixture == "" {
			showMetrics(inv.Scanner.Metrics)
		}
		return nil
	}
	return fmt.Errorf("subcomando desconocido: %s", args[0])
}

// runWizard ejecuta el asistente; con pause=true (doble clic) espera Enter antes
// de cerrar para que la ventana no desaparezca, también si hay un error.
func runWizard(pause bool) {
	setupConsole()
	w := newWizard(os.Stdin, os.Stdout)
	w.pause = pause
	if err := w.run(); err != nil {
		fmt.Fprintln(os.Stdout, "\n  Ocurrió un problema:", err)
	}
	if pause {
		w.ask("\n  Presiona Enter para cerrar esta ventana…")
	}
}
