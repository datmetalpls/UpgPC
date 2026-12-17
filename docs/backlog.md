# Backlog breve (después de la primera entrega)

1. **Precios en vivo**: adaptador `market.Adapter` para una fuente pública permitida (respetando términos de uso, con caché y tiempos de espera). Hoy sólo CSV.
2. **Benchmark breve opcional** (CPU, memoria, disco) separado del inventario, con versión, duración y condiciones; habilita «rendimiento medido» y comparaciones de rendimiento en «antes y después». Hoy todo rendimiento se rotula «estimado».
3. **Linux**: el proveedor (`/proc`, `/sys/class/dmi/id`, `/sys/block`) compila y está separado de las reglas, pero **no se ha ejecutado en un Linux real**. Falta GPU/VRAM vía `/sys/class/drm`, batería vía `/sys/class/power_supply`.
4. **TPM y batería sin admin en Windows**: hoy TPM queda «desconocido» sin admin y las clases WMI de batería no existen en desktops; probar `powercfg /batteryreport` y `Get-Tpm` alternativos en notebooks reales.
5. **Base de conocimiento por modelo**: RAM máxima, ranuras M.2 y protocolos, listas de CPU soportadas y BIOS mínimas por placa/notebook (con fuente y fecha). Hoy esos datos los aporta el usuario con `manual`.
6. **CPU de notebook**: marcar como incompatibles los reemplazos de CPU BGA (sufijos U/H/G7…) en vez de «información insuficiente».
7. **Edición manual desde el HTML** (formulario que genere `manual.json`), sin servidor.
8. **Actualización firmada de reglas y fuentes** (opcional, con conexión).
9. Pulido de UX que Agy deje anotado en `docs/ux-reporte.md`.
10. Firma de código del `.exe` para evitar advertencias de SmartScreen.
