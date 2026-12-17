package main

import "fmt"

func help() {
	fmt.Print(`Uso: quelefalta <subcomando> [opciones]

  (Doble clic en quelefalta.exe abre la ventana paso a paso; sin WebView2, el asistente de consola.)

  asistente Asistente interactivo: lee las piezas, pregunta usos y presupuesto, y abre el informe. Ejemplo: quelefalta asistente
  ventana   Abre la ventana gráfica (WebView2): piezas, usos, resultado y simulador. Ejemplo: quelefalta ventana

  escanear  Detecta los componentes. Ejemplo: quelefalta escanear --metricas -o inventario.json
  manual    Registra datos de inspección. Ejemplo: quelefalta manual --set psu_watts=550
  evaluar   Recomienda qué hacer. Ejemplo: quelefalta evaluar --fixture demo-ofimatica-ia --perfiles ofimatica,programacion,ia-chat --prioridad programacion --presupuesto 150000 --ofertas testdata/offers/DEMO-ofertas.csv
  simular   Compara una pieza propuesta. Ejemplo: quelefalta simular --fixture demo-ofimatica-ia --pieza tipo=ram,capacidad_gb=32,velocidad_mts=3200
  comparar  Compara dos inventarios. Ejemplo: quelefalta comparar antes.json despues.json --html comparacion.html
  ofertas   Muestra ofertas de un CSV. Ejemplo: quelefalta ofertas --ofertas testdata/offers/DEMO-ofertas.csv
  reglas    Muestra reglas publicadas. Ejemplo: quelefalta reglas
  rubrica   Muestra la rúbrica. Ejemplo: quelefalta rubrica
  version   Muestra la versión. Ejemplo: quelefalta version
  ayuda     Muestra esta ayuda. Ejemplo: quelefalta ayuda

Usa quelefalta <subcomando> --help para ver sus opciones.
`)
}
