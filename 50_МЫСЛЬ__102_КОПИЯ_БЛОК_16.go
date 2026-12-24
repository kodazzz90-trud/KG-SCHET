// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__102_КОПИЯ_БЛОК_16.go — блок 16, п. 2: слышат ли друг друга идущие почти в ногу. Условия и числа — `50_МЫСЛЬ__99_ОТЧЁТ_НОЧЬ_3.md`, 16.2.
// Собирается вместе с `39`–`100`; правило толчка (8.160) — ключ -firm абвм.
//
//	-mode "в ногу"                числа двух кругов по отношению темпов; сколько чисел в Наве достигло единицы; прибавка
//	-mode "в ногу, братья"        темпы инверсий у согласных братьев (как 10.3)
//	-mode "в ногу, бабка"         касание бабки (как 14.3); "в ногу, бабка, чужие"
package main

import (
	"bufio"
	"fmt"
	"math"
	"strings"
)

func init() {
	modes["в ногу"] = stepNumbers
	modes["в ногу, братья"] = stepKin
	modes["в ногу, кто"] = stepWho
	modes["касание"] = roomTouch
	modes["касания нет"] = roomCalm
	hows := []string{"в", "в + все", "в + все, не тем", "в + ближе", "в + ближе, не тем"}
	modes["в ногу, бабка"] = func(out *bufio.Writer, c cfg) { grannyHows = hows; granny(out, c) }
	modes["в ногу, бабка, чужие"] = func(out *bufio.Writer, c cfg) { grannyHows, alienKin = hows, true; granny(out, c) }
}

// abreast — чтение равных: "" — не слышны; «все»; «ближе» — ближе Раза за оборот; «…, не тем» — проверка: то же число, но соседу по списку.
func abreast(c *cfg, how string) {
	if how == "" {
		return
	}
	name, _, stray := strings.Cut(how, ", ")
	same := math.Inf(1)
	if name == "ближе" {
		same = c.raz
	}
	old := c.before
	c.before = func(w *world) {
		for _, k := range w.kids {
			k.same, k.stray = same, stray
		}
		old(w)
	}
}

func stepNumbers(out *bufio.Writer, c cfg) {
	razs := []float64{.034, .01, .0034}
	ways := []string{"", "все", "ближе"}
	text := make([]string, len(razs)*len(ways))
	parallel(len(text), func(i int) {
		raz, way := razs[i/len(ways)], ways[i%len(ways)]
		k := c
		k.raz, k.lid, k.floors, k.maxAlive, k.mild, k.acts = raz, 3, 0, 0, true, int(7/raz)
		k, b := heard14(k, "в + "+way)
		all, over, top := 0.0, 0.0, 0.0
		old := k.answer
		k.answer = func(w *world) {
			for _, h := range b.now {
				if len(h.vs) < 2 {
					continue
				}
				for _, v := range h.vs {
					all++
					top = max(top, v.num)
					if v.num >= 1 {
						over++
					}
				}
			}
			old(w)
		}
		w := newWorld(k)
		why := w.run()
		// Два круга одного веса: темп второго — по отношению; рисунок у обоих — этого круга.
		names := []string{"1:2", "2:3", "3:4", "97:113", "9:10", "100:103", "100:101", "1000:1001"}
		turns := []float64{2, 1.5, 4. / 3, 113. / 97, 10. / 9, 1.03, 1.01, 1.001}
		sum := make([]float64, len(turns))
		order := make([]float64, 3) // 1:2 > 2:3, 2:3 > 3:4, 3:4 > 97:113
		closer, most, n, ahead := 0.0, 0.0, 0.0, 0.0
		for _, s := range w.kids {
			if s.on == 0 || s.tempo == 0 {
				continue
			}
			s.curve()
			x := make([]float64, len(turns))
			for j, t := range turns {
				a, z := *s, *s
				z.tempo = s.tempo * t
				a.stray, z.stray = false, false
				p := ownNumber([]*sab{&a, &z}, []float64{1, 1}, true)
				x[j] = (p[0] + p[1]) / 2
				sum[j] += x[j]
				most = max(most, p[0], p[1])
			}
			n++
			for j := range order {
				if x[j] > x[j+1] {
					order[j]++
				}
			}
			if x[3] > x[2] {
				ahead += x[3] - x[2]
			}
			if x[4] < x[5] && x[5] < x[6] && x[6] < x[7] {
				closer++
			}
		}
		t := fmt.Sprintf("Раз %v, равные «%s»: %.60s; кругов %.0f; среднее число пары:", raz, way, why, n)
		for j := range turns {
			t += fmt.Sprintf(" %s %.3f;", names[j], sum[j]/n)
		}
		text[i] = t + fmt.Sprintf(" 1:2 > 2:3 у %.2f, 2:3 > 3:4 у %.2f, 3:4 > 97:113 у %.2f (где наоборот — на %.3f); 9:10 < 100:103 < 100:101 < 1000:1001 у %.2f; наибольшее у пар %.4f; в Наве чисел %.0f, не меньше единицы %.0f, наибольшее %.4f; прибавка от обычного %.3f\n",
			order[0]/n, order[1]/n, order[2]/n, ahead/max(1, n-order[2]), closer/n, most, all, over, top, b.more/b.usual)
	})
	fmt.Fprint(out, strings.Join(text, ""))
}

func stepKin(out *bufio.Writer, c cfg) {
	type run struct{ raz, till float64 }
	runs := []run{{.034, 16}, {.02, 16}, {.01, 14}}
	ways := []string{"без третьей связи", "", "все", "все, не тем", "ближе", "ближе, не тем"}
	books := make([]*book, len(runs)*len(ways))
	whys := make([]string, len(books))
	parallel(len(books), func(i int) {
		r, way := runs[i/len(ways)], ways[i%len(ways)]
		k := now9(c, keeping{})
		k.raz, k.lid, k.floors, k.maxAlive, k.mild, k.check = r.raz, 3, 0, 0, true, true
		k.share, k.catch, k.acts = true, true, int(r.till/r.raz)
		if way == ways[0] {
			books[i] = linked(&k, way, r.till/4)
		} else {
			books[i] = linked(&k, "свой возврат", r.till/4)
			abreast(&k, way)
		}
		whys[i] = newWorld(k).run()
	})
	for i, b := range books {
		if i%len(ways) == 0 {
			fmt.Fprintf(out, "Раз %v, до %v: %s\n", runs[i/len(ways)].raz, runs[i/len(ways)].till, whys[i])
			continue
		}
		base := books[i-i%len(ways)]
		a, s, k := drift(b, base, false)
		x, y, q := drift(b, base, true)
		fmt.Fprintf(out, "  равные «%s»: %s; рознь темпов инверсий, со связью минус без неё: братья %+.5f ± %.5f (матерей %d); дети разных матерей %+.5f ± %.5f (%d)", ways[i%len(ways)], whys[i], a, s, k, x, y, q)
		if i%len(ways) > 1 { // против нынешнего чтения и против «не тем»
			d, e, _ := drift(b, books[i-i%len(ways)+1], false)
			fmt.Fprintf(out, "; братья против нынешнего %+.5f ± %.5f", d, e)
			if !strings.HasSuffix(ways[i%len(ways)], "не тем") {
				d, e, _ = drift(b, books[i+1], false)
				fmt.Fprintf(out, "; против «не тем» %+.5f ± %.5f", d, e)
			}
		}
		fmt.Fprintln(out)
	}
}

// ─── п. 3: касание в любой миг ───

// refit — кто сколько примет в этом акте: сперва волна считается целиком, от матери к ребёнку, и каждому находится его доля; потом круги идут уже с ней.
// На Г/Пр правила нет.
func (w *world) refit(st []float64, pz bool) {
	w.tight = false
	all := w.kids
	if w.car != nil {
		all = append([]*sab{w.car}, w.kids...)
	}
	for _, s := range all {
		s.fit, s.fits = 1, nil
	}
	if !pz || w.car == nil {
		return
	}
	w.fitting = true
	w.spread(st, pz)
	w.fitting = false
	if w.check && w.touch[w.act] != 0 { // толчок пришёл извне счёта: отдано = дошло сверяется без него, но с теми же долями
		w.quiet = true
		w.spread(st, pz)
		w.quiet = false
	}
}

// fitTo — доля пришедшего (got), которую сабит может принять; gave — его отдача, не меньше настоящей: путь берётся от дальнего из мест до неё и после.
func (w *world) fitTo(s *sab, got, gave float64) {
	if w.firm.pz {
		got *= s.open
	}
	if got == 0 {
		return
	}
	dir := float64(sign(got))
	reach := func(y, back, x, edge float64) float64 { // y — место, back — своя отдача, x — толчок, edge — край в сторону толчка
		d := min((edge-y)*dir, (edge-y+back)*dir)
		x *= dir
		if d <= 0 {
			return 0
		}
		if strings.HasPrefix(w.room, "б") {
			return dir * x * d / (d + x)
		}
		return dir * min(x, (1-w.raz)*d)
	}
	x, back := 2*got, 2*gave
	if s.kind == space {
		x, back = x/s.had(), back/s.had()
		sum, less := 0.0, false
		fits := make([]float64, len(s.licks))
		for i, l := range s.licks {
			fits[i] = reach(l.y, back, x, dir)
			sum += l.size * fits[i]
			less = less || fits[i] != x
		}
		if less {
			s.fit, s.fits = sum/(2*got), fits
		}
	} else {
		took := x
		at := func(y, scale, edge float64) { // scale — на сколько сдвигается это место, если целое — на единицу
			if z := reach(y, back*scale, x*scale, edge); z != x*scale && z/scale*dir < took*dir { // принял всё — доля ровно единица, без ошибки округления
				took = z / scale
			}
		}
		if s.kind == matter {
			at(s.ground, 1, dir)
			for _, l := range s.licks {
				at(l.y, 1, dir)
			}
		} else {
			at(s.ground, 1/(1-s.had()), dir)
		}
		if strings.HasSuffix(w.room, "п") && (s.kind == matter) == (dir < 0) {
			at(s.over(), 1, 0)
			if s.kind == matter {
				at(s.ground, 1, 0)
			}
		}
		if took != x {
			s.fit = took / x
		}
	}
	if s.fit != 1 || s.fits != nil {
		w.tight = true
		w.tightN++
	}
}

func roomTouch(out *bufio.Writer, c cfg) {
	razs := []float64{.034, .01, .0034}
	rooms := []string{"", "а", "ап", "б", "бп"}
	for _, raz := range razs {
		k := c
		k.raz, k.lid, k.floors, k.maxAlive, k.mild, k.check = raz, 1, 0, 0, true, true
		k.acts = int(24 / raz)
		base := atomOnce(now9(k, keeping{}))
		born := base.births["пространство"]
		if len(born) < 8 {
			fmt.Fprintf(out, "Раз %v: родов пространства всего %d (%s)\n", raz, len(born), base.why)
			continue
		}
		for _, room := range rooms {
			t := fmt.Sprintf("Раз %v, «%s»: остановок из 32 по актам после родов:", raz, room)
			short, gap, first := 0, 0.0, ""
			for after := 1; after <= 5; after++ {
				ws, why := make([]*world, 32), make([]string, 32)
				parallel(32, func(i int) {
					q := now9(k, keeping{})
					q.room, q.pinned = room, i%4 > 1
					at := born[i/4] + after
					x := raz
					if i%2 == 1 {
						x = -raz
					}
					q.touch, q.acts = map[int]float64{at: x}, at+int(4/raz)
					ws[i] = newWorld(q)
					why[i] = ws[i].run()
				})
				stops := 0
				for i, w := range ws {
					if strings.HasPrefix(why[i], "ВСТАЛО") {
						stops++
						if first == "" {
							first = why[i]
						}
					}
					short += w.tightN
					if room != "" {
						gap = max(gap, w.gapPay)
					}
				}
				t += fmt.Sprintf(" %d", stops)
			}
			fmt.Fprintf(out, "%s; неполных приёмов %d; отдано минус дошло %.2g; %s\n", t, short, gap, first)
			out.Flush()
		}
	}
}

func roomCalm(out *bufio.Writer, c cfg) {
	razs := []float64{.1, .034, .01, .0034}
	rooms := []string{"", "а", "ап", "б", "бп"}
	text := make([]string, len(razs)*len(rooms))
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.lid, k.floors, k.maxAlive, k.mild, k.check = razs[i/len(rooms)], 0, 6, 0, true, true
		if k.raz == .1 {
			k.floors, k.maxAlive = 0, 20000
		}
		k = now9(k, keeping{})
		k.room = rooms[i%len(rooms)]
		w := newWorld(k)
		why := w.run()
		t := fmt.Sprintf("Раз %v, «%s»: %s; первые роды по этажам:", k.raz, k.room, why)
		for f := 1; w.floorAct[f] > 0; f++ {
			t += fmt.Sprintf(" %d", w.floorAct[f])
		}
		text[i] = t + fmt.Sprintf("; неполных приёмов %d; отдано минус дошло %.2g\n", w.tightN, w.gapPay)
	})
	fmt.Fprint(out, strings.Join(text, ""))
}

// stepWho — 16.2, проверка: кто из братьев расходится, когда равные слышны, — близкие или далёкие. Отбор — по прогону без связи, один для всех.
func stepWho(out *bufio.Writer, c cfg) {
	type run struct{ raz, till float64 }
	runs := []run{{.034, 16}, {.02, 16}, {.01, 14}}
	ways := []string{"без третьей связи", "", "все", "все, не тем"}
	books := make([]*book, len(runs)*len(ways))
	parallel(len(books), func(i int) {
		r, way := runs[i/len(ways)], ways[i%len(ways)]
		k := now9(c, keeping{})
		k.raz, k.lid, k.floors, k.maxAlive, k.mild = r.raz, 3, 0, 0, true
		k.share, k.catch, k.acts = true, true, int(r.till/r.raz)
		if way == ways[0] {
			books[i] = linked(&k, way, r.till/4)
		} else {
			books[i] = linked(&k, "свой возврат", r.till/4)
			abreast(&k, way)
		}
		newWorld(k).run()
	})
	cuts := []float64{0, .03, .1, 99}
	for i, r := range runs {
		b := books[i*len(ways) : (i+1)*len(ways)]
		for _, two := range [][2]int{{2, 3}, {2, 1}, {3, 1}} {
			x, y := b[two[0]], b[two[1]]
			fam := map[string][]string{}
			for p, l := range b[0].life {
				if a, z := x.life[p], y.life[p]; a != nil && z != nil && min(l.births, a.births, z.births) >= 4 {
					fam[l.up] = append(fam[l.up], p)
				}
			}
			fmt.Fprintf(out, "Раз %v, рознь «%s» минус «%s»:", r.raz, ways[two[0]], ways[two[1]])
			for g := range 3 {
				var d []float64
				pairs := 0
				far := func(b *book, p, q string) float64 { return abs(math.Log(b.life[p].pace() / b.life[q].pace())) }
				for _, ps := range fam {
					s, n := 0.0, 0.0
					for i, p := range ps {
						for _, q := range ps[:i] {
							if z := far(b[0], p, q); z >= cuts[g] && z < cuts[g+1] {
								s += far(x, p, q) - far(y, p, q)
								n++
							}
						}
					}
					if n > 0 {
						d = append(d, s/n)
						pairs += int(n)
					}
				}
				m, sd := mean(d)
				fmt.Fprintf(out, " до %v — %+.5f ± %.5f (матерей %d, пар %d);", cuts[g+1], m, sd/math.Sqrt(float64(len(d))), len(d), pairs)
			}
			fmt.Fprintln(out)
		}
	}
}
