// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__67_КОПИЯ_БЛОК_10.go — блок 10 почты: вспоминание через поколения; положение; сближение согласных. Условия и числа — `50_МЫСЛЬ__66_ОТЧЁТ_ДЕНЬ_2.md`.
// Собирается вместе с `39`, `41`, `43`, `45`, `46`, `48`, `50`, `53`, `57`, `59`, `65`:
//
//	-mode внуки                       три чтения: первые роды, законы, прибавка
//	-mode внуки2 -raz 0.01 -till 12   согласие бабки с внуком: бывает ли, чьи роды его меняют, кто слышнее
//	-mode место                       ребёнок и место матери: при рождении её и в миг родов
package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"strings"
)

func init() {
	modes["внуки"] = kinFirst
	modes["внуки2"] = kinLong
	modes["место"] = birthPlace
	modes["положение3"] = placeNow   // связь и близость темпом накопления Пр сейчас
	modes["рисунок3"] = placeNowDraw // -mode рисунок3 > файл.svg
}

// voice10 — один круг, который слышит мать: сам сабит и его величина в её мере.
type voice10 struct {
	s     *sab
	size  float64
	back  int // сколько поколений вниз: 0 — сама мать
	num   float64
	usual float64 // `103`, -near: число нынешним весом, только для сверки
	near  float64 // величина его матери в мере слышащей; у ребёнка и у неё самой — целое (блок 17, п. 2)
}

type hears struct {
	m     *sab
	vs    []voice10
	best  float64
	first int // номер первого не матери
}

// kinBook — что вышло у чтения: прибавка по поколениям и обычный ответ.
type kinBook struct {
	usual, more float64
	by          map[int]float64 // прибавка по тому, на сколько поколений выше тот, кто её дал
	now         []*hears
	look        string          // `103`: чьё число снять ещё и нынешним весом
	sum, n      map[int]float64 // числа согласия по тому же счёту и сколько их

	deaf func(w *world, s *sab) bool               // `106`: прибавка до s не доходит
	gave func(w *world, m, s *sab, a, num float64) // `106`: от m до s дошло a
}

// kin — третья связь (8.153, 8.154) в трёх чтениях: "а" — свой круг и дети; "б" — все внутри, прибавка детям; "в" — все внутри, прибавка каждому согласному;
// "т" — то же, что "в", но чем дальше, тем тише: число — на величину матери этого круга в мере предка (блок 17, п. 2 — ОСТАНОВЛЕНО автором: резонанс от
// расстояния не зависит; числа — `99`, 17.2, только для истории).
func kin(c *cfg, how string) *kinBook {
	b := &kinBook{by: map[int]float64{}, sum: map[int]float64{}, n: map[int]float64{}}
	c.before = func(w *world) {
		by := map[*sab]*hears{}
		b.now = b.now[:0]
		put := func(m *sab) *hears {
			h := by[m]
			if h == nil {
				h = &hears{m: m}
				if m.on > 0 && m.tempo > 0 && !stands39(m) {
					h.vs, h.first = append(h.vs, voice10{s: m, size: 1, near: 1}), 1
				}
				by[m] = h
				b.now = append(b.now, h)
			}
			return h
		}
		for _, k := range w.kids {
			if *core18 {
				k.same = math.Inf(1)
			}
			if k.on == 0 || k.tempo == 0 || k.gone || stands39(k) {
				continue
			}
			size, back, near := k.size, 1, 1.0
			for m := k.up; m != nil; m = m.up {
				h := put(m)
				h.vs = append(h.vs, voice10{s: k, size: size, back: back, near: near})
				if how == "а" {
					break
				}
				size *= m.size
				near *= m.size
				back++
			}
		}
		parallel(len(b.now), func(i int) {
			h := b.now[i]
			if len(h.vs) < 2 {
				return
			}
			rs, e := make([]*sab, len(h.vs)), make([]float64, len(h.vs))
			for j, v := range h.vs {
				rs[j] = v.s
				a := v.size * (1 - v.s.had()) * v.s.fade
				e[j] = weigh21(a * a * v.s.self0) // `109`
			}
			if b.look != "" { // `103`, -near
				sq, at := make([]float64, len(e)), -1
				for j, v := range h.vs {
					a := v.size * (1 - v.s.had()) * v.s.fade
					if sq[j] = a * a * v.s.self0; v.s.path == b.look {
						at = j
					}
				}
				if at >= 0 {
					h.vs[at].usual = ownNumber(rs, sq, true)[at]
				}
			}
			if lad("р") || lad("с") { // `109`: другая мера лада
				h.best = 0
				for j, x := range ownNumber(rs, e, true) {
					h.vs[j].num, h.best = x, max(h.best, x)
				}
				return
			}
			h.best, _, _, _ = accordOf(rs, e)
			for j, u := range ownShare(rs, e) {
				if h.vs[j].num = h.best * u; how == "т" {
					h.vs[j].num *= h.vs[j].near
				}
			}
		})
		if w.nat == "" {
			return
		}
		for _, k := range w.kids {
			k.deep = 0
		}
		for _, h := range b.now { // блок 20: то же число, что у Поля
			if len(h.vs) < 2 || h.best <= 0 {
				continue
			}
			for _, v := range h.vs {
				if b.deaf != nil && b.deaf(w, v.s) {
					continue
				}
				if w.nat == "сумма" {
					v.s.deep += v.num
				} else {
					v.s.deep = max(v.s.deep, v.num)
				}
			}
		}
	}
	c.answer = func(w *world) {
		for _, h := range b.now {
			if len(h.vs) < 2 || h.best <= 0 {
				continue
			}
			m := h.m
			a := w.raz * (m.all/(1+m.S) - w.voice(m))
			for _, v := range h.vs {
				b.sum[v.back] += v.num
				b.n[v.back]++
				if v.s.gone || how == "б" && v.back > 1 {
					continue
				}
				if b.deaf != nil && b.deaf(w, v.s) {
					continue
				}
				if b.gave != nil {
					b.gave(w, m, v.s, a*v.num, v.num)
				}
				give(v.s, a*v.num)
				b.usual += abs(a)
				b.more += abs(a * v.num)
				b.by[v.back] += abs(a * v.num)
			}
		}
	}
	return b
}

func kinCfg(c cfg) cfg {
	c.tempo, c.back, c.share, c.catch = "жизнь", true, true, true
	return c
}

func kinFirst(out *bufio.Writer, c cfg) {
	razs := razsOf(c)
	hows := []string{"а", "б", "в"}
	for _, raz := range razs {
		for _, how := range hows {
			k := kinCfg(c)
			k.raz, k.floors, k.check, k.maxAlive, k.acts = raz, 6, true, 60000, int(40/raz)
			b := kin(&k, how)
			curves(&k)
			w := newWorld(k)
			why := w.run()
			fmt.Fprintf(out, "Раз %v, (%s): первые роды %s; %s; концов %d; отдано минус дошло %.1g; среднее частей минус место Г %.1g; прибавка от обычного %.4f; по поколениям", raz, how, w.firsts(), why, w.ends, w.gapPay, w.gapMean, b.more/b.usual)
			for g := 0; g < 6; g++ {
				fmt.Fprintf(out, " %.3f", b.by[g]/b.more)
			}
			fmt.Fprintln(out)
		}
	}
}

// curves — рисунок каждого круга заранее, чтобы счёт мер шёл рядом без спора за запись.
func curves(c *cfg) {
	old := c.before
	c.before = func(w *world) {
		for _, k := range w.kids {
			if k.on > 0 {
				k.curve()
			}
		}
		old(w)
	}
}

func kinLong(out *bufio.Writer, c cfg) {
	if c.lid == 0 {
		c.lid = 3
	}
	if c.till == 0 {
		c.till = 12
	}
	for _, how := range []string{"а", "б", "в"} {
		k := kinCfg(c)
		k.maxAlive, k.acts = 0, int(k.till/k.raz)
		b := kin(&k, how)
		curves(&k)
		type pair struct{ a, b *sab }
		was := map[pair]float64{}
		var on, n, shift, comes [3]float64 // мать — ребёнок, бабка — внук
		var who [3][4]float64              // чьи роды были в акт перемены: старшего, младшего, того, кто между, ничьи
		var louder, twice, numM, numG float64
		k.each = func(w *world) {
			for _, s := range w.kids {
				if s.kind != matter || s.on == 0 || s.tempo == 0 {
					continue
				}
				s.curve()
				up := s.up
				for g := 1; g <= 2 && up != nil; g, up = g+1, up.up {
					if up.on == 0 || up.tempo == 0 {
						continue
					}
					up.curve()
					p := pair{up, s}
					x := bond(up, s)
					n[g]++
					if x >= bound {
						on[g]++
					}
					if y, ok := was[p]; ok && x != y {
						shift[g]++
						if (x >= bound) != (y >= bound) {
							comes[g]++
						}
						j := 3
						switch { // темп берётся в конце акта, после родов: перемена видна в тот же акт
						case up.from == w.act:
							j = 0
						case s.from == w.act:
							j = 1
						case g == 2 && s.up.from == w.act:
							j = 2
						}
						who[g][j]++
					}
					was[p] = x
				}
			}
			// Кто слышнее внуку: число согласия внутри матери и внутри бабки.
			num := map[*sab][3]float64{}
			for _, h := range b.now {
				for _, v := range h.vs {
					if v.back == 1 || v.back == 2 {
						q := num[v.s]
						q[v.back] = v.num
						num[v.s] = q
					}
				}
			}
			for s, q := range num {
				if s.floor < 2 {
					continue
				}
				twice++
				numM, numG = numM+q[1], numG+q[2]
				if q[1] > q[2] {
					louder++
				}
			}
		}
		w := newWorld(k)
		why := w.run()
		fmt.Fprintf(out, "Раз %v, (%s), этажей %d, до %v: %s; прибавка от обычного %.4f\n", k.raz, how, k.lid, k.till, why, b.more/b.usual)
		for g, name := range []string{"", "мать — ребёнок", "бабка — внук"} {
			if g == 0 {
				continue
			}
			fmt.Fprintf(out, "  %s: связаны %.3f актов (пар · актов %.0f); связь меняется %.4f за акт, порог переходит %.4f; в акт родов старшего %.2f, младшего %.2f, среднего %.2f, ничьих %.2f\n",
				name, on[g]/n[g], n[g], shift[g]/n[g], comes[g]/n[g], who[g][0]/shift[g], who[g][1]/shift[g], who[g][2]/shift[g], who[g][3]/shift[g])
		}
		fmt.Fprintf(out, "  внуку: число внутри матери %.4f, внутри бабки %.4f; мать слышнее у %.3f\n", numM/twice, numG/twice, louder/twice)
	}
}

// birthPlace — почему у материй место узнаётся слабо (`56`, 8.1): ближе ли ребёнок к месту рождения своей матери или к месту, где она стояла в миг родов; чужие — матери
// того же этажа и рода, рожавшие последними не раньше чем за половину единицы (акты · Раз).
func birthPlace(out *bufio.Writer, c cfg) {
	razs := razsOf(c)
	text := make([]string, len(razs))
	parallel(len(razs), func(i int) {
		k := now9(c, keepings[0])
		k.raz, k.maxAlive, k.acts = razs[i], 12000, int(40/razs[i])
		rnd := rand.New(rand.NewSource(5))
		type key struct{ kind, how int }
		win := map[key]map[*sab][]float64{}
		type trip struct{ far, n float64 }
		var trips [2]trip
		var bases [2][]float64
		k.each = func(w *world) {
			pool := map[[2]int][]*sab{}
			for _, s := range w.kids {
				if s.births > 0 && float64(w.act-s.from)*w.raz < .5 {
					pool[[2]int{s.floor, s.kind}] = append(pool[[2]int{s.floor, s.kind}], s)
				}
			}
			for _, s := range w.kids {
				if s.born != w.act || s.up == w.car {
					continue
				}
				m := s.up
				q := 0
				if m.kind == mirror {
					q = 1
				}
				trips[q].far += abs(m.where - m.base)
				trips[q].n++
				bases[q] = append(bases[q], m.base)
				ps := pool[[2]int{m.floor, m.kind}]
				if len(ps) < 6 {
					continue
				}
				for how := range 2 {
					place := func(x *sab) float64 {
						if how == 0 {
							return x.base
						}
						return x.where
					}
					y, n := 0.0, 0.0
					for range 16 {
						o := ps[rnd.Intn(len(ps))]
						if o == m {
							continue
						}
						n++
						if a, b := abs(s.base-place(m)), abs(s.base-place(o)); a < b {
							y++
						} else if a == b {
							y += .5
						}
					}
					if n > 0 {
						e := key{m.kind, how}
						if win[e] == nil {
							win[e] = map[*sab][]float64{}
						}
						win[e][m] = append(win[e][m], y/n)
					}
				}
			}
		}
		w := newWorld(k)
		t := fmt.Sprintf("Раз %v: %s\n", k.raz, w.run())
		for q, kind := range []int{matter, mirror} {
			_, sd := mean(bases[q])
			t += fmt.Sprintf("  %s: мать в миг родов от своего места рождения в среднем на %.3f; разброс мест рождения матерей %.3f;", kindName(kind), trips[q].far/trips[q].n, sd)
			for how, name := range []string{"свой ближе чужого — к месту рождения матери", "к месту в миг родов"} {
				var x []float64
				for _, m := range w.kids { // порядок списка, чтобы счёт был воспроизводим
					if v := win[key{kind, how}][m]; v != nil {
						a, _ := mean(v)
						x = append(x, a)
					}
				}
				a, sd := mean(x)
				t += fmt.Sprintf(" %s %.3f ± %.3f (%d);", name, a, sd/math.Sqrt(float64(len(x))), len(x))
			}
			t += "\n"
		}
		text[i] = t
	})
	fmt.Fprint(out, strings.Join(text, ""))
}

// place10 — положение детей-материй пространства (A33): связь двоих и темп накопления Пр прямо сейчас — сколько прибавилось различённого за этот акт, в Разах.
type place10 struct {
	names []int
	pace  []float64
	link  map[[2]int]float64
	birth map[int]bool // рожал в этот акт
	car   bool         // рожал носитель
	act   int
}

func places(c cfg) (all []*place10, w *world, why string) {
	c = now9(c, keepings[0])
	c.maxAlive, c.acts = 0, int(c.till/c.raz)
	was := map[*sab]float64{}
	c.each = func(w *world) {
		if w.car == nil {
			return
		}
		p := &place10{link: map[[2]int]float64{}, birth: map[int]bool{}, car: w.car.births > 0 && w.car.from == w.act, act: w.act}
		var ds []*sab
		for _, k := range w.kids {
			if k.up != w.car || k.on == 0 || k.tempo == 0 {
				continue
			}
			k.curve()
			d := k.differed()
			x := (d - was[k]) / w.raz
			own := k.births > 0 && k.from == w.act
			if _, ok := was[k]; !ok || own {
				x = d / w.raz // первое различие новой жизни
			}
			was[k] = d
			if own {
				p.birth[k.batch] = true
			}
			for i, o := range ds {
				p.link[[2]int{p.names[i], k.batch}] = bond(o, k)
			}
			ds, p.names, p.pace = append(ds, k), append(p.names, k.batch), append(p.pace, x)
		}
		all = append(all, p)
	}
	w = newWorld(c)
	why = w.run()
	return
}

func placeNow(out *bufio.Writer, c cfg) {
	if c.lid == 0 {
		c.lid = 2
	}
	if c.till == 0 {
		c.till = 10
	}
	razs := []float64{.034, .01, .0034}
	text := make([]string, len(razs))
	parallel(len(razs), func(i int) {
		k := c
		k.raz = razs[i]
		all, w, why := places(k)
		// Перемены за акт: связь и близость пары; кто рожал в этот акт — носитель, кто-то из двоих, никто.
		var link, near [3][]float64
		var moved [3]float64
		same, pairs := 0, 0
		var bondNear, bondFar, nNear, nFar float64
		for j := 1; j < len(all); j++ {
			p, o := all[j], all[j-1]
			old := map[int]float64{}
			for a, n := range o.names {
				old[n] = o.pace[a]
			}
			var ds []float64
			var ls []float64
			for b, m := range p.names {
				for a, n := range p.names[:b] {
					q := [2]int{n, m}
					x := p.link[q]
					d := abs(math.Log(p.pace[a] / p.pace[b]))
					if d == 0 && x == 1 {
						same++
					}
					pairs++
					ds, ls = append(ds, d), append(ls, x)
					y, ok := o.link[q]
					if !ok {
						continue
					}
					g := 2
					if p.car {
						g = 0
					}
					if p.birth[n] || p.birth[m] {
						g = 1
					}
					link[g] = append(link[g], abs(x-y))
					if x != y {
						moved[g]++
					}
					near[g] = append(near[g], abs(d-abs(math.Log(old[n]/old[m]))))
				}
			}
			if len(ds) < 6 {
				continue
			}
			mid := quant(ds, .5)
			for a, d := range ds {
				if d < mid {
					bondNear, nNear = bondNear+ls[a], nNear+1
				} else {
					bondFar, nFar = bondFar+ls[a], nFar+1
				}
			}
		}
		t := fmt.Sprintf("Раз %v: %s; родов носителя %d\n", k.raz, why, w.car.births)
		for g, name := range []string{"рожал носитель, из двоих — никто", "рожал кто-то из двоих", "никто"} {
			a, _ := mean(link[g])
			b, _ := mean(near[g])
			t += fmt.Sprintf("  %s: связь за акт меняется на %.4f (у доли %.3f), близость на %.4f; случаев %d\n", name, a, moved[g]/float64(len(link[g])), b, len(link[g]))
		}
		// У каждого ли свой рисунок: последний снимок, ряд связей со всеми прочими у двоих.
		p := all[len(all)-1]
		least := math.Inf(1)
		row := func(a, b int) float64 {
			if a > b {
				a, b = b, a
			}
			return p.link[[2]int{a, b}]
		}
		for b, m := range p.names {
			for _, n := range p.names[:b] {
				d := 0.0
				for _, z := range p.names {
					if z != m && z != n {
						d = max(d, abs(row(m, z)-row(n, z)))
					}
				}
				least = min(least, d)
			}
		}
		t += fmt.Sprintf("  рисунок: материй %d; самые похожие двое отличаются связью хотя бы с одним третьим на %.4f; связь пар: ближе по темпу %.3f, дальше %.3f\n", len(p.names), least, bondNear/nNear, bondFar/nFar)
		text[i] = t
	})
	fmt.Fprint(out, strings.Join(text, ""))
}

// placeNowDraw — три снимка: до родов носителя, после них, после своих родов одного из детей. Слева направо — темп накопления Пр сейчас, толщина — связь.
func placeNowDraw(out *bufio.Writer, c cfg) {
	c.raz, c.lid, c.till = .01, 2, 8
	all, _, _ := places(c)
	births, at := 0, 0
	for j, p := range all {
		if p.car {
			if births++; births == 7 {
				at = j
			}
		}
	}
	after, who := 0, 0
	for j := at + 2; j < len(all) && after == 0; j++ {
		if len(all[j].birth) > 0 {
			after = j + 1
			for n := range all[j].birth {
				who = max(who, n)
			}
		}
	}
	pick := []*place10{all[at-1], all[at+1], all[after]}
	lo, hi := math.Inf(1), 0.0
	for _, p := range pick {
		for _, x := range p.pace {
			lo, hi = min(lo, x), max(hi, x)
		}
	}
	level := []float64{.5, .12, .85, .3, .7, .5, .95, .1, .6}
	fmt.Fprint(out, `<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="1500" viewBox="0 0 1200 1500" font-family="DejaVu Sans, Arial, sans-serif"><rect width="1200" height="1500" fill="#fbfaf6"/>`)
	for i, p := range pick {
		top := 75 + float64(i)*475
		xy := func(j int) (x, y float64) {
			return 130 + 940*math.Log(p.pace[j]/lo)/math.Log(hi/lo), top + 55 + 270*level[p.names[j]%len(level)]
		}
		fmt.Fprintf(out, `<text x="50" y="%.0f" font-size="42" font-weight="700" fill="#3b3a36">%s</text>`, top-15, []string{"до родов пространства", "после них: пришёл новый", "один из детей родил сам"}[i])
		fmt.Fprintf(out, `<rect x="30" y="%.0f" width="1140" height="370" rx="34" fill="#fff" stroke="#d8d2c4" stroke-width="3"/>`, top+5)
		for b, m := range p.names {
			for a, n := range p.names[:b] {
				x1, y1 := xy(a)
				x2, y2 := xy(b)
				q := p.link[[2]int{n, m}]
				fmt.Fprintf(out, `<line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#c98a2b" stroke-opacity="%.2f" stroke-width="%.1f" stroke-linecap="round"/>`, x1, y1, x2, y2, min(.9, .15+q), 1+60*q*q)
			}
		}
		for j, n := range p.names {
			x, y := xy(j)
			col := "#2f6f8f"
			if i == 1 && j == len(p.names)-1 {
				col = "#b8402f"
			}
			if i == 2 && n == who {
				col = "#3f8f4f"
			}
			fmt.Fprintf(out, `<circle cx="%.0f" cy="%.0f" r="33" fill="%s" stroke="#fff" stroke-width="5"/><text x="%.0f" y="%.0f" font-size="36" font-weight="700" fill="#fff" text-anchor="middle">%d</text>`, x, y, col, x, y+13, n)
		}
	}
	fmt.Fprint(out, `<text x="40" y="1485" font-size="32" fill="#3b3a36">рядом — темп согласнее · толще — связь сильнее</text></svg>`)
}
