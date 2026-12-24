// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__81_ТУ_ЛИ_СТРОКУ.go — блок 12 почты, п. 2: проверял ли замер то, что говорит строка. Числа — `50_МЫСЛЬ__66_ОТЧЁТ_ДЕНЬ_2.md`, 12.2.
// Собирается вместе с `39`–`80`.
//
//	-mode "ребёнок и мать"   A20: живёт ли ребёнок дольше своей матери, от родов до родов
//	-mode "по одному"        A38, тройной: пространство и по одному ребёнку каждого рода
//	-mode "отчего ноль"      A07, A21: почему мера кругов бывает нулём
//	-mode "концы и порог"    A29: рожает ли пространство иначе, когда внутри кончаются
package main

import (
	"bufio"
	"fmt"
	"math"
)

func init() {
	modes["ребёнок и мать"] = childAndMother
	modes["по одному"] = oneEach
	modes["отчего ноль"] = whyZero
	modes["концы и порог"] = endsAndEdge
}

// childAndMother — первая жизнь ребёнка (от рождения до своих родов) против средней жизни его матери к этому мигу. Взяты дети, у которых времени было не меньше
// трёх жизней матери: кто за это время не родил, прожил дольше неё.
func childAndMother(out *bufio.Writer, c cfg) {
	for i, raz := range []float64{.034, .01, .0034} {
		k := c
		k.raz, k.lid, k.floors, k.maxAlive, k.acts = raz, 0, 0, 0, []int{122, 575, 1900}[i]
		k = now9(k, keeping{})
		type one struct {
			mother float64
			kind   int
			floor  int
			born   int
			life   int
		}
		all := map[*sab]*one{}
		from := map[*sab]int{}
		k.each = func(w *world) {
			for _, s := range w.kids {
				if s.born == w.act {
					from[s] = w.act
					if s.up != w.car && s.up.births > 0 {
						all[s] = &one{mother: float64(w.act-s.up.born) / float64(s.up.births), kind: s.up.kind, floor: s.up.floor, born: w.act}
					}
				}
				if o := all[s]; o != nil && o.life == 0 && s.births > 0 {
					o.life = w.act - o.born
				}
			}
		}
		w := newWorld(k)
		w.run()
		for _, kind := range []int{mirror, matter} {
			fmt.Fprintf(out, "Раз %v, мать — %s; этаж матери: ребёнок к матери, среднее (геометрическое); живут дольше матери (сколько пар):", raz, kinds11[kind])
			for f := 1; f <= 12; f++ {
				var r []float64
				logs, ln := 0.0, 0.0
				longer := 0
				for _, o := range all {
					if o.kind != kind || o.floor != f || float64(w.act-o.born) < 3*o.mother {
						continue
					}
					x := math.Inf(1)
					if o.life > 0 {
						x = float64(o.life) / o.mother
					}
					if x > 1 {
						longer++
					}
					if o.life > 0 {
						logs, ln = logs+math.Log(x), ln+1
					}
					r = append(r, x)
				}
				if len(r) >= 10 {
					fmt.Fprintf(out, " %d: %.2f, %.0f %% (%d);", f, math.Exp(logs/ln), 100*float64(longer)/float64(len(r)), len(r))
				}
			}
			fmt.Fprintln(out)
		}
	}
}

func oneEach(out *bufio.Writer, c cfg) {
	for _, raz := range []float64{.034, .01, .0034} {
		k := c
		k.raz, k.lid, k.floors, k.maxAlive, k.acts = raz, 1, 0, 0, int(8/raz)
		k = now9(k, keeping{})
		var part [3]float64
		sum, mod, n := 0.0, 0.0, 0.0
		k.each = func(w *world) {
			if len(w.kids) < 2 {
				return
			}
			v := [3]float64{2*w.car.p - 1}
			for j, s := range w.kids[:2] { // первые двое — по одному каждого рода
				v[j+1] = w.voice(s) * s.size
			}
			if w.kids[0].kind == w.kids[1].kind {
				halt("первые двое одного рода")
			}
			x := 0.0
			for j, y := range v {
				part[j] += y
				x += y
				mod += abs(y)
			}
			sum += abs(x)
			n++
		}
		newWorld(k).run()
		fmt.Fprintf(out, "Раз %v: пространство %+.4f, первые двое %+.4f и %+.4f; сумма по модулю %.4f — это %.3f от суммы модулей\n", raz, part[0]/n, part[1]/n, part[2]/n, sum/n, sum/mod)
	}
}

func whyZero(out *bufio.Writer, c cfg) {
	for i, raz := range razsOf(c) {
		k := c
		k.raz, k.lid, k.floors, k.maxAlive, k.acts = raz, 0, 0, 0, []int{20, 115, 540, 1800}[i%4]
		k = now9(k, keeping{})
		zero, all, two, same, against := 0, 0, 0, 0, 0
		k.each = func(w *world) {
			if w.act%5 != 0 {
				return
			}
			for _, ch := range choirs(w) {
				if len(ch.rs) < 2 {
					continue
				}
				e := make([]float64, len(ch.rs))
				for i, s := range ch.rs {
					s.curve()
					size := s.size
					if s == ch.m {
						size = 1
					}
					a := size * (1 - s.had()) * s.fade
					e[i] = a * a * s.self0
				}
				all++
				if best, _, _, _ := accordOf(ch.rs, e); best > 0 {
					continue
				}
				zero++
				if len(ch.rs) == 2 {
					two++
				}
				// Был ли хоть один возврат с разным числом оборотов, и лёг ли там кто-нибудь на себя.
				met := false
				for i := range ch.rs {
					for n := 1.0; n <= 200; n++ {
						for j, r := range ch.rs {
							if m := math.Round(n / ch.rs[i].tempo * r.tempo); j != i && m != n && m != 0 {
								met = true
							}
						}
					}
				}
				if met {
					against++
				} else {
					same++
				}
			}
		}
		newWorld(k).run()
		fmt.Fprintf(out, "Раз %v: групп кругов %d, мера ноль у %d; из них кругов двое — %d; за 200 оборотов ни одного возврата с разным числом оборотов — %d; возвраты есть, но круги лежат против себя — %d\n",
			raz, all, zero, two, same, against)
	}
}

func endsAndEdge(out *bufio.Writer, c cfg) {
	for _, raz := range []float64{.1, .034} {
		for _, bare := range []bool{false, true} {
			k := c
			k.raz, k.floors, k.maxAlive, k.acts = raz, 0, 0, map[float64]int{.1: 40, .034: 128}[raz]
			k.lid = 0
			if bare {
				k.lid = 1
			}
			k = now9(k, keeping{})
			var births []int
			k.onLife = func(w *world, s *sab, x float64) {
				if s == w.car {
					births = append(births, w.act)
				}
			}
			deep := map[int]int{}
			k.onEnd = func(w *world, m *sab, before, after bool) { deep[m.floor]++ }
			w := newWorld(k)
			why := w.run()
			up := 99
			for f := range deep {
				up = min(up, f)
			}
			fmt.Fprintf(out, "Раз %v, один этаж %v (%.70s): концов %d, ближайшая к пространству мать кончившегося — этаж %d; роды пространства %v; его Пр сейчас %.6f\n", raz, bare, why, w.ends, up, births, w.car.differed())
		}
	}
}
