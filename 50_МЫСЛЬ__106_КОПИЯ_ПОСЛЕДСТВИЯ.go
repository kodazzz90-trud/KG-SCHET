// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__106_КОПИЯ_ПОСЛЕДСТВИЯ.go — блок 19 почты: что происходит после резонанса. Условия и числа — `50_МЫСЛЬ__99_ОТЧЁТ_НОЧЬ_3.md`, 19.
// Собирается вместе с `39`–`104`; правила ядра сейчас — ключ -firm абвм.
//
//	-mode "последствие"   19.1: X с прибавкой и без неё; та же добавка чужому
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"sort"
	"strings"
)

func init() { modes["последствие"] = after19 }

var tail19 = flag.Float64("tail", 4, "`106`: сколько жить после копии, акты · Раз; строки о большем сроке тогда неполны")

// child19 — ребёнок в миг рождения: место, где взят ритм, и рисунок круга.
type child19 struct {
	place float64
	draw  []float64
}

// turn19 — один прогон от копии мира: когда рожали все и каким вышел ребёнок того, за кем смотрят.
type turn19 struct {
	births map[string][]int
	kids   map[string]child19
	first  int // ближайшие роды того, за кем смотрят
	got    []float64
	ok     bool
}

// life19 — одна жизнь материи: от родов до родов; число согласия у матери в начале.
type life19 struct {
	path      string
	from, to  int
	size, num float64
	sings     bool
}

func (l *life19) floor() int { return strings.Count(l.path, "/") }

func after19(out *bufio.Writer, c cfg) {
	for _, raz := range three18(c) {
		k := base18(c, raz)
		tail := int(*tail19 / raz)
		type life = life19
		// Один прогон ради сцен: жизни материй и число согласия у матери в начале каждой.
		var lives []*life
		now := map[string]*life{}
		q, b := cfg18(k, "в + все")
		q.onDeliver = func(w *world, s *sab) {
			if s.kind != matter {
				return
			}
			if l := now[s.path]; l != nil {
				l.to = w.act
				lives = append(lives, l)
			}
			now[s.path] = &life{path: s.path, from: w.act, size: size18(s)}
		}
		var side [2][2]float64 // дети пространства, дети материи: к Г, к Пр
		b.gave = func(w *world, m, s *sab, a, num float64) {
			j := 1
			if s.up == w.car {
				j = 0
			}
			if a > 0 {
				side[j][0] += a
			} else {
				side[j][1] -= a
			}
		}
		q.each = func(w *world) {
			for _, h := range b.now {
				for _, v := range h.vs {
					if l := now[v.s.path]; l != nil && v.s.up == h.m && w.act == l.from+2 {
						l.num, l.sings = v.num, true
					}
				}
			}
		}
		newWorld(q).run()
		var all []*life
		for _, l := range lives {
			if l.sings && l.to > l.from+4 && l.from+2+tail < k.acts && strings.Count(l.path, "/") < max(2, c.lid) {
				all = append(all, l)
			}
		}
		sort.SliceStable(all, func(i, j int) bool { return all[i].num < all[j].num })
		low, high := all[:len(all)/4], all[len(all)-len(all)/4:]
		type scene struct {
			x, y *life19
		}
		var scenes []scene
		for _, x := range high {
			var y *life
			far := func(l *life) float64 { // насколько несхожи величиной и сроком жизни
				return abs(math.Log(l.size/x.size)) + abs(math.Log(float64(l.to-l.from)/float64(x.to-x.from)))
			}
			for _, l := range low {
				r := l.size / x.size
				if l.path == x.path || r < .5 || r > 2 || l.floor() != x.floor() {
					continue
				}
				if y == nil || far(l) < far(y) {
					y = l
				}
			}
			if y != nil {
				scenes = append(scenes, scene{x, y})
			}
		}
		found := len(scenes)
		scenes = some18(scenes, *scenes18)
		at := map[int]bool{}
		for _, s := range scenes {
			at[s.x.from+2], at[s.y.from+2] = true, true
		}
		ws := forks(k, "в + все", at)
		// run — за кем смотреть, от начала его жизни; deaf: до него прибавка не доходит; more: добавка ему, акт за актом.
		run := func(l *life, deaf bool, more []float64) *turn19 {
			watch, t := l.path, l.from+2
			q, b := cfg18(k, "в + все")
			q.acts = t + tail
			r := &turn19{births: map[string][]int{}, kids: map[string]child19{}}
			if deaf {
				b.deaf = func(w *world, s *sab) bool { return r.first == 0 && s.path == watch }
			}
			sum := 0.0
			b.gave = func(w *world, m, s *sab, a, num float64) {
				if r.first == 0 && s.path == watch {
					sum += a
				}
			}
			old := q.answer
			q.answer = func(w *world) {
				sum = 0
				old(w)
				if r.first == 0 {
					r.got = append(r.got, sum-w.find(watch).extra) // блок 20: и новое от лада — в ту же добавку; плюс — к глубине
					if i := w.act - t - 1; i >= 0 && i < len(more) {
						give(w.find(watch), more[i])
					}
				}
			}
			q.onDeliver = func(w *world, s *sab) {
				r.births[s.path] = append(r.births[s.path], w.act)
				if s.path == watch && r.first == 0 {
					r.first = w.act
				}
			}
			q.each = func(w *world) {
				if r.first != w.act {
					return
				}
				for _, s := range w.kids {
					if s.up.path == watch && s.born == w.act && s.on > 0 && s.up != w.car {
						r.kids[s.path] = child19{s.stand, drawn(s)}
					}
				}
			}
			why := ws[t].clone(q).run()
			r.ok = r.first > 0 && strings.Contains(why, "предел")
			return r
		}
		type res struct {
			ok                 bool
			shift, place, draw [2]float64 // X без прибавки; чужой с добавкой
			later              [2]float64 // с прибавкой позже (плюс) или раньше, чем без неё
			kids               [2]float64
			moved, there       [2][3][4]float64 // чей прогон; срок; кто: предки, дети, братья, чужие
			got                float64
		}
		rs := make([]res, len(scenes))
		parallel(len(scenes), func(i int) {
			sc := scenes[i]
			is := run(sc.x, false, nil)
			if !is.ok {
				return
			}
			calm := run(sc.y, false, nil) // тот же ход, но смотрят за Y от начала его жизни
			mute := run(sc.x, true, nil)
			more := run(sc.y, false, is.got)
			if !calm.ok || !mute.ok || !more.ok {
				return
			}
			r := &rs[i]
			for _, a := range is.got {
				r.got += abs(a) / raz
			}
			for j, p := range [2][2]*turn19{{mute, is}, {more, calm}} {
				r.shift[j] = abs(float64(p[0].first-p[1].first)) * raz
				r.later[j] = float64(p[1].first-p[0].first) * raz
				if j == 1 {
					r.later[j] = -r.later[j]
				}
				for path, kid := range p[1].kids {
					if twin, ok := p[0].kids[path]; ok {
						r.kids[j]++
						r.place[j] += abs(kid.place-twin.place) / raz
						r.draw[j] += 1 - fits18(kid.draw, twin.draw)
					}
				}
				if r.kids[j] == 0 {
					return
				}
				r.place[j] /= r.kids[j]
				r.draw[j] /= r.kids[j]
				who, from := sc.x.path, sc.x.from+2
				if j == 1 {
					who, from = sc.y.path, sc.y.from+2
				}
				for h, span := range []float64{1, 2, 4} {
					end := from + int(span/raz)
					cut := func(a []int) string {
						t := ""
						for _, x := range a {
							if x <= end {
								t += fmt.Sprint(x, " ")
							}
						}
						return t
					}
					for path, a := range p[1].births {
						if path == who || path == "" || cut(a) == "" {
							continue
						}
						kin := 3
						switch {
						case strings.HasPrefix(who, path+"/"):
							kin = 0
						case strings.HasPrefix(path, who+"/"):
							kin = 1
						case path[:strings.LastIndex(path, "/")+1] == who[:strings.LastIndex(who, "/")+1]:
							kin = 2
						}
						r.there[j][h][kin]++
						if cut(a) != cut(p[0].births[path]) {
							r.moved[j][h][kin]++
						}
					}
				}
			}
			r.ok = true
		})
		n := 0
		var shift, place, draw, later [2][]float64
		var more [3][]float64
		var moved, there [2][3][4]float64
		var got []float64
		for _, r := range rs {
			if !r.ok {
				continue
			}
			n++
			got = append(got, r.got)
			for j := range 2 {
				later[j] = append(later[j], r.later[j])
				shift[j], place[j], draw[j] = append(shift[j], r.shift[j]), append(place[j], r.place[j]), append(draw[j], r.draw[j])
				for h := range 3 {
					for q := range 4 {
						moved[j][h][q] += r.moved[j][h][q]
						there[j][h][q] += r.there[j][h][q]
					}
				}
			}
			more[0], more[1], more[2] = append(more[0], r.shift[0]-r.shift[1]), append(more[1], r.place[0]-r.place[1]), append(more[2], r.draw[0]-r.draw[1])
		}
		g, _ := mean(got)
		fmt.Fprintf(out, "Раз %v: сцен %d из %d взятых, найдено %d; прибавка за жизнь — %.3f Раза\n", raz, n, len(scenes), found, g)
		for j, t := range []string{"согласный без прибавки", "чужой с той же добавкой"} {
			fmt.Fprintf(out, "  %s: роды сдвинулись на %s (акты · Раз), прибавка их отодвинула на %s; ребёнок: место на %s Раза, рисунок круга на %s\n", t, pm(shift[j]), pm(later[j]), pm(place[j]), pm(draw[j]))
			for h, span := range []int{1, 2, 4} {
				fmt.Fprintf(out, "    через %d: рожали иначе — предки %.0f из %.0f, дети %.0f из %.0f, братья %.0f из %.0f, чужие %.0f из %.0f\n", span,
					moved[j][h][0], there[j][h][0], moved[j][h][1], there[j][h][1], moved[j][h][2], there[j][h][2], moved[j][h][3], there[j][h][3])
			}
		}
		fmt.Fprintf(out, "  согласный больше чужого: роды на %s, место на %s, рисунок на %s\n", pm(more[0]), pm(more[1]), pm(more[2]))
		for j, t := range []string{"дети пространства", "дети материи и глубже"} {
			fmt.Fprintf(out, "  прибавка, %s: к глубине %.3f, к пред-распаду %.3f\n", t, side[j][0]/(side[j][0]+side[j][1]), side[j][1]/(side[j][0]+side[j][1]))
		}
		out.Flush()
	}
}

func init() {
	modes["запись"] = wrote19
	modes["на родах матери"] = closer19
}

// ─── 19.2 ───

func wrote19(out *bufio.Writer, c cfg) {
	marks := []string{"ППЗЗ", "ПЗПЗ", "ПЗЗП", "ЗППЗ", "ЗПЗП", "ЗЗПП"}
	for _, raz := range razs18(c) {
		k := base18(c, raz)
		ls := lives18(k, "в + все", 2)
		type scene struct {
			path     string
			n        int
			from, to int
		}
		var scenes []scene
		for _, p := range paths18(ls) {
			l := ls[p]
			for n := 1; n+1 < len(l.act); n++ {
				if l.act[n+1]-l.act[n] >= int(.34/raz) && l.act[n+1]+int(.3/raz) < k.acts {
					scenes = append(scenes, scene{p, n + 2, l.act[n], l.act[n+1]})
					break
				}
			}
		}
		found := len(scenes)
		scenes = some18(scenes, *scenes18)
		at := map[int]bool{}
		for _, s := range scenes {
			at[s.from] = true
		}
		ws := forks(k, "в + все", at)
		type print struct {
			draw       []float64
			place, num float64
			ok         bool
		}
		run := func(sc scene, mark string) (r print) {
			q, b := cfg18(k, "в + все")
			look := max(3, int(.1/raz))
			q.acts = sc.to + soon + look + 1
			child := fmt.Sprintf("%s/%d+1", sc.path, sc.n)
			var sides []rune
			if mark != "" {
				sides = []rune(mark)
			}
			failed := false
			n := 0.0
			q.each = func(w *world) {
				for i, s := range sides {
					if w.act == sc.from+int(math.Round(float64(sc.to-sc.from)*float64(i+1)/5)) {
						x := raz
						if s == 'З' {
							x = -x
						}
						failed = failed || !touch18(w, sc.path, x)
					}
				}
				if r.draw == nil {
					if s := w.find(child); s != nil && s.on > 0 {
						r.draw, r.place = drawn(s), s.stand
					}
				}
				for _, h := range b.now {
					if h.m.path != sc.path || n >= float64(look) {
						continue
					}
					for _, v := range h.vs {
						if v.s.path == child {
							r.num += v.num
							n++
						}
					}
				}
			}
			ws[sc.from].clone(q).run()
			r.num /= n
			r.ok = !failed && r.draw != nil && n == float64(look)
			return
		}
		type row struct {
			ok   bool
			look [6][3][]float64 // рисунок круга, ритм, число — против двойника без касаний
		}
		rs := make([]row, len(scenes))
		parallel(len(scenes), func(i int) {
			calm := run(scenes[i], "")
			if !calm.ok {
				return
			}
			for j, m := range marks {
				p := run(scenes[i], m)
				if !p.ok {
					return
				}
				d := make([]float64, len(p.draw))
				for q := range d {
					d[q] = p.draw[q] - calm.draw[q]
				}
				rs[i].look[j] = [3][]float64{d, {(p.place - calm.place) / raz}, {p.num - calm.num}}
			}
			rs[i].ok = true
		})
		var good []row
		for _, r := range rs {
			if r.ok {
				good = append(good, r)
			}
		}
		fmt.Fprintf(out, "Раз %v: матерей %d из %d взятых, найдено %d; случайно — 0.167\n", raz, len(good), len(scenes), found)
		for l, name := range []string{"рисунок круга", "ритм", "число согласия"} {
			var hit []float64
			size := 0.0
			for i, r := range good {
				h := 0.0
				for j := range marks {
					best, near := -1, math.Inf(1)
					for m := range marks {
						d := 0.0
						for q := range r.look[j][l] {
							mid := 0.0
							for o, other := range good {
								if o != i {
									mid += other.look[m][l][q] / float64(len(good)-1)
								}
							}
							x := r.look[j][l][q] - mid
							d += x * x
						}
						if d < near {
							best, near = m, d
						}
					}
					if best == j {
						h += 1. / float64(len(marks))
					}
					for _, x := range r.look[j][l] {
						size += x * x / float64(len(r.look[j][l])*len(marks)*len(good))
					}
				}
				hit = append(hit, h)
			}
			m, sd := mean(hit)
			se := sd / math.Sqrt(float64(max(1, len(hit))))
			fmt.Fprintf(out, "  %s: угадано %.3f ± %.3f (%+.1f погрешности сверх случайного); сам сдвиг от касаний %.4f\n", name, m, se, (m-1./6)/se, math.Sqrt(size))
		}
		for j, m := range marks {
			var x []float64
			for _, r := range good {
				x = append(x, r.look[j][1][0])
			}
			fmt.Fprintf(out, "    %s: место, где взят ритм, сдвинуто на %s Раза\n", m, pm(x))
		}
		out.Flush()
	}
}

// ─── 19.3 ───

func closer19(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		k, _ := cfg18(base18(c, raz), "в + все")
		type pair struct {
			m      string
			a, b   *sab
			na, nb int // сколько раз [Г, счёт] рожали к этим родам матери
			num    float64
			r0, g0 float64
			r1, g1 float64
			doneA  [2]float64
			doneB  [2]float64
			gotA   bool
			gotB   bool
		}
		var open, all []*pair
		mother := map[string]bool{}
		last := map[*sab]int{}
		k.onDeliver = func(w *world, s *sab) { mother[s.path] = true }
		k.each = func(w *world) {
			var still []*pair
			for _, p := range open {
				if !p.gotA && p.a.births > p.na {
					p.gotA, p.doneA = true, [2]float64{p.a.stand, p.a.ground}
				}
				if !p.gotB && p.b.births > p.nb {
					p.gotB, p.doneB = true, [2]float64{p.b.stand, p.b.ground}
				}
				if p.gotA && p.gotB {
					p.r1, p.g1 = abs(p.doneA[0]-p.doneB[0])/raz, abs(p.doneA[1]-p.doneB[1])/raz
					all = append(all, p)
				} else {
					still = append(still, p)
				}
			}
			open = still
			kids := map[*sab][]*sab{}
			for _, s := range w.kids {
				if s.kind == matter && s.on > 0 && s.tempo > 0 && !s.gone && s.born < w.act && last[s] == s.births && mother[s.up.path] {
					s.curve()
					kids[s.up] = append(kids[s.up], s)
				}
				last[s] = s.births
			}
			for _, m := range append([]*sab{w.car}, w.kids...) {
				for i, a := range kids[m] {
					for _, b := range kids[m][:i] {
						n := ownNumber([]*sab{a, b}, []float64{1, 1}, true)
						open = append(open, &pair{m: m.path, a: a, b: b, na: a.births, nb: b.births, num: max(n[0], n[1]),
							r0: abs(a.stand-b.stand) / raz, g0: abs(a.ground-b.ground) / raz})
					}
				}
			}
			clear(mother)
		}
		why := newWorld(k).run()
		sort.SliceStable(all, func(i, j int) bool { return all[i].r0 < all[j].r0 })
		type score struct{ r, g, n float64 }
		by := map[string]*score{}
		var gap [2]float64
		blocks := 0.0
		for i := 0; i+8 <= len(all); i += 8 {
			bl := append([]*pair(nil), all[i:i+8]...)
			var mr, mg float64
			for _, p := range bl {
				mr, mg = mr+(p.r0-p.r1)/8, mg+(p.g0-p.g1)/8
			}
			sort.SliceStable(bl, func(i, j int) bool { return bl[i].num < bl[j].num })
			blocks++
			for q, s := range map[int]float64{0: -1, 1: -1, 6: 1, 7: 1} {
				p := bl[q]
				e := by[p.m]
				if e == nil {
					e = &score{}
					by[p.m] = e
				}
				e.r, e.g, e.n = e.r+2*s*(p.r0-p.r1-mr), e.g+2*s*(p.g0-p.g1-mg), e.n+1
				if s > 0 {
					gap[1] += p.num / 2
				} else {
					gap[0] += p.num / 2
				}
			}
		}
		var r, g []float64
		for _, p := range sorted18(by) {
			r, g = append(r, by[p].r/by[p].n), append(g, by[p].g/by[p].n)
		}
		out.WriteString(fmt.Sprintf("Раз %v (%s): пар %d, матерей %d; число у согласных %.3f, у несогласных %.3f; согласные сошлись больше: место, где взят ритм, на %s Раза; место Г на %s Раза\n",
			raz, why, len(all), len(by), gap[1]/blocks, gap[0]/blocks, pm(r), pm(g)))
		out.Flush()
	}
}
