// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__97_КОПИЯ_БЛОК_15.go — блок 15 почты, п. 2–4: счёт на копии. Условия и числа — `50_МЫСЛЬ__66_ОТЧЁТ_ДЕНЬ_2.md`, 15.2–15.4.
// Собирается вместе с `39`–`95`; правило блока 12 — ключ -firm.
//
//	-mode "забывание"          п. 2: сумма по парам с разными матерями против детей одной матери
//	-mode "зеркало слышит"     п. 3, условия 1 и 2; рядом — то же без зеркал, должно совпасть с нынешней связью
//	-mode "зеркало узнают"     п. 3, условие 4
//	-mode "зеркало дежавю"     п. 3, условие 5
//	-mode "атом 15"            п. 4
//	-mode "атом 15, другие Разы"  проверка замеченного: расходятся ли прогоны слабее, где зеркала слышны
package main

import (
	"bufio"
	"fmt"
	"math"
	"sort"
	"strings"
)

func init() {
	modes["забывание"] = fading
	modes["зеркало слышит"] = singFirst
	modes["зеркало узнают"] = singKnown
	modes["зеркало дежавю"] = singBefore
	modes["атом 15"] = atom15
	modes["атом 15, другие Разы"] = func(out *bufio.Writer, c cfg) { atomRazs = []float64{.02, .007}; atom15(out, c) }
}

// ─── п. 2 ───

func fading(out *bufio.Writer, c cfg) {
	razs := []float64{.034, .01, .0034}
	text := make([]string, len(razs))
	parallel(len(razs), func(i int) {
		k := c
		k.raz, k.lid, k.floors, k.maxAlive, k.mild = razs[i], 4, 0, 0, true
		k.acts = int(8 / k.raz)
		k = now9(k, keeping{})
		type acc struct{ one, sum, mid, n float64 }
		sizes := []int{2, 4, 6, 8, 12, 16, 24, 32}
		books := [3]map[int]*acc{{}, {}, {}} // пары внутри пространства; внутри первой материи; дети одной матери
		pre := map[*sab]float64{}
		add := func(m map[int]*acc, kids []*sab, now map[*sab]float64) {
			for _, n := range sizes {
				if n > len(kids) {
					return
				}
				s, d, one := 0.0, 0.0, 0.0
				for _, x := range kids[:n] {
					old, ok := pre[x]
					if !ok {
						return
					}
					s, d, one = s+now[x], d+now[x]-old, one+math.Abs(now[x]-old)
				}
				a := m[n]
				if a == nil {
					a = &acc{}
					m[n] = a
				}
				a.one, a.sum, a.mid, a.n = a.one+one, a.sum+math.Abs(d), a.mid+s, a.n+1
			}
		}
		k.each = func(w *world) {
			if w.since() < 3 {
				return
			}
			now := map[*sab]float64{}
			group := map[*sab][]*sab{}
			var mothers []*sab
			var first *sab
			for _, s := range w.kids { // по порядку рождения
				if s.kind == matter && s.floor == 1 && first == nil {
					first = s
				}
				if s.kind != matter || s.on == 0 || s.tempo == 0 || s.up.on == 0 || s.up.tempo == 0 || s.up.kind != matter {
					continue
				}
				now[s] = s.agree * s.up.accord
				if group[s.up] == nil {
					mothers = append(mothers, s.up)
				}
				group[s.up] = append(group[s.up], s)
			}
			var all, inner []*sab
			for _, m := range mothers {
				s := group[m][0]
				all = append(all, s)
				for u := m; u != nil; u = u.up {
					if u == first {
						inner = append(inner, s)
						break
					}
				}
				add(books[2], group[m], now)
			}
			add(books[0], all, now)
			add(books[1], inner, now)
			pre = now
		}
		why := newWorld(k).run()
		t := fmt.Sprintf("Раз %v (%.60s)\n", k.raz, why)
		for j, name := range []string{"внутри пространства, матери разные", "внутри первой материи, матери разные", "дети одной матери"} {
			t += "  " + name + " — пар: скачок суммы, доля её; отношение к скачку одного (случаев):"
			for _, n := range sizes {
				if a := books[j][n]; a != nil && a.n >= 50 && a.mid > 0 {
					t += fmt.Sprintf(" %d: %.4f; %.2f (%.0f);", n, a.sum/a.mid, a.sum/a.one, a.n)
				}
			}
			t += "\n"
		}
		text[i] = t
	})
	fmt.Fprint(out, strings.Join(text, ""))
}

// ─── п. 3: мера ───

// tone — один звучащий: темп, вес и насколько он лёг на себя к мигу s, когда открывший прошёл k оборотов.
type tone struct {
	s        *sab
	tempo, e float64
}

func (t tone) lay(s, k float64) float64 {
	turns := s * t.tempo
	n := math.Round(turns + 1e-9)
	if n == k || n == 0 {
		return 0
	}
	if t.s.kind == mirror { // качание уложилось в целое число, и одно из двух чисел — единица
		if n != 1 && k != 1 {
			return 0
		}
		return math.Cos(2 * math.Pi * (turns - n))
	}
	return t.s.lies(turns)
}

// chime15 — число каждого: лучший из возвратов, где вернулся он сам; открывает возврат только материя. at — какой возврат его дал; share — доля зеркал в нём.
type chime15 struct {
	num, share []float64
	who        []int
	k          []float64
}

func chime(ts []tone) chime15 {
	n := len(ts)
	c := chime15{make([]float64, n), make([]float64, n), make([]int, n), make([]float64, n)}
	mid, all, fast := 0.0, 0.0, 0.0
	var open, order []int
	for j, t := range ts {
		mid += t.tempo / float64(n)
		all += t.e
		open, order = append(open, j), append(order, j)
		if t.s.kind == matter {
			fast = max(fast, t.tempo)
		}
	}
	if fast == 0 {
		return c
	}
	sort.Slice(order, func(a, b int) bool { return ts[order[a]].e > ts[order[b]].e })
	for k := 1.0; k < 2000 && len(open) > 0; k++ {
		for i, t := range ts {
			if t.s.kind != matter || all-t.e <= 0 {
				continue
			}
			s := k / t.tempo
			top := 1 / (s * mid)
			need := math.Inf(1)
			for _, j := range open {
				if j == i {
					need = min(need, c.num[j])
				} else if c.num[j] < top {
					if y := ts[j].lay(s, k); y > 0 {
						need = min(need, c.num[j]/y)
					}
				}
			}
			if need >= top {
				continue
			}
			x, z, left, ask := 0.0, 0.0, all-t.e, need*(all-t.e)*s*mid
			for _, j := range order {
				if j == i {
					continue
				}
				if x+left < ask {
					break
				}
				left -= ts[j].e
				y := ts[j].e * ts[j].lay(s, k)
				x += y
				if ts[j].s.kind == mirror {
					z += y
				}
			}
			v := x / (all - t.e) * top
			if x <= 0 || v <= need || x+left < ask {
				continue
			}
			for _, j := range open {
				y := 1.0
				if j != i {
					y = ts[j].lay(s, k)
				}
				if v*y > c.num[j] {
					c.num[j], c.share[j], c.who[j], c.k[j] = v*y, z/x, i, k
				}
			}
		}
		most := fast / ((k + 1) * mid)
		still := open[:0]
		for _, j := range open {
			if c.num[j] >= most || ts[j].s.kind == mirror && k > 1 && (k+1)/fast*ts[j].tempo > 1.5 {
				continue
			}
			still = append(still, j)
		}
		open = still
	}
	return c
}

type hall struct {
	m  *sab
	ts []tone
	c  chime15
}

type singBook struct {
	now              []*hall
	usual, more, toZ float64
	num, share       [2]float64 // сумма и сколько: число зеркал; доля зеркал в числах материй
}

func toneOf(raz float64, s *sab, size float64) tone {
	if s.kind == mirror {
		a := size * (1 - s.had()) * -s.over()
		return tone{s, raz * -s.over(), a * a / 2}
	}
	a := size * (1 - s.had()) * s.fade
	return tone{s, s.tempo, a * a * s.self0}
}

// sing — третья связь, как сейчас; mirrors — внутри пространства звучат и его зеркала.
func sing(c *cfg, mirrors bool) *singBook {
	b := &singBook{}
	c.before = func(w *world) {
		by := map[*sab]*hall{}
		b.now = b.now[:0]
		for _, k := range w.kids {
			if k.gone || k.kind == space || k.kind == mirror && !(mirrors && k.up == w.car) || k.kind == matter && (k.on == 0 || k.tempo == 0) {
				continue
			}
			h := by[k.up]
			if h == nil {
				h = &hall{m: k.up}
				if k.up.on > 0 && k.up.tempo > 0 {
					h.ts = append(h.ts, toneOf(w.raz, k.up, 1))
				}
				by[k.up] = h
				b.now = append(b.now, h)
			}
			h.ts = append(h.ts, toneOf(w.raz, k, k.size))
		}
		parallel(len(b.now), func(i int) {
			if h := b.now[i]; len(h.ts) > 1 {
				h.c = chime(h.ts)
			}
		})
		for _, h := range b.now {
			if h.m != w.car || len(h.ts) < 2 {
				continue
			}
			for j, t := range h.ts {
				if t.s.kind == mirror {
					b.num[0], b.num[1] = b.num[0]+h.c.num[j], b.num[1]+1
				} else {
					b.share[0], b.share[1] = b.share[0]+h.c.share[j], b.share[1]+1
				}
			}
		}
	}
	c.answer = func(w *world) {
		for _, h := range b.now {
			if len(h.ts) < 2 {
				continue
			}
			a := w.raz * (h.m.all/(1+h.m.S) - w.voice(h.m))
			for j, t := range h.ts {
				if t.s.gone || h.c.num[j] == 0 {
					continue
				}
				give(t.s, a*h.c.num[j])
				b.usual, b.more = b.usual+abs(a), b.more+abs(a*h.c.num[j])
				if t.s.kind == mirror {
					b.toZ += abs(a * h.c.num[j])
				}
			}
		}
	}
	return b
}

// now15 — ядро нынешнее; mirrors — «зеркало слышит» вместе со следом (З − П) · волна. Дети и так берутся от основания, без следа.
func now15(c cfg, mirrors bool) (cfg, *singBook) {
	kp := keeping{}
	if mirrors {
		kp.keeps = "З−П"
	}
	k := now9(c, kp)
	b := sing(&k, mirrors)
	curves(&k)
	return k, b
}

func singFirst(out *bufio.Writer, c cfg) {
	razs := []float64{.1, .034, .01, .0034}
	text := make([]string, len(razs)*3)
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.floors, k.maxAlive, k.check = razs[i/3], 6, 0, true
		k.acts = int(8 / k.raz)
		way := []string{"нынешняя связь", "та же, новой записью", "зеркало слышит"}[i%3]
		var b *singBook
		if i%3 == 0 {
			k = now9(k, keeping{})
		} else {
			k, b = now15(k, i%3 == 2)
		}
		w := newWorld(k)
		why := w.run()
		text[i] = fmt.Sprintf("Раз %v, %s: %s; %.80s; отдано − дошло %.1g; рождено %d", k.raz, way, w.firsts(), why, w.gapPay, w.bornKids)
		if b != nil {
			text[i] += fmt.Sprintf("; прибавка от обычного %.4f", b.more/b.usual)
		}
		if i%3 == 2 {
			text[i] += fmt.Sprintf(", из неё зеркалам %.3f; число зеркала %.4f; доля зеркал в числах материй %.3f", b.toZ/b.more, b.num[0]/b.num[1], b.share[0]/b.share[1])
		}
		text[i] += "\n"
	})
	fmt.Fprint(out, strings.Join(text, ""))
}

// ─── п. 3: узнавание ───

type scene15 struct {
	path string
	act  int
	size float64 // «дежавю»: каким касанием привести к прежнему месту
	was  int     // тогдашний акт
}

func some15(all []scene15, n int) []scene15 { // [Г, только для счёта] каждая n-я, без выбора
	if len(all) <= n {
		return all
	}
	var some []scene15
	for i := range n {
		some = append(some, all[i*len(all)/n])
	}
	return some
}

func touch15(k *cfg, sc scene15, x float64) {
	inner := k.before
	k.before = func(w *world) {
		if w.act == sc.act+1 && x != 0 {
			for _, s := range w.kids {
				if s.path == sc.path {
					w.trade(s, x, 0)
				}
			}
		}
		inner(w)
	}
}

func singKnown(out *bufio.Writer, c cfg) {
	for _, raz := range []float64{.034, .01, .0034} {
		for _, hear := range []bool{true, false} { // рядом — след тот же, а зеркала не слышат
			k := c
			k.raz, k.lid, k.floors, k.maxAlive, k.mild = raz, 1, 0, 0, true
			k.acts = int(10 / raz)
			window := int(1.5 / raz)
			make15 := func(acts int) (cfg, *singBook) {
				q := k
				q.acts = acts
				r, b := now15(q, true)
				if !hear {
					real := r.answer
					r.answer = func(w *world) { // звучат, но прибавки от зеркал нет: числа пересчитаны без них
						for _, h := range b.now {
							var ts []tone
							for _, t := range h.ts {
								if t.s.kind == matter {
									ts = append(ts, t)
								}
							}
							h.ts, h.c = ts, chime(ts)
						}
						real(w)
					}
				}
				return r, b
			}
			var scenes []scene15
			r, _ := make15(k.acts)
			r.each = func(w *world) {
				if w.since() < 3 || w.act+window > k.acts || w.act%max(1, int(.1/raz)) != 0 {
					return
				}
				for _, s := range w.kids {
					if s.kind == mirror && s.floor == 1 {
						scenes = append(scenes, scene15{path: s.path, act: w.act})
					}
				}
			}
			newWorld(r).run()
			scenes = some15(scenes, 60)
			run := func(sc scene15, x float64) (map[string]int, map[string]bool, bool) {
				r, b := make15(sc.act + window)
				touch15(&r, sc, x)
				inner := r.before
				with := map[string]bool{}
				r.before = func(w *world) {
					inner(w)
					if w.act != sc.act+1 {
						return
					}
					for _, h := range b.now {
						if h.m != w.car {
							continue
						}
						for j, t := range h.ts {
							if t.s.path != sc.path || h.c.num[j] == 0 {
								continue
							}
							i, k := h.c.who[j], h.c.k[j]
							for q, u := range h.ts {
								if u.s.kind == matter && (q == i || u.lay(k/h.ts[i].tempo, k) > 0) {
									with[u.s.path] = true
								}
							}
						}
					}
				}
				next := map[string]int{}
				r.onDeliver = func(w *world, s *sab) {
					if w.act > sc.act && s.born <= sc.act && s.kind == matter && s.floor == 1 {
						if _, ok := next[s.path]; !ok {
							next[s.path] = w.act
						}
					}
				}
				why := newWorld(r).run()
				return next, with, strings.Contains(why, "предел")
			}
			type found struct {
				n, moved, late [2]float64
				ok             bool
			}
			fs := make([]found, len(scenes))
			parallel(len(scenes), func(i int) {
				zero, with, ok := run(scenes[i], 0)
				if !ok || len(with) == 0 {
					return
				}
				for _, x := range []float64{raz, -raz} {
					other, _, ok := run(scenes[i], x)
					if !ok {
						continue
					}
					fs[i].ok = true
					for p, a := range zero {
						g := 1
						if with[p] {
							g = 0
						}
						b, ok := other[p]
						fs[i].n[g]++
						if !ok || a != b {
							fs[i].moved[g]++
						}
						if ok {
							fs[i].late[g] += math.Abs(float64(a-b)) * raz
						}
					}
				}
			})
			var diff []float64
			var n, moved [2]float64
			for _, f := range fs {
				for g := range 2 {
					n[g], moved[g] = n[g]+f.n[g], moved[g]+f.moved[g]
				}
				if f.n[0] > 0 && f.n[1] > 0 {
					diff = append(diff, f.moved[0]/f.n[0]-f.moved[1]/f.n[1])
				}
			}
			m, e := mean(diff)
			fmt.Fprintf(out, "Раз %v, зеркала слышат %v: сцен %d; роды сдвинулись у бывших в возврате с ним %.3f (%.0f), у остальных %.3f (%.0f); разница по сценам %.3f ± %.3f (%d)\n",
				raz, hear, len(scenes), moved[0]/n[0], n[0], moved[1]/n[1], n[1], m, e/math.Sqrt(float64(max(1, len(diff)))), len(diff))
			out.Flush()
		}
	}
}

func singBefore(out *bufio.Writer, c cfg) {
	for _, raz := range []float64{.034, .01, .0034} {
		k := c
		k.raz, k.lid, k.floors, k.maxAlive, k.mild = raz, 1, 0, 0, true
		k.acts = int(10 / raz)
		k, b := now15(k, true)
		pairs := func(w *world, z *sab) map[string]float64 { // число зеркала с каждым кругом наедине
			v := map[string]float64{}
			for _, h := range b.now {
				if h.m != w.car {
					continue
				}
				for _, t := range h.ts {
					if t.s.kind == matter {
						v[t.s.path] = chime([]tone{t, toneOf(w.raz, z, z.size)}).num[1]
					}
				}
			}
			return v
		}
		type look struct {
			act    int
			over   float64
			v      map[string]float64
			births map[string]int
		}
		seen := map[string][]look{}
		var won, n [2]float64 // круги, не рожавшие с тех пор; рожавшие
		step := max(1, int(.2/raz))
		k.each = func(w *world) {
			if w.since() < 3 || w.act%step != 0 {
				return
			}
			births := map[string]int{}
			for _, s := range w.kids {
				if s.kind == matter {
					births[s.path] = s.births
				}
			}
			for _, z := range w.kids {
				if z.kind != mirror || z.floor != 1 {
					continue
				}
				now, at := pairs(w, z), z.over()
				for _, old := range seen[z.path] {
					d := (old.over - at) / 2
					if math.Abs(d) < raz/2 || math.Abs(d) > .1 || at-2*math.Abs(d) <= -1 || at+2*math.Abs(d) >= 0 {
						continue
					}
					p := z.p // касание — только взгляд: зеркало ставится и тут же возвращается, ход не меняется
					z.p = p + d
					back := pairs(w, z)
					z.p = p - d
					away := pairs(w, z)
					z.p = p
					var far, near [2]float64
					var any [2]bool
					for q, x := range old.v {
						if _, ok := now[q]; !ok {
							continue
						}
						g := 1
						if births[q] == old.births[q] {
							g = 0
						}
						any[g] = true
						near[g] += math.Abs(back[q] - x)
						far[g] += math.Abs(away[q] - x)
					}
					for g := range 2 {
						if any[g] && near[g] != far[g] {
							n[g]++
							if near[g] < far[g] {
								won[g]++
							}
						}
					}
				}
				if len(seen[z.path]) < 12 {
					seen[z.path] = append(seen[z.path], look{w.act, at, now, births})
				}
			}
		}
		why := newWorld(k).run()
		fmt.Fprintf(out, "Раз %v (%.50s): приведённое к прежнему месту ближе к тогдашнему, чем отведённое в другую сторону: с кругами, не рожавшими с тех пор, — %.3f (%.0f); с рожавшими — %.3f (%.0f)\n",
			raz, why, won[0]/n[0], n[0], won[1]/n[1], n[1])
		out.Flush()
	}
}

// ─── п. 4 ───

// atomRazs — при каких Разах; для проверки замеченного — другие.
var atomRazs = []float64{.034, .01, .0034}

func atom15(out *bufio.Writer, c cfg) {
	if c.till == 0 {
		c.till = 24
	}
	for _, raz := range []float64{.034, .01, .0034} {
		for _, hear := range []bool{true, false} {
			k := c
			k.raz, k.lid, k.floors, k.maxAlive = raz, 1, 0, 0
			k.acts = int(k.till / raz)
			run := func(pin bool, at int, x float64) *atomRun {
				q := k
				q.pinned = pin
				if at > 0 {
					q.touch = map[int]float64{at: x}
				}
				if hear {
					r, _ := now15(q, true)
					return atomOnce(r)
				}
				return atomOnce(now9(q, keeping{}))
			}
			base := run(false, 0, 0)
			first, who := 0, ""
			for a := 1; first == 0 && a <= base.last; a++ {
				for p := range base.at[a] {
					first, who = a, p
				}
			}
			life := append([]int{first}, base.births[who]...)
			if len(life) < 5 {
				fmt.Fprintf(out, "Раз %v, зеркала слышат %v: у первой материи жизней меньше четырёх (%s)\n", raz, hear, base.why)
				continue
			}
			for when, name := range []string{"сразу после родов", "середина жизни", "перед родами"} {
				rs := make([]*atomRun, 8*4)
				at := make([]int, 8)
				for q := range at {
					a, b := life[q/2], life[q/2+1]
					at[q] = []int{a + 1 + q%2, (a+b)/2 + q%2, b - 1 - q%2}[when]
				}
				parallel(len(rs), func(i int) {
					x := raz
					if i%2 == 1 {
						x = -raz
					}
					rs[i] = run(i%4 > 1, at[i/4], x)
				})
				cuts := []float64{0, 2, 4, 8, 16, 1e9}
				var sum, n [2][5]float64
				stops := 0
				for _, r := range rs {
					if strings.HasPrefix(r.why, "ВСТАЛО") {
						stops++
					}
				}
				for q := range at {
					for pin := range 2 {
						b, v := rs[4*q+2*pin], rs[4*q+2*pin+1]
						for a := at[q] + 1; a <= min(b.last, v.last); a++ {
							x, ok := b.at[a][who]
							y, ok2 := v.at[a][who]
							if !ok || !ok2 {
								break
							}
							for g := range 5 {
								if t := float64(a-at[q]) * raz; t >= cuts[g] && t < cuts[g+1] {
									sum[pin][g] += abs(x.turn-y.turn) / raz
									n[pin][g]++
								}
							}
						}
					}
				}
				t := fmt.Sprintf("Раз %v, зеркала слышат %v, %s (остановок %d из %d); Б − В по отрезкам 0–2 2–4 4–8 8–16 дальше:", raz, hear, name, stops, len(rs))
				for pin, w := range []string{" свободное", "; закреплённое"} {
					t += w
					for g := range 5 {
						t += fmt.Sprintf(" %.2f", sum[pin][g]/n[pin][g])
					}
				}
				fmt.Fprintln(out, t)
				out.Flush()
			}
		}
	}
}
