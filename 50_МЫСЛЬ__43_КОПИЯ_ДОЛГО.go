// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__43_КОПИЯ_ДОЛГО.go — блок 2 почты, п. 2–3: целые круги и «громче» в долгой жизни; условия и числа — `50_МЫСЛЬ__42_БЛОК_2.md`.
// Собирается вместе с копией дня и копией резонанса:
//
//	go run 50_МЫСЛЬ__39_КОПИЯ_ДЕНЬ.go 50_МЫСЛЬ__41_КОПИЯ_РЕЗОНАНС.go 50_МЫСЛЬ__43_КОПИЯ_ДОЛГО.go -mode долго -raz 0.01
//	… -mode голос -raz 0.01    насколько громко звучит материя к концу первого круга и дальше
package main

import (
	"bufio"
	"fmt"
	"math"
)

func init() {
	modes["долго"] = longTest
	modes["голос"] = voiceTest
}

// life — ребёнок-материя, проживший всё окно: качание по кругу (в долях размаха, без громкости) и усилен ли он в этот акт (согласованность, если да).
type life struct {
	path, up string
	side     int
	born     int
	song     []float32
	lift     []float32
	from, to float64 // пройдено кругов к началу и к концу окна
	last     float64
	births   int
	fade     float64
}

type longRun struct {
	why   string
	lives map[string]*life
	order []string
	loud  []float64 // громкость против рождения у всех материй с обходом в конце, по порядку списка
	gain  []float64 // усилено третьей связью за жизнь, показатель степени
}

func long(c cfg, name string, from float64) *longRun {
	r := &longRun{lives: map[string]*life{}}
	c.tempo, c.maxAlive = "а", 0
	c.acts = int(c.till / c.raz)
	ans, birth := third(name, false)
	c.answer, c.onBirth = ans, birth
	step := max(1, int(math.Round(.02/c.raz)))
	start := int(from / c.raz)
	var last *world
	c.each = func(w *world) {
		last = w
		if w.act == start {
			for _, k := range w.kids {
				if k.on > 0 {
					l := &life{path: k.path, up: k.up.path, side: k.parts[0].side, born: k.born, from: k.turn}
					r.lives[k.path] = l
					r.order = append(r.order, k.path)
				}
			}
		}
		if w.act < start || w.act%step != 0 {
			return
		}
		by := groups(w)
		for _, k := range w.kids {
			l := r.lives[k.path]
			if l == nil || k.on == 0 {
				continue
			}
			lift := 0.0
			if g := by[k.up]; g != nil && g.with >= 2 && swingOf(k)*g.sum > 0 {
				lift = abs(g.sum) / g.abs
			}
			l.song = append(l.song, float32(k.dy/k.span))
			l.lift = append(l.lift, float32(lift))
			l.to, l.last, l.births, l.fade = k.turn, float64(k.last), k.births, k.fade
		}
	}
	r.why = newWorld(c).run()
	if last != nil {
		for _, k := range last.kids {
			if k.on > 0 {
				r.loud = append(r.loud, k.fade)
				r.gain = append(r.gain, k.aRes)
			}
		}
	}
	return r
}

type duo struct {
	ratio, chord, lift float64
	same, twins        bool
}

func duos(r *longRun) []duo {
	n := 0
	for _, l := range r.lives {
		n = max(n, len(l.song))
	}
	fam := map[string][]*life{}
	var ups []string
	for _, p := range r.order {
		l := r.lives[p]
		if len(l.song) < n || l.to <= l.from {
			continue
		}
		if fam[l.up] == nil {
			ups = append(ups, l.up)
		}
		fam[l.up] = append(fam[l.up], l)
	}
	var out []duo
	for _, u := range ups {
		ls := fam[u]
		for i, a := range ls {
			for _, b := range ls[:i] {
				top, low, both := 0.0, 0.0, 0.0
				for t := range a.song {
					x, y := float64(a.song[t]), float64(b.song[t])
					top += abs(x + y)
					low += abs(x) + abs(y)
					both += float64(min(a.lift[t], b.lift[t]))
				}
				ta, tb := a.to-a.from, b.to-b.from
				out = append(out, duo{min(ta/tb, tb/ta), top / low, both / float64(n), a.side == b.side, a.born == b.born})
			}
		}
	}
	return out
}

// bump — насколько величина у отношения x (не дальше 0,01) выше, чем у соседних (0,02–0,05 с обеих сторон).
func bump(ps []duo, x float64, f func(duo) float64) (d float64, in int) {
	var a, lo, hi []float64
	for _, p := range ps {
		switch q := p.ratio - x; {
		case abs(q) <= .01:
			a = append(a, f(p))
		case q <= -.02 && q >= -.05:
			lo = append(lo, f(p))
		case q >= .02 && q <= .05:
			hi = append(hi, f(p))
		}
	}
	if len(a) < 10 || len(lo) < 10 || len(hi) < 10 {
		return math.NaN(), len(a)
	}
	m, _ := mean(a)
	l, _ := mean(lo)
	h, _ := mean(hi)
	return m - (l+h)/2, len(a)
}

var easy = []struct {
	n string
	x float64
}{{"1:2", .5}, {"2:3", 2. / 3}, {"3:4", .75}}

// plain — непростые отношения для сверки: не ближе 0,03 к 1:2, 2:3, 3:4.
func plain() []float64 {
	var xs []float64
	for x := .36; x < .94; x += .01 {
		ok := true
		for _, s := range easy {
			ok = ok && abs(x-s.x) >= .03
		}
		if ok {
			xs = append(xs, x)
		}
	}
	return xs
}

func bumps(ps []duo, f func(duo) float64) string {
	var bg []float64
	for _, x := range plain() {
		if d, _ := bump(ps, x, f); !math.IsNaN(d) {
			bg = append(bg, d)
		}
	}
	_, sd := mean(bg)
	b := ""
	for _, s := range easy {
		d, n := bump(ps, s.x, f)
		b += fmt.Sprintf(" %s %+.4f (пар %d);", s.n, d, n)
	}
	return b + fmt.Sprintf(" у непростых разброс %.4f (отношений %d)", sd, len(bg))
}

// nearSimple — доля пар не дальше 0,01 от 1:2, 2:3, 3:4 и то же в среднем у непростых троек.
func nearSimple(ps []duo) string {
	at := func(x float64) float64 {
		n := 0
		for _, p := range ps {
			if abs(p.ratio-x) <= .01 {
				n++
			}
		}
		return float64(n) / float64(len(ps))
	}
	b := ""
	for _, s := range easy {
		b += fmt.Sprintf(" %s %.4f против соседних %.4f;", s.n, at(s.x), (at(s.x-.03)+at(s.x+.03))/2)
	}
	return b
}

func longTest(out *bufio.Writer, c cfg) {
	if c.till == 0 {
		c.till = 40
	}
	if c.lid == 0 {
		c.lid = 2
	}
	from := 15.0
	hows := []struct {
		n, link string
		walk    bool
	}{
		{"части шагают (8.147), без третьей связи", "", true},
		{"части шагают (8.147), «громче»", "громче", true},
		{"части едут с Г (снято 8.147, для сравнения), без третьей связи", "", false},
		{"части едут с Г (снято 8.147, для сравнения), «громче»", "громче", false},
	}
	rs := make([]*longRun, len(hows))
	parallel(len(hows), func(i int) {
		k := c
		k.walk = hows[i].walk
		rs[i] = long(k, hows[i].link, from)
	})
	fmt.Fprintf(out, "Раз %v, этажей %d, до %v (акты · Раз), окно с %v\n", c.raz, c.lid, c.till, from)
	for i, r := range rs {
		fmt.Fprintf(out, "\n%s: %s\n", hows[i].n, r.why)
		fmt.Fprintf(out, "  громкость в конце против рождения: середина %.3g, девять из десяти ниже %.3g, наибольшая %.3g; усилено за жизнь (показатель) в среднем %.3f\n",
			quant(r.loud, .5), quant(r.loud, .9), quant(r.loud, 1), first(mean(r.gain)))
		ps := duos(r)
		var turns []float64
		for _, l := range r.lives {
			turns = append(turns, l.to-l.from)
		}
		if len(ps) == 0 {
			continue
		}
		fmt.Fprintf(out, "  проживших окно %d, кругов за окно: середина %.1f, наибольшее %.1f; пар %d\n", len(r.lives), quant(turns, .5), quant(turns, 1), len(ps))
		for _, same := range []bool{true, false} {
			var part, twins []duo
			for _, p := range ps {
				if p.same == same {
					part = append(part, p)
					if p.twins {
						twins = append(twins, p)
					}
				}
			}
			if len(part) == 0 {
				continue
			}
			where := map[bool]string{true: "в одну сторону", false: "в разные стороны"}[same]
			var ch, li []float64
			for _, p := range part {
				ch, li = append(ch, p.chord), append(li, p.lift)
			}
			fmt.Fprintf(out, "  %s, пар %d (рождённых вместе %d): согласованность %.4f, общее усиление %.4f\n", where, len(part), len(twins), first(mean(ch)), first(mean(li)))
			fmt.Fprintf(out, "    согласованность, простое минус соседние:%s\n", bumps(part, func(d duo) float64 { return d.chord }))
			fmt.Fprintf(out, "    общее усиление, простое минус соседние:%s\n", bumps(part, func(d duo) float64 { return d.lift }))
			fmt.Fprintf(out, "    доля пар у простых отношений:%s\n", nearSimple(part))
		}
		if i%2 == 1 {
			for _, same := range []bool{true, false} {
				fmt.Fprintf(out, "  сближение, %s: %s\n", map[bool]string{true: "в одну сторону", false: "в разные"}[same], closer(r, rs[i-1], same))
			}
		}
	}
}

func first(m, _ float64) float64 { return m }

// closer — рознь двух детей одной матери со связью минус без неё, те же двое: по темпу инверсий и по кругам за окно.
func closer(run, base *longRun, same bool) string {
	a, b := map[string]stand{}, map[string]stand{}
	for _, x := range []struct {
		r *longRun
		m map[string]stand
	}{{run, a}, {base, b}} {
		for p, l := range x.r.lives {
			if l.births > 0 && l.to > l.from {
				x.m[p] = stand{l.last, l.to - l.from, 0, 0, l.births, l.side, l.up}
			}
		}
	}
	return apart(a, b, same)
}

// voiceTest — громкость материи (отход частей от места Г против рождения) к концу каждого своего круга.
func voiceTest(out *bufio.Writer, c cfg) {
	if c.till == 0 {
		c.till = 20
	}
	if c.lid == 0 {
		c.lid = 2
	}
	c.walk, c.tempo, c.maxAlive = true, "а", 0
	for _, name := range []string{"", "громче"} {
		k := c
		k.acts = int(k.till / k.raz)
		k.answer, k.onBirth = third(name, false)
		seen := map[int][]float64{}
		age := map[int][]float64{}
		k.each = func(w *world) {
			for _, s := range w.kids {
				if s.on == 0 {
					continue
				}
				if n := int(s.turn); n >= 1 && n <= 5 && int(s.turn-s.tempo) < n {
					seen[n] = append(seen[n], s.fade)
					age[n] = append(age[n], float64(w.act-s.born)*w.raz)
				}
			}
		}
		why := newWorld(k).run()
		fmt.Fprintf(out, "Раз %v, третья связь «%s»: %s\n", k.raz, name, why)
		for n := 1; n <= 5; n++ {
			fmt.Fprintf(out, "  к концу %d-го круга (материй %d): возраст %.2f, громкость против рождения — середина %.4f, от %.4f до %.4f\n",
				n, len(seen[n]), quant(age[n], .5), quant(seen[n], .5), quant(seen[n], 0), quant(seen[n], 1))
		}
	}
}
