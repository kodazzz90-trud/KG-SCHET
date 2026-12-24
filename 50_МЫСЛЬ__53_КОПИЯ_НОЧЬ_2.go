// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__53_КОПИЯ_НОЧЬ_2.go — блок 6 почты: третья связь долго, вспоминание и забывание. Условия и числа — `50_МЫСЛЬ__52_ОТЧЁТ_НОЧЬ_2.md`.
// Собирается вместе с `39`, `41`, `43`, `45`, `46`, `48`, `50`:
//
//	go run 50_МЫСЛЬ__39_….go … 50_МЫСЛЬ__53_КОПИЯ_НОЧЬ_2.go -mode ночь -raz 0.01 -lid 2 -till 40
//	-mode концы     кончившийся прежними различиями, с третьей связью и без неё, до 60 000 вложенных
//	-mode предел    у предела своего рода чужая волна сдвигает меньше
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"sort"
	"strings"
)

func init() {
	modes["ночь"] = nightLong
	modes["чья"] = func(out *bufio.Writer, c cfg) {
		nightWays = []string{"без третьей связи", "свой возврат", "свой возврат, только детям", "свой возврат, только матери"}
		nightLong(out, c)
	}
	modes["своё"] = sameOwn
	modes["место"] = placeText
	modes["рисунок"] = placeDraw
	modes["концы"] = endings
	modes["предел"] = limits
}

// tail — прогон без предела этажей до 60 000 вложенных: что остановило, концы, роды в тот же акт, волна у предела.
func tail(c cfg, link string) string {
	c.share, c.catch, c.check, c.maxAlive = true, true, true, 60000
	b := linked(&c, link, 0)
	birth := c.onBirth
	took := map[*sab]int{}
	ready := map[*sab]bool{}
	same, brought, took0, births, matters := 0, 0, 0, 0, 0
	c.onEnd = func(w *world, m *sab, before, after bool) {
		if took[m] != w.act { // мать могла принять в этот акт нескольких
			took[m], ready[m] = w.act, before
			took0++
		}
	}
	c.onBirth = func(w *world, m *sab) {
		birth(w, m)
		if m.kind == matter {
			births++
		}
		if took[m] == w.act && w.act > 0 {
			same++
			if !ready[m] {
				brought++
			}
		}
	}
	c.each = func(w *world) {
		for _, k := range w.kids {
			if k.kind == matter {
				matters++
			}
		}
	}
	w := newWorld(c)
	why := w.run()
	var f []string
	for n := 2; n <= 6 && w.floorAct[n] > 0; n++ {
		f = append(f, fmt.Sprint(w.floorAct[n]))
	}
	t := fmt.Sprintf("%s; вложенных %d; первые роды %s; концов %d, приёмов (мать · акт) %d, из них родила в том же акте %d, до приёма была не у порога %d; обычно рожает %.4f материй за акт",
		why, len(w.kids), strings.Join(f, " "), w.ends, took0, same, brought, float64(births)/float64(matters))
	t += fmt.Sprintf("; отдано минус дошло %.2g; среднее частей минус место Г %.2g; наименьший вклад %.5f", w.gapPay, w.gapMean, w.low)
	if link != "без третьей связи" {
		t += fmt.Sprintf("; прибавка Поля %.4f", b.more/b.usual)
	}
	if w.softN > 0 {
		t += fmt.Sprintf("; не принято в среднем %.5f волны, у самого предела %.3f", w.softSum/float64(w.softN), 1-w.softLow)
	}
	return t
}

func razsOf(c cfg) []float64 {
	rs := []float64{.1, .034, .01, .0034}
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "raz" {
			rs = []float64{c.raz}
		}
	})
	return rs
}

// endings — блок 6, п. 3.
func endings(out *bufio.Writer, c cfg) {
	razs := razsOf(c)
	text := make([]string, 3*len(razs))
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.back = razs[i/3], i%3 != 2
		link := []string{"без третьей связи", "свой возврат", "без третьей связи"}[i%3]
		text[i] = fmt.Sprintf("Раз %v, прежними различиями %v, %s: %s\n", k.raz, k.back, link, tail(k, link))
	})
	for _, t := range text {
		fmt.Fprint(out, t)
	}
}

// limits — блок 6, п. 4: у предела волна сдвигает меньше; рядом нынешнее.
func limits(out *bufio.Writer, c cfg) {
	razs := razsOf(c)
	text := make([]string, 4*len(razs))
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.soft, k.back = razs[i/4], i%4 > 0, i%4 > 1
		link := "без третьей связи"
		if i%4 == 3 {
			link = "свой возврат"
		}
		text[i] = fmt.Sprintf("Раз %v, у предела меньше %v, прежними различиями %v, %s: %s\n", k.raz, k.soft, k.back, link, tail(k, link))
	})
	for _, t := range text {
		fmt.Fprint(out, t)
	}
}

// Чтения п. 1. «Свой возврат» — решение автора по 8.154: у каждого круга своё число — лучшее по возвратам, в которых вернулся он сам: сила возврата · насколько он лёг
// на себя (у замкнувшегося — 1); прибавка = обычный ответ · это число; мать, если её круг среди согласных, получает то же в своей мере. Форма — [Г].
// «Ровное» — моя проба до этого решения [Г, моё]: каждый круг по очереди замыкается в свой лучший миг, доли участия складываются весом этих возвратов.
// «Участие чужое» — не чтение, а проверка: число берётся у соседа по списку.
var nightWays = []string{"без третьей связи", "Поле", "свой возврат", "свой возврат, участие чужое", "Поле, участие чужое", "Поле, участие ровное", "круги", "Поле при родах"}

// linked — третья связь по имени чтения.
func linked(c *cfg, name string, from float64) *book {
	call := name
	var share func([]*sab, []float64) []float64
	switch name {
	case "Поле, участие ровное":
		call, share = "Поле", evenShare
	case "свой возврат":
		call, share = "Поле", ownShare
	case "свой возврат, участие чужое":
		call, share = "Поле, участие чужое", ownShare
	}
	switch name { // проверка: чья прибавка что делает — детей или матери
	case "свой возврат, только детям":
		call, share = "Поле", ownShare
	case "свой возврат, только матери":
		call, share = "без третьей связи", ownShare
	}
	b := act5(c, call, from)
	b.smooth, b.both = share, strings.HasPrefix(name, "свой возврат") && name != "свой возврат, только детям"
	return b
}

// ownShare — у каждого круга лучшее из (сила возврата · насколько он лёг на себя) по всем возвратам, где вернулся он сам. Отдаётся долей меры матери: мера — самое
// большое из этих чисел, поэтому «мера · доля» и есть это число.
func ownShare(rs []*sab, e []float64) []float64 {
	p := ownNumber(rs, e, true)
	best := 0.0
	for _, x := range p {
		best = max(best, x)
	}
	if best > 0 {
		if rs[0].stray { // `102`: столько же, но не тем
			q := ownNumber(rs, e, false)
			more := make([]float64, len(p))
			for j := range p {
				more[j] = p[j] - q[j]
			}
			for j := range p {
				p[j] = q[j] + more[(j+len(p)-1)%len(p)]
			}
		}
		for j := range p {
			p[j] /= best
		}
	}
	return p
}

// ownNumber — сами числа; same — считать ли и прошедших столько же оборотов, как велено кругу (`102`).
var beat20 = flag.Bool("beat", false, "блок 20, п. 3: число согласия — в оборотах самого быстрого круга; только проба")

func ownNumber(rs []*sab, e []float64, same bool) []float64 {
	if lad("р") || lad("с") { // `109`, блок 21
		return number21(rs, e, true)
	}
	mid, all := 0.0, 0.0
	for i, r := range rs {
		mid += r.tempo / float64(len(rs))
		all += e[i]
	}
	p, fast := make([]float64, len(rs)), 0.0
	var open, order []int // чьё число ещё может вырасти; все — от тяжёлого круга к лёгкому
	for j, r := range rs {
		open, order, fast = append(open, j), append(order, j), max(fast, r.tempo)
	}
	if *beat20 { // блок 20, п. 3: сила возврата — в оборотах самого быстрого, а не среднего
		mid = fast
	}
	sort.Slice(order, func(a, b int) bool { return e[order[a]] > e[order[b]] })
	lay := func(j int, s, k float64) float64 {
		if n := math.Round(s*rs[j].tempo + 1e-9); n == k && !(same && abs(s*rs[j].tempo-k) < k*rs[j].same) || n == 0 {
			return 0
		}
		return rs[j].lies(s * rs[j].tempo)
	}
	slow, had, mark := lay, make([]float64, len(rs)), make([]int, len(rs)) // быстрее (блок 18): посчитанное для этого возврата второй раз не считается
	turn := 0
	lay = func(j int, s, k float64) float64 {
		if mark[j] != turn {
			had[j], mark[j] = slow(j, s, k), turn
		}
		return had[j]
	}
	for k := 1.0; k < 2000 && len(open) > 0; k++ {
		for i := range rs {
			turn++
			s := k / rs[i].tempo
			if all-e[i] <= 0 {
				continue
			}
			top := 1 / (s * mid) // сила возврата не больше этого: круг лежит на себе не больше чем на 1
			need := math.Inf(1)  // какая сила нужна, чтобы хоть чьё-то число выросло
			for _, j := range open {
				if j == i {
					need = min(need, p[j])
				} else if p[j] < top {
					if y := lay(j, s, k); y > 0 {
						need = min(need, p[j]/y)
					}
				}
			}
			if need >= top {
				continue
			}
			x, left, ask := 0.0, all-e[i], need*(all-e[i])*s*mid
			for _, j := range order {
				if j == i {
					continue
				}
				if x+left < ask {
					break
				}
				left -= e[j]
				x += e[j] * lay(j, s, k)
			}
			v := x / (all - e[i]) * top
			if x <= 0 || v <= need || x+left < ask {
				continue
			}
			for _, j := range open {
				if j == i {
					p[j] = max(p[j], v)
				} else {
					p[j] = max(p[j], v*lay(j, s, k))
				}
			}
		}
		most := fast / ((k + 1) * mid)
		still := open[:0]
		for _, j := range open {
			if p[j] < most {
				still = append(still, j)
			}
		}
		open = still
	}
	return p
}

// ownPlain — то же число без сокращений счёта: каждый замыкается, все обороты до 200. Только сверка (-mode своё).
func ownPlain(rs []*sab, e []float64) []float64 {
	mid, all, best := 0.0, 0.0, 0.0
	for i, r := range rs {
		mid += r.tempo / float64(len(rs))
		all += e[i]
	}
	p := make([]float64, len(rs))
	for i := range rs {
		for k := 1.0; k <= 200; k++ {
			s, x := k/rs[i].tempo, 0.0
			on := make([]float64, len(rs))
			for j, r := range rs {
				if n := math.Round(s*r.tempo + 1e-9); j != i && n != k && n != 0 {
					on[j] = r.lies(s * r.tempo)
					x += e[j] * on[j]
				}
			}
			on[i] = 1
			for j := range p {
				p[j] = max(p[j], x/(all-e[i])/(s*mid)*max(0, on[j]))
			}
		}
	}
	for _, x := range p {
		best = max(best, x)
	}
	for j := range p {
		p[j] /= best
	}
	return p
}

// Положение (блок 6, п. 5; A33): дети-материи пространства. Связь двоих — мера 8.153 на двух кругах; близость — разница темпов инверсий (последняя полная жизнь).
// Пары — только для рисунка, в правила не входят, ничего не двигают.
type dot struct {
	s    *sab
	name int     // которыми по счёту родами рождён
	life float64 // последняя полная жизнь, акты · Раз; 0 — ещё не рожал
}

func (w *world) dots() (ds []dot) {
	for _, k := range w.kids {
		if k.up == w.car && k.on > 0 && k.tempo > 0 {
			k.curve()
			t := 0.0
			if k.births > 0 {
				t = float64(k.last) * w.raz
			}
			ds = append(ds, dot{k, k.batch, t})
		}
	}
	return
}

func bond(a, b *sab) float64 {
	x, _, _, _ := accordOf([]*sab{a, b}, []float64{1, 1})
	return x
}

type shot struct {
	title string
	names []int
	life  []float64
	link  map[[2]int]float64
}

func (w *world) shoot(title string) *shot {
	p := &shot{title: title, link: map[[2]int]float64{}}
	ds := w.dots()
	for i, d := range ds {
		p.names, p.life = append(p.names, d.name), append(p.life, d.life)
		for _, e := range ds[:i] {
			p.link[[2]int{e.name, d.name}] = bond(e.s, d.s)
		}
	}
	return p
}

func placeRun(c cfg, births int) (shots []*shot, text string) {
	c.share, c.catch, c.maxAlive = true, true, 0
	c.acts = int(c.till / c.raz)
	linked(&c, "свой возврат", 0)
	was := map[[2]int]float64{}
	n0 := -1
	var at, calm []float64 // насколько за акт меняется связь пары: в акт родов носителя и в остальные
	var atT, calmT []float64
	wasT := map[int]float64{}
	c.each = func(w *world) {
		if w.car == nil {
			return
		}
		p := w.shoot("")
		birth := n0 >= 0 && w.car.births != n0
		n0 = w.car.births
		for q, x := range p.link {
			if y, ok := was[q]; ok {
				if birth {
					at = append(at, abs(x-y))
				} else {
					calm = append(calm, abs(x-y))
				}
			}
		}
		for i, n := range p.names {
			if y := wasT[n]; y > 0 && p.life[i] > 0 {
				if birth {
					atT = append(atT, abs(math.Log(p.life[i]/y)))
				} else {
					calmT = append(calmT, abs(math.Log(p.life[i]/y)))
				}
			}
			wasT[n] = p.life[i]
		}
		was = p.link
		switch {
		case w.car.births == births-1:
			p.title = "до"
			if len(shots) == 0 {
				shots = append(shots, p)
			}
			shots[0] = p
		case w.car.births == births:
			p.title = "в акт родов"
			if len(shots) == 1 {
				shots = append(shots, p)
			}
			q := *p
			q.title = "после"
			if len(shots) == 2 {
				shots = append(shots, &q)
			}
			shots[2] = &q
		}
	}
	w := newWorld(c)
	why := w.run()
	m := func(x []float64) float64 { return first(mean(x)) }
	text = fmt.Sprintf("Раз %v: %s; родов носителя %d. Связь пары за акт меняется: в акт родов %.4f, в остальные %.4f (случаев %d / %d); темп инверсий: %.4f, %.4f\n",
		c.raz, why, w.car.births, m(at), m(calm), len(at), len(calm), m(atT), m(calmT))
	return
}

func placeText(out *bufio.Writer, c cfg) {
	if c.lid == 0 {
		c.lid = 2
	}
	if c.till == 0 {
		c.till = 8
	}
	razs := []float64{.034, .01, .0034}
	text := make([]string, len(razs))
	parallel(len(razs), func(i int) {
		k := c
		k.raz = razs[i]
		shots, t := placeRun(k, 9)
		for _, s := range shots {
			t += "  " + s.title + ":"
			for i, n := range s.names {
				t += fmt.Sprintf(" %d — жизнь %.3f;", n, s.life[i])
			}
			t += "\n    связь:"
			for i, n := range s.names {
				for _, m := range s.names[:i] {
					t += fmt.Sprintf(" %d–%d %.3f;", m, n, s.link[[2]int{m, n}])
				}
			}
			t += "\n"
		}
		text[i] = t
	})
	for _, t := range text {
		fmt.Fprint(out, t)
	}
}

// placeDraw — рисунок: слева направо — темп инверсий (ближе — согласнее), толщина линии — связь двоих. Высота ничего не значит, только чтобы точки не слились.
func placeDraw(out *bufio.Writer, c cfg) {
	c.raz, c.lid, c.till = .01, 2, 8
	shots, _ := placeRun(c, 8)
	pick := []*shot{shots[0], shots[2]}
	lo, hi := 9.0, 0.0
	for _, s := range pick {
		for _, l := range s.life {
			if l > 0 {
				lo, hi = min(lo, l), max(hi, l)
			}
		}
	}
	level := []float64{.5, .08, .84, .3, .7, .52, 1, .4, .62}
	fmt.Fprint(out, `<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="1200" viewBox="0 0 1200 1200" font-family="DejaVu Sans, Arial, sans-serif"><rect width="1200" height="1200" fill="#fbfaf6"/>`)
	for i, s := range pick {
		top := 95 + float64(i)*570
		at := func(j int) (x, y float64) {
			return 130 + 940*math.Log(s.life[j]/lo)/math.Log(hi/lo), top + 20 + 370*level[s.names[j]%len(level)]
		}
		fmt.Fprintf(out, `<rect x="30" y="%.0f" width="1140" height="470" rx="34" fill="#fff" stroke="#d8d2c4" stroke-width="3"/>`, top-35)
		fmt.Fprintf(out, `<text x="60" y="%.0f" font-size="40" font-weight="700" fill="#3b3a36">%s</text>`, top-48, []string{"до родов пространства", "после: к следующим родам"}[i])
		for a, n := range s.names {
			for b, m := range s.names[:a] {
				x1, y1 := at(a)
				x2, y2 := at(b)
				q := s.link[[2]int{m, n}]
				fmt.Fprintf(out, `<line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#c98a2b" stroke-opacity="%.2f" stroke-width="%.1f" stroke-linecap="round"/>`, x1, y1, x2, y2, min(.9, .15+q), 1+60*q*q)
			}
		}
		for a, n := range s.names {
			x, y := at(a)
			col := "#2f6f8f"
			if i == 1 && n == s.names[len(s.names)-1] {
				col = "#b8402f"
			}
			fmt.Fprintf(out, `<circle cx="%.0f" cy="%.0f" r="33" fill="%s" stroke="#fff" stroke-width="5"/><text x="%.0f" y="%.0f" font-size="36" font-weight="700" fill="#fff" text-anchor="middle">%d</text>`, x, y, col, x, y+13, n)
		}
	}
	fmt.Fprint(out, `<text x="40" y="1183" font-size="30" fill="#3b3a36">ближе — темп согласнее · толще — связь сильнее</text><text x="890" y="1183" font-size="30" font-weight="700" fill="#b8402f">красный — новый</text></svg>`)
}

func sameOwn(out *bufio.Writer, c cfg) {
	c.raz, c.share, c.catch, c.maxAlive, c.lid, c.acts = .01, true, true, 0, 3, 600
	w := newWorld(c)
	w.run()
	n, gap, gapM := 0, 0.0, 0.0
	for _, ch := range choirs(w) {
		if len(ch.rs) < 2 {
			continue
		}
		var e []float64
		for _, s := range ch.rs {
			size := s.size
			if s == ch.m {
				size = 1
			}
			s.curve()
			a := size * (1 - s.had()) * s.fade
			e = append(e, a*a*s.self0)
		}
		x, y := ownShare(ch.rs, e), ownPlain(ch.rs, e)
		for j := range x {
			gap = max(gap, abs(x[j]-y[j]))
		}
		_, u, _, _ := accordOf(ch.rs, e)
		for j := range u { // замкнувшийся в лучшем возврате — у него число и есть мера матери
			if u[j] == 1 {
				gapM = max(gapM, abs(x[j]-1))
			}
		}
		n++
	}
	fmt.Fprintf(out, "матерей %d; короткий счёт против прямого: %.2g; у замкнувшегося число — мера матери, расхождение %.2g\n", n, gap, gapM)
}

func evenShare(rs []*sab, e []float64) []float64 {
	mid, all := 0.0, 0.0
	for i, r := range rs {
		mid += r.tempo / float64(len(rs))
		all += e[i]
	}
	u, sum := make([]float64, len(rs)), 0.0
	mine := make([]float64, len(rs))
	for i := range rs {
		if all-e[i] <= 0 {
			continue
		}
		best, at, turns := 0.0, 0.0, 0.0
		for k := 1.0; ; k++ {
			s := k / rs[i].tempo
			if s*mid*best >= 1 || s*mid > 2000 {
				break
			}
			x := 0.0
			left, need := all-e[i], best*(all-e[i])*s*mid
			for j, r := range rs {
				if j == i {
					continue
				}
				if x+left < need {
					break
				}
				left -= e[j]
				if n := math.Round(s*r.tempo + 1e-9); n != k && n != 0 {
					x += e[j] * r.lies(s*r.tempo)
				}
			}
			if v := x / (all - e[i]) / (s * mid); v > best {
				best, at, turns = v, s, k
			}
		}
		if best <= 0 {
			continue
		}
		sum += best
		for j, r := range rs {
			mine[j] = 0
			if j == i {
				mine[j] = 1
			} else if n := math.Round(at*r.tempo + 1e-9); n != turns && n != 0 {
				mine[j] = max(0, r.lies(at*r.tempo))
			}
			u[j] += best * mine[j]
		}
	}
	if sum > 0 {
		for j := range u {
			u[j] /= sum
		}
	}
	return u
}

// spell — как держится одно состояние: сколько прожито в нём, сколько отдельных отрезков, сколько перерывов.
type spell struct {
	on             bool
	since          float64
	runs, gaps     []float64
	inside, looked float64
}

func (p *spell) see(on bool, t float64) {
	p.looked++
	if on {
		p.inside++
	}
	if p.looked == 1 {
		p.on, p.since = on, t
		return
	}
	if on != p.on {
		if p.on {
			p.runs = append(p.runs, t-p.since)
		} else {
			p.gaps = append(p.gaps, t-p.since)
		}
		p.on, p.since = on, t
	}
}

type kidRec struct {
	up              string
	mother          bool // мать — материя
	own, pair       spell
	from, to        float64 // turn в начале и в конце окна
	act0, act1      float64
	parts0, parts1  int
	fadeLow         float64
	gift, giftAbs   float64
	giftOn, giftOff float64 // величина ответа третьей связи в акты вместе с матерью и порознь
	step            float64
	apart           bool
	both            []float64 // общее участие с братьями, что старше по списку
	n               []float64
	idx             int
	share           float64 // сколько пар выше
}

func (r *kidRec) tempo() float64 { return (r.to - r.from) / (r.act1 - r.act0) }

type famRec struct {
	kids  []*sab
	level [8]float64 // мера по возрасту матери, отрезками по 5 (акты · Раз)
	many  [8]float64
	n     [8]float64
	own   [8]float64 // доля круга матери в весе всех кругов
	kin   [8]float64 // во сколько дети вместе тяжелее остатка матери, логарифм
	birth [8]float64 // родов у матери к этому возрасту
	was   float64
	seen  bool
	step  float64 // насколько мера меняется за акт
	acts  float64
	mid   spell // мера выше своей средней
}

type nightBook struct {
	*book
	why        string
	w          *world
	kid        map[*sab]*kidRec
	fam        map[*sab]*famRec
	fams       []*sab
	near, side [2]float64 // общее участие матери и ребёнка, когда их темпы сейчас у простого отношения и рядом с ним
	nn, ns     float64
	fams2      []string
}

// far — до ближайшего из 1:1, 1:2, 2:3, 3:4. Только для отчёта (8.118).
func far(a, b float64) float64 {
	q, d := min(a, b)/max(a, b), 9.0
	for _, z := range ratios {
		d = min(d, abs(q-z))
	}
	return d
}

func nightRun(c cfg, name string) *nightBook {
	c.share, c.catch, c.maxAlive = true, true, 0
	c.acts = int(c.till / c.raz)
	n := &nightBook{book: linked(&c, name, c.till/4), kid: map[*sab]*kidRec{}, fam: map[*sab]*famRec{}}
	n.gift = func(k *sab, x float64) {
		if r := n.kid[k]; r != nil {
			r.gift -= x // give вычитает: здесь плюс — к инверсии ближе
			r.giftAbs += abs(x)
			if r.apart {
				r.giftOff += abs(x)
			} else {
				r.giftOn += abs(x)
			}
		}
	}
	n.seen = func(w *world, ch *choir, best float64, u []float64) {
		t := w.since()
		f := n.fam[ch.m]
		if f == nil {
			f = &famRec{}
			n.fam[ch.m] = f
			n.fams = append(n.fams, ch.m)
		}
		b := min(7, int(float64(w.act-ch.m.born)*w.raz/5))
		f.level[b] += best
		f.many[b] += float64(len(ch.rs))
		f.n[b]++
		if ch.rs[0] == ch.m {
			all, mine := 0.0, 0.0
			for i, s := range ch.rs {
				size := s.size
				if i == 0 {
					size = 1
				}
				a := size * (1 - s.had()) * s.fade
				all += a * a * s.self0
				if i == 0 {
					mine = all
				}
			}
			f.own[b] += mine / all
			f.kin[b] += math.Log(ch.m.S)
			f.birth[b] += float64(ch.m.births)
		}
		if f.seen {
			f.step += abs(best - f.was)
			f.acts++
		}
		f.was, f.seen = best, true
		withMother := ch.rs[0] == ch.m
		for i, s := range ch.rs {
			if s == ch.m {
				continue
			}
			r := n.kid[s]
			if r == nil {
				r = &kidRec{up: ch.m.path, mother: ch.m.kind == matter, from: s.turn, act0: float64(w.act), parts0: len(s.parts), fadeLow: 9, idx: len(f.kids)}
				r.both, r.n = make([]float64, r.idx), make([]float64, r.idx)
				f.kids = append(f.kids, s)
				n.kid[s] = r
			}
			r.to, r.act1, r.parts1 = s.turn, float64(w.act), len(s.parts)
			r.fadeLow = min(r.fadeLow, s.fade)
			r.step += s.step
			r.own.see(u[i] >= .5, t)
			r.apart = true
			if withMother {
				r.pair.see(u[i] >= .5 && u[0] >= .5, t)
				r.apart = !(u[i] >= .5 && u[0] >= .5)
				switch d := far(s.tempo, ch.m.tempo); {
				case d <= .01:
					n.near[0] += u[i] * u[0]
					n.near[1] += r.b2f()
					n.nn++
				case d > .02 && d <= .04:
					n.side[0] += u[i] * u[0]
					n.side[1] += r.b2f()
					n.ns++
				}
			}
			for j, q := range ch.rs[:i] { // братья раньше по списку
				if q == ch.m {
					continue
				}
				if o := n.kid[q]; o != nil && o.idx < r.idx && u[i] > 0 && u[j] > 0 {
					r.both[o.idx] += u[i] * u[j]
				}
				if o := n.kid[q]; o != nil && o.idx < r.idx {
					r.n[o.idx]++
				}
			}
		}
	}
	n.w = newWorld(c)
	n.why = n.w.run()
	return n
}

func (r *kidRec) b2f() float64 {
	if r.apart {
		return 0
	}
	return 1
}

// pairsOf — пары кругов: дети одной матери либо (cross) дети разных матерей; отношение темпов за окно и общее участие.
func (n *nightBook) pairsOf(cross bool) (ps []duo) {
	add := func(a, b *kidRec, both float64) {
		x, y := a.tempo(), b.tempo()
		ps = append(ps, duo{ratio: min(x/y, y/x), chord: both})
	}
	ok := func(r *kidRec) bool { return r.act1-r.act0 >= .9*(n.w.till-n.from)/n.w.raz }
	var all []*kidRec
	for _, m := range n.fams {
		ks := n.fam[m].kids
		for i, k := range ks {
			r := n.kid[k]
			if !ok(r) {
				continue
			}
			all = append(all, r)
			if cross {
				continue
			}
			for j, q := range ks[:i] {
				if o := n.kid[q]; ok(o) && r.n[j] > 0 {
					add(r, o, r.both[j]/r.n[j])
				}
			}
		}
	}
	if cross {
		for i, a := range all {
			for _, b := range all[:i] {
				if a.up != b.up {
					add(a, b, 0)
				}
			}
		}
	}
	return
}

// crowd — доля пар у простых отношений минус у соседних; погрешность — разброс той же разности у непростых (`42`).
func crowd(ps []duo) string {
	at := func(x float64) float64 {
		in, side := 0.0, 0.0
		for _, p := range ps {
			switch d := abs(p.ratio - x); {
			case d <= .01:
				in++
			case d > .02 && d <= .04:
				side++
			}
		}
		return (in - side/2) / float64(len(ps))
	}
	var bg []float64
	for _, x := range plain() {
		bg = append(bg, at(x))
	}
	_, sd := mean(bg)
	t := ""
	for _, s := range easy {
		t += fmt.Sprintf(" %s %+.4f;", s.n, at(s.x))
	}
	return t + fmt.Sprintf(" у непростых разброс %.4f (пар %d)", sd, len(ps))
}

// drift — рознь темпов инверсий со связью минус без неё, те же двое. cross — дети разных матерей. По ребёнку: средняя по всем его парам; погрешность — по матерям.
func drift(run, base *book, cross bool) (m, sem float64, n int) {
	type kid struct{ a, b *span5 }
	fam := map[string][]kid{}
	for p, l := range run.life {
		if b := base.life[p]; b != nil && l.births >= 4 && b.births >= 4 {
			fam[l.up] = append(fam[l.up], kid{l, b})
		}
	}
	var d []float64
	for u, ks := range fam {
		s, g := 0.0, 0.0
		for i, x := range ks {
			for v, qs := range fam {
				if (v == u) == cross {
					continue
				}
				for j, y := range qs {
					if v == u && j >= i {
						continue
					}
					z := x.a.u / x.a.n * y.a.u / y.a.n
					s += z * (abs(math.Log(x.a.pace()/y.a.pace())) - abs(math.Log(x.b.pace()/y.b.pace())))
					g += z
				}
			}
		}
		if g > 0 && len(ks) >= 3 {
			d = append(d, s/g)
		}
	}
	m, sd := mean(d)
	return m, sd / math.Sqrt(float64(len(d))), len(d)
}

// held5 — отрезки: доля времени, длины, сколько прожито до возвращения.
func held5(ps []*spell) string {
	var part, runs, gaps []float64
	some, back := 0.0, 0.0
	for _, p := range ps {
		if p.looked == 0 {
			continue
		}
		part = append(part, p.inside/p.looked)
		runs, gaps = append(runs, p.runs...), append(gaps, p.gaps...)
		if len(p.runs) > 0 {
			some++
			if len(p.runs) > 1 || p.on {
				back++
			}
		}
	}
	return fmt.Sprintf("времени в согласии %.3f; отрезок: середина %.3f, девять десятых до %.3f, наибольший %.2f; перерыв: середина %.3f, девять десятых до %.3f, наибольший %.2f; у кого уходило %.0f из %d, из них вернулось %.0f",
		first(mean(part)), quant(runs, .5), quant(runs, .9), quant(runs, 1), quant(gaps, .5), quant(gaps, .9), quant(gaps, 1), some, len(part), back)
}

func nightLong(out *bufio.Writer, c cfg) {
	if c.lid == 0 {
		c.lid = 2
	}
	if c.till == 0 {
		c.till = 40
	}
	c.check, c.mild = true, true
	ways := nightWays
	if c.raz < .02 { // «круги» и «при родах» уходят вместе с Разом (`49`, раздел 4) — при мелком Разе не считаются
		ways = ways[:min(4, len(ways))]
	}
	rs := make([]*nightBook, len(ways))
	text := make([]string, len(rs))
	parallel(len(rs), func(i int) {
		n := nightRun(c, nightWays[i])
		rs[i] = n
		b := &strings.Builder{}
		fmt.Fprintf(b, "\n%s: %s; вложенных %d, концов %d; отдано минус дошло %.2g; вкладов не выше равенства %d\n", nightWays[i], n.why, len(n.w.kids), n.w.ends, n.w.gapPay, n.w.mildN)
		fmt.Fprintf(b, "  прибавка к обычному %.4f, из неё матерям %.3f; за акт участие меняется на %.4f, замкнувшийся сменился в %.3f актов\n", (n.more+n.wave)/(n.usual+n.waves), n.moreUp/n.more, n.jump/n.acts, n.flips/n.acts)
		fmt.Fprintf(b, "  темпы кругов, братья:%s\n  темпы кругов, дети разных матерей:%s\n", crowd(n.pairsOf(false)), crowd(n.pairsOf(true)))
		fmt.Fprintf(b, "  общее участие братьев, простое минус соседние:%s\n", bumps(n.pairsOf(false), func(d duo) float64 { return d.chord }))
		var lvl, many, cnt [8]float64
		var st []float64
		var up, down, flat int
		for _, m := range n.fams {
			f := n.fam[m]
			for k := range lvl {
				if f.n[k] > 0 {
					lvl[k] += f.level[k] / f.n[k]
					many[k] += f.many[k] / f.n[k]
					cnt[k]++
				}
			}
			if f.acts > 0 {
				st = append(st, f.step/f.acts/n.w.raz)
			}
			var xs []float64
			for k := range lvl {
				if f.n[k] > 0 {
					xs = append(xs, f.level[k]/f.n[k])
				}
			}
			if len(xs) > 2 {
				u, d := 0, 0
				for k := 1; k < len(xs); k++ {
					if xs[k] > xs[k-1] {
						u++
					} else {
						d++
					}
				}
				switch {
				case d == 0:
					up++
				case u == 0:
					down++
				default:
					flat++
				}
			}
		}
		fmt.Fprint(b, "  мера матери по её возрасту, отрезками по 5 (акты · Раз) — мера / кругов внутри / матерей:")
		for k := range lvl {
			if cnt[k] > 0 {
				fmt.Fprintf(b, " %.4f/%.0f/%.0f;", lvl[k]/cnt[k], many[k]/cnt[k], cnt[k])
			}
		}
		fmt.Fprintf(b, " только росла у %d, только падала у %d, гуляла у %d; ход меры за единицу (акты · Раз): середина %.3f\n", up, down, flat, quant(st, .5))
		fmt.Fprint(b, "  материи-матери по возрасту — доля её круга в весе всех / дети тяжелее её остатка, раз / родов:")
		for k := range lvl {
			o, q, h, z := 0.0, 0.0, 0.0, 0.0
			for _, m := range n.fams {
				if f := n.fam[m]; m.kind == matter && f.n[k] > 0 {
					o, q, h, z = o+f.own[k]/f.n[k], q+f.kin[k]/f.n[k], h+f.birth[k]/f.n[k], z+1
				}
			}
			if z > 0 {
				fmt.Fprintf(b, " %.3f/%.1f/%.1f;", o/z, math.Exp(q/z), h/z)
			}
		}
		fmt.Fprintln(b)
		var own, pair []*spell
		less, low := 0, 9.0
		var gift, giftAbs, on []float64
		for _, m := range n.fams {
			for _, k := range n.fam[m].kids {
				r := n.kid[k]
				own = append(own, &r.own)
				if r.parts1 != r.parts0 {
					less++
				}
				low = min(low, r.fadeLow)
				if r.mother {
					pair = append(pair, &r.pair)
					gift, giftAbs = append(gift, r.gift/r.step), append(giftAbs, r.giftAbs/r.step)
					if r.giftAbs > 0 {
						on = append(on, r.giftOn/r.giftAbs)
					}
				}
			}
		}
		fmt.Fprintf(b, "  согласие ребёнка (участие от половины): %s\n", held5(own))
		fmt.Fprintf(b, "  вместе с матерью-материей: %s\n", held5(pair))
		fmt.Fprintf(b, "  темпы матери и ребёнка сейчас у простого отношения: общее участие %.4f, вместе %.4f актов; рядом с простым: %.4f, %.4f (случаев %.0f / %.0f)\n",
			n.near[0]/n.nn, n.near[1]/n.nn, n.side[0]/n.ns, n.side[1]/n.ns, n.nn, n.ns)
		fmt.Fprintf(b, "  частей стало другое число у %d из %d; отход частей от рождения, наименьший %.3f\n", less, len(own), low)
		fmt.Fprintf(b, "  получено ребёнком от третьей связи за окно, в долях своего различённого: по величине середина %.5f, с знаком %+.5f; из этого в акты вместе с матерью %.3f\n",
			quant(giftAbs, .5), quant(gift, .5), quant(on, .5))
		text[i] = b.String()
	})
	fmt.Fprintf(out, "Раз %v, этажей %d, до %v (акты · Раз), окно с %v\n", c.raz, c.lid, c.till, c.till/4)
	for i, n := range rs {
		fmt.Fprint(out, text[i])
		if i == 0 {
			continue
		}
		a, s, k := drift(n.book, rs[0].book, false)
		x, y, q := drift(n.book, rs[0].book, true)
		fmt.Fprintf(out, "  рознь темпов инверсий, со связью минус без неё: братья %+.5f ± %.5f (матерей %d); дети разных матерей %+.5f ± %.5f (%d)\n", a, s, k, x, y, q)
		var hi, lo []float64 // чей темп сдвинулся: участвовавшие больше других и меньше
		var us []float64
		for _, l := range n.life {
			us = append(us, l.u/l.n)
		}
		mid := quant(us, .5)
		for p, l := range n.life {
			if z := rs[0].life[p]; z != nil && l.births >= 4 && z.births >= 4 {
				d := math.Log(z.pace() / l.pace())
				if l.u/l.n > mid {
					hi = append(hi, d)
				} else {
					lo = append(lo, d)
				}
			}
		}
		h, hs := mean(hi)
		l, ls := mean(lo)
		fmt.Fprintf(out, "  темп инверсий ребёнка стал чаще на: больше участвовавшие %+.5f ± %.5f, меньше %+.5f ± %.5f\n", h, hs/math.Sqrt(float64(len(hi))), l, ls/math.Sqrt(float64(len(lo))))
	}
}
