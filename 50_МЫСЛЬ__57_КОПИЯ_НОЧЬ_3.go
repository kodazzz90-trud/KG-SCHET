// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__57_КОПИЯ_НОЧЬ_3.go — блок 7 почты: ритм держится от инверсии до инверсии; знак третьей связи; зеркало. Условия и числа — `50_МЫСЛЬ__56_ОТЧЁТ_НОЧЬ_3.md`.
// Собирается вместе с `39`, `41`, `43`, `45`, `46`, `48`, `50`, `53`:
//
//	-mode этажи               первые роды: три ритма, с третьей связью и без неё; рядом — шаг зеркала самой Г
//	-mode сверка -raz 0.01    что третья связь дала первым вложенным: против ядра
//	-mode вместе -raz 0.01    группы, согласие матери с ребёнком, знак
//	-mode зеркало             обе остановки при 0,1
package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"strings"
)

func init() {
	modes["ритм"] = func(out *bufio.Writer, c cfg) { // замеры ночи 2 (`53`) при своём ритме: -tempo рождение, жизнь
		nightWays = []string{"без третьей связи", "свой возврат", "свой возврат, участие чужое"}
		nightLong(out, c)
	}
	modes["этажи"] = floorsOf
	modes["сверка"] = against
	modes["вместе"] = inGroups
	modes["зеркало"] = mirrors
}

var tempos = []string{"а", "рождение", "жизнь"}

var tempoName = map[string]string{"а": "нынешний", "рождение": "от рождения", "жизнь": "от родов до родов"}

func (w *world) firsts() string {
	var f []string
	for n := 2; w.floorAct[n] > 0; n++ {
		f = append(f, fmt.Sprint(w.floorAct[n]))
	}
	return strings.Join(f, " ")
}

func floorsOf(out *bufio.Writer, c cfg) {
	razs := razsOf(c)
	text := make([]string, len(razs)*len(tempos)*3)
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.tempo, k.share, k.catch, k.check, k.floors = razs[i/9], tempos[i/3%3], true, true, true, 6
		link := []string{"без третьей связи", "свой возврат", "свой возврат"}[i%3]
		k.mirG = i%3 == 2
		linked(&k, link, 0)
		w := newWorld(k)
		why := w.run()
		text[i] = fmt.Sprintf("Раз %v, ритм %s, %s, шаг зеркала самой Г %v: первые роды %s; %s; доля чужого %.4f; наименьший вклад %.4f; отдано минус дошло %.2g\n",
			k.raz, tempoName[k.tempo], link, k.mirG, w.firsts(), why, w.alien1, w.low, w.gapPay)
	})
	for _, t := range text {
		fmt.Fprint(out, t)
	}
}

// against — что третья связь дала каждому из первых вложенных, со знаком, до первых его родов: те же числа печатает ядро («откуда Пр»).
func against(out *bufio.Writer, c cfg) {
	c.share, c.catch, c.floors = true, true, 6
	b := linked(&c, "свой возврат", 0)
	sum := map[*sab]float64{}
	at := map[*sab]int{}
	b.gift = func(k *sab, x float64) {
		if at[k] != k.births {
			sum[k], at[k] = 0, k.births
		}
		sum[k] -= x
	}
	b.giftUp = b.gift
	w := newWorld(c)
	fmt.Fprintf(out, "Раз %v, ритм %s: %s; первые роды %s\n", c.raz, tempoName[c.tempo], w.run(), w.firsts())
	for i, k := range w.kids {
		if at[k] != k.births {
			sum[k] = 0
		}
		if k.kind == matter && i < 8 {
			fmt.Fprintf(out, "  потомок %d: третья связь %.5f; всего %.5f\n", i, sum[k], k.face)
		}
	}
}

// bound — «связаны» [Г, только для замера]: мера 8.153 на двух кругах не меньше четверти.
const bound = .25

type sign3 struct {
	up, down, usualUp, usualDown float64 // прибавка: Г больше / Пр больше; рядом — обычный ответ тем же кругам
	n, nUp                       float64
}

func (s *sign3) add(a, num float64) {
	x := a * num
	s.n++
	if a > 0 {
		s.nUp++
		s.up, s.usualUp = s.up+x, s.usualUp+a
	} else {
		s.down, s.usualDown = s.down-x, s.usualDown-a
	}
}

func (s *sign3) String() string {
	return fmt.Sprintf("Г от связи растёт в %.3f актов; прибавка к Г %.3f всей прибавки, обычный ответ к Г %.3f всего обычного; число согласия, когда к Г, %.3f, когда к Пр, %.3f",
		s.nUp/s.n, s.up/(s.up+s.down), s.usualUp/(s.usualUp+s.usualDown), s.up/s.usualUp, s.down/s.usualDown)
}

// group — одна мать в снимке: круги, темпы и кто с кем связан.
type groupShot struct {
	rs    []*sab
	tempo map[*sab]float64
	on    map[[2]*sab]bool
}

func bondAt(a, b *sab, x, y float64) float64 { // мера двоих при заданных темпах
	p, q := *a, *b
	p.tempo, q.tempo = x, y
	return bond(&p, &q)
}

func inGroups(out *bufio.Writer, c cfg) {
	if c.lid == 0 {
		c.lid = 2
	}
	if c.till == 0 {
		c.till = 40
	}
	c.share, c.catch, c.check, c.mild, c.maxAlive = true, true, true, true, 0
	c.acts = int(c.till / c.raz)
	names := []string{"свой возврат", "без третьей связи"}
	text := make([]string, len(tempos)*len(names))
	parallel(len(text), func(i int) {
		k := c
		k.tempo = tempos[i/len(names)]
		text[i] = groupRun(k, names[i%len(names)])
	})
	for _, t := range text {
		fmt.Fprint(out, t)
	}
}

func groupRun(c cfg, link string) string {
	from := c.till / 4
	b := linked(&c, link, from)
	// Согласие матери с ребёнком: когда меняется — в акт после чьих-то родов или сам по себе.
	type pairKey struct{ m, k *sab }
	type state struct {
		on     bool
		births int
	}
	last := map[pairKey]state{}
	fam := map[*sab]int{}
	var acts, turns [3]float64 // 0 — никто не рожал; 1 — рожала мать или этот ребёнок; 2 — сменился только состав: рожал брат или вошёл новый
	var toSpace, toMatter, toMother sign3
	var phases [2]sign3 // мать-материя: избыток у неё на части ниже места Г / выше
	b.seen = func(w *world, ch *choir, best float64, u []float64) {
		m := ch.m
		all := len(ch.rs)
		for _, s := range ch.rs {
			all += s.births * 1000
		}
		changed := fam[m] != 0 && fam[m] != all
		known := fam[m] != 0
		fam[m] = all
		mum := ch.rs[0] == m
		for i, s := range ch.rs {
			if s == m || !mum {
				continue
			}
			key := pairKey{m, s}
			now := state{u[i] >= .5 && u[0] >= .5, m.births + s.births}
			if old, ok := last[key]; ok && known {
				q := 0
				if changed {
					q = 2
				}
				if old.births != now.births {
					q = 1
				}
				acts[q]++
				if old.on != now.on {
					turns[q]++
				}
			}
			last[key] = now
		}
	}
	answer := c.answer
	c.answer = func(w *world) {
		answer(w)
		if w.since() < from {
			return
		}
		for _, k := range w.kids {
			if k.gone || k.agree == 0 {
				continue
			}
			m := k.up
			if m.accord == 0 {
				continue
			}
			a := w.raz * (m.all/(1+m.S) - w.voice(m))
			if m.kind == space {
				toSpace.add(a, m.accord*k.agree)
				continue
			}
			toMatter.add(a, m.accord*k.agree)
			if m.on > 0 {
				q := 0
				if m.dy > 0 {
					q = 1
				}
				phases[q].add(a, m.accord*k.agree)
			}
		}
	}
	_ = toMother
	var shots [][]groupShot
	var times []float64
	next := from
	c.each = func(w *world) {
		if w.car == nil || w.since() < next {
			return
		}
		next++
		var gs []groupShot
		for _, ch := range choirs(w) {
			if len(ch.rs) < 3 {
				continue
			}
			g := groupShot{ch.rs, map[*sab]float64{}, map[[2]*sab]bool{}}
			for i, x := range ch.rs {
				x.curve()
				g.tempo[x] = x.tempo
				for _, y := range ch.rs[:i] {
					if bond(y, x) >= bound {
						g.on[[2]*sab{y, x}] = true
					}
				}
			}
			gs = append(gs, g)
		}
		shots, times = append(shots, gs), append(times, w.since())
	}
	w := newWorld(c)
	why := w.run()
	t := fmt.Sprintf("Раз %v, этажей %d, до %v, ритм %s, %s: %s; вложенных %d; отдано минус дошло %.2g; за акт участие меняется на %.4f, на единицу (акты · Раз) %.2f\n",
		c.raz, c.lid, c.till, tempoName[c.tempo], link, why, len(w.kids), w.gapPay, b.jump/b.acts, b.jump/b.acts/c.raz)
	if len(shots) == 0 {
		return t
	}
	// Группы: двое связаны с третьим — связаны ли между собой чаще, чем любые двое. Рядом — столько же кругов, взятых у разных матерей.
	rnd := rand.New(rand.NewSource(7))
	closed := func(gs []groupShot, mix bool) (pair, tri float64) {
		var pool []*sab
		tempo := map[*sab]float64{}
		for _, g := range gs {
			for _, s := range g.rs {
				pool = append(pool, s)
				tempo[s] = g.tempo[s]
			}
		}
		p, on, wedge, shut := 0.0, 0.0, 0.0, 0.0
		for _, g := range gs {
			rs := g.rs
			if mix {
				rs = make([]*sab, len(g.rs))
				for i := range rs {
					rs[i] = pool[rnd.Intn(len(pool))]
				}
			}
			n := len(rs)
			link := make([][]bool, n)
			for i := range link {
				link[i] = make([]bool, n)
			}
			for i := range n {
				for j := range i {
					ok := g.on[[2]*sab{rs[j], rs[i]}]
					if mix {
						ok = rs[i] != rs[j] && bondAt(rs[j], rs[i], tempo[rs[j]], tempo[rs[i]]) >= bound
					}
					link[i][j], link[j][i] = ok, ok
					p++
					if ok {
						on++
					}
				}
			}
			for i := range n {
				for j := range n {
					for k := range j {
						if i != j && i != k && link[i][j] && link[i][k] {
							wedge++
							if link[j][k] {
								shut++
							}
						}
					}
				}
			}
		}
		return on / p, shut / wedge
	}
	var own, alien [2][]float64
	for i := 0; i < len(shots); i += max(1, len(shots)/4) {
		p, s := closed(shots[i], false)
		own[0], own[1] = append(own[0], p), append(own[1], s)
		p, s = closed(shots[i], true)
		alien[0], alien[1] = append(alien[0], p), append(alien[1], s)
	}
	m := func(x []float64) string { a, s := mean(x); return fmt.Sprintf("%.3f ± %.3f", a, s) }
	t += fmt.Sprintf("  связано пар: %s; если двое связаны с третьим, связаны и между собой: %s. То же у кругов от разных матерей: %s; %s\n", m(own[0]), m(own[1]), m(alien[0]), m(alien[1]))
	// Держатся ли: связанные сейчас — связаны ли спустя 1, 5, 20.
	t += "  связанная пара связана и спустя (акты · Раз):"
	for _, d := range []int{1, 5, 20} {
		was, still := 0.0, 0.0
		for i := 0; i+d < len(shots); i++ {
			later := map[*sab]groupShot{}
			for _, g := range shots[i+d] {
				for _, s := range g.rs {
					later[s] = g
				}
			}
			for _, g := range shots[i] {
				for q := range g.on {
					h, ok := later[q[0]]
					if !ok || h.tempo[q[1]] == 0 {
						continue
					}
					was++
					if h.on[q] || h.on[[2]*sab{q[1], q[0]}] {
						still++
					}
				}
			}
		}
		t += fmt.Sprintf(" %d — %.3f;", d, still/was)
	}
	t += "\n"
	for q, n := range []string{"никто внутри не рожал", "рожала мать или этот ребёнок", "рожал другой брат или вошёл новый"} {
		if acts[q] > 0 {
			t += fmt.Sprintf("  согласие матери с ребёнком сменилось — %s: %.5f актов (смен %.0f из %.0f)\n", n, turns[q]/acts[q], turns[q], acts[q])
		}
	}
	if link != "без третьей связи" {
		t += fmt.Sprintf("  дети пространства: %s\n  дети материи: %s\n    избыток у матери на низкой части: %s\n    на высокой: %s\n", &toSpace, &toMatter, &phases[0], &phases[1])
	}
	return t
}

// mirrors — обе остановки зеркала при 0,1: как целым (сейчас) и как самой Г.
func mirrors(out *bufio.Writer, c cfg) {
	for _, r := range []float64{.1, .034, .01, .0034} {
		text := make([]string, 4)
		parallel(4, func(i int) {
			k := c
			k.raz, k.share, k.catch, k.check, k.maxAlive, k.mirG = r, true, true, true, 60000, i%2 == 1
			linked(&k, "свой возврат", 0)
			if i > 1 {
				k.back = true
			}
			over, looked, far := 0, 0, -9.0
			low := 0.0
			k.each = func(w *world) {
				for _, s := range w.kids {
					if s.kind == mirror {
						looked++
						far = max(far, s.ground)
						low = min(low, s.ground)
						if s.ground >= 0 {
							over++
						}
					}
				}
			}
			w := newWorld(k)
			why := w.run()
			text[i] = fmt.Sprintf("Раз %v, шаг мерит %s, кончившийся прежними различиями %v: первые роды %s; %s; вложенных %d, концов %d; Г зеркала за равенством %d из %d, крайние места %.4f и %.4f\n",
				r, map[bool]string{false: "целое", true: "сама Г"}[k.mirG], k.back, w.firsts(), why, len(w.kids), w.ends, over, looked, far, low)
		})
		for _, t := range text {
			fmt.Fprint(out, t)
		}
		out.Flush()
	}
	fmt.Fprintf(out, "зеркало рождается уже за порогом, если место дальше −(1 − Раз/(1 − Раз)): при 0,1 — %.4f\n", -(1 - .1/.9))
	_ = math.Pi
}
