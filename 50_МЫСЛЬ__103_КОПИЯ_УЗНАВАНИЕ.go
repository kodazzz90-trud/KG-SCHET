// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__103_КОПИЯ_УЗНАВАНИЕ.go — блок 18 почты, п. 1: узнаёт ли Нава то, что с ней уже было. Условия и числа — `50_МЫСЛЬ__99_ОТЧЁТ_НОЧЬ_3.md`, 18.1.
// Собирается вместе с `39`–`102`; правила ядра сейчас — ключ -firm абвм, третья связь — «в + все» (8.163, 8.164).
//
//	-mode "ветвь"         прогон, начатый с копии мира в середине, — тот же до знака
//	-mode "дежавю 18"     1А: касанием приведена к месту прежних родов перед самыми новыми родами
//	-mode "два места"     1Б: X и Y тронуты в свои роды, в одну сторону и в разные
//	-lid — сколько этажей; -till — актов · Раз; -scenes — сколько сцен
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"os"
	"runtime/pprof"
	"slices"
	"sort"
	"strings"
)

var nat20 = flag.String("nat", "", "блок 20: в ладу рождается и новое — «глубже» или «сумма»; пусто — как в ядре")

var scenes18 = flag.Int("scenes", 60, "`103`: сколько сцен")

func init() {
	modes["ветвь"] = branch18
	modes["дежавю 18"] = dejavu18
	modes["два места"] = twoPlaces
}

// clone — тот же мир с этого места, отдельной записью: c — его правила (со своей третьей связью).
func (w *world) clone(c cfg) *world {
	n := *w
	n.cfg = c
	n.links = slices.Clone(w.links)
	copyMap := func(m map[int]int) map[int]int {
		r := map[int]int{}
		for k, v := range m {
			r[k] = v
		}
		return r
	}
	n.floorAct, n.born, n.astray = copyMap(w.floorAct), copyMap(w.born), copyMap(w.astray)
	n.nowTurns, n.ownTurns, n.homes, n.baseMove, n.joinSpan = nil, nil, 0, nil, nil // только для отчёта
	as := map[*sab]*sab{nil: nil}
	one := func(s *sab) *sab {
		if s == nil {
			return nil
		}
		k := *s
		k.licks, k.parts, k.now = slices.Clone(s.licks), slices.Clone(s.parts), slices.Clone(s.now)
		k.song, k.self, k.fits = nil, s.self, slices.Clone(s.fits)
		as[s] = &k
		return &k
	}
	n.car = one(w.car)
	n.kids = make([]*sab, len(w.kids))
	for i, s := range w.kids {
		n.kids[i] = one(s)
	}
	for _, k := range n.kids {
		up, ok := as[k.up]
		if !ok {
			panic("копия мира: мать не найдена")
		}
		k.up = up
	}
	return &n
}

func (w *world) find(path string) *sab {
	for _, s := range w.kids {
		if s.path == path {
			return s
		}
	}
	return nil
}

// cfg18 — ядро сейчас; how: «в + все» — оба новых правила; «в» — без 8.164; «нет» — третья связь считается, но ничего не прибавляет.
func cfg18(c cfg, how string) (cfg, *kinBook) {
	if c.nat = *nat20; strings.HasSuffix(how, ", нат") { // блок 20
		how, c.nat = strings.TrimSuffix(how, ", нат"), "глубже"
	} else if strings.HasSuffix(how, ", нат сумма") {
		how, c.nat = strings.TrimSuffix(how, ", нат сумма"), "сумма"
	}
	mute := how == "нет"
	if mute {
		how = "в + все"
	}
	k, b := heard14(c, how)
	if mute {
		k.answer = nil
	}
	return k, b
}

func base18(c cfg, raz float64) cfg {
	if c.lid == 0 {
		c.lid = 3
	}
	if c.till == 0 {
		c.till = 12
	}
	c.raz, c.floors, c.maxAlive, c.mild = raz, 0, 0, true
	c.acts = int(c.till / raz)
	return c
}

func branch18(out *bufio.Writer, c cfg) {
	for _, raz := range []float64{.034, .01} {
		for _, how := range []string{"в + все", "в", "нет"} {
			k, _ := cfg18(base18(c, raz), how)
			k.acts /= 2
			line := func(w *world) string {
				t := ""
				for _, s := range w.kids {
					t += fmt.Sprintf("%s %v %v %v %d;", s.path, s.face, s.p, s.ground, s.births)
				}
				return t
			}
			var half *world
			k.each = func(w *world) {
				if w.act == k.acts/2 {
					q, _ := cfg18(base18(c, raz), how)
					q.acts = k.acts
					half = w.clone(q)
				}
			}
			a := newWorld(k)
			a.run()
			half.run()
			fmt.Fprintf(out, "Раз %v, «%s»: акт %d, вложенных %d; с середины — то же до знака: %v\n", raz, how, a.act, len(a.kids), line(a) == line(half))
			out.Flush()
		}
	}
}

// life18 — роды одной материи: акты, место её Г в них, место её в Наве.
type life18 struct {
	path string
	act  []int
	g    []float64
	size []float64 // величина в мере Навы
	sing []bool    // круг идёт
}

func lives18(k cfg, how string, floors int) map[string]*life18 {
	b, _ := cfg18(k, how)
	ls := map[string]*life18{}
	b.onDeliver = func(w *world, s *sab) {
		if s.kind != matter || s.floor > floors {
			return
		}
		l := ls[s.path]
		if l == nil {
			l = &life18{path: s.path}
			ls[s.path] = l
		}
		size := 1.0
		for m := s; m != nil; m = m.up {
			size *= m.size
		}
		l.act, l.g, l.size, l.sing = append(l.act, w.act), append(l.g, s.ground), append(l.size, size), append(l.sing, s.on > 0 && s.tempo > 0)
	}
	newWorld(b).run()
	return ls
}

func paths18(ls map[string]*life18) []string {
	ps := make([]string, 0, len(ls))
	for p := range ls {
		ps = append(ps, p)
	}
	sort.Strings(ps)
	return ps
}

// forks — копии мира в конце названных актов (одним прогоном).
func forks(k cfg, how string, acts map[int]bool) map[int]*world {
	b, _ := cfg18(k, how)
	last := 0
	for a := range acts {
		last = max(last, a)
	}
	b.acts = last
	res := map[int]*world{}
	b.each = func(w *world) {
		if acts[w.act] {
			res[w.act] = w.clone(w.cfg)
		}
	}
	newWorld(b).run()
	return res
}

func touch18(w *world, path string, x float64) bool {
	s := w.find(path)
	if s == nil || s.ground+2*x < w.raz || s.ground+2*x > 1-w.raz { // такого касания не бывает: увело бы Г за край или за равенство
		return false
	}
	if x != 0 {
		w.trade(s, x, 0) // принято целиком
	}
	return true
}

const soon = 3 // роды тронутой — в этот акт или не позже чем через столько

// ─── 1А ───

func dejavu18(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		k := base18(c, raz)
		window := int(.3 / raz)
		const how = "в + все"
		type scene struct {
			path  string
			t     int // акт новых родов
			n, to int // которые они; к месту каких приведена
			d     float64
		}
		var all []scene
		ls := lives18(k, how, 2)
		for _, p := range paths18(ls) {
			l := ls[p]
			for n := 3; n < len(l.act); n++ {
				if l.act[n]+window+soon+2 > k.acts {
					continue
				}
				for to := range n {
					d := (l.g[to] - l.g[n]) / 2
					if abs(d) < raz/2 || abs(d) > .1 {
						continue
					}
					all = append(all, scene{p, l.act[n], n + 1, to + 1, d})
				}
			}
		}
		found := len(all)
		all = some18(all, *scenes18)
		at := map[int]bool{}
		for _, s := range all {
			at[s.t-1] = true
		}
		ws := forks(k, how, at)
		type num struct {
			sum, n float64
			depth  int
			batch  int
			born   int
		}
		run := func(sc scene, x float64) (map[string]*num, float64, bool) {
			q, b := cfg18(k, how)
			q.acts = sc.t + soon + window + 2
			r := map[string]*num{}
			was, now, ok := 0, 0, false
			g := math.NaN()
			q.onDeliver = func(w *world, s *sab) {
				if s.path == sc.path && now == 0 {
					now, g = w.act, s.ground
				}
			}
			q.each = func(w *world) {
				if now == 0 || w.act < now+2 || w.act >= now+2+window {
					return
				}
				for _, h := range b.now {
					if h.m.path != sc.path || h.m.births != was+1 {
						continue
					}
					ok = true
					for _, v := range h.vs {
						e := r[v.s.path]
						if e == nil {
							e = &num{depth: v.back, batch: v.s.batch, born: v.s.born}
							r[v.s.path] = e
						}
						e.sum += v.num
						e.n++
					}
				}
			}
			w := ws[sc.t-1].clone(q)
			was = w.find(sc.path).births
			if !touch18(w, sc.path, x) {
				return nil, 0, false
			}
			why := w.run()
			return r, g, ok && now <= sc.t+soon && strings.Contains(why, "предел")
		}
		type res struct {
			ok             bool
			chance, wide   float64 // по случаю: среди детей; среди всех внутри
			win, first     [2]bool // свой ребёнок первый среди детей; среди всех внутри
			who            [2]int  // этаж того, кто отозвался сильнее всех
			mine, rest     [2]float64
			g, gTo, gOther float64
			lead           [2]float64
		}
		rs := make([]res, len(all))
		parallel(len(all), func(i int) {
			sc := all[i]
			zero, _, ok := run(sc, 0)
			if !ok {
				return
			}
			r := &rs[i]
			r.gTo = ls[sc.path].g[sc.to-1]
			var sum, his, kids float64
			for _, e := range zero {
				if e.depth == 0 || e.born >= sc.t {
					continue
				}
				sum++
				if e.depth == 1 {
					kids++
					if e.batch == sc.to {
						his++
					}
				}
			}
			if his == 0 || his == kids {
				return
			}
			r.chance, r.wide = his/kids, his/sum
			for j, x := range []float64{sc.d, -sc.d} {
				got, g, ok := run(sc, x)
				if !ok {
					return
				}
				if j == 0 {
					r.g = g
				} else {
					r.gOther = g
				}
				ps := make([]string, 0, len(zero))
				for p := range zero {
					ps = append(ps, p)
				}
				sort.Strings(ps)
				bestKid, best := math.Inf(-1), math.Inf(-1)
				for _, p := range ps {
					a, b := zero[p], got[p]
					if b == nil || a.born >= sc.t {
						continue
					}
					d := b.sum/b.n - a.sum/a.n
					if a.depth == 0 {
						r.lead[j] = d
						continue
					}
					own := a.depth == 1 && a.batch == sc.to
					if a.depth == 1 && d > bestKid {
						bestKid, r.win[j] = d, own
					}
					if d > best {
						best, r.first[j], r.who[j] = d, own, a.depth
					}
					if own {
						r.mine[j] += d / his
					} else if a.depth == 1 {
						r.rest[j] += d / (kids - his)
					}
				}
			}
			r.ok = true
		})
		var n, chance, vary, wide, varyW, near, off float64
		var win, first [2]float64
		var who [2]map[int]int
		who[0], who[1] = map[int]int{}, map[int]int{}
		var mine, rest, lead [2][]float64
		for _, r := range rs {
			if !r.ok {
				continue
			}
			n++
			chance, vary = chance+r.chance, vary+r.chance*(1-r.chance)
			wide, varyW = wide+r.wide, varyW+r.wide*(1-r.wide)
			near += abs(r.g-r.gTo) / raz
			off += abs(r.gOther-r.gTo) / raz
			for j := range 2 {
				if r.win[j] {
					win[j]++
				}
				if r.first[j] {
					first[j]++
				}
				who[j][r.who[j]]++
				mine[j], rest[j], lead[j] = append(mine[j], r.mine[j]), append(rest[j], r.rest[j]), append(lead[j], r.lead[j])
			}
		}
		fmt.Fprintf(out, "Раз %v: сцен %.0f из %d взятых, найдено %d; место в роды от прежнего — %.2f Раза, при касании в другую сторону — %.2f\n", raz, n, len(all), found, near/n, off/n)
		for j, t := range []string{"к прежнему месту", "в другую сторону"} {
			fmt.Fprintf(out, "  %s: ребёнок тех родов первый среди детей — %.0f, по случаю %.1f ± %.1f; первый среди всех внутри — %.0f, по случаю %.1f ± %.1f; кто первый, по этажам вниз: %v; число согласия матери %s; тех детей %s; прочих детей %s\n",
				t, win[j], chance, math.Sqrt(vary), first[j], wide, math.Sqrt(varyW), who[j], pm(lead[j]), pm(mine[j]), pm(rest[j]))
		}
		out.Flush()
	}
}

func pm(x []float64) string {
	m, sd := mean(x)
	return fmt.Sprintf("%+.5f ± %.5f", m, sd/math.Sqrt(float64(max(1, len(x)))))
}

func some18[T any](all []T, n int) []T { // [Г, только для счёта] каждая n-я, без выбора
	if len(all) <= n {
		return all
	}
	var some []T
	for i := range n {
		some = append(some, all[i*len(all)/n])
	}
	return some
}

// razs18 — 0,034 и 0,01; с ключом -raz иным — только он.
func razs18(c cfg) []float64 {
	if c.raz != .01 {
		return []float64{c.raz}
	}
	return []float64{.034, .01}
}

// ─── 1Б ───

var hows18 = flag.String("hows", "в + все|в|нет", "`103`: как слышат")

var far18 = flag.Bool("far", false, "`103`: пары, у которых темпы дальше всех")

// near23 — блок 23, п. 1: близость до касания мерится Разами, как и само касание.
var near23 = flag.Float64("near", 0, "`103`: только пары, стоящие до касания не дальше стольких Разов")

var kin18 = flag.String("kin", "чужие", "`103`: Y — «чужие», «внук»")

func twoPlaces(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		k := base18(c, raz)
		window := int(.2 / raz)
		type scene struct {
			x, y       string
			t1, t2, t3 int
			gap        float64 // разница мест, где взяты ритмы, в Разах
		}
		for _, how := range strings.Split(*hows18, "|") {
			ls := lives18(k, how, 3)
			ps := paths18(ls)
			top := func(p string) string {
				a := strings.SplitN(strings.TrimPrefix(p, "/"), "/", 2)
				return a[0]
			}
			var all []scene
			for _, p := range ps {
				x := ls[p]
				for i := 0; i+1 < len(x.act); i++ {
					best := scene{gap: math.Inf(1)}
					for _, q := range ps {
						kin := strings.HasPrefix(q, p+"/") && strings.Count(q, "/") == strings.Count(p, "/")+2
						if *kin18 == "внук" && !kin || *kin18 == "чужие" && top(p) == top(q) {
							continue
						}
						y := ls[q]
						for j, t2 := range y.act {
							if t2 <= x.act[i]+soon+1 || t2+soon+2+window >= x.act[i+1] || x.act[i+1]+window > k.acts {
								continue
							}
							if r := y.size[j] / x.size[i]; *kin18 == "чужие" && (r < .5 || r > 2) {
								continue
							}
							if !x.sing[i] || !y.sing[j] {
								continue
							}
							if d := abs(x.g[i]-y.g[j]) / raz; best.x == "" || (d > best.gap) == *far18 {
								best = scene{p, q, x.act[i], t2, x.act[i+1], d}
							}
						}
						if *kin18 == "внук" && best.x != "" { // внуков мало: каждый — своя сцена
							all, best = append(all, best), scene{gap: math.Inf(1)}
						}
					}
					if best.x != "" {
						all = append(all, best)
					}
				}
			}
			found := len(all)
			sort.SliceStable(all, func(i, j int) bool { return all[i].gap < all[j].gap })
			if *far18 {
				slices.Reverse(all)
			}
			if *near23 > 0 {
				all = slices.DeleteFunc(all, func(s scene) bool { return s.gap > *near23 })
				found = len(all)
				all = some18(all, *scenes18) // все близкие, без предпочтения самых близких
			}
			all = all[:min(len(all), *scenes18)] // темпы ближе всех; с ключом -far — дальше всех
			at := map[int]bool{}
			gaps := []float64{}
			for _, s := range all {
				at[s.t1-1] = true
				gaps = append(gaps, s.gap)
			}
			ws := forks(k, how, at)
			const looks = 11
			names := [looks]string{10: "то же, всё вместе, но слушать нынешним весом (квадрат)", 9: "сходство структур (блок 21)", 0: "число согласия там, где слышны оба", "число согласия, всё вместе", "прибавка за окно, в Разах", "Пр в конце окна, в Разах", "следующие роды, акты · Раз", "близость темпов, в Разах", "число двоих наедине", "то же среди всех, если бы весили поровну", "доля Y среди прочих голосов"}
			run := func(sc scene, dx, dy float64) (r [looks]float64, ok bool) {
				q, b := cfg18(k, how)
				q.acts = sc.t2 - 1
				if *near23 > 0 {
					b.look = sc.x
				}
				w := ws[sc.t1-1].clone(q)
				born := map[string]int{}
				q.onDeliver = func(w *world, s *sab) {
					if s.path == sc.x || s.path == sc.y {
						if born[s.path] == 0 || w.act < sc.t2 && s.path == sc.x {
							born[s.path] = w.act
						} else if s.path == sc.x && born["ещё"] == 0 {
							born["ещё"] = w.act
						}
					}
				}
				n, from := 0.0, sc.t2+soon+1
				q.each = func(w *world) {
					if w.act < from || w.act >= from+window || born["ещё"] > 0 {
						return
					}
					n++
					for _, h := range b.now {
						var mine, both float64
						hearsY, hearsX := false, false
						for _, v := range h.vs {
							if v.s.path == sc.x {
								mine, hearsX = v.num, true
							}
							hearsY = hearsY || v.s.path == sc.y
						}
						if !hearsX {
							continue
						}
						if hearsY {
							both = mine
							// не правило, а поиск места обрыва: тот же хор, где все весят поровну, и сколько в нём голоса Y
							rs, one, all, hisX, hisY, at := []*sab{}, []float64{}, 0.0, 0.0, 0.0, 0
							for _, v := range h.vs {
								a := v.size * (1 - v.s.had()) * v.s.fade
								e := weigh21(a * a * v.s.self0)
								all += e
								switch v.s.path {
								case sc.x:
									hisX, at = e, len(rs)
								case sc.y:
									hisY = e
								}
								rs, one = append(rs, v.s), append(one, 1)
							}
							if w.act == from {
								r[7] += ownNumber(rs, one, true)[at] * float64(window)
							}
							r[8] += hisY / (all - hisX)
						}
						if *near23 > 0 { // блок 23: те же сцены, тот же хор — нынешним весом
							for _, v := range h.vs {
								if v.s.path != sc.x {
									continue
								}
								if *lad21 == "" && abs(v.usual-mine) > 1e-9 {
									panic(fmt.Sprintf("нынешний вес: %v, а в ходе — %v", v.usual, mine))
								}
								r[10] += v.usual
							}
						}
						r[0] += both
						r[1] += mine
						if how != "нет" {
							r[2] += abs((h.m.all/(1+h.m.S) - w.voice(h.m)) * mine)
						}
					}
					// шаги, на которых узнавание может оборваться: темпы сблизились? двое наедине слышнее?
					if a, b := w.find(sc.x), w.find(sc.y); a != nil && b != nil && a.tempo > 0 && b.tempo > 0 {
						r[5] -= abs(a.tempo-b.tempo) / raz / raz
						a.curve()
						b.curve()
						p := ownNumber([]*sab{a, b}, []float64{1, 1}, true)
						r[6] += p[0]
						if t := w.act - from; t == 0 || t == window/2 || t == window-1 { // `109`: внутри обоих не меньше двух кругов
							x, y := struct21(w, a, ""), struct21(w, b, "")
							if len(x) < 2 || len(y) < 2 {
								r[9] = math.NaN()
							} else {
								r[9] += alike21(x, y) / 3
							}
						}
					}
					if s := w.find(sc.x); s != nil && w.act == from+window-1 {
						r[3] = s.face / raz
					}
				}
				w.cfg = q
				if !touch18(w, sc.x, dx) {
					return r, false
				}
				w.run()
				if w.act != sc.t2-1 || born[sc.x] == 0 || born[sc.x] > sc.t1+soon {
					return r, false
				}
				born[sc.y] = 0
				if !touch18(w, sc.y, dy) {
					return r, false
				}
				w.acts = sc.t3 + window
				old := w.each
				w.each = func(w *world) {
					old(w)
					if born["ещё"] > 0 {
						halt("родил снова")
					}
				}
				w.run()
				if born["ещё"] == 0 || n < float64(window) || born[sc.y] == 0 || born[sc.y] > sc.t2+soon {
					return r, false
				}
				r[0], r[1], r[5], r[6], r[7], r[8] = r[0]/n, r[1]/n, r[5]/n, r[6]/n, r[7]/n, r[8]/n
				r[10] /= n
				r[4] = float64(born["ещё"]) * raz
				return r, true
			}
			type res struct {
				ok     bool
				known  [looks]float64 // узнавание
				effect [looks]float64 // насколько вообще отозвался на касание Y, по модулю
			}
			rs := make([]res, len(all))
			parallel(len(all), func(i int) {
				for _, dx := range []float64{raz, -raz} {
					still, ok := run(all[i], dx, 0)
					if !ok {
						return
					}
					for _, dy := range []float64{raz, -raz} {
						got, ok := run(all[i], dx, dy)
						if !ok {
							return
						}
						for l := range looks {
							d := got[l] - still[l]
							rs[i].effect[l] += abs(d) / 4
							if dx != dy {
								d = -d
							}
							rs[i].known[l] += d
						}
					}
				}
				rs[i].ok = true
			})
			n := 0
			var known, effect [looks][]float64
			for _, r := range rs {
				if !r.ok {
					continue
				}
				n++
				for l := range looks {
					if math.IsNaN(r.known[l]) {
						continue
					}
					known[l], effect[l] = append(known[l], r.known[l]), append(effect[l], r.effect[l])
				}
			}
			gapM, _ := mean(gaps)
			fmt.Fprintf(out, "Раз %v, «%s», Y — %s: сцен %d из %d взятых, найдено %d; разница мест, где взяты ритмы, — %.2f Раза в среднем, у дальней пары %.2f\n", raz, how, *kin18, n, len(all), found, gapM, append(gaps, 0)[max(0, len(gaps)-1)])
			if *near23 > 0 { // сцены одной материи — одна: не держится ли всё на немногих
				for _, l := range []int{1, 10} {
					for name, key := range map[string]func(scene) string{"X": func(s scene) string { return s.x }, "парам ветвей": func(s scene) string { return top(s.x) + "–" + top(s.y) }} {
						by := map[string][]float64{}
						for i, r := range rs {
							if r.ok {
								by[key(all[i])] = append(by[key(all[i])], r.known[l])
							}
						}
						var ms []float64
						up := 0
						for _, x := range by {
							m, _ := mean(x)
							ms = append(ms, m)
							if m > 0 {
								up++
							}
						}
						m, sd := mean(ms)
						se := sd / math.Sqrt(float64(max(1, len(ms))))
						fmt.Fprintf(out, "  %s — средние по %s: их %d, больше нуля у %d, %+.3g ± %.2g (%+.1f погрешности)\n", names[l], name, len(ms), up, m, se, m/se)
					}
				}
			}
			for l := range looks {
				m, sd := mean(known[l])
				se := sd / math.Sqrt(float64(max(1, len(known[l]))))
				e, _ := mean(effect[l])
				up, down := 0, 0
				for _, x := range known[l] {
					if x > 0 {
						up++
					} else if x < 0 {
						down++
					}
				}
				fmt.Fprintf(out, "  %s: узнавание %+.3g ± %.2g (%+.1f погрешности), больше нуля у %d, меньше у %d; весь отклик на касание Y %.3g\n", names[l], m, se, m/se, up, down, e)
			}
			out.Flush()
		}
	}
}

func init() { modes["время"] = time18 }

// time18 — на что уходит время: один прогон без сцен.
func time18(out *bufio.Writer, c cfg) {
	k, _ := cfg18(base18(c, c.raz), "в + все")
	if f, err := os.Create("prof"); err == nil {
		pprof.StartCPUProfile(f)
		defer pprof.StopCPUProfile()
	}
	w := newWorld(k)
	w.run()
	n := 0
	for _, s := range w.kids {
		if s.on > 0 && s.tempo > 0 {
			n++
		}
	}
	fmt.Fprintf(out, "акт %d, вложенных %d, с кругом %d\n", w.act, len(w.kids), n)
}

func init() { modes["встаёт"] = stops18 }

// stops18 — где встаёт копия, если жить дальше: чтения третьей связи — ключ -hows, глубина — ключ -lid.
func stops18(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		hows := strings.Split(*hows18, "|")
		text := make([]string, len(hows))
		parallel(len(hows), func(i int) {
			k, _ := cfg18(base18(c, raz), hows[i])
			w := newWorld(k)
			why := w.run()
			text[i] = fmt.Sprintf("Раз %v, «%s», этажей %d: акт %d, вложенных %d — %s", raz, hows[i], k.lid, w.act, len(w.kids), why)
		})
		for _, t := range text {
			fmt.Fprintln(out, t)
		}
		out.Flush()
	}
}
