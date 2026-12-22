// 50_МЫСЛЬ__29_8_95_ФОРМА_ЗАМЕР.go — черновик к `29` 8.96: одна материя и одно зеркало, без кругов и Поля. Три формы доли с одними
// концами (равенство — ноль, край — всё): прямая s; «медленно» s² (сначала медленно, потом быстро); «быстро» 2s − s² (наоборот).
// Выигрыш — против пути без обмена, акты × Раз; рост — Пр материи за акт, в Разах. Арифметика правил, не находка.
package main

import (
	"fmt"
	"math"
)

var forms = map[string]func(float64) float64{"прямая": func(s float64) float64 { return s }, "медленно": func(s float64) float64 { return s * s }, "быстро": func(s float64) float64 { return 2*s - s*s }, "нет": func(float64) float64 { return 0 }}

func matter(b, r float64, g func(float64) float64) (acts, rounds int, lo, hi float64) {
	own := r
	e := g(b) * own
	q := (1 + b - e) / 2
	base := q
	away, low := true, false
	lo = 9
	for own+e < 1-own {
		acts++
		s := r * (2*q - 1) / 2
		fwd, back := q+s, q-s
		if away {
			if z := 1 - fwd - e/2; z < r || z < fwd-base {
				q, away = back, false
			} else {
				q = fwd
				if low && q >= base {
					low = false
					rounds++
				}
			}
		} else if 2*back-1 < r || back-0.5 < base-back {
			q, away, low = fwd, true, true
		} else {
			q = back
		}
		was := own + e
		x := g(math.Abs(2*q-1+e))*own - e
		q -= x / 2
		e += x
		own += r * (own + e)
		v := ((own+e)/was - 1) / r
		lo, hi = math.Min(lo, v), math.Max(hi, v)
	}
	return
}
func mirror(b, r float64, g func(float64) float64) (n int) {
	for p := r; p < (1-p)*(1-g(b)); p += r * p {
		n++
	}
	return
}
func main() {
	for _, b := range []float64{0.1, 0.3, 0.7} {
		for _, r := range []float64{0.034, 0.0034, 1e-3, 1e-4, 1e-5} {
			n0, k0, _, _ := matter(b, r, forms["нет"])
			m0 := mirror(b, r, forms["нет"])
			fmt.Printf("перевес %.1f Раз %-6g без обх %d", b, r, k0)
			for _, f := range []string{"медленно", "прямая", "быстро"} {
				n, k, lo, hi := matter(b, r, forms[f])
				fmt.Printf(" | %s: выигрыш %.2f обх %d рост %.3f–%.3f; зеркало %.3f", f, float64(n0-n)*r, k, lo, hi, float64(m0-mirror(b, r, forms[f]))*r)
			}
			fmt.Println()
		}
	}
}
