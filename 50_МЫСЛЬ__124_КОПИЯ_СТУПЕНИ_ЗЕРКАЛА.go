// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__124_КОПИЯ_СТУПЕНИ_ЗЕРКАЛА.go — блок 39 почты: отличают ли ступени зеркал прежнее слово от нового. Правил не добавляет, только смотрит.
// Что такое «попало» и условия — `50_МЫСЛЬ__99_ОТЧЁТ_НОЧЬ_3.md`, 39. Слова, касания, порог и начала — из `117` и `119`. Мера лада 8.168 — ключ -lad рв.
//
// Режимы: «ступени» — проба; «ступени, чтение» — условие 1 и сверка чтения с прямым, по всем родам подряд.
package main

import (
	"bufio"
	"fmt"
	"maps"
	"math"
	"slices"
	"sort"
	"strings"
	"time"
)

func init() {
	modes["ступени"] = steps124
	modes["ступени, чтение"] = check124
	modes["ступени, объём"] = size124
}

// frame124 — сабит как рамка: акт его последних родов (до первых — рождения), акт последних родов внутри него, кто попал в его последние роды.
type frame124 struct {
	last, inner int
	hit         map[string]bool
}

type read124 map[string]frame124

func (r read124) clone() read124 { return maps.Clone(r) } // hit после записи не меняется

// look — в конце каждого акта. Роды одного акта одновременны: сперва считаются все рамки, родившие сейчас, потом роды записываются.
func (r read124) look(w *world) (now []string) {
	all := append([]*sab{w.car}, w.kids...)
	if w.car == nil {
		return
	}
	var born []*sab
	for _, s := range all {
		if s.births > 0 && s.from == w.act {
			born = append(born, s)
		}
	}
	next := map[string]map[string]bool{}
	for _, f := range born {
		was, seen := r[f.path]
		if !seen {
			was.last = f.born
		}
		hit := map[string]bool{}
		for _, s := range w.kids {
			if s.kind != mirror || s.births == 0 || !strings.HasPrefix(s.path, f.path+"/") {
				continue
			}
			whole := s.born >= was.last || was.hit[s.path] // начал без куска
			if whole && s.from > was.last && (s.from == w.act || s.from == was.inner) {
				hit[s.path] = true
			}
		}
		next[f.path] = hit
		now = append(now, f.path)
	}
	for _, s := range born {
		for a := s.up; a != nil; a = a.up {
			f, seen := r[a.path]
			if !seen {
				f.last = a.born
			}
			f.inner = w.act
			r[a.path] = f
		}
	}
	for p, hit := range next {
		f := r[p]
		f.last, f.hit = w.act, hit
		r[p] = f
	}
	return
}

type stage124 struct {
	mid  [7]*world
	read [7]read124
	mums map[string][]string
	lost string
}

// stages124 — то же, что stages119, и рядом — чтение, от самого начала Навы.
func stages124(base cfg, deep, gap, far, long int) []*stage124 {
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
	type start struct {
		w *world
		r read124
	}
	starts := map[int]start{}
	q, _ := mk119(base)
	r0 := read124{}
	q.each = func(w *world) {
		r0.look(w)
		if slices.Contains(at, w.act) {
			starts[w.act] = start{w.clone(w.cfg), r0.clone()}
		}
	}
	newWorld(q).run()
	out := make([]*stage124, len(at))
	parallel(len(at), func(n int) {
		g := &stage124{mums: map[string][]string{}}
		out[n] = g
		from := starts[at[n]]
		if from.w == nil {
			g.lost = "до начала не дошло"
			return
		}
		strong := map[string]bool{}
		for _, s := range from.w.kids {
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
			r := from.r.clone()
			q, _ := mk119(base)
			q.acts, q.each = at[n]+far, func(w *world) { r.look(w); first(w) }
			w := from.w.clone(q)
			first(w)
			if why := w.run(); w.act < q.acts {
				g.lost = "на первом слове: " + why
				return
			}
			g.mid[f], g.read[f], kin[f] = w, r, map[string]string{}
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

func steps124(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		deep := max(1, c.floors)
		base := base18(c, raz)
		base.lid = max(base.lid, deep+1)
		gap := max(1, int(math.Round(.05/raz)))
		far, long, wait := int(.6/raz), 4*gap, int(.5/raz)
		st := stages124(base, deep, gap, far, long)
		type unit struct {
			g   int
			mum string
		}
		var us []unit
		for n, g := range st {
			for _, m := range slices.Sorted(maps.Keys(g.mums)) {
				us = append(us, unit{n, m})
			}
		}
		type cell struct {
			ok    [2]bool // рамка родила в срок
			share [2]float64
			hit   [2]map[string]bool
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
				who := g.mums[x.mum]
				for j, word := range words117 {
					m, r := g.mid[f], g.read[f].clone()
					t := m.act
					q, _ := mk119(base)
					q.acts = t + 3*gap + wait
					second := say(word, t, gap, func(s *sab) bool { return slices.Contains(who, s.path) }, nil)
					var c cell
					q.each = func(w *world) {
						now := r.look(w)
						second(w)
						if w.act <= t+3*gap {
							return
						}
						for k, frame := range []string{x.mum, w.car.path} {
							if c.ok[k] || !slices.Contains(now, frame) {
								continue
							}
							c.ok[k], c.hit[k] = true, map[string]bool{}
							for _, p := range who {
								if r[frame].hit[p] {
									c.hit[k][p] = true
									c.share[k] += 1 / float64(len(who))
								}
							}
						}
						if c.ok[0] && c.ok[1] {
							w.acts = w.act
						}
					}
					w := m.clone(q)
					second(w)
					if why := w.run(); strings.HasPrefix(why, "ВСТАЛО") {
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
		for k, who := range []string{"рамка — мать", "рамка — вся Нава"} {
			var in []int
			touched, ever, wobble := 0, 0, 0
			for u, x := range us {
				ok := true
				for f := range 7 {
					for j := range 6 {
						ok = ok && res[u][f][j].ok[k]
					}
				}
				if !ok {
					continue
				}
				in = append(in, u)
				for _, p := range st[x.g].mums[x.mum] {
					times := 0
					for f := range 6 {
						for j := range 6 {
							if res[u][f][j].hit[k][p] {
								times++
							}
						}
					}
					touched++
					if times > 0 {
						ever++
						if times < 36 {
							wobble++
						}
					}
				}
			}
			fmt.Fprintf(out, "  %s: матерей %d из %d, тронутых зеркал %d; попали хоть в одном из 36 прогонов %d, из них не всегда %d\n", who, len(in), len(us), touched, ever, wobble)
			if len(in) < 2 {
				continue
			}
			for shift := range 6 {
				var x []float64
				level := 0.0
				by := map[int][]float64{}
				for _, u := range in {
					d := 0.0
					for f := range 6 {
						for j := range 6 {
							y := res[u][f][j].share[k]
							level += y / 36 / float64(len(in))
							if j == (f+shift)%6 {
								d += y / 6
							} else {
								d -= y / 30
							}
						}
					}
					x = append(x, d)
					by[us[u].g] = append(by[us[u].g], d)
				}
				m, sd := mean(x)
				se := sd / math.Sqrt(float64(len(x)))
				var s []float64
				for _, y := range by {
					d, _ := mean(y)
					s = append(s, d)
				}
				sort.Float64s(s)
				a, b := mean(s)
				if shift == 0 {
					fmt.Fprintf(out, "    попадает %.4g; то же слово минус новое %+.3g ± %.2g (%+.1f), по началам %+.1f из %d; подставные", level, m, se, m/se, a/(b/math.Sqrt(float64(len(s)))), len(s))
				} else {
					fmt.Fprintf(out, " %+.1f", m/se)
				}
			}
			var touch []float64
			for _, u := range in {
				lo, hi := math.Inf(1), math.Inf(-1)
				for j := range 6 {
					y := res[u][6][j].share[k]
					lo, hi = min(lo, y), max(hi, y)
				}
				touch = append(touch, hi-lo)
			}
			t, _ := mean(touch)
			fmt.Fprintf(out, "; размах по второму слову %.3g\n", t)
		}
		out.Flush()
	}
}

// size124 — объём пробы до чисел: сколько матерей у каждого начала и сколько секунд идёт один прогон. Попаданий не печатает.
func size124(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		deep := max(1, c.floors)
		base := base18(c, raz)
		base.lid = max(base.lid, deep+1)
		gap := max(1, int(math.Round(.05/raz)))
		began := time.Now()
		st := stages124(base, deep, gap, int(.6/raz), 4*gap)
		fmt.Fprintf(out, "Раз %v, до %v: начал %d, начала готовы за %.0f с\n", raz, c.till, len(st), time.Since(began).Seconds())
		out.Flush()
		for n, g := range st {
			if g.lost != "" || len(g.mums) == 0 {
				fmt.Fprintf(out, "   начало %d: матерей 0 %.100s\n", n, g.lost)
				continue
			}
			touched := 0
			for _, m := range g.mums {
				touched += len(m)
			}
			m, r := g.mid[0], g.read[0].clone()
			q, _ := mk119(base)
			q.acts = m.act + 3*gap + int(.5/raz)
			births := 0
			q.each = func(w *world) {
				if now := r.look(w); w.act > m.act+3*gap && slices.Contains(now, w.car.path) {
					births, w.acts = w.act, w.act
				}
			}
			t := time.Now()
			w := m.clone(q)
			w.run()
			fmt.Fprintf(out, "   начало %d: матерей %d, тронутых %d; прогон с акта %d (вложенных %d) до %d (%d), роды Навы — %d; %.1f с\n",
				n, len(g.mums), touched, m.act, len(m.kids), w.act, len(w.kids), births, time.Since(t).Seconds())
			out.Flush()
		}
	}
}

// check124 — условие 1: вывод с чтением и без него один до знака. И само чтение — против прямого: все роды подряд, определение буквой.
func check124(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		base := base18(c, raz)
		base.lid = max(base.lid, max(1, c.floors)+1)
		type birth struct {
			act  int
			path string
		}
		type seen struct {
			born int
			kind int
		}
		var all []birth
		sabs := map[string]seen{}
		got := map[birth]map[string]bool{}
		var end [2]*world
		for i := range end {
			q, _ := mk119(base)
			if i == 1 {
				r := read124{}
				q.each = func(w *world) {
					for _, p := range r.look(w) {
						got[birth{w.act, p}] = r[p].hit
					}
					if w.car == nil {
						return
					}
					for _, s := range append([]*sab{w.car}, w.kids...) {
						sabs[s.path] = seen{s.born, s.kind}
						if s.births > 0 && s.from == w.act {
							all = append(all, birth{w.act, s.path})
						}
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
		// Прямо по определению, от родов к родам назад.
		inside := func(p, frame string) bool { return strings.HasPrefix(p, frame+"/") }
		var hit func(frame string, t int, p string) bool
		hit = func(frame string, t int, p string) bool {
			prev, had := sabs[frame].born, false
			for _, b := range all {
				if b.path == frame && b.act < t {
					prev, had = b.act, true
				}
			}
			mine := -1
			for _, b := range all {
				if b.path == p && b.act <= t {
					mine = b.act
				}
			}
			if mine <= prev {
				return false
			}
			for _, b := range all {
				if inside(b.path, frame) && b.act > mine && b.act < t {
					return false
				}
			}
			return sabs[p].born >= prev || had && hit(frame, prev, p)
		}
		frames, hits, wrong, top := 0, 0, 0, 0
		for _, f := range all {
			frames++
			for p, s := range sabs {
				if s.kind != mirror || !inside(p, f.path) || s.born >= f.act {
					continue
				}
				want := hit(f.path, f.act, p)
				if want {
					hits++
					if f.path == end[1].car.path {
						top++
					}
				}
				if want != got[f][p] {
					wrong++
				}
			}
		}
		fmt.Fprintf(out, "Раз %v: акт %d, вложенных %d; без чтения и с ним одно и то же до знака: %v\n", raz, end[0].act, len(end[0].kids), same)
		fmt.Fprintf(out, "   родов %d, попаданий %d, из них в роды всей Навы %d; против прямого счёта не сошлось %d\n", frames, hits, top, wrong)
		out.Flush()
	}
}
