// 50_МЫСЛЬ__29_8_109_СТОРОНА_СЧЁТ.go — арифметика одного правила к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.109. Не ядро и без ядра.
//
//	go run 50_МЫСЛЬ__29_8_109_СТОРОНА_СЧЁТ.go
//
// Пр родителя растёт от Раза до ½, каждый акт на Раз от себя; прибавка — новое различие. Сторона нового — против нынешнего
// смещения целого. [Г] Форма роста отклонения: у равенства сильнее всего, дальше слабеет (A01), останавливается на ½ или на ⅓ —
// взято две, чтобы видеть, что зависит от формы. [Г] Начальное смещение целого — 0,4 Раза. Кругов и ответа Поля на Г/Пр нет.
//
// Всё меряется долей Пр родителя, а не числом различий. «на два» — каждое новое различие заменено двумя вдвое меньшими.
package main

import (
	"fmt"
	"math"
)

type lik struct{ side, size, off float64 }

func run(raz, stop float64, split int, own bool) (up, down, near, sum, most float64, n int) {
	start := 0.4 * raz
	var in []lik
	whole := func() float64 {
		s := start
		for _, l := range in {
			s += l.side * l.size * l.off
		}
		return s
	}
	add := func(size float64, act int) {
		for range split {
			s := -1.0
			if own { // сторона от прежнего качания родителя: акт вверх, акт вниз
				if act%2 == 1 {
					s = 1
				}
			} else if whole() < 0 {
				s = 1
			}
			in = append(in, lik{s, size / float64(split), raz})
		}
	}
	add(raz, 0)
	x := raz
	for act := 1; x < 0.5; act++ {
		for i := range in {
			in[i].off += raz * (1 - in[i].off/stop)
		}
		add(raz*x, act)
		x *= 1 + raz
		if x > 0.25 {
			most = math.Max(most, math.Abs(whole()))
		}
	}
	all := 0.0
	for _, l := range in {
		all += l.size
		switch {
		case l.off <= 0.1:
			near += l.size
		case l.side > 0:
			up += l.size
		default:
			down += l.size
		}
	}
	return up / all, down / all, near / all, whole(), most, len(in)
}

func main() {
	for _, own := range []bool{false, true} {
		fmt.Println("сторона от прежнего качания родителя (чередование):", own)
		for _, stop := range []float64{0.5, 1.0 / 3} {
			for _, raz := range []float64{0.1, 0.034, 0.01, 0.0034} {
				for _, split := range []int{1, 2} {
					u, d, c, s, m, n := run(raz, stop, split, own)
					fmt.Printf("  предел %.2f Раз %.4f на %d: к П %.3f, к З %.3f, у равенства %.3f; целое в конце %+.3f Раза, наибольшее во второй половине %.3f Раза; различий %d\n",
						stop, raz, split, u, d, c, s/raz, m/raz, n)
				}
			}
		}
	}
}
