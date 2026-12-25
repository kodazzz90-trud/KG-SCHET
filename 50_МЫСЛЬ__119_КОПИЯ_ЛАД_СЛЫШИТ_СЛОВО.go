// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__119_КОПИЯ_ЛАД_СЛЫШИТ_СЛОВО.go — блок 37 почты: различает ли слова лад кругов, который в ядре уже есть. Правил не добавляет, только смотрит.
// Мерило и условия — `50_МЫСЛЬ__99_ОТЧЁТ_НОЧЬ_3.md`, 37. Слова, касания и порог — из `117`. Мера лада 8.168 — ключ -lad рв.
//
// Режимы: «лад слышит слово»; «лад, где круги» — сколько кругов у тронутых зеркал и меняет ли чтение хоть что-нибудь.
package main

import (
	"bufio"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
)

func init() {
	modes["лад слышит слово"] = heard119
	modes["лад, где круги"] = where119
}

// deep119 — лад у одного носителя: среднее число по его кругам; рядом — самое глубокое, сумма и доля среднего от кругов тронутой линии.
type deep119 struct{ mean, best, sum, line, n float64 }

func lad119(h *hears, mum string) (d deep119) {
	if h == nil || len(h.vs) < 2 {
		return
	}
	d.n = float64(len(h.vs))
	for _, v := range h.vs {
		d.sum += v.num
		d.best = max(d.best, v.num)
		if v.s.path == mum || strings.HasPrefix(v.s.path, mum+"/") {
			d.line += v.num
		}
	}
	d.mean, d.line = d.sum/d.n, d.line/d.n
	return
}

func mk119(base cfg) (cfg, *kinBook) {
	k, b := cfg18(base, "в + все")
	return hows25[0].on(k), b
}

// stage119 — от одного начала: шесть первых слов и ни одного; кого касаться вторым — по матерям.
type stage119 struct {
	mid  [7]*world
	mums map[string][]string // тронутый предок — его дети для второго слова
	lost string
}

func stages119(base cfg, deep, gap, far, long int) []*stage119 {
	var at []int
	k0, _ := mk119(base)
	k0.each = func(w *world) {
		if a := w.floorAct[1]; a > 0 && len(at) == 0 {
			for t := a + int(.3/base.raz); t+far+long < k0.acts; t += int(.5 / base.raz) {
				at = append(at, t)
			}
		}
	}
	newWorld(k0).run()
	starts := map[int]*world{}
	q, _ := mk119(base)
	q.each = func(w *world) {
		if slices.Contains(at, w.act) {
			starts[w.act] = w.clone(w.cfg)
		}
	}
	newWorld(q).run()
	out := make([]*stage119, len(at))
	parallel(len(at), func(n int) {
		g := &stage119{mums: map[string][]string{}}
		out[n] = g
		from := starts[at[n]]
		if from == nil {
			g.lost = "до начала не дошло"
			return
		}
		strong := map[string]bool{}
		for _, s := range from.kids {
			strong[s.path] = s.kind == mirror && min(shut117(s, true), -s.over()) >= *far117
		}
		var kin [7]map[string]string
		for f := range g.mid {
			word := ""
			if f < 6 {
				word = words117[f]
			}
			hit := map[string]int{}
			first := say(word, at[n], gap, func(s *sab) bool { return s.floor <= deep && strong[s.path] }, hit)
			q, _ := mk119(base)
			q.acts, q.each = at[n]+far, first
			w := from.clone(q)
			first(w)
			if why := w.run(); w.act < q.acts {
				g.lost = "на первом слове: " + why
				return
			}
			g.mid[f], kin[f] = w, map[string]string{}
			for _, s := range w.kids {
				if s.kind != mirror || s.born <= at[n]+3*gap || s.gone {
					continue
				}
				for a, up := s.up, 1; a != nil && up <= 2; a, up = a.up, up+1 {
					if f == 6 || hit[a.path] == 4 {
						kin[f][s.path] = a.path
						break
					}
				}
			}
		}
		weak := map[string]bool{}
		for _, m := range g.mid {
			for _, s := range m.kids {
				if s.kind == mirror && min(shut117(s, true), -s.over()) < *far117 {
					weak[s.path] = true
				}
			}
		}
		for who, mum := range kin[0] {
			ok := !weak[who]
			for f := 1; f < 7; f++ {
				_, has := kin[f][who]
				ok = ok && has
			}
			if ok {
				g.mums[mum] = append(g.mums[mum], who)
			}
		}
	})
	return out
}

func heard119(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		deep := max(1, c.floors)
		base := base18(c, raz)
		base.lid = max(base.lid, deep+1)
		gap := max(1, int(math.Round(.05/raz)))
		far, long := int(.6/raz), 4*gap
		st := stages119(base, deep, gap, far, long)
		type unit struct {
			g   int
			mum string
		}
		var us []unit
		for n, g := range st {
			var l []string
			for m := range g.mums {
				l = append(l, m)
			}
			sort.Strings(l)
			for _, m := range l {
				us = append(us, unit{n, m})
			}
		}
		// Дальше у каждой матери — своё второе слово: касаются только её детей; смотрят у неё и у всей Навы.
		type cell struct {
			at [2]deep119 // мать, вся Нава
			ok bool
		}
		res := make([][7][6]cell, len(us))
		lost := make([]string, len(st)*7)
		parallel(len(st)*7, func(i int) {
			n, f := i/7, i%7
			g := st[n]
			if g.lost != "" {
				return
			}
			for u, x := range us {
				if x.g != n {
					continue
				}
				for j, word := range words117 {
					m := g.mid[f]
					t := m.act
					q, book := mk119(base)
					q.acts = t + long
					second := say(word, t, gap, func(s *sab) bool { return slices.Contains(g.mums[x.mum], s.path) }, nil)
					q.each = second
					old := q.before
					var c cell
					q.before = func(w *world) {
						old(w)
						for _, h := range book.now {
							for k, yes := range []bool{h.m.path == x.mum, h.m.up == nil} {
								if yes {
									d, z := lad119(h, x.mum), &c.at[k]
									y := float64(long)
									z.mean, z.best, z.sum, z.line, z.n = z.mean+d.mean/y, z.best+d.best/y, z.sum+d.sum/y, z.line+d.line/y, z.n+d.n/y
								}
							}
						}
					}
					w := m.clone(q)
					second(w)
					why := w.run()
					if c.ok = w.act >= q.acts; !c.ok {
						lost[i] = why
					}
					res[u][f][j] = c
				}
			}
		})
		fmt.Fprintf(out, "Раз %v, этажей %d, лад «%s», начал %d, матерей %d\n", raz, base.lid, *lad21, len(st), len(us))
		for n, g := range st {
			if g.lost != "" {
				fmt.Fprintf(out, "   начало %d: %.150s\n", n, g.lost)
			}
			for f := range 7 {
				if s := lost[n*7+f]; s != "" {
					fmt.Fprintf(out, "   начало %d, слово %d: %.150s\n", n, f, s)
				}
			}
		}
		whole := make([]bool, len(us))
		for u := range us {
			whole[u] = true
			for f := range 7 {
				for j := range 6 {
					whole[u] = whole[u] && res[u][f][j].ok
				}
			}
		}
		for k, who := range []string{"мать", "вся Нава"} {
			for v, what := range []string{"среднее число (условие)", "самое глубокое", "сумма", "среднее, от тронутой линии"} {
				get := func(d deep119) float64 { return []float64{d.mean, d.best, d.sum, d.line}[v] }
				fmt.Fprintf(out, "  %s, %s:", who, what)
				for shift := range 6 {
					var x, level, num []float64
					by := map[int][]float64{}
					for u := range us {
						if !whole[u] {
							continue
						}
						d, l, n := 0.0, 0.0, 0.0
						for f := range 6 {
							for j := range 6 {
								y := get(res[u][f][j].at[k])
								l, n = l+y/36, n+res[u][f][j].at[k].n/36
								if j == (f+shift)%6 {
									d += y / 6
								} else {
									d -= y / 30
								}
							}
						}
						if n == 0 { // лада тут нет ни при одном слове
							continue
						}
						x, level, num = append(x, d), append(level, l), append(num, n)
						by[us[u].g] = append(by[us[u].g], d)
					}
					m, sd := mean(x)
					se := sd / math.Sqrt(float64(max(1, len(x))))
					if shift == 0 {
						l, _ := mean(level)
						n, _ := mean(num)
						fmt.Fprintf(out, " матерей %d, кругов %.1f, уровень %.4g; настоящее %+.3g ± %.2g (%+.1f)", len(x), n, l, m, se, m/se)
						var s []float64
						for _, y := range by {
							d, _ := mean(y)
							s = append(s, d)
						}
						a, b := mean(s)
						fmt.Fprintf(out, ", по началам %+.1f из %d; подставные", a/(b/math.Sqrt(float64(len(s)))), len(s))
					} else {
						fmt.Fprintf(out, " %+.1f", m/se)
					}
				}
				// Рядом: само второе слово, без оглядки на первое.
				var touch []float64
				for u := range us {
					if whole[u] && res[u][0][0].at[k].n > 0 {
						lo, hi := math.Inf(1), math.Inf(-1)
						for j := range 6 {
							y := get(res[u][6][j].at[k])
							lo, hi = min(lo, y), max(hi, y)
						}
						touch = append(touch, hi-lo)
					}
				}
				t, _ := mean(touch)
				fmt.Fprintf(out, "; размах по второму слову %.3g\n", t)
			}
		}
		out.Flush()
	}
}

func where119(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		deep := max(1, c.floors)
		base := base18(c, raz)
		base.lid = max(base.lid, deep+1)
		gap := max(1, int(math.Round(.05/raz)))
		st := stages119(base, deep, gap, int(.6/raz), 4*gap)
		fmt.Fprintf(out, "Раз %v\n", raz)
		for n, g := range st {
			if g.lost != "" {
				fmt.Fprintf(out, "   начало %d: %.120s\n", n, g.lost)
				continue
			}
			with, circles, all := 0, 0, 0
			for m := range g.mums {
				k := 0
				for _, s := range g.mid[0].kids {
					if s.on > 0 && s.tempo > 0 && !s.gone && strings.HasPrefix(s.path, m+"/") {
						k++
					}
				}
				circles += k
				if k > 1 {
					with++
				}
			}
			for _, s := range g.mid[0].kids {
				if s.on > 0 && s.tempo > 0 && !s.gone {
					all++
				}
			}
			fmt.Fprintf(out, "   начало %d: матерей %d, из них с двумя кругами внутри и больше %d; кругов в них %d, во всей Наве %d\n", n, len(g.mums), with, circles, all)
		}
		// Чтение ничего не меняет.
		var end [2]*world
		read := 0.0
		for i := range end {
			q, book := mk119(base)
			if i == 1 {
				old := q.before
				q.before = func(w *world) {
					old(w)
					for _, h := range book.now {
						read += lad119(h, "").mean
					}
				}
			}
			end[i] = newWorld(q)
			end[i].run()
		}
		same := len(end[0].kids) == len(end[1].kids) && end[0].act == end[1].act
		for i := range end[0].kids {
			if !same {
				break
			}
			a, b := end[0].kids[i], end[1].kids[i]
			same = a.path == b.path && a.base == b.base && a.trace == b.trace && a.size == b.size && a.over() == b.over() && a.S == b.S
		}
		fmt.Fprintf(out, "   чтение: акт %d, вложенных %d, прочитано %.4g; без него и с ним одно и то же до знака: %v\n", end[0].act, len(end[0].kids), read, same)
		out.Flush()
	}
}
