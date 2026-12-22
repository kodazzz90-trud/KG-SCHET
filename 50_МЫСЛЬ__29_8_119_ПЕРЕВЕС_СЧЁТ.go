// 50_МЫСЛЬ__29_8_119_ПЕРЕВЕС_СЧЁТ.go — черновик к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.119. Не ядро и без ядра.
//
//	go run 50_МЫСЛЬ__29_8_118_ДО_ВНУКОВ_СЧЁТ.go 50_МЫСЛЬ__29_8_119_ПЕРЕВЕС_СЧЁТ.go
//
// Правила и [Г] — как в 8.118 (чтение Б, кругов и Поля нет). Два вопроса:
//
//  1. Перевес ребёнка «как есть» и по 8.52: сходится ли перевес детей вместе (по величине) с перевесом родителя.
//  2. Сумма перевесов детей внутри носителя: при рождении и когда первый из них у порога.
package main

import (
	"fmt"
	"math"
	"os"
)

func init() {
	for _, r := range []float64{0.034, 0.01, 0.0034, 0.001, 0.0001, 0.00001} {
		fmt.Printf("Раз %g\n", r)
		for _, d := range []float64{0, 0.307, 0.463, -0.307, -0.473} {
			l := live(d, r, startOf(d), 0)
			var mass, asIs, dev [2]float64 // стороны: к П, к З
			for _, p := range l.parts {
				i := 0
				if p.side < 0 {
					i = 1
				}
				mass[i] += p.size
				asIs[i] += p.size * p.y
				dev[i] += p.size * math.Abs(p.y-d)
			}
			tot, all := mass[0]+mass[1], dev[0]+dev[1]
			share := [2]float64{dev[0] / all, dev[1] / all}
			// 8.52 от места родителя: на долю пути от места к своему краю; от равенства — просто ±доля
			fromPlace := (mass[0]*(d+share[0]*(1-d)) + mass[1]*(d-share[1]*(1+d))) / tot
			fromEven := (mass[0]*share[0] - mass[1]*share[1]) / tot
			fmt.Printf("  родитель %+.3f (сам у порога %+.3f): как есть — дети %+.4f и %+.4f, вместе %+.4f; 8.52 — доли %.3f и %.3f, вместе от места %+.4f, от равенства %+.4f\n",
				d, math.Copysign(l.off, d+1e-300), asIs[0]/mass[0], asIs[1]/mass[1], (asIs[0]+asIs[1])/tot, share[0], share[1], fromPlace, fromEven)
			// 8.52 по букве: отклонения частей меряются от равенства, доля — в их сумме
			up, sum := 0.0, 0.0
			for _, p := range l.parts {
				v := p.size * math.Abs(p.y)
				sum += v
				if p.side > 0 {
					up += v
				}
			}
			fmt.Printf("      8.52 по букве (от равенства): доли %.3f и %.3f; по Пр к П %.3f\n", up/sum, 1-up/sum, mass[0]/tot)
		}
		// носитель-пространство и его двое: материя уходит, зеркало дрожит у своего места
		p := live(0, r, 0.4, 0)
		k := cut(p, true)
		sum := k[0].size*k[0].y + k[1].size*k[1].y
		m := live(k[0].y, r, startOf(k[0].y), 0)
		later := k[0].size*m.off + k[1].size*k[1].y
		fmt.Printf("  внутри носителя: сумма при рождении %+.5f (%.2f Раза); когда материя у порога %+.4f\n", sum, sum/r, later)
	}
	os.Exit(0)
}
