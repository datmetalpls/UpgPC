# Formato CSV de cotizaciones

Codificación UTF-8, separador coma, comillas dobles estándar (RFC 4180).
Las líneas que empiezan con `#` son comentarios. Si algún comentario o la columna
`tienda`/`modelo` contiene `DEMO`/`DEMOSTRACION`, o el archivo se llama `DEMO-*`,
todas sus ofertas se marcan `is_demo` y el informe NO las presenta como precios de mercado.

| Columna | Obligatoria | Notas |
|---|---|---|
| tipo | sí | ram, ssd, gpu, cpu, psu, cooler, placa, gabinete, equipo |
| modelo | sí | nombre comercial |
| sku | no | SKU o número de parte; clave principal de deduplicación |
| variante | no | capacidad/variante (16GB 2x8, 1TB). Nunca se mezclan variantes al deduplicar |
| tienda | sí | |
| url | no | |
| condicion | sí | nuevo, usado, reacondicionado |
| precio_transferencia | * | CLP enteros, sin puntos. Al menos uno de los dos precios |
| precio_otros_medios | * | tarjeta u otros medios |
| despacho | no | CLP; vacío = desconocido (el costo final queda incompleto); 0 = gratis/retiro |
| stock | no | disponible, sin-stock, desconocido (vacío = desconocido) |
| fecha_consulta | sí | AAAA-MM-DD. Más de 14 días = oferta antigua |
| region | no | región o comuna |
| capacidad_gb, modulos, tipo_memoria, velocidad_mts, formato, interfaz, pcie_gen, largo_mm, ranuras, tdp_w, fuente_min_w, conector_energia, perfil_bajo, socket, vram_gb, watts, alto_mm, nucleos, hilos, clase_rendimiento | no | especificaciones; mapean a `model.PartSpec`. Vacío = desconocido. `perfil_bajo`: si/no |

Para un SSD M.2, `largo_mm` es el largo del módulo (2280 → 80).
`clase_rendimiento` (1–10) es una clase estimada de catálogo, no una medición.
