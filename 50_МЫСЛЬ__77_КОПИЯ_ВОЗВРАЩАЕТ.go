// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__77_КОПИЯ_ВОЗВРАЩАЕТ.go — блок 11 почты, п. 6: зеркало «держит внутри и возвращает» (ПАМЯТЬ), чтение 4. Условие и числа —
// `50_МЫСЛЬ__66_ОТЧЁТ_ДЕНЬ_2.md`, 11.6. Собирается вместе с `39`–`75`.
//
//	-mode возвращает
package main

import (
	"bufio"
	"fmt"
)

func init() { modes["возвращает"] = giveBack }

func giveBack(out *bufio.Writer, c cfg) {
	c.lid = 2
	for _, raz := range []float64{.034, .01, .0034} {
		c.raz = raz
		base := life11(c, nil, true, nil, 2)
		third := (base.births[0] - base.born) / 3
		one, two := base.born+third, base.born+2*third
		const after = 5
		for _, keeps := range []string{"", "всё"} {
			for _, size := range []float64{1, 3} {
				var part [2]float64
				held := 0.0
				for r := range 2 {
					var x [4]float64 // касания: нет, первое, второе, оба
					parallel(4, func(j int) {
						k := now9(c, keeping{keeps, false})
						k.returns, k.acts, k.maxAlive = r == 1, two+after, 0
						var m, z *sab
						link := k.before
						k.before = func(w *world) {
							if j&1 != 0 && w.act == one || j&2 != 0 && w.act == two {
								w.trade(z, size*raz, 0)
							}
							link(w)
						}
						k.each = func(w *world) {
							for _, s := range w.kids {
								if s.floor == 1 && s.kind == matter && m == nil {
									m = s
								}
								if s.floor == 1 && s.kind == mirror && z == nil {
									z = s
								}
							}
						}
						if why := newWorld(k).run(); m == nil || z == nil || len(why) > 6 && why[:6] == "ВСТ" {
							halt("%s", why)
						}
						x[j] = m.p
						if j == 3 && r == 1 {
							held = z.holdP
						}
					})
					fresh := x[2] - x[0]
					part[r] = (x[3] - x[1] - fresh) / fresh
				}
				fmt.Fprintf(out, "Раз %v, держит %q, касание %v Раза, акты %d и %d: без правила %+.5f, с правилом %+.5f, разница %+.5f (удержано к П %.5f)\n",
					raz, keeps, size, one, two, part[0], part[1], part[1]-part[0], held)
			}
		}
	}
}
