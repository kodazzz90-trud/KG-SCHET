// 50_МЫСЛЬ__29_8_89_ВЗЯТОЕ_ЗАМЕР.go — черновик к `29` 8.89: одна материя, без кругов и Поля; старт одинаков.
// Взятое зависит только от П/З сейчас: доля c от перевеса |П − З|. c = Раз — как в ядре; c = ½ — только чтобы видеть, что
// меняет величина (ЗАДАЧА З), не предложение. Своё — от всего Пр или только от незанятого (Пр без взятого).
package main

import (
	"fmt"
	"math"
)

type out struct {
	acts   int
	rounds int
	born   float64 // взятое при рождении
	miss   float64 // наибольшее отличие взятого от «при рождении», приведённое к месту рождения: зависит ли от пути
}

func run(b, r, c float64, all bool) out {
	take := func(off float64) float64 { return c * off / (1 + c) } // П уже отдала: взятое = c·(off − взятое)
	e := take(b)
	base := (1 + b - e) / 2 // своё место — после снятия взятого
	q, f := base, r+e
	away, low := true, false
	o := out{born: e}
	for n := 1; ; n++ {
		s := r * (2*q - 1) / 2
		fwd, back := q+s, q-s
		if away {
			if z := 1 - fwd - e/2; z < r || z < fwd-base {
				q, away = back, false
			} else {
				q = fwd
				if low && q >= base {
					low = false
					o.rounds++
				}
			}
		} else if 2*back-1 < r || back-0.5 < base-back {
			q, away, low = fwd, true, true
		} else {
			q = back
		}
		x := take(2*q-1+e) - e
		q -= x / 2
		e += x
		f += x
		o.miss = math.Max(o.miss, math.Abs(e-c*(2*q-1)))
		if all {
			f += r * f
		} else {
			f += r * (f - e)
		}
		if f >= (1+e)/2 {
			o.acts = n
			return o
		}
	}
}

func main() {
	for _, b := range []float64{0.1, 0.3, 0.5, 0.7} {
		for _, r := range []float64{0.034, 0.0034, 1e-4, 1e-6} {
			no := run(b, r, 0, true)
			fmt.Printf("перевес %.1f Раз %-7g без обмена: актов %d (×Раз %.3f), обх %d", b, r, no.acts, float64(no.acts)*r, no.rounds)
			for _, v := range []struct {
				n string
				c float64
			}{{"c=Раз", r}, {"c=½", 0.5}} {
				a, w := run(b, r, v.c, true), run(b, r, v.c, false)
				fmt.Printf(" | %s: от всего %d (×Раз %.3f) обх %d, от незанятого %d (×Раз %.3f) обх %d, при рождении %.5f, путь %.0e",
					v.n, a.acts, float64(a.acts)*r, a.rounds, w.acts, float64(w.acts)*r, w.rounds, a.born, math.Max(a.miss, w.miss))
			}
			fmt.Println()
		}
	}
}
