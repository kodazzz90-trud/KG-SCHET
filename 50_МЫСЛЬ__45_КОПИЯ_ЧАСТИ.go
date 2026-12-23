// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__45_КОПИЯ_ЧАСТИ.go — блок 3 почты, п. 2: части держат своё место; условия и числа — `50_МЫСЛЬ__44_БЛОК_3.md`.
// Собирается вместе с копией дня, резонанса и долгой:
//
//	go run 50_МЫСЛЬ__39_КОПИЯ_ДЕНЬ.go 50_МЫСЛЬ__41_КОПИЯ_РЕЗОНАНС.go 50_МЫСЛЬ__43_КОПИЯ_ДОЛГО.go 50_МЫСЛЬ__45_КОПИЯ_ЧАСТИ.go -mode части
//	… -mode части -raz 0.034 -lid 3 -till 16     один Раз, три этажа
//	… -mode роды -share -check -floors 6 -raz …  первые роды с ходом «доля своего пути»
package main

import (
	"bufio"
	"flag"
	"fmt"
)

func init() { modes["части"] = partsTest }

// partsTest — размах частей против рождения к концу каждого круга: нынешний ход («шаг», 8.147) и «доля своего пути» рядом.
func partsTest(out *bufio.Writer, c cfg) {
	razs := []float64{.1, .034, .01, .0034}
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "raz" {
			razs = []float64{c.raz}
		}
	})
	if c.till == 0 {
		c.till = 40
	}
	if c.lid == 0 {
		c.lid = 2
	}
	c.tempo, c.maxAlive, c.mild = "а", 0, true
	text := make([]string, 2*len(razs))
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.share, k.walk = razs[i/2], i%2 == 1, i%2 == 0
		k.acts = int(k.till / k.raz)
		seen := map[int][]float64{}
		k.each = func(w *world) {
			for _, s := range w.kids {
				if s.on == 0 {
					continue
				}
				if n := int(s.turn); n >= 1 && int(s.turn-s.tempo) < n {
					seen[n] = append(seen[n], s.fade)
				}
			}
		}
		w := newWorld(k)
		why := w.run()
		b := fmt.Sprintf("Раз %v, этажей %d, ход «%s»: %s\n", k.raz, k.lid, k.how(), why)
		for n := 1; len(seen[n]) > 0; n++ {
			x := seen[n]
			b += fmt.Sprintf("  конец круга %d (материй %d): размах против рождения — середина %.4f, десятая доля %.4f, от %.4f до %.4f\n", n, len(x), quant(x, .5), quant(x, .1), quant(x, 0), quant(x, 1))
		}
		b += fmt.Sprintf("  проверок мест частей %d, не выше равенства %d (самое низкое %.5f); материй с частью, рождённой не выше равенства, %d (самая низкая %.5f)\n", w.looked, w.below, w.lowAny, w.lowBorn, w.lowBornY)
		b += fmt.Sprintf("  вкладов материи не выше равенства %d; первый: %s; наименьший %.5f\n", w.mildN, w.mildTxt, w.low)
		if w.check {
			b += fmt.Sprintf("  среднее частей минус место Г — не больше %.2g; место каждой само против записи — не больше %.2g; отдано минус дошло — %.2g\n", w.gapMean, w.gapPart, w.gapPay)
		}
		text[i] = b
	})
	for _, b := range text {
		fmt.Fprintln(out, b)
	}
}
