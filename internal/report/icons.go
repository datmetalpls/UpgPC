package report

import (
	"html/template"

	"quelefalta/internal/model"
)

// Ilustraciones SVG originales, de trazo y monocromas (heredan currentColor).
// Son constantes del programa, nunca datos del usuario: por eso son template.HTML.

const svgOpen = `<svg class="ico" viewBox="0 0 64 64" aria-hidden="true" focusable="false" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">`

const ola = `<path d="M4 56c5-4 9-4 14 0s9 4 14 0 9-4 14 0 9 4 14 0"/>`

// Un dibujo por nivel de la escala (1 Tablón … 10 PC NASA).
var nivelSVG = map[int]string{
	// Tablón: una tabla a la deriva.
	1: `<g transform="rotate(-8 32 44)"><rect x="10" y="40" width="44" height="8" rx="2"/><path d="M16 44h9M30 43h7M41 45h8"/></g>` + ola,
	// Balsa: troncos amarrados con un mástil y banderín.
	2: `<rect x="10" y="38" width="44" height="6" rx="3"/><rect x="10" y="44" width="44" height="6" rx="3"/><path d="M18 36v16M46 36v16"/><path d="M32 38V14l13 5-13 5"/>` + ola,
	// Bote a remo: casco y dos remos.
	3: `<path d="M8 42h48l-6 10H14z"/><path d="M12 30l20 18M52 30L32 48"/><path d="M10 28l4 4M54 28l-4 4" stroke-width="4"/>` + ola,
	// Lancha: casco con cabina, parabrisas y estela.
	4: `<path d="M10 40h40c6 0 9 4 8 8l-2 4H16z"/><path d="M24 40l5-9h12l6 9"/><path d="M33 31v9"/><path d="M2 44h6M0 49h8"/>` + ola,
	// Velero: casco, mástil, vela mayor y foque.
	5: `<path d="M10 44h44l-6 8H16z"/><path d="M32 44V6"/><path d="M35 9v31h16z"/><path d="M29 13v27H15z"/>` + ola,
	// Yate: casco largo con dos cubiertas y ventanas.
	6: `<path d="M4 42h56l-8 10H12z"/><path d="M14 42v-8h32l7 8"/><path d="M22 34v-7h18l5 7"/><path d="M20 38h2M27 38h2M34 38h2M41 38h2"/>` + ola,
	// Crucero: tres cubiertas, chimenea y ojos de buey.
	7: `<path d="M2 40h60l-7 12H9z"/><path d="M8 40v-8h48v8"/><path d="M13 32v-8h36v8"/><path d="M38 24V13h9v11"/><path d="M38 17h9"/><path d="M11 46h44" stroke-dasharray="2 4"/>` + ola,
	// Portaaviones: cubierta plana, isla con antena y un avión.
	8: `<path d="M4 40h58l-7 12H11z"/><path d="M0 40h64"/><path d="M42 40V27h8v13M46 27v-9M43 20h6"/><path d="M10 36h14M17 32v7M14 33h6"/>` + ola,
	// Transbordador espacial despegando.
	9: `<path d="M32 4c5 4 6 12 6 20v22H26V24c0-8 1-16 6-20z"/><path d="M26 30L13 46h13M38 30l13 16H38"/><path d="M29 46l3 12 3-12"/><path d="M29 16h6"/>`,
	// PC NASA: cohete rumbo a un planeta con anillo, entre estrellas.
	10: `<circle cx="22" cy="44" r="10"/><ellipse cx="22" cy="44" rx="18" ry="5" transform="rotate(-18 22 44)"/><path d="M47 6c4 3 5 8 5 13v9H42v-9c0-5 1-10 5-13z"/><path d="M42 22l-4 7h4M52 22l4 7h-4"/><path d="M45 31l2 6 2-6"/><path d="M10 10v6M7 13h6M30 6v4M28 8h4M58 40v4M56 42h4"/>`,
}

// Un dibujo por decisión.
var decisionSVG = map[model.Decision]string{
	// Mantener: ancla (quedarse fondeado).
	model.DecKeep: `<circle cx="32" cy="11" r="4"/><path d="M32 15v41M22 24h20"/><path d="M12 38c0 10 9 18 20 18s20-8 20-18"/><path d="M8 42l4-5 4 5M48 42l4-5 4 5"/>`,
	// Mejorar: llave inglesa.
	model.DecUpgrade: `<path d="M41 8a13 13 0 0 0-12 17L9 45a5.5 5.5 0 0 0 8 8l20-20a13 13 0 0 0 17-12l-8 7-7-2-2-7z"/>`,
	// Cambiar: flechas de intercambio.
	model.DecReplace: `<path d="M12 28a21 21 0 0 1 36-12"/><path d="M50 6v11H39"/><path d="M52 36a21 21 0 0 1-36 12"/><path d="M14 58V47h11"/>`,
	// Esperar y verificar: catalejo sobre trípode.
	model.DecWaitVerify: `<g transform="rotate(-22 32 28)"><rect x="6" y="24" width="14" height="10" rx="1"/><rect x="20" y="22" width="16" height="14" rx="1"/><rect x="36" y="20" width="20" height="18" rx="1"/></g><path d="M30 38l-9 20M30 38l9 20M30 38v20"/>`,
	// Guarda la plata: cofre con candado y monedas.
	model.DecSaveMoney: `<path d="M8 30h48v24H8z"/><path d="M8 30c0-10 10-15 24-15s24 5 24 15"/><path d="M8 38h48"/><rect x="28" y="34" width="8" height="9" rx="1"/><circle cx="50" cy="10" r="4"/><circle cx="58" cy="18" r="3"/>`,
}

func iconoNivel(level int) template.HTML {
	s, ok := nivelSVG[level]
	if !ok {
		return ""
	}
	return template.HTML(svgOpen + s + `</svg>`)
}

func iconoDecision(d model.Decision) template.HTML {
	s, ok := decisionSVG[d]
	if !ok {
		return ""
	}
	return template.HTML(svgOpen + s + `</svg>`)
}
