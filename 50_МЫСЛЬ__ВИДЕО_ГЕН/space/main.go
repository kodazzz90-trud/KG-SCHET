// Кадры 3D-видео прочтения 8.43 (рисунок, не вывод ядра): сабит-пространство — шар; не вращается.
// П ≈ З: стрелки наружу и внутрь равны, по всем сторонам одинаково (A29, `11`).
// Своя пульсация гаснет (A29: само не расширяется и не сжимается; RLC — колебания затухают).
// Пульсацию двигают вложенные: рождение — шар чуть раздаётся, исчезновение — чуть сжимается, и возвращается без звона.
// Пр исчезнувших вложенных уходит вверх и копится в пространстве (A29, следствие 3).
// Конец: нет вложенных — ничто не движет — застывание (`06`, Г ≫ Пр).
//
// Запуск: go run ./space <папка кадров>; затем снимок (Playwright) и сборка ffmpeg в MP4.
package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

const (
	partA  = 28  // своя пульсация гаснет
	partB  = 160 // вложенные двигают
	partC  = 48  // застывание
	frames = partA + partB + partC
	cx, cy = 380.0, 410.0
	R0     = 215.0
	tilt   = 0.38
)

type v3 struct{ x, y, z float64 }

type nested struct {
	x, y        float64 // место внутри шара, в долях радиуса (на экране)
	mirror      bool
	born, death int
}

func f(x float64) string { return fmt.Sprintf("%.1f", x) }

// отклик пространства на толчок: раздаётся и возвращается без звона (передемпфированный)
func kick(s float64) float64 {
	if s < 0 {
		return 0
	}
	return math.Exp(-s/9) - math.Exp(-s/3)
}

func main() {
	dir := "../frames_space"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	b0 := partA
	ns := []nested{
		{-0.35, -0.25, false, b0 + 4, b0 + 70},
		{0.30, 0.20, true, b0 + 18, b0 + 96},
		{0.05, -0.45, false, b0 + 34, b0 + 112},
		{-0.20, 0.40, true, b0 + 50, b0 + 122},
		{0.42, -0.15, false, b0 + 66, b0 + 128},
		{-0.45, 0.10, true, b0 + 84, b0 + 134},
	}
	for fr := 0; fr < frames; fr++ {
		// размах «дыхания»: своё гаснет, остальное — от вложенных
		breath := 0.0
		if fr < partA {
			breath += 0.10 * math.Exp(-float64(fr)/7) * math.Cos(2*math.Pi*float64(fr)/14)
		}
		died := 0
		for _, n := range ns {
			breath += 0.22 * kick(float64(fr-n.born))
			breath -= 0.22 * kick(float64(fr-n.death))
			if fr >= n.death {
				died++
			}
		}
		R := R0 * (1 + breath)
		pr := 0.10 + 0.066*float64(died) // Пр исчезнувших вложенных копится — к порогу Г = Пр
		p := 0.5 + 0.35*breath           // П ≈ З: чуть больше при раздаче, чуть меньше при сжатии
		frozen := fr >= partA+partB
		if frozen { // другой конец: вложенных нет — Пр не приходит, мал (Г ≫ Пр)
			pr, p = 0.05, 0.5
		}
		g := 1 - pr
		var b strings.Builder
		b.WriteString(`<!DOCTYPE html><html><head><meta charset="utf-8"><style>body{margin:0;background:#fff}</style></head><body>
<svg xmlns="http://www.w3.org/2000/svg" width="1280" height="720" font-family="Arial, sans-serif" font-weight="bold">
<defs>
<radialGradient id="core" cx="40%" cy="35%" r="70%"><stop offset="0" stop-color="#48c9b0"/><stop offset="1" stop-color="#0e6655"/></radialGradient>
<radialGradient id="cold" cx="40%" cy="35%" r="70%"><stop offset="0" stop-color="#aab7b8"/><stop offset="1" stop-color="#566573"/></radialGradient>
<marker id="ao" markerWidth="5" markerHeight="5" refX="3" refY="2.5" orient="auto"><path d="M0,0 L5,2.5 L0,5 z" fill="#d35400"/></marker>
<marker id="ab" markerWidth="5" markerHeight="5" refX="3" refY="2.5" orient="auto"><path d="M0,0 L5,2.5 L0,5 z" fill="#1f5fa0"/></marker>
<marker id="ar" markerWidth="5" markerHeight="5" refX="3" refY="2.5" orient="auto"><path d="M0,0 L5,2.5 L0,5 z" fill="#c0392b"/></marker>
</defs>
`)
		proj := func(p v3) (float64, float64, float64) {
			y := p.y*math.Cos(tilt) - p.z*math.Sin(tilt)
			z := p.y*math.Sin(tilt) + p.z*math.Cos(tilt)
			return cx + R*p.x, cy - R*y, z
		}
		curve := func(pt func(s float64) v3, front bool, col string, wd float64) {
			var seg []string
			flush := func() {
				if len(seg) > 1 {
					op, dash := "0.85", ""
					if !front {
						op, dash = "0.22", ` stroke-dasharray="6,6"`
					}
					fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-width="%v" opacity="%s"%s/>`, strings.Join(seg, " "), col, wd, op, dash)
				}
				seg = seg[:0]
			}
			for i := 0; i <= 120; i++ {
				x, y, d := proj(pt(float64(i) / 120))
				if (d >= 0) == front {
					seg = append(seg, f(x)+","+f(y))
				} else {
					flush()
				}
			}
			flush()
		}
		meridian := func(k int) func(s float64) v3 {
			lam := float64(k) * math.Pi / 4
			return func(s float64) v3 {
				a := s * math.Pi
				return v3{math.Sin(a) * math.Cos(lam), math.Cos(a), math.Sin(a) * math.Sin(lam)}
			}
		}
		parallel := func(lat float64) func(s float64) v3 {
			return func(s float64) v3 {
				a := 2 * math.Pi * s
				return v3{math.Cos(lat) * math.Cos(a), math.Sin(lat), math.Cos(lat) * math.Sin(a)}
			}
		}
		line := "#7f8c8d"
		if frozen {
			line = "#aab7b8"
		}
		for k := 0; k < 8; k++ {
			curve(meridian(k), false, line, 2)
		}
		// тело: Пр — слой, Г — ядро
		layer, coreFill := "#f5b7b1", "url(#core)"
		if frozen {
			layer, coreFill = "#e5e8e8", "url(#cold)"
		}
		fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" fill="%s" opacity="0.6"/>`, f(cx), f(cy), f(R), layer)
		fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" fill="%s"/>`, f(cx), f(cy), f(R*g*0.98), coreFill)
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="44" fill="#fff" text-anchor="middle">Г</text>`, f(cx+0.05*R), f(cy+0.62*R))
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="34" fill="#c0392b" text-anchor="middle">Пр</text>`, f(cx-0.30*R), f(cy-0.80*R))
		fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" fill="none" stroke="#1a5276" stroke-width="5"/>`, f(cx), f(cy), f(R))
		for k := 0; k < 8; k++ {
			curve(meridian(k), true, "#34495e", 2.5)
		}
		for _, lat := range []float64{-0.6, 0, 0.6} {
			curve(parallel(lat), true, "#34495e", 2.5)
		}

		// вложенные сабиты: материя — оранжевые, зеркало — синие
		for _, n := range ns {
			if fr < n.born || fr >= n.death+10 {
				continue
			}
			x, y := cx+n.x*R, cy+n.y*R
			if fr >= n.death { // исчез: его Пр уходит вверх, к пространству
				s := float64(fr-n.death) / 10
				ty := cy - 0.95*R
				fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#c0392b" stroke-width="8" marker-end="url(#ar)" opacity="%.2f"/>`,
					f(x), f(y), f(x+(cx-x)*0.3), f(y+(ty-y)*(0.3+0.6*s)), 1-0.6*s)
				continue
			}
			col := "#e67e22"
			if n.mirror {
				col = "#1f5fa0"
			}
			rr := 14 + 6*math.Min(1, float64(fr-n.born)/6)
			fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" fill="%s" stroke="#fff" stroke-width="3"/>`, f(x), f(y), f(rr), col)
		}

		// П наружу и З внутрь — поровну, со всех сторон
		if !frozen {
			for i := 0; i < 6; i++ {
				a := float64(i)*math.Pi/3 + math.Pi/6
				ux, uy := math.Cos(a), math.Sin(a)
				ex, ey := cx+ux*R, cy+uy*R
				lp := 34 + 160*math.Max(breath, 0)
				lz := 34 + 160*math.Max(-breath, 0)
				fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#d35400" stroke-width="7" marker-end="url(#ao)"/>`,
					f(ex+ux*6-uy*14), f(ey+uy*6+ux*14), f(ex+ux*(6+lp)-uy*14), f(ey+uy*(6+lp)+ux*14))
				fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#1f5fa0" stroke-width="7" marker-end="url(#ab)"/>`,
					f(ex+ux*(14+lz)+uy*14), f(ey+uy*(14+lz)-ux*14), f(ex+ux*8+uy*14), f(ey+uy*8-ux*14))
				if i == 5 {
					fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="40" fill="#d35400">П</text>`, f(ex+ux*(lp+20)-30), f(ey+uy*(lp+20)+40))
					fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="40" fill="#1f5fa0">З</text>`, f(ex+ux*(lz+40)+10), f(ey+uy*(lz+40)-20))
				}
			}
		}

		// подписи
		var cap, sub, col string
		switch {
		case fr < partA:
			cap, sub, col = "своя пульсация гаснет", "само не расширяется и не сжимается", "#1a5276"
		case !frozen:
			cap, sub, col = "пульсацию двигают вложенные", "П ≈ З · по всем сторонам одинаково", "#1a5276"
			for _, n := range ns {
				if fr >= n.death && fr < n.death+10 {
					sub = "исчез вложенный — его Пр вверх"
				}
			}
			if died == len(ns) {
				cap, sub = "Пр дошёл до Г — инверсия", "рождение нового уровня"
			}
		default:
			cap, sub, col = "иначе — застывание", "нет вложенных · ничто не движет · Пр мал", "#566573"
		}
		fmt.Fprintf(&b, `<text x="40" y="62" font-size="44" fill="%s">%s</text>`, col, cap)
		fmt.Fprintf(&b, `<text x="40" y="110" font-size="32" fill="#333" font-weight="normal">%s</text>`, sub)
		b.WriteString(`<text x="40" y="705" font-size="22" fill="#777" font-weight="normal">рисунок прочтения 8.43, не вывод ядра</text>`)

		bar := func(x float64, top, bot, topCol, botCol string, share float64, title string) {
			h, y0 := 440.0, 150.0
			ht := h * share
			fmt.Fprintf(&b, `<rect x="%v" y="%v" width="120" height="%s" fill="%s"/>`, x, y0, f(ht), topCol)
			fmt.Fprintf(&b, `<rect x="%v" y="%s" width="120" height="%s" fill="%s"/>`, x, f(y0+ht), f(h-ht), botCol)
			fmt.Fprintf(&b, `<rect x="%v" y="%v" width="120" height="%v" fill="none" stroke="#333" stroke-width="3"/>`, x, y0, h)
			fmt.Fprintf(&b, `<line x1="%v" y1="%v" x2="%v" y2="%v" stroke="#333" stroke-width="2" stroke-dasharray="6,6"/>`, x-10, y0+h/2, x+130, y0+h/2)
			if ht > 36 {
				fmt.Fprintf(&b, `<text x="%v" y="%s" font-size="36" fill="#fff" text-anchor="middle">%s</text>`, x+60, f(y0+ht/2+13), top)
			}
			fmt.Fprintf(&b, `<text x="%v" y="%s" font-size="36" fill="#fff" text-anchor="middle">%s</text>`, x+60, f(y0+ht+(h-ht)/2+13), bot)
			fmt.Fprintf(&b, `<text x="%v" y="%v" font-size="26" fill="#333" text-anchor="middle" font-weight="normal">%s</text>`, x+60, y0+h+40, title)
		}
		bar(900, "Пр", "Г", "#c0392b", "#0e6655", pr, "ось Г / Пр")
		bar(1080, "З", "П", "#1f5fa0", "#e67e22", 1-p, "ось П / З")
		b.WriteString(`<text x="1050" y="125" font-size="22" fill="#555" text-anchor="middle" font-weight="normal">пунктир — середина оси</text>`)
		b.WriteString("</svg></body></html>")
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%03d.html", fr)), []byte(b.String()), 0o644); err != nil {
			panic(err)
		}
	}
}
