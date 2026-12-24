// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__82_ТРЕТИЙ_РЕБЁНОК.go — блок 12 почты, п. 3: откуда у пространства мог бы взяться третий ребёнок. Правил не меняет, только считает.
// Чтения и числа — `50_МЫСЛЬ__83_ТРЕТИЙ_РЕБЁНОК.md`. Собирается вместе с `39`–`81`.
//
//	-mode третий
package main

import (
	"bufio"
	"fmt"
	"math"
)

func init() { modes["третий"] = thirdChild }

func thirdChild(out *bufio.Writer, c cfg) {
	acts := []int{26, 122, 575, 1900}
	razs := []float64{.1, .034, .01, .0034}
	text := make([]string, len(razs))
	parallel(len(razs), func(i int) {
		k := c
		k.raz, k.lid, k.floors, k.maxAlive, k.acts = razs[i], 0, 0, 0, acts[i]
		k = now9(k, keeping{})
		t := fmt.Sprintf("Раз %v\n  роды пространства — акт: различий; у равенства (ближе Раза): сколько, доля Пр; побывавших по обе стороны: сколько, доля Пр, их место в Разах; всё вместе, место в Разах\n", razs[i])
		k.onDeliver = func(w *world, s *sab) {
			if s != w.car {
				return
			}
			var near, both, nNear, nBoth, mid, all, at float64
			for _, l := range s.licks {
				all += l.size
				at += l.size * l.y
				if abs(l.y) < w.raz {
					near, nNear = near+l.size, nNear+1
				}
				if sign(l.y) != l.side {
					both, nBoth, mid = both+l.size, nBoth+1, mid+l.size*l.y
				}
			}
			t += fmt.Sprintf("    %d: %d; %.0f, %.4f; %.0f, %.4f, %+.2f; %+.2f\n", w.act, len(s.licks), nNear, near/all, nBoth, both/all, mid/both/w.raz, at/all/w.raz)
		}
		var kids, close [3]int // род матери + 1
		var least [3]float64
		for j := range least {
			least[j] = math.Inf(1)
		}
		one, of := [30]int{}, [30]int{}
		k.each = func(w *world) {
			for _, s := range w.kids {
				if s.born != w.act {
					continue
				}
				j := s.up.kind + 1
				kids[j]++
				of[min(29, s.floor)]++
				least[j] = min(least[j], abs(s.base)/w.raz)
				if abs(s.base) < w.raz {
					close[j]++
					one[min(29, s.floor)]++
				}
			}
		}
		why := newWorld(k).run()
		t += fmt.Sprintf("  (%.60s)\n  дети ближе Раза к равенству: у пространства %d из %d (ближайший %.1f Раза); у материй %d из %d (%.2f); у зеркал %d из %d (%.2f)\n  по этажам:", why,
			close[1], kids[1], least[1], close[2], kids[2], least[2], close[0], kids[0], least[0])
		for f := range of {
			if of[f] > 0 {
				t += fmt.Sprintf(" %d/%d", one[f], of[f])
			}
		}
		text[i] = t + "\n"
	})
	for _, t := range text {
		fmt.Fprint(out, t)
	}
}
