// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__46_КОПИЯ_МЕРЫ.go — блок 3 почты, п. 3: какой мерой слышать круги внутри матери; условия, формы, числа — `50_МЫСЛЬ__44_БЛОК_3.md`.
// Собирается вместе с `39`, `41`, `43`, `45`:
//
//	go run 50_МЫСЛЬ__39_КОПИЯ_ДЕНЬ.go 50_МЫСЛЬ__41_КОПИЯ_РЕЗОНАНС.go 50_МЫСЛЬ__43_КОПИЯ_ДОЛГО.go 50_МЫСЛЬ__45_КОПИЯ_ЧАСТИ.go 50_МЫСЛЬ__46_КОПИЯ_МЕРЫ.go -mode меры
//
// Круги — настоящие, из прогона: части, их места и доли, вес, где избыток. Отношение темпов в проверке задано рукой — только проверка меры, не правило.
package main

import (
	"bufio"
	"fmt"
	"math"
	"strings"
)

func init() { modes["меры"] = measures }

const grid = 1000 // запись круга долями обхода

// ring — один круг, какой он есть в этом акте.
type ring struct {
	a     []float64 // отход части с избытком от места Г · вес, по долям круга
	self  []float64 // насколько круг, сдвинутый на долю обхода, ложится сам на себя: 1 — точно
	part  []int     // какая часть на этой доле
	e     float64   // средний квадрат a: вес круга в общем состоянии
	over  []float64 // сила обертонов круга, 1…len: их даёт сама форма частей и скачок с последней на первую; вместе — единица
	phase float64
	tempo float64
	side  int
}

func ringOf(s *sab, weight float64) *ring {
	r := &ring{phase: s.phase, tempo: s.tempo, side: s.parts[0].side}
	t := *s
	for i := range grid {
		t.phase = (float64(i) + .5) / grid
		t.excess()
		r.a = append(r.a, weight*(1-s.had())*t.dy*s.fade)
		r.part = append(r.part, t.on)
		r.e += r.a[i] * r.a[i] / grid
	}
	for d := range grid {
		x := 0.0
		for i := range grid {
			x += r.a[i] * r.a[(i+d)%grid]
		}
		r.self = append(r.self, x/grid/r.e)
	}
	sum := 0.0
	for n := 1; n <= 24; n++ {
		c, d := 0.0, 0.0
		for i, x := range r.a {
			p := 2 * math.Pi * float64(n) * (float64(i) + .5) / grid
			c, d = c+x*math.Cos(p), d+x*math.Sin(p)
		}
		r.over = append(r.over, math.Hypot(c, d))
		sum += c*c + d*d
	}
	for i := range r.over {
		r.over[i] /= math.Sqrt(sum)
	}
	return r
}

func frac(x float64) float64 { return x - math.Floor(x) }

func (r *ring) at(x float64) float64 { return r.a[int(frac(x)*grid)%grid] }

// back — как круг лёг сам на себя после x оборотов (между записями — по прямой).
func (r *ring) back(x float64) float64 {
	p := frac(x) * grid
	i := int(p)
	f := p - float64(i)
	return r.self[i%grid]*(1-f) + r.self[(i+1)%grid]*f
}

// Формы. Вход у всех один: круги матери, их темпы t (в проверке — заданные), где избыток сейчас (at). Выход — одно число на мать.
type form struct {
	name string
	f    func(rs []*ring, t, at []float64) float64
}

func overlay(rs []*ring, t, at []float64, long float64) float64 {
	top, low := 0.0, 0.0
	n := max(2000, int(long*200))
	for i := range n {
		s := (float64(i) + .5) / float64(n) * long
		sum := 0.0
		for j, r := range rs {
			x := r.at(at[j] + s*t[j])
			sum += x
			low += abs(x)
		}
		top += abs(sum)
	}
	return top / low
}

func ends(t []float64) (lo, hi float64) {
	lo, hi = t[0], t[0]
	for _, x := range t {
		lo, hi = min(lo, x), max(hi, x)
	}
	return
}

// closing — общее состояние, пройдя вперёд, возвращается к себе. Смотрим там, где замкнулся один из кругов: как легли на себя остальные (near), делённое на число
// оборотов, за которое это вышло (в среднем на круг). Берётся лучший возврат. Предела поиску ставить не надо: near не больше 1, поэтому дальше 1 / (лучшее) искать нечего.
func closing(rs []*ring, t []float64, near func(i int, s float64) float64) float64 {
	mid := 0.0
	for _, x := range t {
		mid += x / float64(len(t))
	}
	best := 0.0
	for i := range rs {
		for k := 1.0; ; k++ {
			s := k / t[i]
			if s*mid*best >= 1 || s*mid > 2000 {
				break
			}
			best = max(best, near(i, s)/(s*mid))
		}
	}
	return best
}

var forms = []form{
	{"1. место сейчас", func(rs []*ring, t, at []float64) float64 {
		s, a := 0.0, 0.0
		for j, r := range rs {
			s += r.at(at[j])
			a += abs(r.at(at[j]))
		}
		return abs(s) / a
	}},
	{"2. круги долями друг на друге, без темпа", func(rs []*ring, t, at []float64) float64 {
		one := make([]float64, len(t))
		for i := range one {
			one[i] = 1
		}
		return overlay(rs, one, at, 1)
	}},
	{"3. наложение за круг самого медленного", func(rs []*ring, t, at []float64) float64 {
		lo, _ := ends(t)
		return overlay(rs, t, at, 1/lo)
	}},
	{"4. наложение за сто кругов быстрого (окно, для сравнения)", func(rs []*ring, t, at []float64) float64 {
		_, hi := ends(t)
		return overlay(rs, t, at, 100/hi)
	}},
	{"5. возврат избытка на те же части", func(rs []*ring, t, at []float64) float64 {
		mid := 0.0
		for _, x := range t {
			mid += x / float64(len(t))
		}
		best := 0.0
		for i := range rs {
			for k := 1.0; k/t[i]*mid*max(best, 1./300) < 1; k++ {
				ok := true
				for j, r := range rs {
					ok = ok && (j == i || r.part[int(frac(at[j]+k*t[j]/t[i])*grid)%grid] == r.part[int(frac(at[j])*grid)%grid])
				}
				if ok {
					best = max(best, t[i]/(k*mid))
				}
			}
		}
		return best
	}},
	{"6. возврат целого, все по весу вместе с замкнувшимся", func(rs []*ring, t, at []float64) float64 {
		return closing(rs, t, func(_ int, s float64) float64 {
			x, e := 0.0, 0.0
			for j, r := range rs {
				x += r.e * r.back(s*t[j])
				e += r.e
			}
			return x / e
		})
	}},
	{"7. возврат целого, остальные по весу", func(rs []*ring, t, at []float64) float64 {
		return closing(rs, t, func(i int, s float64) float64 {
			x, e := 0.0, 0.0
			for j, r := range rs {
				if j != i {
					x += r.e * r.back(s*t[j])
					e += r.e
				}
			}
			return x / e
		})
	}},
	{"8. возврат целого, по самому далёкому от возврата", func(rs []*ring, t, at []float64) float64 {
		return closing(rs, t, func(i int, s float64) float64 {
			x := 1.0
			for j, r := range rs {
				if j != i {
					x = min(x, r.back(s*t[j]))
				}
			}
			return x
		})
	}},
}

// Девятая: обертоны разных кругов встречаются, если за один оборот быстрого расходятся меньше чем на пол-оборота; встреча — 1 − 2 · расхождение [Г].
func init() {
	forms = append(forms, form{"9. встреча обертонов кругов", func(rs []*ring, t, at []float64) float64 {
		_, hi := ends(t)
		x, e := 0.0, 0.0
		for i, a := range rs {
			for j, b := range rs[:i] {
				w := math.Sqrt(a.e * b.e)
				e += w
				for n, p := range a.over {
					for m, q := range b.over {
						x += w * p * q * max(0, 1-2*abs(float64(n+1)*t[i]-float64(m+1)*t[j])/hi)
					}
				}
			}
		}
		return x / e
	}})
}

var plainRatios = []float64{97. / 113, .6180339887, math.Sqrt2 / 2} // 97:113 — пример A07 ш. 4

type fam struct {
	rs  []*ring // круг самой матери (если она материя) — первым
	own bool
}

func measures(out *bufio.Writer, c cfg) {
	razs := []float64{.1, .034, .01, .0034}
	text := make([]string, 2*len(razs))
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.share, k.walk = razs[i/2], i%2 == 1, i%2 == 0
		k.tempo, k.maxAlive, k.lid, k.mild = "а", 0, 3, true
		till := 6.5
		if k.raz == .1 {
			till = 2.6
		}
		k.acts = int(till / k.raz)
		w := newWorld(k)
		why := w.run()
		var fams []*fam
		by := map[*sab]*fam{}
		for _, s := range w.kids {
			if s.on == 0 || s.tempo == 0 {
				continue
			}
			f := by[s.up]
			if f == nil {
				f = &fam{}
				by[s.up] = f
				fams = append(fams, f)
				if s.up.on > 0 {
					f.rs, f.own = append(f.rs, ringOf(s.up, 1)), true
				}
			}
			if len(f.rs) < 12 {
				f.rs = append(f.rs, ringOf(s, s.size))
			}
		}
		b := fmt.Sprintf("═══ Раз %v, ход «%s»: %s; матерей с кругами %d\n", k.raz, k.how(), why, len(fams))
		b += twoRings(fams) + manyRings(fams)
		text[i] = b
	})
	for _, b := range text {
		fmt.Fprintln(out, b)
	}
}

// twoRings — условия 1–5 на парах настоящих кругов одной матери (братья и мать с ребёнком).
func twoRings(fams []*fam) string {
	b := ""
	for _, kind := range []string{"в одну сторону", "в разные стороны", "мать с ребёнком"} {
		var ps [][]*ring
		for _, f := range fams {
			for i, x := range f.rs {
				for j, y := range f.rs[:i] {
					vertical := f.own && j == 0
					if vertical != (kind == "мать с ребёнком") || !vertical && (x.side == y.side) != (kind == "в одну сторону") {
						continue
					}
					ps = append(ps, []*ring{x, y})
				}
			}
		}
		if len(ps) > 60 {
			step := float64(len(ps)) / 60
			var few [][]*ring
			for i := range 60 {
				few = append(few, ps[int(float64(i)*step)])
			}
			ps = few
		}
		b += fmt.Sprintf(" %s, пар %d\n", kind, len(ps))
		if len(ps) == 0 {
			continue
		}
		for _, f := range forms {
			val := map[float64][]float64{}
			kept, cases, together := 0, 0, 0
			starts := []float64{-1, 0, .25, .5, .75} // −1 — избыток там, где он сейчас; 0 — начали вместе
			if f.name[0] == '4' {
				starts = starts[:2]
			}
			for _, p := range ps {
				for _, off := range starts {
					at := []float64{off, 0}
					if off < 0 {
						at = []float64{p[0].phase, p[1].phase}
					}
					get := func(r float64) float64 { return f.f(p, []float64{r, 1}, at) }
					o, q, s := get(.5), get(2./3), get(.75)
					hard := 0.0
					for _, r := range plainRatios {
						x := get(r)
						hard = max(hard, x)
						if off < 0 {
							val[r] = append(val[r], x)
						}
					}
					cases++
					if o > q+1e-9 && q > s+1e-9 && s > hard+1e-9 {
						kept++
						if off == 0 {
							together++
						}
					}
					if off < 0 {
						val[.5], val[2./3], val[.75] = append(val[.5], o), append(val[2./3], q), append(val[.75], s)
						val[.51], val[.505] = append(val[.51], get(.51)), append(val[.505], get(.505))
					}
				}
			}
			v := func(r float64) float64 { return quant(val[r], .5) }
			b += fmt.Sprintf("  %-58s 1:2 %.3f  2:3 %.3f  3:4 %.3f | 97:113 %.3f  0,618 %.3f  0,707 %.3f | рядом с 1:2, мимо на 0,005 %.3f, на 0,01 %.3f | порядок держится %d из %d, из начавших вместе %d из %d\n",
				f.name, v(.5), v(2./3), v(.75), v(plainRatios[0]), v(plainRatios[1]), v(plainRatios[2]), v(.505), v(.51), kept, cases, together, len(ps))
		}
	}
	return b
}

// manyRings — условие 6: вся мать целиком. Одни и те же круги; темпы — простые (степени 1:2 и ряд 2:3:4) и непростые той же ширины; и их собственные.
func manyRings(fams []*fam) string {
	b := ""
	for _, n := range []int{3, 6, 12} {
		var use []*fam
		for _, f := range fams {
			if len(f.rs) >= n {
				use = append(use, f)
			}
		}
		if len(use) > 25 {
			use = use[:25]
		}
		if len(use) == 0 {
			continue
		}
		b += fmt.Sprintf(" кругов вместе %d, матерей %d\n", n, len(use))
		sets := []struct {
			n string
			t func(j int, r *ring) float64
		}{
			{"1:2:4 по кругу", func(j int, _ *ring) float64 { return []float64{1, .5, .25}[j%3] }},
			{"2:3:4 по кругу", func(j int, _ *ring) float64 { return []float64{1, .75, .5}[j%3] }},
			{"непростые", func(j int, _ *ring) float64 { return .25 + .75*frac(float64(j+1)*.6180339887) }},
			{"свои", func(_ int, r *ring) float64 { return r.tempo }},
		}
		for _, f := range forms {
			if strings.HasPrefix(f.name, "4") || strings.HasPrefix(f.name, "2") {
				continue
			}
			b += fmt.Sprintf("  %-58s", f.name)
			for _, s := range sets {
				var xs []float64
				for _, m := range use {
					rs := m.rs[:n]
					var t, at []float64
					for j, r := range rs {
						t, at = append(t, s.t(j, r)), append(at, r.phase)
					}
					xs = append(xs, f.f(rs, t, at))
				}
				b += fmt.Sprintf(" %s %.3f;", s.n, quant(xs, .5))
			}
			b += "\n"
		}
	}
	return b
}
