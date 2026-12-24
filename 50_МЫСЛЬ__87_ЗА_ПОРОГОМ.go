// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__87_ЗА_ПОРОГОМ.go — далеко ли за порогом Пр = Г рожает мать, принявшая за эту жизнь кончившихся, и прочие. Числа — `50_МЫСЛЬ__66_ОТЧЁТ_ДЕНЬ_2.md`, 12.5.
// Собирается вместе с `39`–`86`.
//
//	-mode "за порогом"
package main

import (
	"bufio"
	"fmt"

	"sort"
)

func init() { modes["за порогом"] = beyond }

func beyond(out *bufio.Writer, c cfg) {
	razs, acts := []float64{.1, .034, .01, .0034}, []int{26, 126, 620, 1990}
	text := make([]string, len(razs))
	parallel(len(razs), func(i int) {
		k := c
		k.raz, k.acts, k.floors, k.maxAlive, k.lid = razs[i], acts[i], 0, 0, 0
		k = now9(k, keeping{})
		took := map[*sab]bool{}
		over := [2][]float64{}
		k.onEnd = func(w *world, m *sab, _, _ bool) { took[m] = true }
		k.onDeliver = func(w *world, s *sab) {
			j := 0
			if took[s] {
				j = 1
			}
			delete(took, s)
			over[j] = append(over[j], (s.differed()+max(0, s.moved)-s.center())/w.raz)
		}
		why := newWorld(k).run()
		t := fmt.Sprintf("Раз %v (%.50s): насколько Пр больше Г в миг родов, в Разах, середина / наибольшее\n", razs[i], why)
		for j, name := range []string{"никого не принимали", "принимали кончившихся"} {
			a := over[j]
			if len(a) == 0 {
				continue
			}
			sort.Float64s(a)
			t += fmt.Sprintf("  %s: %.2f / %.2f, родов %d; дальше двух Разов — %d\n", name, a[len(a)/2], a[len(a)-1], len(a), len(a)-sort.SearchFloat64s(a, 2))
		}
		text[i] = t
	})
	for _, t := range text {
		fmt.Fprint(out, t)
	}
}
