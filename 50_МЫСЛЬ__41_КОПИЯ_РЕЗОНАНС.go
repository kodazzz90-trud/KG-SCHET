// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__41_КОПИЯ_РЕЗОНАНС.go — третья связь (A24) и «мать тает»; прочтения, условия, числа — `50_МЫСЛЬ__40_ТРЕТЬЯ_СВЯЗЬ.md`.
// Собирается вместе с копией дня:
//
//	go run 50_МЫСЛЬ__39_КОПИЯ_ДЕНЬ.go 50_МЫСЛЬ__41_КОПИЯ_РЕЗОНАНС.go -mode резонанс -cut 4
//	… -mode кратность           видит ли согласованность отношение темпов: два настоящих круга, от трети круга до многих
//	… -mode жизнь -cut 4        «Запас» почты: жизнь от родов до родов против формулы места
//	… -mode мать -raz 0.01     два этажа, долго: первая материя и её дети
//
// Во всех счётах части шагают от своего места (8.147), темп Раз · (П − З) (8.146).
package main

import (
	"bufio"
	"fmt"
	"math"
)

func init() {
	modes["резонанс"] = resonance
	modes["кратность"] = ratioTest
	modes["мать"] = motherTest
	modes["жизнь"] = lifeTest
}

var readings = []string{"без третьей связи", "Г/Пр поверх", "Г/Пр вместо", "место", "роды, накоплено", "роды, состояние", "громче"}

// swingOf — качание ребёнка в мере матери: вес · своя Г · (место части с избытком − место Г).
func swingOf(k *sab) float64 { return k.size * (1 - k.had()) * k.off() }

type group struct {
	kids []*sab
	s    []float64
	sum  float64
	abs  float64
	with int // согласных
}

func groups(w *world) map[*sab]*group {
	by := map[*sab]*group{}
	for _, k := range w.kids {
		if k.on == 0 || k.gone {
			continue
		}
		g := by[k.up]
		if g == nil {
			g = &group{}
			by[k.up] = g
		}
		x := swingOf(k)
		g.kids, g.s = append(g.kids, k), append(g.s, x)
		g.sum += x
		g.abs += abs(x)
	}
	for _, g := range by {
		for _, x := range g.s {
			if x*g.sum > 0 {
				g.with++
			}
		}
	}
	return by
}

// give — ответ a в Г/Пр, как у Поля: качание к П — Г больше (A19).
func give(k *sab, a float64) {
	k.face -= a
	k.aRes += abs(a)
}

func third(name string, sing bool) (func(*world), func(*world, *sab)) {
	answer := func(w *world) {
		by := groups(w)
		for _, k := range w.kids { // порядок списка, а не словаря: счёт воспроизводим
			if k.due != 0 {
				give(k, k.due)
				k.due = 0
			}
		}
		for _, m := range append([]*sab{w.car}, w.kids...) {
			g := by[m]
			if g == nil {
				continue
			}
			if sing {
				for i, k := range g.kids {
					k.song = append(k.song, g.s[i])
				}
			}
			if g.with < 2 {
				continue
			}
			a := w.raz * g.sum / (1 + m.S)
			all, own := 0.0, 0.0
			for i, k := range g.kids {
				all += k.size
				if g.s[i]*g.sum > 0 {
					own += k.size
				}
			}
			for i, k := range g.kids {
				in := g.s[i]*g.sum > 0
				switch name {
				case "Г/Пр поверх":
					if in {
						give(k, a)
					}
				case "Г/Пр вместо": // каждый уже получил a от Поля: лишнее назад, согласным — их часть
					if in {
						give(k, a*(all/own-1))
					} else {
						give(k, -a)
					}
				case "место":
					if in {
						k.p -= a / 2
						k.ground -= a
						for j := range k.licks {
							k.licks[j].y -= a
						}
						k.aRes += a * float64(sign(a))
						k.exchange()
					}
				case "роды, накоплено":
					if in {
						k.pot += a
					}
				case "громче":
					if in {
						k.fade *= 1 + w.raz*abs(g.sum)/g.abs
						k.aRes += w.raz * abs(g.sum) / g.abs
					}
				}
			}
		}
	}
	birth := func(w *world, m *sab) {
		switch name {
		case "роды, накоплено":
			for _, k := range w.kids {
				if k.up == m {
					k.due, k.pot = k.due+k.pot, 0
				}
			}
		case "роды, состояние":
			if g := groups(w)[m]; g != nil && g.with >= 2 {
				all := 1.0
				for _, k := range w.kids {
					if k.up == m {
						all += k.size * (1 + k.S)
					}
				}
				for i, k := range g.kids {
					if g.s[i]*g.sum > 0 {
						k.due += w.raz * g.sum / all
					}
				}
			}
		}
	}
	return answer, birth
}

// pair — двое детей одной матери, только для отчёта: отношение пройденного за СЕЙЧАС матери и согласованность их качаний за него.
type pair struct {
	ratio, chord float64
	same         bool // круг в одну сторону
}

// stand — что известно о ребёнке в снимке.
type stand struct {
	last, tempo, res, pr float64
	births, side         int
	up                   string
}

type outcome struct {
	why   string
	shots []map[string]stand
	pairs []pair
	share []float64 // третья связь за жизнь / Пр из различий у родивших, по порядку
}

func trial(c cfg, name string, times []float64, sing bool) *outcome {
	o := &outcome{}
	c.walk, c.tempo = true, "а"
	ans, birth := third(name, sing)
	c.answer = ans
	c.onBirth = func(w *world, m *sab) {
		birth(w, m)
		if !sing {
			return
		}
		var ks []*sab
		for _, k := range w.kids {
			if k.up == m && len(k.song) > 0 {
				ks = append(ks, k)
			}
		}
		for i, a := range ks {
			for _, b := range ks[:i] {
				if len(a.song) != len(b.song) || len(a.song) < 5 { // оба прожили это СЕЙЧАС с начала
					continue
				}
				top, low, ta, tb := 0.0, 0.0, 0.0, 0.0
				for t := range a.song {
					top += abs(a.song[t]/a.size + b.song[t]/b.size) // в своей мере: иначе решает вес, а не ритм
					low += abs(a.song[t]/a.size) + abs(b.song[t]/b.size)
				}
				ta, tb = a.tempo, b.tempo
				o.pairs = append(o.pairs, pair{min(ta/tb, tb/ta), top / low, a.parts[0].side == b.parts[0].side})
			}
		}
		for _, k := range w.kids {
			if k.up == m {
				k.song = nil
			}
		}
	}
	at := 0
	c.each = func(w *world) {
		if w.floorAct[1] == 0 || at == len(times) || w.since() < times[at] {
			return
		}
		at++
		shot := map[string]stand{}
		for _, k := range w.kids {
			if k.on > 0 && k.births > 0 {
				shot[k.path] = stand{float64(k.last), k.tempo, k.aRes, k.had(), k.births, k.parts[0].side, k.up.path}
			}
		}
		o.shots = append(o.shots, shot)
		if at == len(times) {
			w.acts = w.act
		}
	}
	o.why = newWorld(c).run()
	return o
}

// apart — рознь двух детей одной матери: по темпу инверсий (длина последней жизни) и по темпу круга; разность с прогоном без третьей связи, те же двое.
func apart(run, base map[string]stand, same bool) string {
	fam := map[string][]string{}
	for p, s := range run {
		if b, ok := base[p]; ok && b.births == s.births && b.up == s.up {
			fam[s.up] = append(fam[s.up], p)
		}
	}
	var dl, dt, was []float64
	for _, ps := range fam {
		l, t, w0, n := 0.0, 0.0, 0.0, 0.0
		for i := range ps {
			for _, q := range ps[:i] {
				a, b, x, y := run[ps[i]], run[q], base[ps[i]], base[q]
				if (a.side == b.side) != same {
					continue
				}
				n++
				w0 += abs(math.Log(x.last / y.last))
				l += abs(math.Log(a.last/b.last)) - abs(math.Log(x.last/y.last))
				t += abs(math.Log(a.tempo/b.tempo)) - abs(math.Log(x.tempo/y.tempo))
			}
		}
		if n > 0 {
			dl, dt, was = append(dl, l/n), append(dt, t/n), append(was, w0/n)
		}
	}
	ml, sl := mean(dl)
	mt, st := mean(dt)
	mw, _ := mean(was)
	n := math.Sqrt(float64(len(dl)))
	return fmt.Sprintf("семей %d; рознь темпов инверсий без связи %.4f, со связью %+.4f ± %.4f; рознь темпов круга %+.4f ± %.4f", len(dl), mw, ml, sl/n, mt, st/n)
}

// atRatios — условие 3: согласованность у простого отношения (не дальше 0,01) против соседних (0,01–0,04).
func atRatios(ps []pair, same bool) string {
	b := ""
	for _, r := range []struct {
		n string
		x float64
	}{{"1:2", .5}, {"2:3", 2. / 3}, {"3:4", .75}} {
		var in, out []float64
		for _, p := range ps {
			if p.same != same {
				continue
			}
			if d := abs(p.ratio - r.x); d <= .01 {
				in = append(in, p.chord)
			} else if d <= .04 {
				out = append(out, p.chord)
			}
		}
		mi, si := mean(in)
		mo, so := mean(out)
		b += fmt.Sprintf(" %s: %.4f против %.4f, разность %+.4f ± %.4f (пар %d и %d);", r.n, mi, mo, mi-mo, math.Hypot(si/math.Sqrt(float64(len(in))), so/math.Sqrt(float64(len(out)))), len(in), len(out))
	}
	return b
}

func resonance(out *bufio.Writer, c cfg) {
	razs := []float64{.034, .01, .0034}
	times := []float64{2.6, 3.2, 3.8}
	all := make([]*outcome, len(razs)*len(readings))
	parallel(len(all), func(i int) {
		k := c
		k.raz = razs[i/len(readings)]
		name := readings[i%len(readings)]
		all[i] = trial(k, name, times, true)
	})
	for i, o := range all {
		base := all[i-i%len(readings)]
		name := readings[i%len(readings)]
		fmt.Fprintf(out, "Раз %v, %s: %s\n", razs[i/len(readings)], name, o.why)
		fmt.Fprintf(out, "  согласованность двоих за СЕЙЧАС матери, круг в одну сторону:%s\n", atRatios(o.pairs, true))
		fmt.Fprintf(out, "  в разные стороны:%s\n", atRatios(o.pairs, false))
		if o == base {
			continue
		}
		for s := range min(len(o.shots), len(base.shots)) {
			var r []float64
			for _, x := range o.shots[s] {
				r = append(r, x.res)
			}
			m, _ := mean(r)
			fmt.Fprintf(out, "  снимок %.1f, ответа третьей связи с рождения в среднем %.5f\n    в одну сторону: %s\n    в разные: %s\n", times[s], m,
				apart(o.shots[s], base.shots[s], true), apart(o.shots[s], base.shots[s], false))
		}
	}
}

// ratioTest — видит ли согласованность отношение темпов. Два настоящих круга: материя и её части из прогона; темпы ровные, отношение r задано, длина счёта —
// n кругов медленного. Начинают вместе, с первой части, как рождённые в одном акте. Согласованность — та же: |сумма| / сумма |…|.
func ratioTest(out *bufio.Writer, c cfg) {
	c.walk, c.tempo, c.maxAlive = true, "а", 3000
	if c.cut == 0 {
		c.cut = 4
	}
	w := newWorld(c)
	w.run()
	var up, down *sab
	for _, k := range w.kids {
		if k.on > 0 && len(k.parts) > 10 {
			if k.parts[0].side > 0 && up == nil {
				up = k
			}
			if k.parts[0].side < 0 && down == nil {
				down = k
			}
		}
	}
	wave := func(s *sab) []float64 { // качание по долям круга, в долях размаха
		v := make([]float64, 4000)
		t := *s
		for i := range v {
			t.phase = float64(i) / float64(len(v))
			t.excess()
			v[i] = t.dy / s.span
		}
		return v
	}
	A, B := wave(up), wave(down)
	at := func(v []float64, x float64) float64 { return v[int((x-math.Floor(x))*float64(len(v)))%len(v)] }
	coh := func(a, b []float64, r, n, off float64) float64 {
		top, low := 0.0, 0.0
		steps := int(n * 2000)
		for i := range steps {
			x := (float64(i) + .5) / 2000
			p, q := at(a, x*r+off), at(b, x) // b быстрее: пока b прошёл круг, a прошёл r; n — кругов быстрого
			top += abs(p + q)
			low += abs(p) + abs(q)
		}
		return top / low
	}
	there := make([]float64, len(A)) // для сравнения: та же дорога туда и назад, без прыжка с последней части на первую (снятое 8.103)
	for i := range there {
		x := 2 * i
		if x >= len(A) {
			x = 2*len(A) - 1 - x
		}
		there[i] = A[x]
	}
	fmt.Fprintf(out, "Раз %v; частей %d (к П) и %d (от П)\n", c.raz, len(up.parts), len(down.parts))
	for _, v := range []struct {
		n    string
		a, b []float64
	}{{"в одну сторону", A, A}, {"в разные", A, B}, {"туда и назад, без прыжка", there, there}} {
		for _, n := range []float64{1. / 3, 1, 3, 10, 30, 100} {
			fmt.Fprintf(out, "%s, кругов быстрого %.2f: простое минус соседние (±0,03): ", v.n, n)
			for _, r := range []struct {
				n string
				x float64
			}{{"1:2", .5}, {"2:3", 2. / 3}, {"3:4", .75}, {"0,618", .618034}} {
				near := (coh(v.a, v.b, r.x-.03, n, 0) + coh(v.a, v.b, r.x+.03, n, 0)) / 2
				lo, hi, sum := 9., -9., 0.
				for j := range 40 { // начали не вместе
					d := coh(v.a, v.b, r.x, n, float64(j)/40)
					lo, hi, sum = min(lo, d), max(hi, d), sum+d/40
				}
				fmt.Fprintf(out, " %s %+.3f [при любом начале от %.3f до %.3f, среднее %.3f];", r.n, coh(v.a, v.b, r.x, n, 0)-near, lo, hi, sum)
			}
			fmt.Fprintln(out)
		}
	}
}

// lifeTest — жизнь от родов до родов (акты · Раз) против формулы места (`36`, 3б): ln 2, ln((2+x)/(1+x)), ln(2−|x|), x — место при родах. Круг слышен и нет.
func lifeTest(out *bufio.Writer, c cfg) {
	razs := []float64{.034, .01, .0034}
	how := []string{"круг слышен", "круг не слышен", "круг слышен, Поля внутри матери (8.139) нет"}
	text := make([]string, len(how)*len(razs))
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.mute, k.still, k.walk, k.tempo, k.maxAlive = razs[i/len(how)], i%len(how) == 1, i%len(how) == 2, true, "а", 0
		off := map[int][]float64{}
		long := map[int][]float64{}
		k.onBirth = func(w *world, s *sab) {
			x, f := abs(s.where), math.Ln2
			switch s.kind {
			case matter:
				f = math.Log((2 + x) / (1 + x))
			case mirror:
				f = math.Log(2 - x)
			}
			t := float64(s.last) * w.raz
			off[s.kind], long[s.kind] = append(off[s.kind], t-f), append(long[s.kind], t)
		}
		k.each = func(w *world) {
			if w.floorAct[1] > 0 && w.since() >= 3.8 {
				w.acts = w.act
			}
		}
		why := newWorld(k).run()
		b := fmt.Sprintf("Раз %v, %s: %s\n", k.raz, how[i%len(how)], why)
		for _, kind := range []int{space, matter, mirror} {
			m, sd := mean(off[kind])
			l, _ := mean(long[kind])
			b += fmt.Sprintf("  %s: жизней %d, в среднем %.4f; минус формула %+.4f (%+.1f акта), разброс %.4f, от %+.4f до %+.4f\n",
				kindName(kind), len(off[kind]), l, m, m/k.raz, sd, quant(off[kind], 0), quant(off[kind], 1))
		}
		text[i] = b
	})
	for _, b := range text {
		fmt.Fprint(out, b)
	}
}

// motherTest —два этажа, долго: первая материя, её величина, её дети и то, что от них приходит, против того, что она различает сама.
func motherTest(out *bufio.Writer, c cfg) {
	c.walk, c.tempo, c.maxAlive = true, "а", 0
	if c.lid == 0 {
		c.lid = 2
	}
	if c.till == 0 {
		c.till = 40
	}
	c.acts = int(c.till / c.raz)
	next := 0.0
	var first *sab
	say := func(w *world) {
		m := first
		n, heavy, inside, top := 0, 0, 0.0, 0.0
		for _, k := range w.kids {
			if k.up == m {
				n++
				inside += k.size
				top = max(top, k.size)
				if k.size > 1 {
					heavy++
				}
			}
		}
		fmt.Fprintf(out, "  %.2f (акт %d): величина в пространстве %.4f, родов %d, детей %d, тяжелее матери %d, самый тяжёлый %.3f, все вместе %.3f; за акт — своё %.6f, от детей %.6f, отдано %.6f; место %.4f, Пр %.4f\n",
			w.since(), w.act, m.size, m.births, n, heavy, top, inside, m.step, m.upw, m.gave, m.over(), m.differed())
	}
	crossed := false
	c.each = func(w *world) {
		if first == nil {
			for _, k := range w.kids {
				if k.kind == matter {
					first = k
					break
				}
			}
			if first == nil {
				return
			}
		}
		if !crossed && first.upw > first.step {
			crossed = true
			fmt.Fprint(out, "  ОТ ДЕТЕЙ БОЛЬШЕ, ЧЕМ СВОЁ:\n")
			say(w)
		}
		if w.since() >= next {
			next++
			say(w)
		}
	}
	w := newWorld(c)
	fmt.Fprintf(out, "Раз %v, этажей %d\n", c.raz, c.lid)
	why := w.run()
	if first != nil {
		say(w)
	}
	fmt.Fprintln(out, "  "+why)
}
