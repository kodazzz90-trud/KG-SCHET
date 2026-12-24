// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__100_КОПИЯ_БЛОК_17.go — блок 17, п. 2: слышат все, кто один внутри другого, но чем дальше, тем тише. Условия и числа — `50_МЫСЛЬ__99_ОТЧЁТ_НОЧЬ_3.md`.
// ОСТАНОВЛЕНО АВТОРОМ (24.12, вечер): резонанс от расстояния не зависит. Не вписывать и не считать дальше; файл — только для истории чисел.
// Собирается вместе с `39`–`97`; правило толчка (8.160) — ключ -firm абвм.
//
//	-mode "тише"                   законы, остановки, первые роды, кто громче, прибавка: дети / все / все, но тише
//	-mode "тише, касание бабки"    проба 14.3: слышат дети и слышат все, но тише
//	-mode "тише, чужие"            та же проба, чужие того же этажа
//	-mode "тише, новые Разы"       та же проба на пяти новых Разах, все сцены вместе; "тише, новые Разы, чужие" — чужие
package main

import (
	"bufio"
	"fmt"
	"math"
)

func init() {
	modes["тише"] = quiet
	modes["тише, касание бабки"] = func(out *bufio.Writer, c cfg) { grannyHows = []string{"а", "т"}; granny(out, c) }
	modes["тише, чужие"] = func(out *bufio.Writer, c cfg) { grannyHows, alienKin = []string{"а", "т"}, true; granny(out, c) }
}

func init() {
	modes["тише, новые Разы"] = func(out *bufio.Writer, c cfg) { newRazs(out, c, false) }
	modes["тише, новые Разы, чужие"] = func(out *bufio.Writer, c cfg) { newRazs(out, c, true) }
}

// newRazs — та же проба на Разах, которых прежде не было: не слаба ли она. Рядом — «все одинаково громко»: видит ли проба то, что уже видела.
func newRazs(out *bufio.Writer, c cfg, alien bool) {
	grannyRazs, grannyHows, alienKin = []float64{.028, .024, .02, .017, .014}, []string{"а", "т", "в"}, alien
	granny(out, c)
	m0, e0 := mean(grannyAll["а"])
	n0 := float64(len(grannyAll["а"]))
	for _, how := range grannyHows {
		m, e := mean(grannyAll[how])
		n := float64(len(grannyAll[how]))
		fmt.Fprintf(out, "все Разы, (%s): сцен %.0f, роды сдвинулись у %.4f ± %.4f; против (а) %.4f ± %.4f\n", how, n, m, e/math.Sqrt(n), m-m0, math.Sqrt(e*e/n+e0*e0/n0))
	}
}

func quiet(out *bufio.Writer, c cfg) {
	type run struct {
		raz    float64
		acts   int
		floors int
	}
	runs := []run{{.1, 400, 6}, {.034, 1200, 6}, {.01, 4000, 6}, {.0034, 12000, 6}, {.034, 126, 0}, {.01, 555, 0}}
	hows := []string{"а", "в", "т"}
	lines := make([]string, len(runs)*len(hows))
	parallel(len(lines), func(i int) {
		r, how := runs[i/len(hows)], hows[i%len(hows)]
		k := c
		k.raz, k.acts, k.floors, k.maxAlive, k.check = r.raz, r.acts, r.floors, 0, true
		q, b := heard14(k, how)
		w := newWorld(q)
		why := w.run()
		t := fmt.Sprintf("Раз %v, до этажа %d, (%s): %s; %.90s; отдано − дошло %.1g, части − место Г %.1g; концов %d; прибавка от обычного %.3f; число согласия с самой / матерью / бабкой / прабабкой / дальше:",
			r.raz, r.floors, how, w.firsts(), why, w.gapPay, w.gapMean, w.ends, b.more/b.usual)
		for g := range 5 {
			t += fmt.Sprintf(" %.3f (%.0f)", b.sum[g]/max(1, b.n[g]), b.n[g])
		}
		lines[i] = t
	})
	for _, l := range lines {
		fmt.Fprintln(out, l)
	}
}
