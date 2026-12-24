// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__107_КОПИЯ_ОСТАНОВКА.go — из чего сложился последний акт материи, у которой новое различие вышло меньше нуля (8.117).
// Числа — `50_МЫСЛЬ__99_ОТЧЁТ_НОЧЬ_3.md`, «Важное». Собирается вместе с `39`–`106`; ключи -hows, -lid, -cut 1 (одни материи).
//
//	-mode "отчего встаёт"
package main

import (
	"bufio"
	"fmt"
	"strings"
)

func init() { modes["отчего встаёт"] = whyStop }

// akt107 — один акт материи: своё, обычный ответ матери, прибавка за лад, число согласия, сколько голосов дали прибавку.
type akt107 struct {
	act                   int
	own, usual, more, num float64
	from                  int
	x                     float64 // новое различие, каким его увидит итог акта
	turn                  float64
}

func whyStop(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		hows := strings.Split(*hows18, "|")
		text := make([]string, len(hows))
		parallel(len(hows), func(i int) {
			k, b := cfg18(base18(c, raz), hows[i])
			last := map[*sab][]akt107{}
			more, num, from := map[*sab]float64{}, map[*sab]float64{}, map[*sab]int{}
			b.gave = func(w *world, m, s *sab, a, n float64) {
				more[s] += a
				num[s] = max(num[s], n)
				from[s]++
			}
			var n, over, top float64 // актов у материй; из них прибавка больше обычного ответа; наибольшее отношение унесённого к своему
			var sum, cnt [3]float64  // числа согласия по третям прогона
			peak := 0.0
			old := k.answer
			k.answer = func(w *world) {
				clear(more)
				clear(num)
				clear(from)
				old(w)
				j := min(2, 3*w.act/k.acts)
				for _, h := range b.now {
					for _, v := range h.vs {
						if v.num > 0 {
							sum[j] += v.num
							cnt[j]++
							peak = max(peak, v.num)
						}
					}
				}
				for _, s := range w.kids {
					if s.kind != matter || s.gone {
						continue
					}
					u := w.raz * (s.up.all/(1+s.up.S) - w.voice(s.up)) * w.hears(s)
					a := akt107{w.act, s.step, u, more[s], num[s], from[s], s.differed() + s.step - s.had(), s.fade}
					last[s] = append(last[s], a)
					if len(last[s]) > 4 {
						last[s] = last[s][1:]
					}
					n++
					if abs(a.more) > abs(u) {
						over++
					}
					if s.step > 0 {
						top = max(top, (a.usual+a.more)/s.step)
					}
				}
			}
			w := newWorld(k)
			why := w.run()
			t := fmt.Sprintf("Раз %v, «%s», этажей %d: %s\n  наибольшая доля своего, унесённая ответом с прибавкой, — %.3f; прибавка больше обычного ответа в %.4f актов", raz, hows[i], k.lid, why, top, over/n)
			t += fmt.Sprintf("\n  вложенных %d, концов %d, первые роды %s; отдано минус дошло %.2g; число согласия по третям прогона %.4f / %.4f / %.4f, наибольшее %.4f",
				len(w.kids), w.ends, w.firsts(), w.gapPay, sum[0]/cnt[0], sum[1]/cnt[1], sum[2]/cnt[2], peak)
			for _, s := range w.kids {
				l := last[s]
				if len(l) == 0 || l[len(l)-1].act != w.act || l[len(l)-1].x >= 0 {
					continue
				}
				t += fmt.Sprintf("\n  %s, этаж %d, родов %d", s.path, s.floor, s.births)
				for _, a := range l {
					t += fmt.Sprintf("\n    акт %d: своё %.5f, обычный ответ %.5f, прибавка %.5f (число до %.3f, голосов %d), прочее %.5f, вышло %.5f; затухание %.3f",
						a.act, a.own, a.usual, a.more, a.num, a.from, a.x-a.own+a.usual+a.more, a.x, a.turn)
				}
			}
			text[i] = t
		})
		for _, t := range text {
			fmt.Fprintln(out, t)
		}
		out.Flush()
	}
}
