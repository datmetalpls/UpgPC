# Próximas mejoras

Plan ordenado por impacto para quien compra. Cada punto dice qué resuelve, cómo hacerlo y qué no debe romper:

- funcionar sin internet;
- no inventar datos;
- separar precios reales de los de demostración;
- no tocar la BIOS ni los discos.

Estado al 2026-12-17, versión 0.2.0.

---

## 1. Cruce de cotizaciones con SoloTodo como referencia (prioridad alta)

**Problema.** Hoy el programa sólo conoce los precios del CSV que entrega la persona. Si la cotización está cara, es antigua o le falta una tienda, no hay forma de notarlo.

**Idea.** Comparar cada oferta del CSV con el precio de referencia de [SoloTodo](https://www.solotodo.cl), que agrega precios de cientos de tiendas chilenas, y marcar las diferencias. SoloTodo es **una referencia, no una fuente de compra**. Sus propias condiciones lo dicen: los precios publicados son «sólo información de referencia que deberá ser corroborada con los respectivos oferentes».

### Lo que ya está verificado (revisión del 2026-12-17)

- **API pública en `https://publicapi.solotodo.com/`.** Responde JSON sin clave ni inicio de sesión y pagina al estilo DRF (`count`, `next`, `previous`, `results`, `?page=`, `page_size=`).
- **Endpoints útiles:** `products/` (admite `search=`), `categories/`, `stores/`, `entities/` (un listado por tienda: `store`, `external_url`, `condition`, `is_visible`, `last_pricing_update`, `product`), `products/available_entities/?ids=` y `entity_histories/`.
- **Categorías de piezas:**

| id | Categoría |
|---|---|
| 7 | Ram |
| 39 | Unidades de Estado Sólido |
| 8 | Discos duros |
| 2 | Tarjetas de video |
| 3 | Procesadores |
| 5 | Placas madre |
| 9 | Fuentes de poder |
| 10 | Gabinetes |
| 12 | Cooler CPU |
| 1 | Notebooks |

- **Ficha de producto:** `specs` trae datos útiles para emparejar, como `ram_type_name`, `processor_name` y `dedicated_video_card_name`, además de `part_number`.

### Lo que falta confirmar antes de programar (prueba previa de 1 día)

- **Dónde viene el precio vigente.** Los registros de `entities/` que revisamos no traen un campo de precio y son antiguos (2020–2023). `available_entities` devolvió una lista vacía para un notebook. La web ordena por `offer_price_usd`, así que el dato existe en algún lado. Hay que encontrar el endpoint que entrega **precio normal y precio oferta por tienda**, la disponibilidad y la fecha.
- **Qué filtros funcionan.** `entities/?product=` se ignoró; falta probar el filtro por tienda, por categoría y por país.
- **Si se puede reutilizar.** Las condiciones de uso no mencionan el acceso automatizado. Hay que leer `robots.txt`, que redirige a `media.solotodo.com`, y la política en `/legal`. Lo correcto es **escribirle a SoloTodo** para confirmar que una app de escritorio de bajo volumen puede consultar la API y cómo quieren que se les cite.
- **Si la prueba previa no encuentra precios accesibles**, se descarta esta vía. Ver la alternativa B más abajo.

### Diseño propuesto

1. **Adaptador `market/solotodo`**, opcional y apagado por defecto. Implementa la interfaz `market.Adapter` que ya existe. Sólo se usa con `--referencia solotodo` en la CLI o con la casilla «Comparar con SoloTodo (requiere internet)» en la ventana.
2. **Emparejamiento de piezas**, en orden de confianza:
   1. `part_number` o EAN del CSV contra el de SoloTodo (exacto);
   2. modelo normalizado más specs clave, por ejemplo una RAM con `DDR4`, `16 GB`, `3200` y 1 o 2 módulos; una GPU con el modelo de chip y la VRAM; un SSD con capacidad e interfaz;
   3. búsqueda por texto (`search=`) con puntaje.

   Se muestra **cuán confiable fue el emparejamiento**: exacto, por especificaciones o aproximado. Si es aproximado, **no** se usa para alertas.
3. **Comparación por oferta.** Se compara precio contra precio del mismo tipo: transferencia contra precio oferta y tarjeta contra precio normal. Resultados posibles:
   - «Dentro del rango de mercado»;
   - «X % sobre la referencia: busca otra tienda»;
   - «Más barato que la referencia: verifica stock y vendedor» (puede ser un error o un usado);
   - «Sin referencia».
4. **Precios que no están en tu CSV.** Si SoloTodo muestra una tienda más barata, aparece como sugerencia («SoloTodo ve esta pieza en Tienda X a $Y, consultado hoy»). **Nunca** pasa a ser la recomendación principal sin que la persona la agregue a su cotización.
5. **Caché local** en `%LOCALAPPDATA%\QueLeFaltaAMiPC\referencias\`, con fecha y vigencia de 24 horas. Sin conexión se usa la caché marcada «consultada hace N días», y si no hay caché, nada. **El diagnóstico nunca depende de internet.**
6. **Respeto por el servicio:** una consulta por pieza candidata, nunca rastreos masivos; pausa entre llamadas; `User-Agent` genérico con nombre y versión del programa, sin datos personales; tiempo de espera corto y reintento con espera creciente.
7. **Transparencia en el informe.** Se agrega una sección «Referencia de mercado (SoloTodo, consultada el …)» con un enlace a la ficha de cada pieza. Se mantienen las reglas actuales: los precios demo se marcan como demo y cada precio muestra su fuente y su fecha.
8. **Pruebas** con respuestas JSON grabadas (sin red en `go test`), además de una prueba manual contra la API real con la etiqueta `//go:build online`.

### Alternativa B (si la API no sirve o no lo autorizan)

- **«Abrir en SoloTodo».** Un botón por pieza abre la búsqueda en el navegador (`solotodo.cl/search?search=…`). La persona compara y, si quiere, copia el precio al CSV. No requiere ningún permiso.
- **Importar una exportación de SoloTodo.** Si su función de «cotizaciones» (budgets) permite exportar, se agrega un importador de ese formato.

### Otras fuentes para el mismo cruce

- **Tiendas con API o feed público.** Se agregan como adaptadores independientes cuando sus términos lo permitan.
- **Historial de precios** (`entity_histories`). Permite responder «¿está barato hoy o conviene esperar?» y combina con el resultado «espera y verifica».

---

## 2. Cotización asistida

- **Plantilla CSV pre-llenada.** Con el diagnóstico listo, se genera un CSV con las piezas que conviene cotizar y sus especificaciones mínimas (por ejemplo «RAM DDR4 DIMM 16 GB, 1 módulo»), listo para completar con precios.
- **Validación en la ventana.** Al soltar un CSV se muestran los errores por fila («fila 7: falta precio»), en vez de rechazar el archivo entero.
- **Alertas de presupuesto.** Avisa cuando el costo total, con despacho y mano de obra, supera el monto indicado, y propone la alternativa más cercana.

## 3. Datos del equipo que hoy se preguntan

- **Base de conocimiento por modelo:** RAM máxima, ranuras M.2 y sus protocolos, CPUs soportadas y BIOS mínima por placa o notebook, siempre con fuente y fecha. Hoy esos datos los entrega la persona con `manual`.
- **Formulario «Datos que faltan» en la ventana.** Pide fuente, conectores PCIe, gabinete y ranuras con ayudas visuales y guarda `manual.json` sin usar la consola.
- **CPU de notebook:** marcar como incompatibles los reemplazos de CPU soldada (BGA, con sufijos U, H, G7…) en vez de «información insuficiente».
- **TPM y batería sin administrador:** probar alternativas (`powercfg /batteryreport`, `Get-Tpm`) en notebooks reales.

## 4. Rendimiento

- **Benchmark breve opcional** (CPU, memoria y disco), separado del inventario, con versión, duración y condiciones. Permitiría mostrar «rendimiento medido» y comparar antes y después; hoy todo el rendimiento se rotula «estimado».
- **Menos memoria en el escaneo:** cambiar el ayudante de PowerShell (≈ 128 MB) por consultas WMI/COM nativas desde Go.
- **Ventana más liviana:** medir si conviene cerrar WebView2 mientras se lee el informe, o usar un modo «solo resultado».

## 5. Experiencia de uso

- **Historial de diagnósticos.** Lista de informes anteriores y la comparación «antes y después» con un clic, aprovechando el comando `comparar` que ya existe.
- **Simulador ampliado:** agregar fuente de poder, procesador y equipo completo, con un selector de piezas del catálogo o de la cotización en vez de escribir los datos a mano.
- **Compartir el informe.** Botón «Copiar resumen» con texto listo para WhatsApp o correo, sin datos privados.
- **Modo oscuro** y opción para ocultar los apodos de la escala en la ventana (en el informe ya existe).
- **Accesibilidad:** revisar con lector de pantalla (NVDA) y con navegación sólo por teclado.

## 6. Plataformas y distribución

- **Linux:** probar en un equipo real; agregar GPU y VRAM vía `/sys/class/drm` y batería vía `/sys/class/power_supply`. La ventana podría usar WebKitGTK.
- **Firma de código** del `.exe` para evitar la advertencia de SmartScreen.
- **Icono e información de versión** dentro del `.exe`, para que se vean en el Explorador.
- **Publicación automática:** un GitHub Action que corra las pruebas y suba los binarios a Releases con sus sumas SHA-256 al crear una etiqueta.
- **Aviso de nueva versión** opcional y apagado por defecto, consultando Releases.

## 7. Reglas y confianza

- **Actualización firmada de reglas y fuentes**, opcional y con conexión, sin cambiar el ejecutable.
- **Más escenarios de prueba** con equipos reales anonimizados (notebooks OEM, mini PC, all-in-one).
- **Pulido de UX** pendiente en `docs/ux-reporte.md`.
