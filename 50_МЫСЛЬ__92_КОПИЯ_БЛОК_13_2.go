// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__92_КОПИЯ_БЛОК_13_2.go — блок 13 почты, п. 2–5: счёт на копии. Условия и числа — `50_МЫСЛЬ__66_ОТЧЁТ_ДЕНЬ_2.md`, 13.2–13.5.
// Собирается вместе с `39`–`89`; правило блока 12 — ключ -firm.
//
//	-mode "своя история"     п. 2: раннее, среднее и позднее касание; 160 проб на клетку
//	-mode порог              п. 3: роды далеко за порогом, три чтения
//	-mode вспоминание        п. 4: согласие пар «мать — ребёнок» и отношение ритмов; уходит ли и возвращается; ровнее ли сумма
//	-mode "вспоминание без родов"  то же, скачки — только в тихие акты
//	-mode узнавание          п. 4: мать приведена к месту прежних родов — отзывается ли их ребёнок
//	-mode "поле пз"          п. 5: ответ Поля внутри матери ещё и по П/З
package main

import (
	"bufio"
	"fmt"
	"math"
	"sort"
	"strings"
)

func init() {
	modes["своя история"] = ownStory
	modes["порог"] = overflow
	modes["вспоминание"] = recall
	modes["вспоминание без родов"] = func(out *bufio.Writer, c cfg) { calm = true; recall(out, c) }
	modes["узнавание"] = dejavu
	modes["поле пз"] = fieldBoth
}

// ─── п. 2 ───

// storyWays — с какими буквами считать «свою историю»; блок 14 меняет.
var storyWays = []string{"", "ад", "абвпгдз"}

func ownStory(out *bufio.Writer, c cfg) {
	c.lid = 2
	for _, raz := range []float64{.01, .0034} {
		for _, firm := range storyWays {
			k := c
			k.raz, k.firm = raz, firmOf(firm)
			base := life11(k, nil, true, nil, 6)
			if !base.ok() {
				fmt.Fprintf(out, "Раз %v, %q: без касаний — %s\n", raz, firm, base.why)
				continue
			}
			edge := append([]int{base.born}, base.births...)
			step := max(1, int(math.Round(.01/raz)))
			for _, size := range []float64{1, 3} {
				for when, name := range []string{"раннее", "среднее", "позднее"} {
					eps := []float64{0, .01, -.01}
					fs := make([]*family11, 10*8*len(eps))
					hit := make([]bool, len(fs))
					parallel(len(fs), func(n int) {
						shift, i, e := n/(8*len(eps)), n/len(eps)%8, eps[n%len(eps)]
						var ps []push
						for j := range 3 {
							a := edge[j] + 1 + shift*step
							switch when {
							case 1:
								a = (edge[j]+edge[j+1])/2 + (shift-5)*step
							case 2:
								a = edge[j+1] - 1 - shift*step
							}
							x := size * raz * (1 + e)
							if i>>(2-j)&1 == 1 {
								x = -x
							}
							ps = append(ps, push{a, x})
						}
						f := life11(k, ps, true, nil, 6)
						fs[n] = f
						if f.ok() { // каждое касание — в своей жизни: роды от касаний могли сдвинуться
							b := append([]int{f.born}, f.births...)
							hit[n] = true
							for j, p := range ps {
								hit[n] = hit[n] && p.act > b[j] && p.act <= b[j+1]
							}
						}
					})
					own, tried, ownHit, triedHit, lost := 0, 0, 0, 0, 0
					var self, other []float64
					for n, f := range fs {
						shift, i, e := n/(8*len(eps)), n/len(eps)%8, n%len(eps)
						at := func(j int) *family11 { return fs[(shift*8+j)*len(eps)] }
						if e == 0 {
							for j := range i {
								if f.ok() && at(j).ok() {
									m, _, _ := f.far(at(j), 1, raz)
									other = append(other, m)
								}
							}
							continue
						}
						if !f.ok() || !at(i).ok() {
							lost++
							continue
						}
						m, _, _ := f.far(at(i), 1, raz)
						self = append(self, m)
						best, who := math.Inf(1), -1
						for j := range 8 {
							if g := at(j); g.ok() {
								if m, _, _ := f.far(g, 1, raz); m < best {
									best, who = m, j
								}
							}
						}
						tried++
						if who == i {
							own++
						}
						if hit[n] {
							triedHit++
							if who == i {
								ownHit++
							}
						}
					}
					if tried == 0 {
						fmt.Fprintf(out, "Раз %v, %-8q касание в %v, %s: не дошла ни одна (%.60s)\n", raz, firm, size, name, fs[0].why)
						continue
					}
					sort.Float64s(self)
					sort.Float64s(other)
					fmt.Fprintf(out, "Раз %v, %-8q касание в %v, %s: узнана %d из %d — %.2f; где все касания попали в свою жизнь — %d из %d; не дошло %d; сама от себя %.2f, разные %.2f\n",
						raz, firm, size, name, own, tried, float64(own)/float64(tried), ownHit, triedHit, lost, quant(self, .5), quant(other, .5))
				}
			}
			out.Flush()
		}
	}
}

// ─── п. 3 ───

// remain — что не ушло детям: убирает его из различий матери и отдаёт. Порог — Пр (вместе со взятым) = Г.
func (w *world) remain(s *sab) (stays []lick) {
	from := 0
	if w.spill == "после" {
		from = len(s.licks) - s.fresh
	}
	over, pool := s.had()-(s.center()-(s.face-s.differed())), 0.0 // лишнее: Пр − (Г − взятое)
	if s.kind == mirror {                                         // у зеркала взятое убавило Г, оно уже в center
		over = s.had() - s.center()
	}
	for _, l := range s.licks[from:] {
		pool += l.size
	}
	if over <= 1e-12 || pool == 0 {
		return nil
	}
	part := min(1, over/pool)
	for i := from; i < len(s.licks); i++ {
		l := &s.licks[i]
		stays = append(stays, lick{l.size * part, l.y, l.side})
		l.size *= 1 - part
	}
	if part == 1 {
		s.licks = s.licks[:from]
	}
	return stays
}

// carryOn — новая жизнь матери начинается с оставшегося и одного нового различия, оно — Раз от её Г. rest — что осталось у матери, в прежней мере.
func (w *world) carryOn(s *sab, stays []lick, rest float64) {
	new := s.licks[0]
	had := 0.0
	s.licks = nil
	for _, l := range stays {
		l.size /= rest
		had += l.size
		s.licks = append(s.licks, l)
	}
	new.size = w.raz * (1 - had)
	s.licks = append(s.licks, new)
	was := s.p + abs(s.moved)/2 // место целого, каким его поставило рождение
	if s.kind == space {
		was = s.p
	}
	s.face, s.moved = s.had(), 0
	s.p = toShare(s.sum())
	if s.kind == space {
		s.stone += s.p - was
	}
	s.exchange()
}

func overflow(out *bufio.Writer, c cfg) {
	razs, acts := []float64{.1, .034, .01, .0034}, []int{40, 126, 620, 1990}
	ways := []string{"", "ровно", "после"}
	text := make([]string, len(razs)*len(ways))
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.acts, k.floors, k.maxAlive, k.lid, k.check = razs[i/3], acts[i/3], 0, 0, 0, true
		k.spill = ways[i%3]
		k = now9(k, keeping{})
		took := map[*sab]int{}
		k.onEnd = func(w *world, m *sab, _, _ bool) { took[m] = w.act }
		far, given, again, none := []float64{}, []float64{}, 0, 0
		k.onDeliver = func(w *world, s *sab) {
			if s.from == w.act-1 && s.births > 0 {
				again++
			}
			x := (s.differed() + abs(s.moved) - (1 - s.differed())) / w.raz
			far = append(far, x)
			t := *s
			t.licks = append([]lick(nil), s.licks...)
			if w.spill != "" {
				for _, l := range w.remain(&t) {
					x -= l.size / w.raz
				}
			}
			given = append(given, x)
			if len(t.licks) == 0 {
				none++
			}
		}
		w := newWorld(k)
		why := w.run()
		first := []int{}
		for f := 1; f <= 6; f++ {
			first = append(first, w.floorAct[f])
		}
		sort.Float64s(far)
		sort.Float64s(given)
		beyond := func(a []float64) int { return len(a) - sort.SearchFloat64s(a, 2) }
		text[i] = fmt.Sprintf("Раз %v, %-7q %.110s; первые роды %v; рождено %d, концов %d; родов %d, в миг родов за порогом дальше двух Разов %d, наибольшее %.1f; детям ушло дальше двух Разов за порогом %d, наибольшее %.2f; родов на следующий же акт %d, родов без детей %d; отдано − дошло %.1g\n",
			k.raz, k.spill, why, first, w.bornKids, w.ends, len(far), beyond(far), far[len(far)-1], beyond(given), given[len(given)-1], again, none, w.gapPay)
	})
	fmt.Fprint(out, strings.Join(text, ""))
}

// ─── п. 5 ───

// pushPZ — сдвиг по П/З, не волна: след и ритм его не слышат.
func (w *world) pushPZ(s *sab, dp float64) {
	s.p += dp
	if s.kind == mirror {
		s.carry(2 * dp)
	}
	if s.kind == matter {
		s.ground += 2 * dp
		for i := range s.licks {
			s.licks[i].y += 2 * dp
		}
		for i := range s.now {
			s.now[i] += 2 * dp
		}
		w.keep(s)
	}
	s.exchange()
}

func fieldBoth(out *bufio.Writer, c cfg) {
	razs, acts := []float64{.1, .034, .01, .0034}, []int{40, 124, 555, 1880}
	text := make([]string, len(razs)*2)
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.acts, k.floors, k.maxAlive, k.lid, k.check = razs[i/2], acts[i/2], 0, 0, 0, true
		k.fieldPZ = i%2 == 1
		k = now9(k, keeping{})
		var gone, top, back []float64 // уход в П к концу жизни от места рождения; дальше всего за жизнь; то же у зеркала к З
		most := map[*sab]float64{}
		triple, count, mothers, mcount := 0.0, 0.0, 0.0, 0.0
		k.onDeliver = func(w *world, s *sab) {
			d := s.over() - s.base
			switch s.kind {
			case matter:
				gone, top = append(gone, d), append(top, most[s])
			case mirror:
				back = append(back, -d)
			}
			delete(most, s)
		}
		k.each = func(w *world) {
			if w.car == nil || len(w.kids) == 0 {
				return
			}
			// Место матери вместе со всеми внутри, посчитанное здесь заново: S и all в ходе акта служат и другому.
			all, size := map[*sab]float64{}, map[*sab]float64{}
			for i := len(w.kids) - 1; i >= 0; i-- {
				s := w.kids[i]
				if s.kind == matter {
					most[s] = max(most[s], s.over()-s.base)
				}
				x, n := s.over()+all[s], 1+size[s]
				all[s.up], size[s.up] = all[s.up]+s.size*x, size[s.up]+s.size*n
				if size[s] > 0 && w.act > w.acts/2 {
					mothers, mcount = mothers+abs(x/n), mcount+1
				}
			}
			triple, count = triple+abs((w.car.over()+all[w.car])/(1+size[w.car])), count+1
		}
		w := newWorld(k)
		why := w.run()
		first := []int{}
		for f := 1; f <= 6; f++ {
			first = append(first, w.floorAct[f])
		}
		m1, e1 := mean(gone)
		m2, _ := mean(top)
		m3, _ := mean(back)
		sort.Float64s(gone)
		text[i] = fmt.Sprintf("Раз %v, Поле по П/З %v: %.110s; первые роды %v; рождено %d, концов %d; материя к родам дальше места рождения в П на %.4f (рознь %.4f, жизней %d), дальше всего за жизнь %.4f, у десятой части — дальше %.4f; зеркало в З на %.4f; пространство с детьми %.4f, прочие матери с детьми %.4f\n",
			k.raz, k.fieldPZ, why, first, w.bornKids, w.ends, m1, e1, len(gone), m2, quant(gone, .9), m3, triple/count, mothers/mcount)
	})
	fmt.Fprint(out, strings.Join(text, ""))
}

// ─── п. 4 ───

// ratioOf — простое отношение p : q, к которому отношение ритмов ближе трёх сотых: больший из двух оборотов; 0 — такого нет до семи. Равные — 1.
func ratioOf(r float64) int {
	for n := 1; n <= 7; n++ {
		for m := 1; m <= n; m++ {
			if gcd(m, n) != 1 {
				continue
			}
			x := float64(m) / float64(n)
			if math.Abs(r/x-1) < .03 || math.Abs(1/r/x-1) < .03 {
				return n
			}
		}
	}
	return 0
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// calm — скачки брать только в те акты, перед которыми не рожали ни мать, ни её дети-материи: общее ли у детей — роды матери.
var calm bool

func recall(out *bufio.Writer, c cfg) {
	razs := []float64{.034, .01, .0034}
	text := make([]string, len(razs))
	parallel(len(razs), func(i int) {
		k := c
		k.raz, k.lid, k.floors, k.maxAlive, k.mild = razs[i], 3, 0, 0, true
		k.acts = int(14 / k.raz)
		k = now9(k, keeping{})
		type acc struct{ alone, live, n float64 }
		var by [8]acc
		type line struct {
			at     int
			x      []float64
			births []bool // в этот акт рожала мать или ребёнок
			parts  string
			broken bool
		}
		pairs := map[*sab]*line{}
		kidsOf := map[*sab]float64{}
		var rough = map[int]*[4]float64{} // детей → скачок одного, скачок суммы, сколько
		pre := map[*sab]float64{}
		k.each = func(w *world) {
			if w.since() < 3 {
				return
			}
			group := map[*sab][]*sab{}
			for _, s := range w.kids {
				if s.kind != matter || s.on == 0 || s.tempo == 0 || s.up.on == 0 || s.up.tempo == 0 || s.up.kind != matter {
					continue
				}
				x := s.agree * s.up.accord
				if w.act%max(1, int(.05/w.raz)) == 0 {
					n := ratioOf(s.tempo / s.up.tempo)
					a := &by[n]
					s.curve()
					s.up.curve()
					a.alone, a.live, a.n = a.alone+bond(s.up, s), a.live+x, a.n+1
				}
				l := pairs[s]
				form := fmt.Sprint(len(s.parts), len(s.up.parts), s.parts[0].size, s.up.parts[0].size)
				if l == nil {
					l = &line{at: w.act, parts: form}
					pairs[s] = l
				}
				l.broken = l.broken || l.parts != form
				l.x = append(l.x, x)
				l.births = append(l.births, s.from == w.act-1 || s.up.from == w.act-1)
				group[s.up] = append(group[s.up], s)
			}
			for m, kids := range group {
				sum, was, jump, mid, same := 0.0, 0.0, 0.0, 0.0, float64(len(kids)) == kidsOf[m]
				for _, s := range kids {
					x := s.agree * m.accord
					old, ok := pre[s]
					same = same && ok
					sum, was, jump, mid = sum+x, was+old, jump+math.Abs(x-old), mid+x
				}
				for _, s := range kids {
					same = same && !(calm && (m.from >= w.act-1 || s.from >= w.act-1))
				}
				if n := len(kids); same && mid > 0 {
					r := rough[n]
					if r == nil {
						r = &[4]float64{}
						rough[n] = r
					}
					r[0], r[1], r[2], r[3] = r[0]+jump, r[1]+math.Abs(sum-was), r[2]+mid, r[3]+1
				}
				kidsOf[m] = float64(len(kids))
			}
			for _, s := range w.kids {
				pre[s] = s.agree * s.up.accord
			}
		}
		why := newWorld(k).run()
		t := fmt.Sprintf("Раз %v (%.60s)\n  больший из двух оборотов: число двоих одних / число в жизни (сколько):", k.raz, why)
		for n := 1; n <= 8; n++ {
			a, name := by[n%8], fmt.Sprint(n)
			if n == 8 {
				name = "нет до 7"
			}
			if a.n > 0 {
				t += fmt.Sprintf(" %s — %.3f / %.4f (%.0f);", name, a.alone/a.n, a.live/a.n, a.n)
			}
		}
		// уходит и возвращается
		all, left, returned, back, acts, broken, atBirth, moves := 0, 0, 0, 0, 0, 0, 0, 0
		for _, l := range pairs {
			if float64(len(l.x)) < 1/k.raz {
				continue
			}
			all++
			if l.broken {
				broken++
			}
			m, _ := mean(l.x)
			low, down, up := false, 0, 0
			for j, x := range l.x {
				if !low && x < m/2 {
					low = true
					if j > 0 {
						down++
						moves++
						if l.births[j] {
							atBirth++
						}
					}
				} else if low && x > m {
					low = false
					up++
					moves++
					if l.births[j] {
						atBirth++
					}
				}
			}
			if down > 0 {
				left++
			}
			if down > 0 && up > 0 {
				returned++
			}
			back, acts = back+up, acts+len(l.x)
		}
		t += fmt.Sprintf("\n  пар, проживших вместе дольше 1/Раз: %d; согласие уходило у %d, ушло и вернулось у %d; возвратов на 1/Раз актов %.2f; части сменились у %d; переходов в акт сразу после родов матери или ребёнка %d из %d\n",
			all, left, returned, float64(back)/(float64(acts)*k.raz), broken, atBirth, moves)
		t += "  детей у матери: скачок за акт у одного / у суммы, доля числа; отношение; 1/√n (актов):"
		ns := []int{}
		for n := range rough {
			ns = append(ns, n)
		}
		sort.Ints(ns)
		for _, n := range ns {
			if r := rough[n]; r[3] >= 100 {
				t += fmt.Sprintf(" %d: %.4f / %.4f; %.2f; %.2f (%.0f);", n, r[0]/r[2], r[1]/r[2], r[1]/r[0], 1/math.Sqrt(float64(n)), r[3])
			}
		}
		text[i] = t + "\n"
	})
	fmt.Fprint(out, strings.Join(text, ""))
}

// dejavu — касание приводит мать к месту, где она была при своих прежних родах; рядом — такое же касание в другую сторону.
func dejavu(out *bufio.Writer, c cfg) {
	for _, raz := range []float64{.034, .01, .0034} {
		k := c
		k.raz, k.lid, k.floors, k.maxAlive, k.mild = raz, 3, 0, 0, true
		k.acts = int(12 / raz)
		window := int(.3 / raz)
		type place struct {
			birth int
			over  float64
		}
		type scene struct {
			path   string
			act    int
			births int
			back   place
			size   float64
		}
		places := map[string][]place{}
		lives := map[string][]int{} // акты родов
		over := map[string]map[int]float64{}
		b := now9(k, keeping{})
		b.onDeliver = func(w *world, s *sab) {
			if s.kind == matter {
				places[s.path] = append(places[s.path], place{s.births + 1, s.over()})
				lives[s.path] = append(lives[s.path], w.act)
			}
		}
		b.each = func(w *world) {
			for _, s := range w.kids {
				if s.kind == matter && s.floor <= 2 {
					if over[s.path] == nil {
						over[s.path] = map[int]float64{}
					}
					over[s.path][w.act] = s.over()
				}
			}
		}
		newWorld(b).run()
		var scenes []scene
		var paths []string
		for p := range over {
			paths = append(paths, p)
		}
		sort.Strings(paths)
		for _, p := range paths {
			for n := 3; n < len(lives[p]); n++ { // жизнь после n-х родов
				mid := (lives[p][n-1] + lives[p][n]) / 2
				if mid+window > k.acts || lives[p][n] < mid+window/3 {
					continue
				}
				for _, pl := range places[p][:n] {
					d := (pl.over - over[p][mid]) / 2
					if math.Abs(d) < raz/2 || math.Abs(d) > .1 { // меньше половины Раза — уже там; больше — другая жизнь
						continue
					}
					scenes = append(scenes, scene{p, mid, n, pl, d})
				}
			}
		}
		if len(scenes) > 60 { // [Г, только для счёта] каждая n-я, без выбора
			var some []scene
			for i := range 60 {
				some = append(some, scenes[i*len(scenes)/60])
			}
			scenes = some
		}
		run := func(sc scene, x float64) (map[string]float64, bool) {
			r := now9(k, keeping{})
			r.acts = sc.act + window
			inner := r.before
			r.before = func(w *world) {
				if w.act == sc.act+1 && x != 0 {
					for _, s := range w.kids {
						if s.path == sc.path {
							w.trade(s, x, 0) // принято целиком: иначе с правилом до места она не дойдёт
						}
					}
				}
				if inner != nil {
					inner(w)
				}
			}
			num := map[string]float64{}
			r.each = func(w *world) {
				if w.act <= sc.act {
					return
				}
				for _, s := range w.kids {
					if s.up.path == sc.path && s.kind == matter {
						num[s.path] += s.agree * s.up.accord / float64(window)
					}
				}
			}
			why := newWorld(r).run()
			return num, strings.Contains(why, "предел")
		}
		type found struct {
			ok, win [2]bool
			chance  float64
			rise    [2]float64
			moved   [2]float64
		}
		fs := make([]found, len(scenes))
		parallel(len(scenes), func(i int) {
			sc := scenes[i]
			zero, ok := run(sc, 0)
			if !ok {
				return
			}
			own := fmt.Sprintf("%s/%d+1", sc.path, sc.back.birth)
			own2 := fmt.Sprintf("%s/%d-1", sc.path, sc.back.birth)
			mine := func(p string) bool { return p == own || p == own2 }
			total, his := 0.0, 0.0
			for p := range zero {
				if strings.HasPrefix(p[len(sc.path)+1:], fmt.Sprint(sc.births+1)) {
					continue
				}
				total++
				if mine(p) {
					his++
				}
			}
			if his == 0 || total == his {
				return
			}
			fs[i].chance = his / total
			for j, x := range []float64{sc.size, -sc.size} {
				num, ok := run(sc, x)
				if !ok {
					continue
				}
				fs[i].ok[j] = true
				best, who, sum := math.Inf(-1), "", 0.0
				ps := []string{}
				for p := range zero {
					ps = append(ps, p)
				}
				sort.Strings(ps)
				for _, p := range ps {
					d := num[p] - zero[p]
					sum += math.Abs(d)
					if mine(p) {
						fs[i].rise[j] = max(fs[i].rise[j], d)
					}
					if d > best {
						best, who = d, p
					}
				}
				fs[i].moved[j] = sum / total
				fs[i].win[j] = mine(who)
			}
		})
		n, chance, vary := 0, 0.0, 0.0
		var win [2]int
		var moved, rise [2]float64
		for _, f := range fs {
			if !f.ok[0] || !f.ok[1] {
				continue
			}
			n++
			chance += f.chance
			vary += f.chance * (1 - f.chance)
			for j := range 2 {
				moved[j] += f.moved[j]
				rise[j] += f.rise[j]
				if f.win[j] {
					win[j]++
				}
			}
		}
		d := float64(max(1, n))
		fmt.Fprintf(out, "Раз %v: случаев %d из %d; свой ребёнок вырос больше всех: приведена к месту — %d, в другую сторону — %d, случайно вышло бы %.1f ± %.1f; число согласия у детей сдвинулось в среднем на %.4f / %.4f\n",
			raz, n, len(scenes), win[0], win[1], chance, math.Sqrt(vary), moved[0]/d, moved[1]/d)
		out.Flush()
	}
}
