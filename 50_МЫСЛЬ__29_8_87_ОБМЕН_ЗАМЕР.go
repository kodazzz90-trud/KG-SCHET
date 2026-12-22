// 50_МЫСЛЬ__29_8_87_ОБМЕН_ЗАМЕР.go — черновик к `29` 8.87: одна материя, без кругов и Поля; старт одинаков.
// Правила те же, что в ядре (swingMatter, exchange, ownFeeds). Случаи: без обмена; прежний обмен (занимает у Г);
// новый (П → Пр, Г не тронута); своё — от всего Пр или только от незанятого.
package main

import (
	"fmt"
	"math"
)

type out struct {
	x      float64 // актов до порога × Раз
	rounds int
	back   float64 // сколько займа ещё лежит, когда П вернулась на место после первого ухода
	top    float64 // наибольший заём
	xr     float64 // первый обход: актов × Раз
}

func run(b, r float64, form int, all bool) out {
	base := (1 + b) / 2
	q, f, load, e := base, r, 0.0, 0.0 // q — место на оси П/З (половина + половина перевеса); e — перешло на ось Г/Пр
	away, low := true, false
	o := out{back: -1, xr: -1}
	for n := 1; ; n++ {
		s := r * (2*q - 1) / 2
		fwd, back := q+s, q-s
		was := q
		if away {
			if z := 1 - fwd - e/2; z < r || z < fwd-base {
				q, away = back, false
			} else {
				q = fwd
				if low && q >= base {
					low = false
					o.rounds++
					if o.xr < 0 {
						o.xr = float64(n) * r
					}
				}
			}
		} else if 2*back-1 < r || back-0.5 < base-back {
			q, away, low = fwd, true, true
		} else {
			q = back
		}
		if o.back < 0 && !away && was >= base && q < base {
			o.back = load
		}
		if form > 0 {
			d := 2*q - 1
			over := 2*d - 1 + e
			part := r * math.Abs(over)
			if over <= 0 {
				if load > part {
					part = -part
				} else {
					part = 0
				}
			}
			f += part
			load += part
			if form == 2 {
				e += part
				q -= part / 2
			}
		}
		o.top = math.Max(o.top, load)
		if all {
			f += r * f
		} else {
			f += r * (f - load)
		}
		if f >= (1+e)/2 {
			o.x = float64(n) * r
			return o
		}
	}
}

func main() {
	for _, b := range []float64{0.1, 0.2, 0.3, 0.4, 0.5, 0.7} {
		for _, r := range []float64{0.034, 0.0034, 1e-4, 1e-6} {
			no := run(b, r, 0, true)
			fmt.Printf("перевес %.1f Раз %-7g без обмена %.2f (обх %d, длина %.2f)", b, r, no.x, no.rounds, no.xr)
			for _, c := range []struct {
				n string
				f int
				a bool
			}{{"прежний", 1, true}, {"новый/всё", 2, true}, {"новый/незанятое", 2, false}} {
				o := run(b, r, c.f, c.a)
				fmt.Printf(" | %s %.2f обх %d заём %.4f→%.4f", c.n, o.x, o.rounds, o.top, o.back)
			}
			fmt.Println()
		}
	}
}
