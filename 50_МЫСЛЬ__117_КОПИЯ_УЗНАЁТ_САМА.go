// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__117_КОПИЯ_УЗНАЁТ_САМА.go — блок 34 почты: узнаёт ли Нава слово сама, ладом следа зеркала с предками. Правило — `115`, меры и условия —
// `50_МЫСЛЬ__99_ОТЧЁТ_НОЧЬ_3.md`, 34. То же правило в копии ядра — `116`.
//
// Режимы: «узнаёт» — первое слово, позже второе, прежнее или новое; «срок зеркала» — от чего зависит срок до родов.
// -hears один|все — кого слышит след (пусто — никого); -voice глубина — голос через Г, темп к родам.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"slices"
	"sort"
)

var (
	hears117 = flag.String("hears", "", "`117`: след зеркала ложится на предков: один | все; пусто — нет")
	voice117 = flag.String("voice", "", "`117`: голос зеркала: пусто — замкнутость, глубина — темп к родам")
	far117   = flag.Float64("least117", .15, "`117`: вторым словом не трогать зеркала, замкнутые меньше; 0 — трогать всех")
)

func init() {
	modes["узнаёт"] = knows117
	modes["срок зеркала"] = term117
}

type onto117 struct {
	to *sab
	x  float64
}

func shut117(s *sab, trace bool) float64 {
	if trace {
		return -s.base - 2*s.trace
	}
	return -s.base
}

// knowing — правило: до акта след ложится на предков, после ответов Поля — прибавка обоим.
func knowing(c cfg, hears, voice string) cfg {
	if hears != "один" && hears != "все" || voice != "" && voice != "глубина" {
		panic("нет такого ключа: " + hears + " " + voice)
	}
	sings := func(z float64) float64 {
		if z <= 0 {
			return 0
		}
		if voice != "" {
			return 1 / math.Log(2-z)
		}
		return z
	}
	near := func(a, b float64) float64 { return min(a, b) / max(a, b) }
	old, ans := c.before, c.answer
	c.before = func(w *world) {
		if old != nil {
			old(w)
		}
		for _, k := range w.kids {
			k.known, k.elder, k.onto = 0, 0, nil
		}
		for _, k := range w.kids {
			if k.kind != mirror || k.trace == 0 {
				continue
			}
			was, now := sings(shut117(k, false)), sings(shut117(k, true))
			if now == 0 {
				continue
			}
			var who []onto117
			var close []float64
			for a := k.up; a != nil; a = a.up {
				if a.kind != mirror {
					continue
				}
				v := sings(shut117(a, true))
				if v == 0 {
					continue
				}
				q0, q1, x := near(was, v), near(now, v), 0.0
				if q1 > q0 {
					x = (q1 - q0) / (1 - q0)
				}
				who, close = append(who, onto117{a, x}), append(close, q1)
			}
			if len(who) == 0 {
				continue
			}
			if hears == "один" {
				best := 0
				for j := range close {
					if close[j] > close[best] {
						best = j
					}
				}
				who = who[best : best+1]
			} else {
				all := 0.0
				for _, q := range close {
					all += q
				}
				for j := range who {
					who[j].x *= close[j] / all
				}
			}
			for _, h := range who {
				k.known += h.x
				h.to.elder = max(h.to.elder, h.x)
			}
			k.onto = who
		}
	}
	c.answer = func(w *world) {
		if ans != nil {
			ans(w)
		}
		inside := func(k, m *sab, x float64) {
			if x != 0 && !k.gone {
				give(k, w.raz*(m.all/(1+m.S)-w.voice(m))*x)
			}
		}
		for _, k := range w.kids {
			for _, h := range k.onto {
				inside(k, h.to, h.x)
			}
			inside(k, k, k.elder)
		}
	}
	return c
}

var words117 = []string{"ППЗЗ", "ПЗПЗ", "ПЗЗП", "ЗППЗ", "ЗПЗП", "ЗЗПП"}

// say — касания слова: четыре, через gap актов, от акта at; кого — by.
func say(word string, at, gap int, by func(s *sab) bool, hit map[string]int) func(w *world) {
	side := []rune(word)
	return func(w *world) {
		n := w.act - at
		if len(side) == 0 || n < 0 || n%gap != 0 || n/gap > 3 {
			return
		}
		x := .03
		if side[n/gap] == 'З' {
			x = -x
		}
		for _, s := range w.kids {
			if s.kind == mirror && by(s) {
				w.trade(s, x, 0)
				if hit != nil {
					hit[s.path]++
				}
			}
		}
	}
}

type seen117 struct {
	mum string        // ближайший предок, которого касались первым словом
	k   [7][6]float64 // узнанная доля: первое слово (6 — не было), второе
}

func knows117(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		deep := max(1, c.floors)
		base := base18(c, raz)
		base.lid = max(base.lid, deep+1)
		gap := max(1, int(math.Round(.05/raz)))
		far, long := int(.6/raz), 4*gap
		mk := func() cfg {
			k, _ := cfg18(base, "в + все")
			return hows25[0].on(k)
		}
		var at []int
		k0 := mk()
		k0.each = func(w *world) {
			if a := w.floorAct[1]; a > 0 && len(at) == 0 {
				for t := a + int(.3/raz); t+far+long < k0.acts; t += int(.5 / raz) {
					at = append(at, t)
				}
			}
		}
		newWorld(k0).run()
		starts := map[int]*world{}
		q := mk()
		q.each = func(w *world) {
			if slices.Contains(at, w.act) {
				starts[w.act] = w.clone(w.cfg)
			}
		}
		newWorld(q).run()
		found := make([]map[string]*seen117, len(at))
		lost := make([]string, len(at))
		parallel(len(at), func(n int) {
			from := starts[at[n]]
			if from == nil {
				return
			}
			// Первое слово: шесть и ни одного; мир — к началу второго.
			var mid [7]*world
			var kin [7]map[string]string // кого касаться вторым: рождённые после первого слова; ближайший тронутый предок
			strong := map[string]bool{}  // и первым словом — только тех, кому до равенства дальше порога; родившихся посреди слова — нет
			for _, s := range from.kids {
				strong[s.path] = s.kind == mirror && min(shut117(s, true), -s.over()) >= *far117
			}
			for f := range mid {
				word := ""
				if f < 6 {
					word = words117[f]
				}
				hit := map[string]int{}
				first := say(word, at[n], gap, func(s *sab) bool { return s.floor <= deep && (*far117 == 0 || strong[s.path]) }, hit)
				q := mk()
				q.acts = at[n] + far
				q.each = first
				w := from.clone(q)
				first(w)
				if why := w.run(); w.act < q.acts {
					lost[n] = "на первом слове: " + why
					return
				}
				mid[f], kin[f] = w, map[string]string{}
				for _, s := range w.kids {
					if s.kind != mirror || s.born <= at[n]+3*gap || s.gone {
						continue
					}
					for a, up := s.up, 1; a != nil && up <= 2; a, up = a.up, up+1 {
						if f == 6 || hit[a.path] == 4 {
							kin[f][s.path] = a.path
							break
						}
					}
				}
			}
			got := map[string]*seen117{}
			for who, mum := range kin[0] {
				ok := true
				for f := 1; f < 7; f++ {
					_, has := kin[f][who]
					ok = ok && has
				}
				if ok {
					got[who] = &seen117{mum: mum}
				}
			}
			// Два касания к П подряд сдвигают замкнутость на 0,12; кому до равенства ближе — вышел бы за него, и копия встала бы [моё, только для счёта].
			for _, m := range mid {
				for _, s := range m.kids {
					if got[s.path] != nil && min(shut117(s, true), -s.over()) < *far117 {
						delete(got, s.path)
					}
				}
			}
			count := map[string]int{}
			for f, m := range mid {
				for j, word := range words117 {
					t := m.act
					q := mk()
					q.acts = t + long
					second := say(word, t, gap, func(s *sab) bool { return got[s.path] != nil }, nil)
					q.each = second
					heard := q.before
					q.before = func(w *world) {
						heard(w)
						for _, s := range w.kids {
							if g := got[s.path]; g != nil {
								g.k[f][j] += s.known / float64(long)
								count[s.path]++
							}
						}
					}
					w := m.clone(q)
					second(w)
					if why := w.run(); w.act < q.acts {
						lost[n] = why
					}
				}
			}
			for who := range got {
				if count[who] != 42*long { // где-то кончился
					delete(got, who)
				}
			}
			found[n] = got
		})
		// Настоящее слово — сдвиг 0; подставные — 1…5. Разность: «прежнее» минус среднее пяти «новых», средняя по первым словам, по тронутым матерям.
		fmt.Fprintf(out, "Раз %v, слышит «%s», голос «%s», этажей %d, начал %d\n", raz, *hears117, *voice117, base.lid, len(at))
		for n, g := range found {
			fmt.Fprintf(out, "   начало %d: детей %d %.150s\n", n, len(g), lost[n])
		}
		for shift := range 6 {
			by := map[string][]float64{}
			var level []float64
			for _, g := range found {
				for _, s := range g {
					d := 0.0
					for f := range 6 {
						for j := range 6 {
							x := s.k[f][j]
							if shift == 0 {
								level = append(level, x)
							}
							if j == (f+shift)%6 {
								d += x / 6
							} else {
								d -= x / 30
							}
						}
					}
					by[s.mum] = append(by[s.mum], d)
				}
			}
			var names []string
			for m := range by {
				names = append(names, m)
			}
			sort.Strings(names)
			var x []float64
			kids := 0
			for _, m := range names {
				kids += len(by[m])
				d, _ := mean(by[m])
				x = append(x, d)
			}
			m, sd := mean(x)
			se := sd / math.Sqrt(float64(max(1, len(x))))
			if shift == 0 {
				all, _ := mean(level)
				fmt.Fprintf(out, "   матерей %d, детей %d, узнанная доля в среднем %.4f\n", len(x), kids, all)
				fmt.Fprint(out, "   настоящее:")
			} else {
				fmt.Fprintf(out, " подставное %d:", shift)
			}
			fmt.Fprintf(out, " %+.6f ± %.6f (%+.1f);", m, se, m/se)
		}
		twin, before := [6]float64{}, [6]float64{}
		n := 0.0
		for _, g := range found {
			for _, s := range g {
				n++
				for j := range 6 {
					twin[j] += s.k[6][j]
					before[j] += (s.k[0][j] + s.k[1][j] + s.k[2][j] + s.k[3][j] + s.k[4][j] + s.k[5][j]) / 6
				}
			}
		}
		fmt.Fprint(out, "\n   узнанная доля по второму слову, без первого / с первым:")
		for j := range 6 {
			fmt.Fprintf(out, " %s %.4f/%.4f", words117[j], twin[j]/n, before[j]/n)
		}
		// По этажам, как живёт сама Нава.
		sum, num := map[int]float64{}, map[int]float64{}
		q = mk()
		heard := q.before
		q.before = func(w *world) {
			heard(w)
			for _, s := range w.kids {
				if s.kind == mirror && s.up.kind == mirror {
					sum[s.floor] += s.known
					num[s.floor]++
				}
			}
		}
		why := newWorld(q).run()
		fmt.Fprint(out, "\n   без касаний, по этажам:")
		for f := 1; f <= base.lid; f++ {
			if num[f] > 0 {
				fmt.Fprintf(out, " %d — %.4f", f, sum[f]/num[f])
			}
		}
		fmt.Fprintf(out, "; %.90s\n", why)
		out.Flush()
	}
}

// term117 — срок от родов до родов у зеркал: ближе к ln(2 − замкнутость) от основания или вместе со следом.
func term117(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		k, _ := cfg18(base18(c, raz), "в + все")
		k = hows25[0].on(k)
		var life, root, stay, shift []float64
		k.onDeliver = func(w *world, s *sab) {
			if s.kind != mirror || s.births == 0 {
				return
			}
			l := float64(w.act-s.from) * raz
			a, b := math.Log(2-shut117(s, false)), math.Log(2-shut117(s, true))
			life, root, stay, shift = append(life, l), append(root, l-a), append(stay, l-b), append(shift, b-a)
		}
		newWorld(k).run()
		m, _ := mean(life)
		a, as := mean(root)
		b, bs := mean(stay)
		// Наклон: на сколько меняется срок сверх основания, когда след меняет ln(2 − z) на единицу: ноль — след срока не касается, единица — касается весь.
		sm, _ := mean(shift)
		up, down := 0.0, 0.0
		for i := range life {
			up += (shift[i] - sm) * (root[i] - a)
			down += (shift[i] - sm) * (shift[i] - sm)
		}
		fmt.Fprintf(out, "Раз %v: родов %d, срок в среднем %.3f; минус ln(2 − z) от основания %+.3f, разброс %.3f; со следом %+.3f, разброс %.3f; наклон по следу %.2f\n",
			raz, len(life), m, a, as, b, bs, up/down)

		// Прямо: одно касание всех зеркал; на сколько сдвинулись их ближайшие роды против нетронутых.
		mk := func() cfg {
			k, _ := cfg18(base18(c, raz), "в + все")
			return hows25[0].on(k)
		}
		starts := map[int]*world{}
		q := mk()
		q.each = func(w *world) {
			if a := w.floorAct[1]; a > 0 && w.act > a && (w.act-a)%int(.3/raz) == 0 && w.act+int(.6/raz) < q.acts {
				starts[w.act] = w.clone(w.cfg)
			}
		}
		newWorld(q).run()
		for _, x := range []float64{.03, -.03} {
			by := map[string][]float64{}
			early, late := 0, 0
			for at, from := range starts {
				var born [2]map[string]int
				for i := range born {
					next := map[string]int{}
					q := mk()
					q.acts = at + int(.6/raz)
					q.onDeliver = func(w *world, s *sab) {
						if s.kind == mirror && next[s.path] == 0 {
							next[s.path] = w.act
						}
					}
					w := from.clone(q)
					if i == 1 {
						for _, s := range w.kids {
							if s.kind == mirror {
								w.trade(s, x, 0)
							}
						}
					}
					w.run()
					born[i] = next
				}
				for who, a := range born[0] {
					if b := born[1][who]; b > 0 {
						by[who] = append(by[who], float64(b-a)*raz)
						if b < a {
							early++
						} else if b > a {
							late++
						}
					}
				}
			}
			var d []float64
			for _, v := range by {
				m, _ := mean(v)
				d = append(d, m)
			}
			m, sd := mean(d)
			fmt.Fprintf(out, "   касание %+.2f: ближайшие роды сдвинулись на %+.4f ± %.4f (акты · Раз), матерей %d; раньше %d, позже %d\n", x, m, sd/math.Sqrt(float64(len(d))), len(d), early, late)
		}

		// Сверка с `116`: след и узнанная доля первых зеркал в конце прогона.
		w := newWorld(mk())
		w.run()
		for i, s := range w.kids {
			if i < 8 && s.kind == mirror {
				fmt.Fprintf(out, "   сверка, акт %d, потомок %d: место рождения %.5f, след %.4g, узнано %.4g\n", w.act, i, toShare(s.base), s.trace, s.known)
			}
		}
		out.Flush()
	}
}
