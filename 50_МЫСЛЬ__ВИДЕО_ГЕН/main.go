// Кадры 3D-анимации прочтения 8.39 (рисунок, не вывод ядра): сабит материи — шар, вращается вокруг оси;
// избыток П ходит по кругу; нагрузка пары П ↔ Пр; Пр медленно копится к порогу.
package main

import (
	"fmt"
	"math"
	"os"
	"strings"
)

const (
	perTurn = 48
	turns   = 4
	frames  = perTurn * turns
	cx, cy  = 380.0, 400.0
	R       = 220.0
	tilt    = 0.38 // наклон оси к зрителю, радианы
)

type v3 struct{ x, y, z float64 }

// проекция: ось сабита — y; наклон к зрителю вокруг x.
func proj(p v3) (sx, sy, depth float64) {
	y := p.y*math.Cos(tilt) - p.z*math.Sin(tilt)
	z := p.y*math.Sin(tilt) + p.z*math.Cos(tilt)
	return cx + R*p.x, cy - R*y, z
}

func f(x float64) string { return fmt.Sprintf("%.1f", x) }

func main() {
	for fr := 0; fr < frames; fr++ {
		t := float64(fr) / float64(frames)
		psi := 2 * math.Pi * turns * t           // угол обхода
		phi := math.Pi + psi                     // фаза пары
		p := 0.72 + 0.14*math.Cos(phi)           // П на оси П/З (больше ½ — материя)
		pr := 0.08 + 0.36*t + 0.045*math.Sin(phi) // Пр на оси Г/Пр: копится + обмен в паре
		g := 1 - pr
		z := 1 - p
		var b strings.Builder
		b.WriteString(`<!DOCTYPE html><html><head><meta charset="utf-8"><style>body{margin:0;background:#fff}</style></head><body>
<svg xmlns="http://www.w3.org/2000/svg" width="1280" height="720" font-family="Arial, sans-serif">
<defs>
<radialGradient id="body" cx="40%" cy="35%" r="70%"><stop offset="0" stop-color="#fdebd0" stop-opacity="0.55"/><stop offset="1" stop-color="#e59866" stop-opacity="0.35"/></radialGradient>
<radialGradient id="core" cx="40%" cy="35%" r="70%"><stop offset="0" stop-color="#48c9b0"/><stop offset="1" stop-color="#0e6655"/></radialGradient>
<marker id="ao" markerWidth="5" markerHeight="5" refX="3" refY="2.5" orient="auto"><path d="M0,0 L5,2.5 L0,5 z" fill="#d35400"/></marker>
<marker id="ab" markerWidth="5" markerHeight="5" refX="3" refY="2.5" orient="auto"><path d="M0,0 L5,2.5 L0,5 z" fill="#1f5fa0"/></marker>
<marker id="ar" markerWidth="5" markerHeight="5" refX="3" refY="2.5" orient="auto"><path d="M0,0 L5,2.5 L0,5 z" fill="#c0392b"/></marker>
<marker id="ag" markerWidth="5" markerHeight="5" refX="3" refY="2.5" orient="auto"><path d="M0,0 L5,2.5 L0,5 z" fill="#0e6655"/></marker>
<marker id="ak" markerWidth="5" markerHeight="5" refX="3" refY="2.5" orient="auto"><path d="M0,0 L5,2.5 L0,5 z" fill="#1e8449"/></marker>
</defs>
`)
		// ось вращения (задняя половина)
		ax, ay, _ := proj(v3{0, 1.45, 0})
		bx, by, _ := proj(v3{0, -1.45, 0})
		fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#333" stroke-width="3" stroke-dasharray="10,8"/>`, f(ax), f(ay), f(bx), f(by))
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="28" fill="#333">ось</text>`, f(ax+12), f(ay+8))

		// меридианы и экватор: сначала задние части
		curve := func(pt func(s float64) v3, front bool, col string, w float64) {
			var seg []string
			flush := func() {
				if len(seg) > 1 {
					op := "0.9"
					dash := ""
					if !front {
						op, dash = "0.25", ` stroke-dasharray="6,6"`
					}
					fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-width="%v" opacity="%s"%s/>`, strings.Join(seg, " "), col, w, op, dash)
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
			lam := psi + float64(k)*math.Pi/4
			return func(s float64) v3 {
				a := s * math.Pi
				return v3{math.Sin(a) * math.Cos(lam), math.Cos(a), math.Sin(a) * math.Sin(lam)}
			}
		}
		equator := func(s float64) v3 { a := 2 * math.Pi * s; return v3{math.Cos(a), 0, math.Sin(a)} }
		for k := 0; k < 8; k++ {
			curve(meridian(k), false, "#7f8c8d", 2)
		}
		curve(equator, false, "#1e8449", 3)

		// глубина Г — ядро; пред-распад Пр — слой между ядром и поверхностью
		fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" fill="#f5b7b1" opacity="0.55"/>`, f(cx), f(cy), f(R))
		fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" fill="url(#core)"/>`, f(cx), f(cy), f(R*g*0.98))
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="46" font-weight="bold" fill="#fff" text-anchor="middle">Г</text>`, f(cx-40), f(cy+70))
		// стрелка Г — внутрь, к центру (держит)
		fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#0e6655" stroke-width="7" marker-end="url(#ag)"/>`, f(cx-R*g*0.95), f(cy+R*g*0.35), f(cx-R*g*0.45), f(cy+R*g*0.17))
		// стрелка Пр — наружу, к порогу, длина ∝ Пр
		a0 := -2.3
		ux, uy := math.Cos(a0), math.Sin(a0)
		fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#c0392b" stroke-width="7" marker-end="url(#ar)"/>`,
			f(cx+ux*R*g), f(cy+uy*R*g), f(cx+ux*(R+40+260*pr)), f(cy+uy*(R+40+260*pr)))
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="40" font-weight="bold" fill="#c0392b" text-anchor="end">Пр</text>`, f(cx+ux*(R+60+260*pr)), f(cy+uy*(R+60+260*pr)))

		// оболочка шара
		fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" fill="none" stroke="#a04000" stroke-width="4"/>`, f(cx), f(cy), f(R))
		for k := 0; k < 8; k++ {
			curve(meridian(k), true, "#34495e", 3)
		}
		curve(equator, true, "#1e8449", 4)

		// направление вращения — дуга у верхнего полюса
		var arc []string
		for i := 0; i <= 40; i++ {
			a := -0.3 + 1.9*float64(i)/40
			x, y, _ := proj(v3{0.42 * math.Cos(a), 1.12, 0.42 * math.Sin(a)})
			arc = append(arc, f(x)+","+f(y))
		}
		fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="#1e8449" stroke-width="7" marker-end="url(#ak)"/>`, strings.Join(arc, " "))
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="30" font-weight="bold" fill="#1e8449">вращение</text>`, f(cx+110), f(cy-R-40))

		// избыток П — пятно на экваторе, ходит по кругу (обход ΔП)
		sp := v3{math.Cos(psi + 0.6), 0, math.Sin(psi + 0.6)}
		sx, sy, sd := proj(sp)
		nx, ny := (sx-cx)/R, (sy-cy)/R
		nl := math.Hypot(nx, ny)
		if nl < 0.15 {
			nl = 0.15
		}
		nx, ny = nx/nl, ny/nl
		op := 1.0
		if sd < 0 {
			op = 0.3
		}
		fmt.Fprintf(&b, `<g opacity="%.2f">`, op)
		fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" fill="#e67e22"/>`, f(sx), f(sy), f(14+60*(p-0.5)))
		// П — наружу (проявление), длина ∝ П
		lp := 40 + 200*(p-0.5)
		fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#d35400" stroke-width="8" marker-end="url(#ao)"/>`, f(sx), f(sy), f(sx+nx*lp), f(sy+ny*lp))
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="42" font-weight="bold" fill="#d35400" text-anchor="middle">П</text>`, f(sx+nx*(lp+40)), f(sy+ny*(lp+40)+14))
		// З — внутрь, обхватывает (замкнутость держит форму), длина ∝ З
		lz := 40 + 200*(z-0.1)
		for _, s := range []float64{-1, 1} {
			tx, ty := -ny*s, nx*s
			ox, oy := sx+tx*55+nx*lz*0.6, sy+ty*55+ny*lz*0.6
			fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#1f5fa0" stroke-width="7" marker-end="url(#ab)"/>`, f(ox), f(oy), f(sx+tx*25), f(sy+ty*25))
			if s > 0 {
				fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="38" font-weight="bold" fill="#1f5fa0" text-anchor="middle">З</text>`, f(ox+tx*30), f(oy+ty*30+12))
			}
		}
		b.WriteString(`</g>`)

		// подпись четверти обхода
		q := int(math.Mod(phi-math.Pi, 2*math.Pi) / (math.Pi / 2))
		caps := []string{"1. П уходит от равенства", "2. нагрузка П → Пр", "3. Поле возвращает П", "4. нагрузка Пр → П"}
		cols := []string{"#d35400", "#c0392b", "#2471a3", "#8e44ad"}
		fmt.Fprintf(&b, `<text x="40" y="60" font-size="40" font-weight="bold" fill="%s">%s</text>`, cols[q], caps[q])
		b.WriteString(`<text x="40" y="700" font-size="22" fill="#777">рисунок прочтения 8.39, не вывод ядра</text>`)

		// столбики осей справа
		bar := func(x float64, top, bot, topCol, botCol string, share float64, title string) {
			h, y0 := 440.0, 150.0
			ht := h * share
			fmt.Fprintf(&b, `<rect x="%v" y="%v" width="120" height="%s" fill="%s"/>`, x, y0, f(ht), topCol)
			fmt.Fprintf(&b, `<rect x="%v" y="%s" width="120" height="%s" fill="%s"/>`, x, f(y0+ht), f(h-ht), botCol)
			fmt.Fprintf(&b, `<rect x="%v" y="%v" width="120" height="%v" fill="none" stroke="#333" stroke-width="3"/>`, x, y0, h)
			fmt.Fprintf(&b, `<line x1="%v" y1="%v" x2="%v" y2="%v" stroke="#333" stroke-width="2" stroke-dasharray="6,6"/>`, x-10, y0+h/2, x+130, y0+h/2)
			fmt.Fprintf(&b, `<text x="%v" y="%s" font-size="36" font-weight="bold" fill="#fff" text-anchor="middle">%s</text>`, x+60, f(y0+math.Max(ht/2+13, 42)), top)
			fmt.Fprintf(&b, `<text x="%v" y="%s" font-size="36" font-weight="bold" fill="#fff" text-anchor="middle">%s</text>`, x+60, f(y0+ht+math.Max((h-ht)/2+13, 42)), bot)
			fmt.Fprintf(&b, `<text x="%v" y="%v" font-size="26" fill="#333" text-anchor="middle">%s</text>`, x+60, y0+h+40, title)
		}
		bar(900, "Пр", "Г", "#c0392b", "#0e6655", pr, "ось Г / Пр")
		bar(1080, "З", "П", "#1f5fa0", "#e67e22", z, "ось П / З")
		b.WriteString(`<text x="1050" y="120" font-size="22" fill="#555" text-anchor="middle">пунктир — середина оси</text>`)
		b.WriteString("</svg></body></html>")
		if err := os.WriteFile(fmt.Sprintf("../frames3d/f%03d.html", fr), []byte(b.String()), 0o644); err != nil {
			panic(err)
		}
	}
}
