// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__50_КОПИЯ_БЛОК_5.go — блок 5 почты: что третья связь делает с согласными; кончившийся внутри материи — прежними различиями матери.
// Условия и числа — `50_МЫСЛЬ__49_БЛОК_5.md`. Собирается вместе с `39`, `41`, `43`, `45`, `46`, `48`:
//
//	go run 50_МЫСЛЬ__39_КОПИЯ_ДЕНЬ.go 50_МЫСЛЬ__41_КОПИЯ_РЕЗОНАНС.go 50_МЫСЛЬ__43_КОПИЯ_ДОЛГО.go 50_МЫСЛЬ__45_КОПИЯ_ЧАСТИ.go 50_МЫСЛЬ__46_КОПИЯ_МЕРЫ.go 50_МЫСЛЬ__48_КОПИЯ_БЛОК_4.go 50_МЫСЛЬ__50_КОПИЯ_БЛОК_5.go -mode …
//	-mode действие -lid 2 -till 40     все прочтения рядом, долго
//	-mode первые                       первые роды до 6-го этажа с каждым прочтением
//	-mode мера                         мера с долями участия против формы 12 (`48`)
//	-mode весь                         блок 5, п. 3: концы с -back и по нынешнему правилу
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"strings"
)

func init() {
	modes["действие"] = deeds
	modes["первые"] = firstBirths
	modes["мера"] = sameMeasure
	modes["весь"] = wholeBack
}

// «сдвиг» и «поровну» — не прочтения, а проверка: тот же ответ, но доля участия чужая (соседа по списку) или одна на всех.
var ways = []string{"без третьей связи", "Поле", "Поле, участие чужое", "Поле, участие поровну", "круги", "Поле при родах", "громче"}

// curve — форма круга, данная рождением: в ходе «доля своего пути» (8.152) все отходы частей меняются одинаково, форма прежняя.
func (s *sab) curve() {
	if s.self != nil {
		return
	}
	a := make([]float64, grid)
	t := *s
	for i := range a {
		t.phase = (float64(i) + .5) / grid
		t.excess()
		a[i] = t.dy
		s.self0 += a[i] * a[i] / grid
	}
	s.self = make([]float64, grid)
	for d := range s.self {
		x := 0.0
		for i := range a {
			x += a[i] * a[(i+d)%grid]
		}
		s.self[d] = x / grid / s.self0
	}
}

func (s *sab) lies(x float64) float64 {
	p := frac(x) * grid
	i := int(p)
	f := p - float64(i)
	return s.self[i%grid]*(1-f) + s.self[(i+1)%grid]*f
}

// accordOf — мера 8.153 (форма 12) и доля участия каждого в лучшем возврате: замкнувшийся — 1; вернувшийся — насколько его круг лёг сам на себя, не меньше
// нуля [Г, моё]; остальные — 0. e — вес круга в состоянии матери.
func accordOf(rs []*sab, e []float64) (best float64, u []float64, who int, turns float64) {
	mid, all := 0.0, 0.0
	for i, r := range rs {
		mid += r.tempo / float64(len(rs))
		all += e[i]
	}
	if *beat20 { // `53`, блок 20, п. 3
		for _, r := range rs {
			mid = max(mid, r.tempo)
		}
	}
	at := 0.0
	for i := range rs {
		if all-e[i] <= 0 {
			continue
		}
		for k := 1.0; ; k++ {
			s := k / rs[i].tempo
			if s*mid*best >= 1 || s*mid > 2000 {
				break
			}
			x := 0.0
			left, need := all-e[i], best*(all-e[i])*s*mid // дальше считать незачем, если лучшего уже не выйдет: лежит круг на себе не больше чем на 1
			for j, r := range rs {
				if j == i {
					continue
				}
				if x+left < need {
					break
				}
				left -= e[j]
				if n := math.Round(s*r.tempo + 1e-9); (n != k || abs(s*r.tempo-k) < k*r.same) && n != 0 {
					x += e[j] * r.lies(s*r.tempo)
				}
			}
			if v := x / (all - e[i]) / (s * mid); v > best {
				best, who, turns, at = v, i, k, s
			}
		}
	}
	u = make([]float64, len(rs))
	if best <= 0 {
		return
	}
	for j, r := range rs {
		if j == who {
			u[j] = 1
		} else if n := math.Round(at*r.tempo + 1e-9); (n != turns || abs(at*r.tempo-turns) < turns*r.same) && n != 0 {
			u[j] = max(0, r.lies(at*r.tempo))
		}
	}
	return
}

type choir struct {
	m  *sab
	rs []*sab
	um float64 // участие самой матери в согласии внутри неё
}

// choirs — у каждой матери: её собственный круг, если она материя, и круги её детей. Порядок — по списку.
func choirs(w *world) (out []*choir) {
	by := map[*sab]*choir{}
	for _, k := range w.kids {
		if k.on == 0 || k.tempo == 0 || k.gone {
			continue
		}
		c := by[k.up]
		if c == nil {
			c = &choir{m: k.up}
			if k.up.on > 0 && k.up.tempo > 0 {
				c.rs = append(c.rs, k.up)
			}
			by[k.up] = c
			out = append(out, c)
		}
		c.rs = append(c.rs, k)
	}
	return
}

type book struct {
	usual, more float64 // обычный ответ Поля согласным детям и прибавка, по величине
	meas        []float64
	jump, acts  float64 // насколько за акт меняется доля участия (в среднем на круг)
	flips       float64
	was         map[*sab]*choice
	life        map[string]*span5
	wave, waves float64 // «круги»: прибавка к волнам мать — ребёнок и сами эти волны
	from        float64

	// Для ночной копии (`53`): замеры и другая доля участия. Пусто — всё как в блоке 5.
	seen   func(w *world, ch *choir, best float64, u []float64)
	gift   func(k *sab, x float64)
	giftUp func(m *sab, x float64) // `57`: то же, данное матери
	smooth func(rs []*sab, e []float64) []float64
	both   bool    // 8.154: мать, если её круг среди согласных, получает ту же прибавку
	moreUp float64 // из прибавки — матерям
}

type choice struct {
	who   *sab
	turns float64
	u     map[*sab]float64
}

// span5 — один круг за окно: участие, темп, роды.
type span5 struct {
	up           string
	mother       bool // мать — материя
	u, um, n     float64
	first, last  float64
	births       float64
	turn0, turn1 float64
	act0, act1   float64
	extra        float64
}

func act5(c *cfg, name string, from float64) *book {
	b := &book{was: map[*sab]*choice{}, life: map[string]*span5{}, from: from}
	var now []*choir
	c.before = func(w *world) {
		for _, k := range w.kids {
			k.loud, k.agree, k.accord = 0, 0, 0
		}
		w.car.accord = 0
		now = now[:0]
		for _, ch := range choirs(w) {
			if len(ch.rs) < 2 {
				continue
			}
			e := make([]float64, len(ch.rs))
			for i, s := range ch.rs {
				s.curve()
				size := s.size
				if s == ch.m {
					size = 1
				}
				a := size * (1 - s.had()) * s.fade
				e[i] = a * a * s.self0
			}
			best, u, who, turns := accordOf(ch.rs, e)
			if b.smooth != nil { // `53`: доля участия ровно, а не по одному лучшему возврату
				u = b.smooth(ch.rs, e)
			}
			ch.m.accord = best
			if ch.rs[0] == ch.m {
				ch.um = u[0]
			}
			now = append(now, ch)
			look := w.since() >= from
			if look {
				b.meas = append(b.meas, best)
				c := &choice{ch.rs[who], turns, map[*sab]float64{}}
				old := b.was[ch.m]
				for i, s := range ch.rs {
					c.u[s] = u[i]
				}
				if old != nil {
					n, d := 0.0, 0.0
					for i, s := range ch.rs {
						if x, ok := old.u[s]; ok {
							n, d = n+1, d+abs(x-u[i])
						}
					}
					if n > 0 {
						b.acts++
						b.jump += d / n
						if old.who != c.who || old.turns != c.turns {
							b.flips++
						}
					}
				}
				b.was[ch.m] = c
			}
			for i, s := range ch.rs {
				if s != ch.m {
					s.agree = u[i]
				}
				if name == "громче" && s != ch.m { // состояние, а не накопление (8.150)
					s.loud = best * u[i]
				}
				if !look || s == ch.m {
					continue
				}
				l := b.life[s.path]
				if l == nil {
					l = &span5{up: ch.m.path, mother: ch.m.kind == matter, turn0: s.turn, act0: float64(w.act)}
					b.life[s.path] = l
				}
				l.u += u[i]
				if ch.rs[0] == ch.m {
					l.um += u[i] * u[0]
				}
				l.n++
				l.turn1, l.act1 = s.turn, float64(w.act)
			}
			if look && b.seen != nil {
				b.seen(w, ch, best, u)
			}
		}
	}
	birth := func(w *world, m *sab) {
		if l := b.life[m.path]; l != nil {
			if t := float64(w.act); l.births == 0 {
				l.first, l.last, l.births = t, t, 1
			} else {
				l.last = t
				l.births++
			}
		}
		if name != "Поле при родах" {
			return
		}
		for _, k := range w.kids {
			if k.up == m {
				k.due += k.pot
			}
		}
	}
	c.onBirth = birth
	c.answer = func(w *world) {
		for _, k := range w.kids {
			if k.due != 0 {
				give(k, k.due)
				b.more += abs(k.due)
				k.due = 0
			}
			k.pot = 0
		}
		for _, ch := range now {
			m := ch.m
			a := w.raz * (m.all/(1+m.S) - w.voice(m))
			rs := ch.rs
			if rs[0] == m {
				rs = rs[1:]
			}
			if b.both && len(rs) < len(ch.rs) && !m.gone { // 8.154, поправка 1: мать среди согласных получает то же, в своей мере
				x := a * m.accord * ch.um * w.hears(m)
				give(m, x)
				if b.giftUp != nil {
					b.giftUp(m, x)
				}
				if w.since() >= from {
					b.usual += abs(a)
					b.more += abs(x)
					b.moreUp += abs(x)
				}
			}
			sum := 0.0
			for _, k := range rs {
				sum += k.agree
			}
			for i, k := range rs {
				if k.gone {
					continue
				}
				x := a * m.accord * w.hears(k) // `80`, (г); без правила — единица
				if w.since() >= from {
					b.usual += abs(a)
				}
				switch name {
				case "Поле", "Поле при родах":
					x *= k.agree
				case "Поле, участие чужое":
					x *= rs[(i+1)%len(rs)].agree
				case "Поле, участие поровну":
					x *= sum / float64(len(rs))
				default:
					continue
				}
				if name == "Поле при родах" {
					k.pot = x // не копится: на роды идёт только то, что есть в этот акт
					continue
				}
				give(k, x)
				if w.since() >= from {
					if b.gift != nil {
						b.gift(k, x)
					}
					b.more += abs(x)
				}
			}
		}
	}
	if name == "круги" {
		c.extra = func(w *world, pz bool) {
			pick := func(k *sab) float64 {
				if pz {
					return k.stepP
				}
				return k.step
			}
			for _, ch := range now {
				m := ch.m
				if m.accord == 0 {
					continue
				}
				rs, um := ch.rs, 0.0
				if rs[0] == m {
					rs, um = rs[1:], ch.um
				}
				// Мать — ребёнок. Обычная доля: вниз Раз · камень матери / место детей, вверх Раз · камень · вес / всё место матери. Прибавка — только камень самого
				// сабита и только до другого согласного, дальше не идёт [Г, моё].
				tot, size := 0.0, 0.0
				for _, k := range rs {
					g := m.accord * um * k.agree
					down := w.raz * pick(m) / m.S * g
					k.got += down
					m.gave += down * k.size
					up := w.raz * pick(k) * k.size / (1 + m.S) * g
					m.got += up
					k.gave += up / k.size
					if pz && !w.lone && w.since() >= from {
						b.wave += abs(down) + abs(up)
						b.waves += w.raz*abs(pick(m))/m.S + w.raz*abs(pick(k))*k.size/(1+m.S)
					}
					if d := m.S - k.place; d > 0 {
						tot += w.raz * w.raz * pick(k) * k.size / (1 + m.S) / d * k.agree
					}
					size += k.size * k.agree
				}
				// Брат — брат: обычная доля Раз · (дошедшее до матери) / место остальных.
				for _, k := range rs {
					d := m.S - k.place
					if d <= 0 {
						continue
					}
					own := w.raz * w.raz * pick(k) * k.size / (1 + m.S) / d * k.agree
					k.got += m.accord * k.agree * (tot - own)
					k.gave += m.accord * own * (size - k.size*k.agree) / k.size
				}
			}
		}
	}
	return b
}

func (l *span5) pace() float64 { return (l.last - l.first) / (l.births - 1) }

func (l *span5) tempo() float64 { return (l.turn1 - l.turn0) / (l.act1 - l.act0) }

// near5 — рознь темпов инверсий у двоих: с третьей связью минус без неё, те же двое. По матерям; вес пары — участие обоих (weigh) или один на всех.
func near5(run, base *book, weigh bool) (m, sem, was float64, n int) {
	type two struct{ a, b string }
	fam := map[string][]string{}
	for p, l := range run.life {
		if b := base.life[p]; b != nil && l.births >= 4 && b.births >= 4 {
			fam[l.up] = append(fam[l.up], p)
		}
	}
	var d, w0 []float64
	for _, ps := range fam {
		if len(ps) < 3 {
			continue
		}
		s, z, k := 0.0, 0.0, 0.0
		for i, p := range ps {
			for _, q := range ps[:i] {
				a, b, x, y := run.life[p], run.life[q], base.life[p], base.life[q]
				g := 1.0
				if weigh {
					g = a.u / a.n * b.u / b.n
				}
				r0 := abs(math.Log(x.pace() / y.pace()))
				s += g * (abs(math.Log(a.pace()/b.pace())) - r0)
				z += g * r0
				k += g
			}
		}
		if k > 0 {
			d, w0 = append(d, s/k), append(w0, z/k)
		}
	}
	m, sd := mean(d)
	was, _ = mean(w0)
	return m, sd / math.Sqrt(float64(len(d))), was, len(d)
}

// up5 — то же по вертикали: ребёнок и его мать-материя.
func up5(run, base *book) (m, sem, was float64, n int) {
	var d, w0 []float64
	for p, l := range run.life {
		b := base.life[p]
		if b == nil || !l.mother || l.births < 4 || b.births < 4 {
			continue
		}
		a, x := run.life[l.up], base.life[l.up]
		if a == nil || x == nil || a.births < 4 || x.births < 4 {
			continue
		}
		r0 := abs(math.Log(x.pace() / b.pace()))
		d, w0 = append(d, abs(math.Log(a.pace()/l.pace()))-r0), append(w0, r0)
	}
	m, sd := mean(d)
	was, _ = mean(w0)
	return m, sd / math.Sqrt(float64(len(d))), was, len(d)
}

// simple5 — доля пар кругов одной матери, чьё отношение темпов за окно не дальше 0,01 от 1:2, 2:3, 3:4, и такая же у соседних отношений (на 0,02–0,04 в стороне).
func simple5(r *book) (in, side float64, pairs int) {
	fam := map[string][]float64{}
	for _, l := range r.life {
		if l.act1 > l.act0 && l.births >= 2 {
			fam[l.up] = append(fam[l.up], l.tempo())
		}
	}
	for _, ts := range fam {
		for i, x := range ts {
			for _, y := range ts[:i] {
				q := min(x, y) / max(x, y)
				pairs++
				for _, z := range ratios[1:] {
					if d := abs(q - z); d <= .01 {
						in++
					} else if d > .02 && d <= .04 {
						side += .5
					}
				}
			}
		}
	}
	return in / float64(pairs), side / float64(pairs), pairs
}

func deeds(out *bufio.Writer, c cfg) {
	razs := []float64{.034, .01, .0034}
	if c.lid == 0 {
		c.lid = 2
	}
	if c.till == 0 {
		c.till = 40
	}
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "raz" {
			razs = []float64{c.raz}
		}
	})
	all := make([]*book, len(razs)*len(ways))
	text := make([]string, len(all))
	parallel(len(all), func(i int) {
		k := c
		k.raz, k.share, k.catch, k.check, k.maxAlive, k.mild = razs[i/len(ways)], true, true, true, 0, true
		k.acts = int(k.till / k.raz)
		b := act5(&k, ways[i%len(ways)], k.till/4)
		w := newWorld(k)
		why := w.run()
		all[i] = b
		t := fmt.Sprintf("Раз %v, %s: %s; вложенных %d; вкладов не выше равенства %d, наименьший %.4f; отдано минус дошло %.2g\n", k.raz, ways[i%len(ways)], why, len(w.kids), w.mildN, w.low, w.gapPay)
		t += fmt.Sprintf("  мера у матерей: середина %.4f, от %.4f до %.4f; прибавка к обычному ответу согласным детям %.4f; за акт участие меняется на %.4f, замкнувшийся сменился в %.3f случаев\n",
			quant(b.meas, .5), quant(b.meas, 0), quant(b.meas, 1), (b.more+b.wave)/(b.usual+b.waves), b.jump/b.acts, b.flips/b.acts)
		text[i] = t
	})
	for i, t := range text {
		fmt.Fprint(out, t)
		base, b := all[i-i%len(ways)], all[i]
		in, side, n := simple5(b)
		fmt.Fprintf(out, "  темпы кругов: у простых отношений %.4f пар, рядом %.4f (пар %d)\n", in, side, n)
		var us, ums []float64
		for _, l := range b.life {
			if l.births >= 4 {
				us = append(us, l.u/l.n)
				if l.mother {
					ums = append(ums, l.um/l.n)
				}
			}
		}
		fmt.Fprintf(out, "  доля участия круга, средняя за окно (только для отчёта): середина %.3f, десятая доля %.3f, девять десятых %.3f; вместе с матерью: середина %.3f\n", quant(us, .5), quant(us, .1), quant(us, .9), quant(ums, .5))
		if b == base {
			continue
		}
		m, s, was, k := near5(b, base, true)
		fmt.Fprintf(out, "  рознь темпов инверсий, братья, по участию: без связи %.5f, со связью %+.5f ± %.5f (матерей %d)", was, m, s, k)
		m, s, was, k = near5(b, base, false)
		fmt.Fprintf(out, "; все поровну: %.5f, %+.5f ± %.5f", was, m, s)
		m, s, was, k = up5(b, base)
		fmt.Fprintf(out, "; мать с ребёнком: %.5f, %+.5f ± %.5f (пар %d)\n", was, m, s, k)
	}
}

func firstBirths(out *bufio.Writer, c cfg) {
	razs := []float64{.1, .034, .01, .0034}
	text := make([]string, len(razs)*len(ways))
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.share, k.catch, k.check, k.floors = razs[i/len(ways)], true, true, true, 6
		act5(&k, ways[i%len(ways)], 0)
		w := newWorld(k)
		why := w.run()
		var f []string
		for n := 2; w.floorAct[n] > 0; n++ {
			f = append(f, fmt.Sprint(w.floorAct[n]))
		}
		text[i] = fmt.Sprintf("Раз %v, %s: %s; первые роды %s; доля чужого %.4f; наименьший вклад %.4f; отдано минус дошло %.2g\n", k.raz, ways[i%len(ways)], why, strings.Join(f, " "), w.alien1, w.low, w.gapPay)
	})
	for _, t := range text {
		fmt.Fprint(out, t)
	}
}

// sameMeasure — запись меры здесь короткая; против неё — форма 12 из `48` на тех же кругах.
func sameMeasure(out *bufio.Writer, c cfg) {
	k := c
	k.raz, k.share, k.catch, k.maxAlive, k.lid, k.acts = .01, true, true, 0, 3, 600
	w := newWorld(k)
	w.run()
	n, gap := 0, 0.0
	for _, ch := range choirs(w) {
		if len(ch.rs) < 2 {
			continue
		}
		var rs []*ring
		var t, e []float64
		for _, s := range ch.rs {
			size := s.size
			if s == ch.m {
				size = 1
			}
			s.curve()
			a := size * (1 - s.had()) * s.fade
			e = append(e, a*a*s.self0)
			rs, t = append(rs, ringOf(s, size)), append(t, s.tempo)
		}
		x, _, _, _ := accordOf(ch.rs, e)
		gap = max(gap, abs(x-whole(rs, t, math.Round, true)))
		n++
	}
	fmt.Fprintf(out, "матерей %d, наибольшая разница с формой 12: %.2g\n", n, gap)
}

func wholeBack(out *bufio.Writer, c cfg) {
	razs := []float64{.1, .034, .01, .0034}
	text := make([]string, 2*len(razs))
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.back, k.share, k.catch, k.check, k.maxAlive = razs[i/2], i%2 == 1, true, true, i/2 != 3, 60000
		w := newWorld(k)
		why := w.run()
		var f []string
		for n := 2; n <= 6; n++ {
			f = append(f, fmt.Sprint(w.floorAct[n]))
		}
		text[i] = fmt.Sprintf("Раз %v, прежними различиями %v: %s; первые роды %s; концов %d; наименьший вклад %.5f; среднее частей минус место Г %.2g\n",
			k.raz, k.back, why, strings.Join(f, " "), w.ends, w.low, w.gapMean)
	})
	for _, t := range text {
		fmt.Fprint(out, t)
	}
}
