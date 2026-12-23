// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__48_КОПИЯ_БЛОК_4.go — блок 4 почты: долгая жизнь после 8.152, кончившийся новой частью, мера кругов; условия и числа — `50_МЫСЛЬ__47_БЛОК_4.md`.
// Собирается вместе с `39`, `41`, `43`, `45`, `46`:
//
//	go run 50_МЫСЛЬ__39_КОПИЯ_ДЕНЬ.go 50_МЫСЛЬ__41_КОПИЯ_РЕЗОНАНС.go 50_МЫСЛЬ__43_КОПИЯ_ДОЛГО.go 50_МЫСЛЬ__45_КОПИЯ_ЧАСТИ.go 50_МЫСЛЬ__46_КОПИЯ_МЕРЫ.go 50_МЫСЛЬ__48_КОПИЯ_БЛОК_4.go -mode …
//	-mode роды -share -catch -check -floors 6 -raz …   первые роды по нынешнему ядру (8.152); с -stay — кончившийся новой частью
//	-mode сторона                                      долгий счёт: без остановок ли, кого роды застали не на своей стороне
//	-mode меры -catch                                  все формы, старые условия (`46`), вместе с новыми 10–12
//	-mode обороты                                      новые формы: ряд отношений, свои темпы, матери со многими кругами
package main

import (
	"bufio"
	"fmt"
	"math"
)

func init() {
	modes["сторона"] = caughtTest
	modes["обороты"] = turns
	forms = append(forms,
		form{"10. седьмая, совпавшие не в счёт (целые обороты)", func(rs []*ring, t, at []float64) float64 { return whole(rs, t, math.Floor, false) }},
		form{"11. седьмая, совпавшие не в счёт (ближайшее целое)", func(rs []*ring, t, at []float64) float64 { return whole(rs, t, math.Round, false) }},
		form{"12. то же, и не прошедшие круга не в счёт", func(rs []*ring, t, at []float64) float64 { return whole(rs, t, math.Round, true) }},
	)
}

// whole — седьмая форма с поправкой почты (блок 4, п. 3): круг, прошедший столько же оборотов, сколько замкнувшийся, в возврат не идёт — он совпал, а не
// кратен (A21); в знаменателе по весу остаётся. count — как считать обороты. one — не идёт в возврат и круг, не прошедший ещё ни одного: возврата у
// него не было (`00_СЧЁТ` ш. 3, «Один» = «вернулся») [Клод].
func whole(rs []*ring, t []float64, count func(float64) float64, one bool) float64 {
	return closing(rs, t, func(i int, s float64) float64 {
		k := math.Round(s * t[i])
		x, e := 0.0, 0.0
		for j, r := range rs {
			if j == i {
				continue
			}
			e += r.e
			if n := count(s*t[j] + 1e-9); n != k && !(one && n == 0) {
				x += r.e * r.back(s*t[j])
			}
		}
		return x / e
	})
}

func caughtTest(out *bufio.Writer, c cfg) {
	type job struct {
		raz, till float64
		lid       int
		catch     bool
		by        string
		stay      bool
	}
	var jobs []job
	for _, stay := range []bool{false, true} {
		for _, raz := range []float64{.1, .034, .01, .0034} {
			jobs = append(jobs, job{raz, 40, 2, true, "", stay})
		}
		jobs = append(jobs, job{.034, 16, 3, true, "", stay})
	}
	jobs = append(jobs, job{.034, 40, 2, false, "", false}, job{.034, 40, 2, true, "след", false}, job{.034, 40, 2, true, "сейчас", false},
		job{.1, 2.6, 6, true, "", false}, job{.1, 2.6, 6, true, "след", false}, job{.1, 2.6, 6, true, "сейчас", false})
	text := make([]string, len(jobs))
	parallel(len(jobs), func(i int) {
		j := jobs[i]
		k := c
		k.raz, k.lid, k.catch, k.catchBy, k.stay = j.raz, j.lid, j.catch, j.by, j.stay
		k.share, k.maxAlive, k.check = true, 0, true
		k.acts = int(j.till / j.raz)
		w := newWorld(k)
		why := w.run()
		b := fmt.Sprintf("Раз %v, этажей %d, сторона в миг родов %v %s, кончившийся новой частью %v: %s\n", j.raz, j.lid, j.catch, j.by, j.stay, why)
		b += fmt.Sprintf("  к родам различий: у пространства %d, у материи %d, у зеркала %d; не на начальной стороне: %d / %d / %d, дальше всего на %.3f Раза\n",
			w.born[space], w.born[matter], w.born[mirror], w.astray[space], w.astray[matter], w.astray[mirror], w.astrayFar)
		b += fmt.Sprintf("  наименьший вклад материи %.5f; частей, рождённых не выше равенства, — у %d материй; мест частей не выше равенства %d из %d\n", w.low, w.lowBorn, w.below, w.looked)
		b += fmt.Sprintf("  концов %d; среднее частей минус место Г %.2g; каждая сама против записи %.2g\n", w.ends, w.gapMean, w.gapPart)
		if j.stay {
			b += fmt.Sprintf("  новых частей %d, дом за краем или за равенством у %d (дальше всего на %.4f); место рождения матери сдвинулось: середина %+.4f, от %+.4f до %+.4f\n",
				w.homes, w.homesOut, w.homesFar, quant(w.baseMove, .5), quant(w.baseMove, 0), quant(w.baseMove, 1))
		}
		text[i] = b
	})
	for _, b := range text {
		fmt.Fprint(out, b)
	}
}

// turns — чего прежняя проверка не трогала: далёкие отношения темпов, свои темпы, матери со многими кругами, скачки меры.
func turns(out *bufio.Writer, c cfg) {
	razs := []float64{.034, .01, .0034}
	text := make([]string, len(razs))
	parallel(len(razs), func(i int) {
		k := c
		k.raz, k.share, k.catch, k.maxAlive, k.lid = razs[i], true, true, 0, 3
		k.acts = int(6.5 / k.raz)
		w := newWorld(k)
		why := w.run()
		kids := map[*sab][]*sab{}
		var mums []*sab
		for _, s := range w.kids {
			if s.on > 0 && s.tempo > 0 {
				if kids[s.up] == nil {
					mums = append(mums, s.up)
				}
				kids[s.up] = append(kids[s.up], s)
			}
		}
		var fams []*fam
		most, near, pairs := 0, 0, 0
		wide := []float64{}
		for _, m := range mums {
			f := &fam{}
			if m.on > 0 {
				f.rs, f.own = append(f.rs, ringOf(m, 1)), true
			}
			for _, s := range kids[m] {
				f.rs = append(f.rs, ringOf(s, s.size))
			}
			if len(f.rs) < 2 {
				continue
			}
			fams = append(fams, f)
			most = max(most, len(f.rs))
			lo, hi := 9., 0.
			for a, x := range f.rs {
				lo, hi = min(lo, x.tempo), max(hi, x.tempo)
				for _, y := range f.rs[:a] {
					if pairs++; min(x.tempo, y.tempo)/max(x.tempo, y.tempo) > .8 {
						near++
					}
				}
			}
			wide = append(wide, hi/lo)
		}
		b := fmt.Sprintf("═══ Раз %v: %s; матерей с двумя кругами и больше %d, кругов у одной до %d\n", k.raz, why, len(fams), most)
		b += fmt.Sprintf(" свои темпы: быстрый против медленного у одной матери — середина %.2f, наибольшее %.2f; пар ближе 1:1, чем 4:5, — %d из %d\n", quant(wide, .5), quant(wide, 1), near, pairs)
		use := forms[6:7:7]
		use = append(use, forms[len(forms)-3:]...)
		var two [][]*ring
		for _, f := range fams {
			two = append(two, f.rs[len(f.rs)-2:])
		}
		if len(two) > 40 {
			two = two[:40]
		}
		show := func(name string, vals func(f form) []float64) {
			b += fmt.Sprintf(" %-34s", name)
			for _, f := range use {
				x := vals(f)
				b += fmt.Sprintf(" | %s %.3f (%.3f…%.3f)", f.name[:3], quant(x, .5), quant(x, 0), quant(x, 1))
			}
			b += "\n"
		}
		for _, r := range []struct {
			n string
			r float64
		}{{"1:2", .5}, {"2:3", 2. / 3}, {"1:3", 1. / 3}, {"3:4", .75}, {"1:4", .25}, {"1:5", .2}, {"1:7", 1. / 7}, {"1:10", .1}, {"1:20", .05}, {"97:113", 97. / 113}, {"9:10", .9}, {"99:100", .99}, {"0,618", .6180339887}} {
			show(r.n, func(f form) []float64 {
				var x []float64
				for _, p := range two {
					x = append(x, f.f(p, []float64{r.r, 1}, []float64{0, 0}))
				}
				return x
			})
		}
		// Скачок меры на ничтожный сдвиг отношения: A21, «градуирован непрерывно».
		show("скачок за шаг 0,0002", func(f form) []float64 {
			var x []float64
			for _, p := range two[:min(4, len(two))] {
				was, top := math.NaN(), 0.0
				for r := .05; r < .98; r += .0002 {
					v := f.f(p, []float64{r, 1}, []float64{0, 0})
					if !math.IsNaN(was) {
						top = max(top, abs(v-was))
					}
					was = v
				}
				x = append(x, top)
			}
			return x
		})
		for _, span := range [][2]int{{2, 3}, {4, 6}, {7, 12}, {13, 24}, {25, 1000}} {
			var some []*fam
			for _, f := range fams {
				if len(f.rs) >= span[0] && len(f.rs) <= span[1] {
					some = append(some, f)
				}
			}
			if len(some) == 0 {
				continue
			}
			if len(some) > 20 {
				some = some[:20]
			}
			b += fmt.Sprintf(" кругов %d–%d, матерей %d; порядок 1:2:4 > 2:3:4 > непростые у каждой матери отдельно:", span[0], span[1], len(some))
			for _, f := range use {
				ok := 0
				for _, m := range some {
					var v [3]float64
					at := make([]float64, len(m.rs))
					for q := range v {
						var t []float64
						for j := range m.rs {
							t = append(t, [][]float64{{1, .5, .25}, {1, .75, .5}, {.25 + .75*frac(float64(j+1)*.6180339887), 0, 0}}[q][[]int{j % 3, j % 3, 0}[q]])
						}
						v[q] = f.f(m.rs, t, at)
					}
					if v[0] > v[1]+1e-9 && v[1] > v[2]+1e-9 {
						ok++
					}
				}
				b += fmt.Sprintf(" %s %d;", f.name[:3], ok)
			}
			b += "\n"
			for _, s := range []struct {
				n string
				t func(j, n int, r *ring) float64
			}{
				{"  свои", func(_, _ int, r *ring) float64 { return r.tempo }},
				{"  1:2:4", func(j, _ int, _ *ring) float64 { return []float64{1, .5, .25}[j%3] }},
				{"  2:3:4", func(j, _ int, _ *ring) float64 { return []float64{1, .75, .5}[j%3] }},
				{"  непростые, от 0,25 до 1", func(j, _ int, _ *ring) float64 { return .25 + .75*frac(float64(j+1)*.6180339887) }},
			} {
				show(s.n, func(f form) []float64 {
					var x []float64
					for _, m := range some {
						var t []float64
						for j, r := range m.rs {
							t = append(t, s.t(j, len(m.rs), r))
						}
						x = append(x, f.f(m.rs, t, make([]float64, len(t))))
					}
					return x
				})
			}
		}
		text[i] = b
	})
	for _, b := range text {
		fmt.Fprintln(out, b)
	}
}

func init() { modes["конец"] = lastHome }

// lastHome — блок 4, п. 4: кончившийся внутри материи новой частью, дом её — откуда она, пройдя ту же долю пути, пришла бы на своё нынешнее место.
// Концы бывают только на глубоких этажах, поэтому этажи не срезаны, а прогон кончается по числу вложенных. Рядом — нынешнее правило ядра.
func lastHome(out *bufio.Writer, c cfg) {
	razs := []float64{.1, .034, .01, .0034}
	text := make([]string, 2*len(razs))
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.stay, k.share, k.catch, k.check, k.maxAlive = razs[i/2], i%2 == 1, true, true, true, 30000
		w := newWorld(k)
		why := w.run()
		b := fmt.Sprintf("Раз %v, новой частью %v: %s; концов %d, наименьший вклад %.5f, среднее частей минус место Г %.2g, каждая сама против записи %.2g\n",
			k.raz, k.stay, why, w.ends, w.low, w.gapMean, w.gapPart)
		if w.homes > 0 {
			b += fmt.Sprintf("  новых частей %d, дом за краем или за равенством у %d (дальше всего на %.4f); место рождения матери сдвинулось: середина %+.4f, от %+.4f до %+.4f\n",
				w.homes, w.homesOut, w.homesFar, quant(w.baseMove, .5), quant(w.baseMove, 0), quant(w.baseMove, 1))
		}
		text[i] = b
	})
	for _, b := range text {
		fmt.Fprint(out, b)
	}
}
