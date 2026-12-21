// Кадры видео к 8.42 (рисунок, не вывод ядра): обмен в паре у зеркала.
// Слева — как сейчас в коде: З качается, Пр только растёт (толчок без знака).
// Справа — как надо по КГ38 (прочтение 8.42): З идёт к краю — Пр больше, З отходит — Пр меньше.
//
// Запуск: go run ./pair <папка кадров>; затем снимок (Playwright) и сборка ffmpeg в MP4.
package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

const (
	perCycle = 48
	cycles   = 3
	frames   = perCycle * cycles
)

func f(x float64) string { return fmt.Sprintf("%.1f", x) }

func main() {
	dir := "../frames_pair"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	for fr := 0; fr < frames; fr++ {
		w := 2 * math.Pi * float64(fr) / perCycle
		zz := 0.72 - 0.12*math.Cos(w)            // З: от 0,60 до 0,84 (всегда больше ½ — зеркало)
		toEdge := math.Sin(w) > 0                // З растёт — идёт к краю
		prCode := 0.12 + 0.36*float64(fr)/frames // в коде: только растёт
		prKG := 0.22 + 0.5*(zz-0.60)             // как надо: за З туда и обратно

		var b strings.Builder
		b.WriteString(`<!DOCTYPE html><html><head><meta charset="utf-8"><style>body{margin:0;background:#fff}</style></head><body>
<svg xmlns="http://www.w3.org/2000/svg" width="1280" height="720" font-family="Arial, sans-serif" font-weight="bold">
<defs>
<marker id="r" markerWidth="4" markerHeight="4" refX="2" refY="2" orient="auto"><path d="M0,0 L4,2 L0,4 z" fill="#c0392b"/></marker>
<marker id="b" markerWidth="4" markerHeight="4" refX="2" refY="2" orient="auto"><path d="M0,0 L4,2 L0,4 z" fill="#1f5fa0"/></marker>
</defs>
`)
		b.WriteString(`<text x="320" y="62" font-size="52" fill="#922b21" text-anchor="middle">сейчас в коде</text>`)
		b.WriteString(`<text x="960" y="62" font-size="52" fill="#1e8449" text-anchor="middle">как надо</text>`)
		b.WriteString(`<line x1="640" y1="20" x2="640" y2="700" stroke="#bbb" stroke-width="4" stroke-dasharray="14,10"/>`)

		h, y0 := 440.0, 130.0
		bar := func(x float64, topShare float64, top, bot, topCol, botCol string) {
			ht := h * topShare
			fmt.Fprintf(&b, `<rect x="%v" y="%v" width="130" height="%s" fill="%s"/>`, x, y0, f(ht), topCol)
			fmt.Fprintf(&b, `<rect x="%v" y="%s" width="130" height="%s" fill="%s"/>`, x, f(y0+ht), f(h-ht), botCol)
			fmt.Fprintf(&b, `<rect x="%v" y="%v" width="130" height="%v" fill="none" stroke="#333" stroke-width="4"/>`, x, y0, h)
			fmt.Fprintf(&b, `<text x="%v" y="%s" font-size="48" fill="#fff" text-anchor="middle">%s</text>`, x+65, f(y0+ht/2+16), top)
			fmt.Fprintf(&b, `<text x="%v" y="%s" font-size="48" fill="#fff" text-anchor="middle">%s</text>`, x+65, f(y0+ht+(h-ht)/2+16), bot)
		}
		arrow := func(x, yEdge float64, up bool, col, mk string) {
			y1, y2 := yEdge+45, yEdge-45
			if !up {
				y1, y2 = yEdge-45, yEdge+45
			}
			fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="16" marker-end="url(#%s)"/>`, f(x), f(y1), f(x), f(y2), col, mk)
		}
		for i, pr := range []float64{prCode, prKG} {
			x0 := 90.0 + 640*float64(i)
			bar(x0, zz, "З", "П", "#1f5fa0", "#e67e22")
			bar(x0+290, pr, "Пр", "Г", "#c0392b", "#0e6655")
			// З идёт к краю — граница З/П опускается (стрелка вниз), отходит — вверх
			arrow(x0-35, y0+h*zz, !toEdge, "#1f5fa0", "b")
			prUp := true
			if i == 1 {
				prUp = toEdge
			}
			arrow(x0+290+165, y0+h*pr, prUp, "#c0392b", "r")
		}
		b.WriteString(`<text x="320" y="640" font-size="44" fill="#922b21" text-anchor="middle">Пр только растёт</text>`)
		cap := "З к краю → Пр ↑"
		if !toEdge {
			cap = "З назад → Пр ↓"
		}
		fmt.Fprintf(&b, `<text x="960" y="640" font-size="44" fill="#1e8449" text-anchor="middle">%s</text>`, cap)
		b.WriteString(`<text x="40" y="705" font-size="22" fill="#777">зеркало; рисунок прочтения 8.42, не вывод ядра</text>`)
		b.WriteString("</svg></body></html>")
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%03d.html", fr)), []byte(b.String()), 0o644); err != nil {
			panic(err)
		}
	}
}
