// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__60_КОПИЯ_ПЕРЕСЧЁТ.go — блок 8, п. 4: числа из `47`, `49`, `52` другим способом. Мера написана заново по словам 8.153–8.154, без коротких путей
// и без единой функции прежнего счёта: круг — ступени частей, наложение — точным интегралом по границам, возвраты — перебором всех подряд.
// Собирается вместе с `39`, `41`, `43`, `45`, `46`, `48`, `50`, `53`, `57`, `59`:
//
//	-mode мера2                      отношения темпов на парах одинаковых кругов (`47`)
//	-mode пересчёт -raz 0.01         прибавка (`49`, `52`) и время матери с ребёнком в согласии (`52`)
//	-mode темпы -raz 0.01            насколько разнятся темпы братьев при каждом ритме
package main

import (
	"bufio"
	"fmt"
	"math"
	"sort"
)

func init() {
	modes["мера2"] = again47
	modes["пересчёт"] = again52
	modes["темпы"] = tempoSpread
}

// turnRing — круг: границы частей (доли круга, от 0 до 1) и отход каждой от места Г.
type turnRing struct {
	end, dev []float64
	sq       float64
}

func freshRing(s *sab) turnRing {
	var r turnRing
	n, all := len(s.parts), 0.0
	for _, l := range s.parts {
		all += l.size
	}
	mean, at := 0.0, 0.0
	for i := range n {
		j := i
		if s.parts[0].side < 0 {
			j = n - 1 - i
		}
		l := s.parts[j]
		at += l.size / all
		r.end = append(r.end, at)
		r.dev = append(r.dev, l.y)
		mean += l.y * l.size / all
	}
	r.end[n-1] = 1
	from := 0.0
	for i := range r.dev {
		r.dev[i] -= mean
		r.sq += r.dev[i] * r.dev[i] * (r.end[i] - from)
		from = r.end[i]
	}
	return r
}

// over — насколько круг, прошедший x оборотов, лёг сам на себя: среднее произведение отхода здесь и отхода со сдвигом; 1 — лёг целиком.
func (r turnRing) over(x float64) float64 {
	x -= math.Floor(x)
	at := func(p float64) float64 {
		if p >= 1 {
			p--
		}
		return r.dev[min(sort.SearchFloat64s(r.end, p), len(r.dev)-1)]
	}
	cuts := []float64{0, 1}
	for _, e := range r.end {
		c := e - x
		if c < 0 {
			c++
		}
		cuts = append(cuts, e, c)
	}
	sort.Float64s(cuts)
	sum := 0.0
	for i := 1; i < len(cuts); i++ {
		if d := cuts[i] - cuts[i-1]; d > 0 {
			m := cuts[i-1] + d/2
			sum += d * at(m) * at(m+x)
		}
	}
	return sum / r.sq
}

// returns — все возвраты подряд: круг i замкнул свой k-й оборот. Возвращает число каждого круга (8.154), лучшую силу и кто в ней вернулся (вид блока 5).
// least — слабее этого возврат не искать: на столько самое большее и ошибётся число.
func returns(rs []turnRing, tempo, e []float64, turns int, least float64) (own []float64, best float64, in []float64) {
	n := len(rs)
	own, in = make([]float64, n), make([]float64, n)
	mid, all := 0.0, 0.0
	for i := range rs {
		mid += tempo[i] / float64(n)
		all += e[i]
	}
	for i := range rs {
		for k := 1; k <= turns; k++ {
			acts := float64(k) / tempo[i]
			if 1/(acts*mid) < least {
				break
			}
			lay := make([]float64, n)
			sum := 0.0
			for j := range rs {
				if j == i {
					lay[j] = 1
					continue
				}
				x := acts * tempo[j]
				if m := math.Floor(x + .5); m >= 1 && m != float64(k) {
					lay[j] = rs[j].over(x)
				}
				sum += e[j] * lay[j]
			}
			force := sum / (all - e[i]) / (acts * mid)
			if force <= 0 {
				continue
			}
			for j := range rs {
				own[j] = max(own[j], force*lay[j])
			}
			if force > best {
				best = force
				for j := range rs {
					in[j] = max(0, lay[j])
				}
			}
		}
	}
	return
}

// again47 — пара одинаковых по форме кругов из живого прогона; темпы заданы.
func again47(out *bufio.Writer, c cfg) {
	for _, r := range []float64{.034, .01, .0034} {
		c.raz, c.floors, c.acts, c.maxAlive = r, 0, int(16/r), 1500
		k := swapped(c, "")
		w := newWorld(k)
		w.run()
		ask := [][2]int{{1, 2}, {2, 3}, {3, 4}, {3, 5}, {97, 113}, {9, 10}, {99, 100}, {1, 20}}
		sum := make([]float64, len(ask))
		lo, hi := make([]float64, len(ask)), make([]float64, len(ask))
		n := 0.0
		for i, s := range w.kids {
			if s.on == 0 || i%7 != 0 {
				continue
			}
			o := freshRing(s)
			n++
			for q, a := range ask {
				_, x, _ := returns([]turnRing{o, o}, []float64{r * float64(a[0]) / float64(a[1]), r}, []float64{1, 1}, 400, 1e-3)
				sum[q] += x
				if n == 1 {
					lo[q] = x
				}
				lo[q], hi[q] = min(lo[q], x), max(hi[q], x)
			}
		}
		fmt.Fprintf(out, "Раз %v, кругов %.0f:", r, n)
		for q, a := range ask {
			fmt.Fprintf(out, " %d:%d — %.4f (%.4f–%.4f);", a[0], a[1], sum[q]/n, lo[q], hi[q])
		}
		fmt.Fprintln(out)
	}
}

// again52 — в начале акта, через каждую половину единицы (акты · Раз), мера считается заново у каждой матери. Обычный ответ берётся тут же, из мест и весов.
func again52(out *bufio.Writer, c cfg) {
	if c.till == 0 {
		c.till = 20
	}
	c.lid, c.mild, c.maxAlive, c.acts = 2, true, 0, int(c.till/c.raz)
	c.share, c.catch = true, true
	text := make([]string, 2)
	parallel(2, func(i int) {
		k := c
		name := []string{"свой возврат", "Поле"}[i]
		old := linked(&k, name, 10)
		before := k.before
		var usual, more, moreUp, pairs, both float64
		next := 10.0
		k.before = func(w *world) {
			before(w)
			if w.since() < next {
				return
			}
			next += .5
			in, inside := map[*sab][]*sab{}, map[*sab][]*sab{}
			for _, s := range w.kids {
				inside[s.up] = append(inside[s.up], s)
				if s.on > 0 && s.tempo > 0 {
					in[s.up] = append(in[s.up], s)
				}
			}
			var mothers []*sab
			for _, s := range append([]*sab{w.car}, w.kids...) {
				if len(in[s]) > 0 {
					mothers = append(mothers, s)
				}
			}
			for _, m := range mothers {
				list, mum := in[m], m.on > 0 && m.tempo > 0
				if mum {
					list = append([]*sab{m}, list...)
				}
				if len(list) < 2 {
					continue
				}
				var rs []turnRing
				var tempo, e []float64
				for _, s := range list {
					r := freshRing(s)
					size := s.size
					if s == m {
						size = 1
					}
					f := 0.0 // какую долю пути прошла материя от места рождения
					if s.ground >= s.base {
						f = (s.ground - s.base) / (1 - s.base)
					} else {
						f = (s.base - s.ground) / s.base
					}
					a := size * (1 - s.had()) * (1 - f)
					rs, tempo, e = append(rs, r), append(tempo, s.tempo), append(e, a*a*r.sq)
				}
				own, best, lay := returns(rs, tempo, e, 400, 1e-2)
				if name == "Поле" {
					for j := range own {
						own[j] = best * lay[j]
					}
				}
				// Обычный ответ: отход матери вместе со всеми, кто в ней, от её места (8.139), местом части с избытком (8.145). Внуки входят с ребёнком.
				var sum func(s *sab) (float64, float64)
				sum = func(s *sab) (float64, float64) {
					v, all := w.voice(s), 1.0
					for _, x := range inside[s] {
						a, b := sum(x)
						v, all = v+x.size*a, all+x.size*b
					}
					return v, all
				}
				v, all := sum(m)
				a := abs(v/all - w.voice(m))
				top := 0.0
				for _, x := range own {
					top = max(top, x)
				}
				for j, x := range own {
					if list[j] == m {
						if name == "Поле" {
							continue
						}
						moreUp += a * x
					}
					usual += a
					more += a * x
					if mum && list[j] != m && top > 0 {
						pairs++
						if name == "Поле" {
							if lay[j] >= .5 && lay[0] >= .5 {
								both++
							}
						} else if x >= top/2 && own[0] >= top/2 {
							both++
						}
					}
				}
			}
		}
		w := newWorld(k)
		why := w.run()
		text[i] = fmt.Sprintf("Раз %v, %s: %s; прибавка в долях обычного %.4f, из неё матерям %.3f; мать и ребёнок вместе в согласии %.3f времени (случаев %.0f). Прежний счёт за то же окно: %.4f, %.3f\n",
			c.raz, name, why, more/usual, moreUp/more, both/pairs, pairs, old.more/old.usual, old.moreUp/old.more)
	})
	fmt.Fprint(out, text[0], text[1])
}

// tempoSpread — темпы братьев: насколько они близки к равным. Почти равные — совпадение, а не кратность (A21, 8.153).
func tempoSpread(out *bufio.Writer, c cfg) {
	c.till = 16
	c.lid, c.mild, c.maxAlive, c.acts = 2, true, 0, int(c.till/c.raz)
	text := make([]string, len(tempos))
	parallel(len(tempos), func(i int) {
		k := swapped(c, "")
		k.tempo = tempos[i]
		var ratio [2][]float64 // братья у пространства; у материи
		k.each = func(w *world) {
			if w.act != w.acts {
				return
			}
			for _, ch := range choirs(w) {
				q := 1
				if ch.m.kind == space {
					q = 0
				}
				rs := ch.rs
				if rs[0] == ch.m {
					rs = rs[1:]
				}
				for a := range rs {
					for b := range a {
						x, y := rs[a].tempo, rs[b].tempo
						ratio[q] = append(ratio[q], min(x, y)/max(x, y))
					}
				}
			}
		}
		w := newWorld(k)
		w.run()
		text[i] = fmt.Sprintf("Раз %v, ритм %s:", c.raz, tempoName[k.tempo])
		for q, name := range []string{"братья внутри пространства", "внутри материи"} {
			near := 0.0
			for _, x := range ratio[q] {
				if x > .9 {
					near++
				}
			}
			text[i] += fmt.Sprintf(" %s — отношение темпов в середине %.3f, ближе 9:10 — %.3f пар (%d);", name, quant(ratio[q], .5), near/float64(len(ratio[q])), len(ratio[q]))
		}
		text[i] += "\n"
	})
	for _, t := range text {
		fmt.Fprint(out, t)
	}
}
