// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__89_КОПИЯ_БЛОК_13.go — блок 13 почты (`50_МЫСЛЬ__88_ЗАДАНИЕ_БЛОК_13.md`): счёт на копии. Условия и числа — `50_МЫСЛЬ__66_ОТЧЁТ_ДЕНЬ_2.md`, «Блок 13».
// Собирается вместе с `39`–`87`; правило блока 12 — ключ -firm.
//
//	-mode "концы поровну"
package main

import (
	"bufio"
	"fmt"
)

func init() { modes["концы поровну"] = endsEven }

// endsEven — п. 0: концов на сотню при одном и том же числе рождённых, а не на одном акте.
func endsEven(out *bufio.Writer, c cfg) {
	ways := []string{"", "в", "абвпдз", "абвпгдз"}
	marks := []int{5000, 10000, 20000, 40000, 60000, 90000, 120000}
	text := make([]string, len(ways))
	parallel(len(ways), func(i int) {
		k := c
		k.raz, k.acts, k.lid, k.floors, k.maxAlive = .034, 170, 0, 0, 0
		k.firm = firmOf(ways[i])
		k = now9(k, keeping{})
		seen, ends, at := map[*sab]bool{}, 0, 0
		t := ""
		k.each = func(w *world) {
			now := make(map[*sab]bool, len(w.kids))
			for _, s := range w.kids {
				now[s] = true
			}
			for s := range seen {
				if !now[s] {
					ends++
				}
			}
			seen = now
			for at < len(marks) && w.bornKids >= marks[at] {
				t += fmt.Sprintf(" %d (акт %d): %.2f;", w.bornKids, w.act, 100*float64(ends)/float64(w.bornKids))
				at++
			}
			if at == len(marks) {
				w.acts = w.act
			}
		}
		why := newWorld(k).run()
		text[i] = fmt.Sprintf("0,034, %-7q рождено (акт): концов на сотню —%s %.60s", ways[i], t, why)
	})
	for _, t := range text {
		fmt.Fprintln(out, t)
	}
}
