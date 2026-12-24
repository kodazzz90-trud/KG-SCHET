// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__86_ТРИ_ПУТИ.go — «Запас»: три пути к порогу по A32. Чтение, условия и числа — `50_МЫСЛЬ__85_ДВА_ЧТЕНИЯ.md`. Собирается вместе с `39`–`84`.
//
//	-mode пути
package main

import (
	"bufio"
	"fmt"
)

func init() { modes["пути"] = paths }

func paths(out *bufio.Writer, c cfg) {
	razs, acts := []float64{.034, .01, .0034}, []int{122, 560, 1900}
	text := make([]string, len(razs))
	parallel(len(razs), func(i int) {
		k := c
		k.raz, k.acts, k.floors, k.maxAlive, k.lid = razs[i], acts[i], 0, 0, 0
		k = now9(k, keeping{})
		type sum struct{ n, life, own, hold, took float64 }
		var got [3][5]sum // род + 1; четверть пути от равенства до предела, последняя — все вместе
		edge := float64(acts[i]) - 1/razs[i]
		k.onDeliver = func(w *world, s *sab) {
			from := s.from
			if s.births == 0 {
				from = s.born
			}
			if float64(from) > edge { // у поздних видны одни короткие жизни
				return
			}
			for _, q := range []int{min(3, int(4*abs(s.over()))), 4} {
				g := &got[s.kind+1][q]
				g.n++
				g.life += float64(w.act-from) * w.raz
				g.own += s.differed()
				g.hold += s.center()
				g.took += abs(s.moved)
			}
		}
		why := newWorld(k).run()
		t := fmt.Sprintf("Раз %v (%.40s): жизнь в 1/Раз; своё различённое; Г у порога; взятое (сколько жизней)\n", razs[i], why)
		for _, kd := range []int{space, matter, mirror} {
			t += "  " + kinds11[kd] + ":"
			for q, g := range got[kd+1] {
				if g.n > 0 {
					t += fmt.Sprintf(" [%s] %.3f; %.3f; %.3f; %.3f (%.0f)", []string{"0–¼", "¼–½", "½–¾", "¾–1", "все"}[q], g.life/g.n, g.own/g.n, g.hold/g.n, g.took/g.n, g.n)
				}
			}
			t += "\n"
		}
		text[i] = t
	})
	for _, t := range text {
		fmt.Fprint(out, t)
	}
}
