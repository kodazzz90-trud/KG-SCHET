// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__84_КОГДА_КОСНУЛОСЬ.go — блок 12 почты, п. 4: одно касание сразу после рождения, в середине жизни и перед самыми родами; доходит ли разница
// до детей и внуков. Условия и числа — `50_МЫСЛЬ__66_ОТЧЁТ_ДЕНЬ_2.md`, 12.4. Собирается вместе с `39`–`82`; правило — ключ `-firm ад`.
//
//	-mode когда
package main

import (
	"bufio"
	"fmt"
)

func init() { modes["когда"] = whenTouched }

func whenTouched(out *bufio.Writer, c cfg) {
	c.lid = 3
	for _, raz := range []float64{.034, .01, .0034} {
		c.raz = raz
		base := life11(c, nil, true, nil, 7)
		if !base.ok() {
			fmt.Fprintf(out, "Раз %v: без касаний — %s\n", raz, base.why)
			continue
		}
		edge := append([]int{base.born}, base.births...)
		for life := 0; life < 2; life++ { // первая жизнь и вторая
			at := []int{edge[life] + 1, (edge[life] + edge[life+1]) / 2, edge[life+1] - 1}
			fs := make([]*family11, 6)
			parallel(6, func(i int) { fs[i] = life11(c, []push{{at[i/2], raz * float64(1-2*(i%2))}}, true, nil, 7) })
			fmt.Fprintf(out, "Раз %v, жизнь %d (акты %d–%d), к П против к З, середина / наибольшее в Разах:", raz, life+1, edge[life], edge[life+1])
			for j, name := range []string{"после рождения", "в середине", "перед родами"} {
				a, b := fs[2*j], fs[2*j+1]
				if !a.ok() || !b.ok() {
					fmt.Fprintf(out, " %s — не дошло (%.60s / %.60s);", name, a.why, b.why)
					continue
				}
				near := 0.0 // дети ближайших родов
				for _, side := range []string{"+1", "-1"} {
					p := fmt.Sprintf("%s/%d%s", a.who, life+1, side)
					if x, y := a.kids[p], b.kids[p]; x != nil && y != nil {
						near = max(near, abs(x.base-y.base)/raz)
					}
				}
				most, mid, _ := a.far(b, 1, raz)
				most2, mid2, n := a.far(b, 2, raz)
				fmt.Fprintf(out, " %s — ближайшие роды %.2f, дети %.2f / %.2f, внуки %.2f / %.2f (%d);", name, near, mid, most, mid2, most2, n)
			}
			fmt.Fprintln(out)
		}
	}
}
