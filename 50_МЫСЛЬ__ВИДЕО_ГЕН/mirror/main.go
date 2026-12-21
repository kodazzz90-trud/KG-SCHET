// Кадры 3D-видео прочтения 8.40 (рисунок, не вывод ядра): сабит-зеркало — шар; не вращается;
// избыток З стоит на месте — стоячая волна: пучности сжимаются и отпускают по очереди, узлы неподвижны;
// нагрузка пары Г + З: З берёт у Г и возвращает (A32, A04); след — на месте (A28, `08`).
// Вторая часть — «не удержал»: З давит на Г, П → 0 — схлопывание (`06`, ЭКС03).
//
// Запуск: go run . <папка кадров>; затем снимок кадров (Playwright) и сборка ffmpeg в MP4.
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
	holdCyc  = 3 // удержал
	failCyc  = 2 // не удержал
	tailFr   = 24
	frames   = perCycle*(holdCyc+failCyc) + tailFr
	cx, cy   = 380.0, 410.0
	tilt     = 0.38
)

type v3 struct{ x, y, z float64 }

func f(x float64) string { return fmt.Sprintf("%.1f", x) }

func main() {
	dir := "../frames_mirror"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	holdEnd := perCycle * holdCyc
	failEnd := holdEnd + perCycle*failCyc
	for fr := 0; fr < frames; fr++ {
		w := 2 * math.Pi * float64(fr) / perCycle // фаза стоячей волны
		c := math.Cos(w)
		failing := fr >= holdEnd
		u := 0.0 // доля пути к схлопыванию (0 — держит)
		if failing {
			u = math.Min(1, float64(fr-holdEnd)/float64(failEnd-holdEnd))
		}
		R := 220.0 * (1 - 0.55*math.Pow(u, 3)) // шар сжимается в самоудержание лишь в самом конце
		amp := 0.17 + 0.18*u                   // размах стоячей волны
		// оси: З всегда больше ½ (зеркало); при «не удержал» З → 1, П → 0
		zz := 0.70 + 0.07*math.Abs(c) + 0.29*u
		if zz > 0.995 {
			zz = 0.995
		}
		// Г: З берёт у Г и отдаёт обратно (дыхание); медленно Г убывает к порогу (A32)
		g := 0.84 - 0.05*float64(fr)/float64(holdEnd)*boolf(!failing) - 0.05*boolf(failing) - 0.05*math.Abs(c) - 0.24*u
		if g < 0.5 {
			g = 0.5
		}
		pr := 1 - g

		proj := func(p v3) (float64, float64, float64) {
			y := p.y*math.Cos(tilt) - p.z*math.Sin(tilt)
			z := p.y*math.Sin(tilt) + p.z*math.Cos(tilt)
			return cx + R*p.x, cy - R*y, z
		}
		var b strings.Builder
		b.WriteString(`<!DOCTYPE html><html><head><meta charset="utf-8"><style>body{margin:0;background:#fff}</style></head><body>
<svg xmlns="http://www.w3.org/2000/svg" width="1280" height="720" font-family="Arial, sans-serif">
<defs>
<radialGradient id="core" cx="40%" cy="35%" r="70%"><stop offset="0" stop-color="#48c9b0"/><stop offset="1" stop-color="#0e6655"/></radialGradient>
<marker id="ao" markerWidth="5" markerHeight="5" refX="3" refY="2.5" orient="auto"><path d="M0,0 L5,2.5 L0,5 z" fill="#d35400"/></marker>
<marker id="ab" markerWidth="5" markerHeight="5" refX="3" refY="2.5" orient="auto"><path d="M0,0 L5,2.5 L0,5 z" fill="#1f5fa0"/></marker>
<marker id="ag" markerWidth="5" markerHeight="5" refX="3" refY="2.5" orient="auto"><path d="M0,0 L5,2.5 L0,5 z" fill="#0e6655"/></marker>
</defs>
`)
		curve := func(pt func(s float64) v3, front bool, col string, wd float64) {
			var seg []string
			flush := func() {
				if len(seg) > 1 {
					op, dash := "0.9", ""
					if !front {
						op, dash = "0.25", ` stroke-dasharray="6,6"`
					}
					fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-width="%v" opacity="%s"%s/>`, strings.Join(seg, " "), col, wd, op, dash)
				}
				seg = seg[:0]
			}
			for i := 0; i <= 160; i++ {
				x, y, d := proj(pt(float64(i) / 160))
				if (d >= 0) == front {
					seg = append(seg, f(x)+","+f(y))
				} else {
					flush()
				}
			}
			flush()
		}
		meridian := func(k int) func(s float64) v3 { // меридианы неподвижны: шар не вращается
			lam := float64(k) * math.Pi / 4
			return func(s float64) v3 {
				a := s * math.Pi
				return v3{math.Sin(a) * math.Cos(lam), math.Cos(a), math.Sin(a) * math.Sin(lam)}
			}
		}
		// экватор — стоячая волна: r = 1 − amp·cos(wt)·cos(2λ); узлы при λ = 45°, 135°, …
		rad := func(lam float64) float64 { return 1 - amp*c*math.Cos(2*lam) }
		equator := func(s float64) v3 {
			a := 2 * math.Pi * s
			r := rad(a)
			return v3{r * math.Cos(a), 0, r * math.Sin(a)}
		}
		for k := 0; k < 8; k++ {
			curve(meridian(k), false, "#7f8c8d", 2)
		}
		curve(equator, false, "#1f5fa0", 4)

		// тело: Пр — слой, Г — ядро
		fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" fill="#f5b7b1" opacity="0.55"/>`, f(cx), f(cy), f(R))
		fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" fill="url(#core)"/>`, f(cx), f(cy), f(R*g*0.98))
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="%s" font-weight="bold" fill="#fff" text-anchor="middle">Г</text>`, f(cx-0.42*R), f(cy+0.62*R), f(26+20*R/220))
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="34" font-weight="bold" fill="#c0392b" text-anchor="middle">Пр</text>`, f(cx-0.62*R), f(cy-0.70*R))

		fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" fill="none" stroke="#1a3c66" stroke-width="5"/>`, f(cx), f(cy), f(R))
		for k := 0; k < 8; k++ {
			curve(meridian(k), true, "#34495e", 3)
		}
		curve(equator, true, "#1f5fa0", 7)

		// узлы — неподвижные точки
		for i, lam := range []float64{math.Pi / 4, 3 * math.Pi / 4} {
			x, y, _ := proj(v3{math.Cos(lam), 0, math.Sin(lam)})
			fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="11" fill="#111"/>`, f(x), f(y))
			if i == 0 && R > 150 {
				fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="30" font-weight="bold" fill="#111">узел</text>`, f(x+14), f(y+44))
			}
		}

		// пучности: З — стрелки внутрь (сжимает), П — маленькая наружу
		for _, lam := range []float64{0, math.Pi / 2, math.Pi} {
			s := c * math.Cos(2*lam) // >0 — здесь З сжимает
			r := rad(lam)
			x, y, _ := proj(v3{r * math.Cos(lam), 0, r * math.Sin(lam)})
			nx, ny := x-cx, y-cy
			nl := math.Hypot(nx, ny)
			if nl < 1 {
				nl = 1
			}
			nx, ny = nx/nl, ny/nl
			if lam == math.Pi/2 { // фронтальная пучность — смотрит на зрителя; стрелки рисуем вниз-вверх
				nx, ny = 0, 1
			}
			lz := 45 + 95*math.Max(s, 0)*(1+u)  // З
			lp := 22 + 14*math.Max(-s, 0)*(1-u) // П
			if s > 0 {
				fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" fill="#1f5fa0" opacity="0.35"/>`, f(x), f(y), f(18+40*s))
			}
			fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#1f5fa0" stroke-width="9" marker-end="url(#ab)"/>`,
				f(x+nx*(lz+20)), f(y+ny*(lz+20)), f(x+nx*14), f(y+ny*14))
			if lam == 0 {
				fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="44" font-weight="bold" fill="#1f5fa0">З</text>`, f(x+nx*(lz+30)), f(y+14))
			}
			fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#d35400" stroke-width="6" marker-end="url(#ao)"/>`,
				f(x-nx*8), f(y-ny*8), f(x-nx*(8+lp)), f(y-ny*(8+lp)))
			if lam == math.Pi {
				fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="36" font-weight="bold" fill="#d35400" text-anchor="middle">П</text>`, f(x-nx*(lp+40)), f(y+12))
			}
		}

		// Г отдаёт З и получает обратно — стрелка у ядра
		gIn := math.Mod(w, math.Pi) >= math.Pi/2 // |cos| растёт — З берёт (как подпись)
		if !failing || u < 0.9 {
			x0, y0 := cx+0.30*R*g, cy-0.05*R
			x1, y1 := cx+0.30*R*g+70, cy-0.05*R
			if !gIn {
				x0, x1 = x1, x0
			}
			fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#0e6655" stroke-width="8" marker-end="url(#ag)"/>`, f(x0), f(y0), f(x1), f(y1))
		}

		// след — неподвижная звезда на шаре
		{
			lat, lam := 0.55, 1.95
			x, y, _ := proj(v3{math.Cos(lat) * math.Cos(lam), math.Sin(lat), math.Cos(lat) * math.Sin(lam)})
			fmt.Fprintf(&b, `<polygon points="%s" fill="#f1c40f" stroke="#7d6608" stroke-width="2"/>`, star(x, y, 20*R/220+4))
			if R > 150 {
				fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="30" font-weight="bold" fill="#7d6608" text-anchor="end">след</text>`, f(x-26), f(y-10))
			}
		}

		// подписи
		var cap, col string
		switch {
		case failing && u >= 0.98:
			cap, col = "не удержал: П → 0 — схлопывание", "#922b21"
		case failing:
			cap, col = "не удержал: З давит на Г", "#922b21"
		case math.Mod(w, math.Pi) < math.Pi/2: // |cos| убывает
			cap, col = "Поле возвращает — З отдаёт Г", "#2471a3"
		default:
			cap, col = "З сжимает — берёт у Г", "#1f5fa0"
		}
		fmt.Fprintf(&b, `<text x="40" y="62" font-size="42" font-weight="bold" fill="%s">%s</text>`, col, cap)
		if !failing {
			b.WriteString(`<text x="40" y="112" font-size="32" fill="#333">стоит на месте · не вращается</text>`)
		} else {
			b.WriteString(`<text x="40" y="112" font-size="32" fill="#333">волна растёт · Г тает до порога</text>`)
		}
		b.WriteString(`<text x="40" y="705" font-size="22" fill="#777">рисунок прочтения 8.40, не вывод ядра</text>`)

		bar := func(x float64, top, bot, topCol, botCol string, share float64, title string) {
			h, y0 := 440.0, 150.0
			ht := h * share
			fmt.Fprintf(&b, `<rect x="%v" y="%v" width="120" height="%s" fill="%s"/>`, x, y0, f(ht), topCol)
			fmt.Fprintf(&b, `<rect x="%v" y="%s" width="120" height="%s" fill="%s"/>`, x, f(y0+ht), f(h-ht), botCol)
			fmt.Fprintf(&b, `<rect x="%v" y="%v" width="120" height="%v" fill="none" stroke="#333" stroke-width="3"/>`, x, y0, h)
			fmt.Fprintf(&b, `<line x1="%v" y1="%v" x2="%v" y2="%v" stroke="#333" stroke-width="2" stroke-dasharray="6,6"/>`, x-10, y0+h/2, x+130, y0+h/2)
			if ht > 36 {
				fmt.Fprintf(&b, `<text x="%v" y="%s" font-size="36" font-weight="bold" fill="#fff" text-anchor="middle">%s</text>`, x+60, f(y0+ht/2+13), top)
			}
			if h-ht > 36 {
				fmt.Fprintf(&b, `<text x="%v" y="%s" font-size="36" font-weight="bold" fill="#fff" text-anchor="middle">%s</text>`, x+60, f(y0+ht+(h-ht)/2+13), bot)
			}
			fmt.Fprintf(&b, `<text x="%v" y="%v" font-size="26" fill="#333" text-anchor="middle">%s</text>`, x+60, y0+h+40, title)
		}
		bar(900, "Пр", "Г", "#c0392b", "#0e6655", pr, "ось Г / Пр")
		bar(1080, "З", "П", "#1f5fa0", "#e67e22", zz, "ось П / З")
		b.WriteString(`<text x="1050" y="125" font-size="22" fill="#555" text-anchor="middle">пунктир — середина оси</text>`)
		b.WriteString("</svg></body></html>")
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%03d.html", fr)), []byte(b.String()), 0o644); err != nil {
			panic(err)
		}
	}
}

func boolf(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func star(x, y, r float64) string {
	var pts []string
	for i := 0; i < 10; i++ {
		a := -math.Pi/2 + float64(i)*math.Pi/5
		rr := r
		if i%2 == 1 {
			rr = r * 0.45
		}
		pts = append(pts, f(x+rr*math.Cos(a))+","+f(y+rr*math.Sin(a)))
	}
	return strings.Join(pts, " ")
}
