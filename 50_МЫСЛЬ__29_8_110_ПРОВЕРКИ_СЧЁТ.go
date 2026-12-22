// 50_МЫСЛЬ__29_8_110_ПРОВЕРКИ_СЧЁТ.go — две проверки автора к правилу 8.109 (`50_МЫСЛЬ__29_ШАГ_8.md`, 8.110). Не ядро и без ядра.
//
//	go run 50_МЫСЛЬ__29_8_110_ПРОВЕРКИ_СЧЁТ.go
//
// Правило и [Г] — как в `50_МЫСЛЬ__29_8_109_СТОРОНА_СЧЁТ.go`: сторона нового — против смещения целого (основание + доли), своего
// качания родителя нет; рост отклонения сильнее всего у равенства, остановка на ½ — моё допущение.
//
//  1. Переворот: смещение основания взято с обратным знаком. Картина должна перевернуться целиком.
//  2. Одновременные: несколько различий видят одно и то же смещение. Группа задана двояко: числом актов и долей Пр родителя
//     (пока Пр не вырос в столько-то). Вторая не зависит от Раза.
package main

import (
	"fmt"
	"math"
)

type lik struct{ side, size, off float64 }

const stop = 0.5

// run: start — смещение основания в Разах; acts — актов в группе (0 — не по актам); grow — группа, пока Пр не вырос в grow.
func run(raz, start float64, acts int, grow float64) (up, down, near, end, most float64, ties int, sides []float64) {
	start *= raz
	var in []lik
	whole := func() float64 {
		s := start
		for _, l := range in {
			s += l.side * l.size * l.off
		}
		return s
	}
	seen := whole() // смещение, которое видит группа
	from, count := raz, 0
	add := func(size, x float64) {
		if acts > 0 && count >= acts || acts == 0 && x >= from*grow {
			seen, from, count = whole(), x, 0
		}
		count++
		s := -1.0
		if seen < 0 {
			s = 1
		}
		if seen == 0 { // ничья: правило стороны не даёт
			ties++
		}
		in = append(in, lik{s, size, raz})
		sides = append(sides, s)
	}
	add(raz, raz)
	for x := raz; x < 0.5; x *= 1 + raz {
		for i := range in {
			in[i].off += raz * (1 - in[i].off/stop)
		}
		add(raz*x, x)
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
	return up / all, down / all, near / all, whole() / raz, most / raz, ties, sides
}

func main() {
	razs := []float64{0.1, 0.034, 0.01, 0.0034}
	fmt.Println("1. переворот смещения основания")
	for _, raz := range razs {
		u, d, c, _, _, t, a := run(raz, 0.4, 1, 0)
		u2, d2, c2, _, _, t2, b := run(raz, -0.4, 1, 0)
		same := 0
		for i := range a {
			if a[i] == b[i] {
				same++
			}
		}
		fmt.Printf("  Раз %.4f: +: к П %.3f к З %.3f у равенства %.3f | −: к П %.3f к З %.3f у равенства %.3f; не перевернулось %d из %d; ничьих %d/%d\n",
			raz, u, d, c, u2, d2, c2, same, len(a), t, t2)
	}
	fmt.Println("2а. одновременные — группа по актам")
	for _, k := range []int{1, 2, 4, 8} {
		for _, raz := range razs {
			u, d, c, e, m, _, _ := run(raz, 0.4, k, 0)
			fmt.Printf("  актов в группе %d, Раз %.4f: к П %.3f к З %.3f у равенства %.3f; целое в конце %+.3f, наибольшее %.3f Раза\n", k, raz, u, d, c, e, m)
		}
	}
	fmt.Println("2б. одновременные — группа, пока Пр родителя не вырос в столько-то")
	for _, g := range []float64{1.1, 1.25, 1.5, 2, 1e9} {
		for _, raz := range razs {
			u, d, c, e, m, _, _ := run(raz, 0.4, 0, g)
			fmt.Printf("  в %.4g, Раз %.4f: к П %.3f к З %.3f у равенства %.3f; целое в конце %+.3f, наибольшее %.3f Раза (%.4f оси)\n", g, raz, u, d, c, e, m, m*raz)
		}
	}
}
