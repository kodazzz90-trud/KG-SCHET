// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__65_КОПИЯ_БЛОК_9.go — блок 9 почты: отпечаток зеркала и атом мысли. Условия и числа — `50_МЫСЛЬ__66_ОТЧЁТ_ДЕНЬ_2.md`.
// Собирается вместе с `39`, `41`, `43`, `45`, `46`, `48`, `50`, `53`, `57`, `59`:
//
//	-mode отпечаток              сколько держит и сколько живёт: первые роды, законы, что удержано, различны ли зеркала одной матери
//	-mode отпечаток2 -raz 0.01 -acts 560   то же долго: остановки, концы
//	-mode отпечаток3             пробная волна, вторая такая же, обратная: что осталось по сторонам
//	-mode атом                   четыре прогона `32`, раздел 6
package main

import (
	"bufio"
	"fmt"
	"math"
	"sort"
	"strings"
)

func init() {
	modes["отпечаток"] = imprints
	modes["отпечаток2"] = imprintsLong
	modes["отпечаток3"] = imprintsProbe
	modes["атом"] = atom
	modes["атом2"] = atomSum
}

type keeping struct {
	keeps string
	life  bool
}

var keepings = []keeping{{"", false}, {"", true}, {"всё", false}, {"всё", true}, {"З−П", false}, {"З−П", true}}

func (k keeping) String() string {
	a, b := k.keeps, "дальше"
	if a == "" {
		a = "Раз"
	}
	if k.life {
		b = "до своих родов"
	}
	return a + ", " + b
}

// now9 — нынешнее ядро: ритм от родов до родов, кончившийся — прежними различиями, третья связь.
func now9(c cfg, k keeping) cfg {
	c.tempo, c.back, c.keeps, c.keepsLife = "жизнь", true, k.keeps, k.life
	if c.firm == (firm12{}) { // `80`: правило блока 12, только по ключу -firm
		c.firm = firmFlag
	}
	c = swapped(c, "")
	if *core18 { // блок 18, опись: третья связь — как в ядре после 8.163 и 8.164
		kin(&c, "в")
		curves(&c)
	}
	return c
}

// apart — насколько двое различны: |a − b| / (a + b), 0 — одинаковы, 1 — у одного ничего.
func differ9(a, b float64) float64 {
	if a+b == 0 {
		return 0
	}
	return abs(a-b) / (a + b)
}

type held9 [4]float64

func (s *sab) held9() held9 { return held9{s.holdP, s.holdZ, s.holdG, s.holdPr} }

func imprints(out *bufio.Writer, c cfg) {
	razs := razsOf(c)
	n := len(razs)
	text := make([]string, len(keepings)*n)
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.floors, k.check, k.maxAlive, k.acts = razs[i%n], 6, true, 60000, int(40/razs[i%n])
		k = now9(k, keepings[i/n])
		// Первая жизнь зеркал — детей пространства: что пришло и что удержано к первым родам.
		var first held9
		var place, cnt float64
		prev := map[*sab]held9{}
		prevT := map[*sab]float64{}
		old := map[[2]*sab][2]held9{}
		k.each = func(w *world) {
			for _, s := range w.kids {
				if s.kind != mirror {
					continue
				}
				if s.floor == 1 && s.births == 1 && s.from == w.act {
					h := prev[s]
					for j := range h {
						first[j] += h[j]
					}
					place, cnt = place+abs(prevT[s]), cnt+1
				}
				prev[s], prevT[s] = s.held9(), s.trace
				if s.born == w.act && !k.keepsLife {
					for _, o := range w.kids {
						if o != s && o.up == s.up && o.kind == mirror && (o.born < w.act || o.id < s.id) {
							old[[2]*sab{o, s}] = [2]held9{o.held9(), s.held9()}
						}
					}
				}
			}
		}
		w := newWorld(k)
		why := w.run()
		if strings.HasPrefix(why, "дошло") {
			why = "остановок нет"
		}
		t := fmt.Sprintf("  Раз %v: первые роды %s; %s; концов %d; отдано минус дошло %.1g; среднее частей минус место Г %.1g\n", k.raz, w.firsts(), why, w.ends, w.gapPay, w.gapMean)
		t += fmt.Sprintf("    первая жизнь зеркал пространства (%v): удержано к П %.3g, к З %.3g, к Г %.3g, к Пр %.3g; место сдвинуто на %.3g\n",
			cnt, first[0]/cnt, first[1]/cnt, first[2]/cnt, first[3]/cnt, place/cnt)
		if !k.keepsLife {
			var twin, sib [4][]float64
			for p, h := range old {
				a, b := p[0].held9(), p[1].held9()
				if p[0].gone || p[1].gone || float64(w.act-p[1].born)*k.raz < .25 { // вместе прожито слишком мало
					continue
				}
				for j := range a {
					x := differ9(a[j]-h[0][j], b[j]-h[1][j])
					if p[0].born == p[1].born {
						twin[j] = append(twin[j], x)
					} else {
						sib[j] = append(sib[j], x)
					}
				}
			}
			for q, s := range [][4][]float64{twin, sib} {
				t += fmt.Sprintf("    %s, пар %d: различие середина / меньше Раза у доли —", []string{"зеркала одних родов", "зеркала одной матери, разных родов"}[q], len(s[0]))
				for j, name := range []string{"к П", "к З", "к Г", "к Пр"} {
					sort.Float64s(s[j])
					less := 0
					for _, x := range s[j] {
						if x < k.raz {
							less++
						}
					}
					if len(s[j]) > 0 {
						t += fmt.Sprintf(" %s %.4f / %.2f;", name, quant(s[j], .5), float64(less)/float64(len(s[j])))
					}
				}
				t += "\n"
			}
		}
		text[i] = t
	})
	for i, k := range keepings {
		fmt.Fprintf(out, "%v\n%s", k, strings.Join(text[i*n:i*n+n], ""))
	}
}

func imprintsLong(out *bufio.Writer, c cfg) {
	c.check = true
	text := make([]string, len(keepings))
	parallel(len(text), func(i int) {
		w := newWorld(now9(c, keepings[i]))
		why := w.run()
		far := 0.0
		for _, s := range w.kids {
			if s.kind == mirror {
				far = max(far, abs(s.trace))
			}
		}
		text[i] = fmt.Sprintf("Раз %v, %v: %s; первые роды %s; вложенных %d; концов %d; место зеркала сдвинуто не дальше %.3g; отдано минус дошло %.1g; среднее частей минус место Г %.1g\n",
			c.raz, keepings[i], why, w.firsts(), len(w.kids), w.ends, far, w.gapPay, w.gapMean)
	})
	fmt.Fprint(out, strings.Join(text, ""))
}

// imprintsProbe — пробная волна прямо в первое зеркало [Г, только для замера], как в `59`: что от неё осталось по сторонам, до родов и после.
func imprintsProbe(out *bufio.Writer, c cfg) {
	names := []string{"одна", "две одинаковые", "волна и обратная"}
	for _, raz := range razsOf(c) {
		c.raz, c.lid, c.maxAlive = raz, 1, 0
		c.acts = int(16 / raz)
		at := int(4 / raz)
		plans := []map[int]float64{{}, {at: 1}, {at: 1, at + 1: 1}, {at: 1, at + 1: -1}}
		n := len(plans)
		type state struct {
			up, down, move float64
			births         int
		}
		logs := make([]map[int]state, len(keepings)*n)
		parallel(len(logs), func(i int) {
			k := now9(c, keepings[i/n])
			logs[i] = map[int]state{}
			var m *sab
			start := 0
			k.extra = func(w *world, pz bool) {
				if !pz || w.lone {
					return
				}
				for _, s := range w.kids {
					if m == nil && s.kind == mirror {
						m, start = s, w.act
					}
				}
				if m != nil {
					m.got += raz * plans[i%n][w.act-start]
				}
			}
			k.each = func(w *world) {
				if m != nil {
					logs[i][w.act-start] = state{m.holdP, m.holdZ, m.trace, m.births}
				}
			}
			w := newWorld(k)
			w.run()
		})
		fmt.Fprintf(out, "Раз %v; пробная волна — Раз; остаток в долях волны\n", raz)
		for i, k := range keepings {
			base := logs[i*n]
			for j := 1; j < n; j++ {
				run := logs[i*n+j]
				fmt.Fprintf(out, "  %v; %s:", k, names[j-1])
				for _, d := range []int{2, at / 4, at, 2 * at} {
					a, b := run[at+d], base[at+d]
					fmt.Fprintf(out, " через %d актов (родов с волны %d) к П %+.4f, к З %+.4f, место %+.4f;", d, a.births-run[at-1].births, (a.up-b.up)/raz, (a.down-b.down)/raz, (a.move-b.move)/raz)
				}
				fmt.Fprintln(out)
			}
		}
	}
}

type orbit9 struct {
	turn, ground float64
	on, births   int
}

type atomRun struct {
	at     map[int]map[string]orbit9 // акт → материя → её круг
	births map[string][]int          // чей угодно путь → акты родов
	mirror map[int]map[string]float64
	why    string
	last   int
}

func atomOnce(c cfg) *atomRun {
	r := &atomRun{at: map[int]map[string]orbit9{}, births: map[string][]int{}, mirror: map[int]map[string]float64{}}
	c.each = func(w *world) {
		if w.car == nil {
			return
		}
		m, z := map[string]orbit9{}, map[string]float64{}
		for _, s := range w.kids {
			if s.kind == matter && s.on > 0 {
				m[s.path] = orbit9{s.turn, s.ground, s.on, s.births}
			}
			if s.kind == mirror {
				z[s.path] = s.over()
			}
			if s.births > 0 && s.from == w.act {
				r.births[s.path] = append(r.births[s.path], w.act)
			}
		}
		if w.car.births > 0 && w.car.from == w.act {
			r.births["пространство"] = append(r.births["пространство"], w.act)
		}
		r.at[w.act], r.mirror[w.act], r.last = m, z, w.act
	}
	r.why = newWorld(c).run()
	return r
}

// unlike9 — сравнение двух прогонов с акта from: первые сдвинутые роды; отличие кругов по отрезкам.
func (r *atomRun) unlike9(o *atomRun, from int, who []string) (shift int, by string) {
	shift = math.MaxInt
	for _, side := range []*atomRun{r, o} {
		for p := range side.births {
			a, b := r.births[p], o.births[p]
			for i := range max(len(a), len(b)) {
				x, y := math.MaxInt, math.MaxInt
				if i < len(a) {
					x = a[i]
				}
				if i < len(b) {
					y = b[i]
				}
				if x != y {
					if m := min(x, y); m < shift || m == shift && p < by {
						shift, by = m, p
					}
					break
				}
			}
		}
	}
	return shift, by
}

// gap — среднее по материям who отличие пройденной доли круга на акте a; у скольких оно не меньше Раза; у скольких избыток на другой части; отличие места Г.
func (r *atomRun) gap(o *atomRun, a int, who []string, raz float64) (turn, more, other, ground float64) {
	n := 0.0
	for _, p := range who {
		x, ok := r.at[a][p]
		y, ok2 := o.at[a][p]
		if !ok || !ok2 {
			continue
		}
		n++
		d := abs(x.turn - y.turn)
		turn += d
		if d >= raz {
			more++
		}
		if x.on != y.on {
			other++
		}
		ground += abs(x.ground - y.ground)
	}
	return turn / n, more / n, other / n, ground / n
}

func atom(out *bufio.Writer, c cfg) {
	if c.lid == 0 {
		c.lid = 1
	}
	if c.till == 0 {
		c.till = 24
	}
	keep := []keeping{{"", false}, {"всё", false}, {"З−П", false}, {"З−П", true}}
	for _, raz := range razsOf(c) {
		c.raz, c.maxAlive, c.acts = raz, 0, int(c.till/raz)
		for _, kp := range keep {
			base := atomOnce(now9(c, kp))
			pin := now9(c, kp)
			pin.pinned = true
			basePin := atomOnce(pin)
			var who []string
			first, end := 0, 0
			for a := 1; a <= base.last && end == 0; a++ { // первая материя с кругом и её первые роды
				for p := range base.at[a] {
					if first == 0 {
						first = a
						who = []string{p}
					}
				}
				if first > 0 && len(base.births[who[0]]) > 0 {
					end = base.births[who[0]][0]
				}
			}
			fmt.Fprintf(out, "Раз %v, след: %v; первая материя с кругом с акта %d, её первые роды %d; прогон А %s; с закреплённым местом: её первые роды %v, %s\n", raz, kp, first, end, base.why, basePin.births[who[0]][:1], basePin.why)
			runs := make([]*atomRun, 9)
			parts := []float64{.25, .5, .75}
			parallel(9, func(i int) {
				k := now9(c, kp)
				k.pinned = i%3 == 2
				x := raz
				if i%3 == 1 {
					x = -raz
				}
				k.touch = map[int]float64{first + int(parts[i/3]*float64(end-first)): x}
				runs[i] = atomOnce(k)
			})
			for q, part := range parts {
				at := first + int(part*float64(end-first))
				var alive []string
				for p := range base.at[at] {
					alive = append(alive, p)
				}
				sort.Strings(alive)
				fmt.Fprintf(out, "  толчок на акте %d (материй с кругом %d)\n", at, len(alive))
				b, v, g := runs[3*q], runs[3*q+1], runs[3*q+2]
				fmt.Fprintf(out, "    Б %s; В %s; Г %s\n", b.why, v.why, g.why)
				for _, t := range []struct {
					name string
					x, y *atomRun
				}{{"Б − А", b, base}, {"В − А", v, base}, {"Б − В", b, v}, {"Г − своё А", g, basePin}} {
					shift, by := t.x.unlike9(t.y, at, alive)
					last := min(t.x.last, t.y.last)
					txt := "сдвинутых родов нет"
					if shift < math.MaxInt {
						txt = fmt.Sprintf("первые сдвинутые роды через %d (%s)", shift-at, by)
					}
					fmt.Fprintf(out, "    %s: %s;", t.name, txt)
					if s := min(shift-1, last); s > at {
						x, more, other, gr := t.x.gap(t.y, s, alive, raz)
						fmt.Fprintf(out, " перед ними круг %.4f (≥ Раза у %.2f), другая часть у %.2f, место Г %.4f;", x, more, other, gr)
					}
					fmt.Fprint(out, " дальше, через 2 4 8 16 (акты · Раз):")
					for _, d := range []float64{2, 4, 8, 16} {
						if a := at + int(d/raz); a <= last {
							x, more, other, gr := t.x.gap(t.y, a, alive, raz)
							fmt.Fprintf(out, " круг %.4f (≥ Раза у %.2f), часть %.2f, место %.4f |", x, more, other, gr)
						}
					}
					fmt.Fprintln(out)
				}
			}
		}
	}
}

// atomSum — то же одной строкой на след: восемь мигов толчка; круг первой материи; до первых сдвинутых родов и после, по отрезкам. Всё — в Разах.
func atomSum(out *bufio.Writer, c cfg) {
	if c.lid == 0 {
		c.lid = 1
	}
	if c.till == 0 {
		c.till = 24
	}
	const moments = 8
	keep := []keeping{{"", false}, {"всё", false}, {"З−П", false}, {"З−П", true}}
	razs := razsOf(c)
	text := make([]string, len(razs)*len(keep))
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.maxAlive = razs[i/len(keep)], 0
		k.acts = int(k.till / k.raz)
		run := func(pin bool, at int, x float64) *atomRun {
			q := now9(k, keep[i%len(keep)])
			q.pinned = pin
			q.touch = map[int]float64{at: x}
			return atomOnce(q)
		}
		base, basePin := run(false, 0, 0), run(true, 0, 0)
		first, who := 0, ""
		for a := 1; first == 0; a++ {
			for p := range base.at[a] {
				first, who = a, p
			}
		}
		end := base.births[who][0]
		names := []string{"Б − А", "В − А", "Б − В", "Г − своё А"}
		cuts := []float64{0, 2, 4, 8, 16, 1e9}
		var sum, n [4][5]float64
		var pre, npre [4]float64
		same, both, stops := 0.0, 0.0, 0
		for q := range moments {
			at := first + int((float64(q)+.5)/moments*float64(end-first))
			b, v, g := run(false, at, k.raz), run(false, at, -k.raz), run(true, at, k.raz)
			for _, r := range []*atomRun{b, v, g} {
				if strings.HasPrefix(r.why, "ВСТАЛО") {
					stops++
				}
			}
			pairs := [4][2]*atomRun{{b, base}, {v, base}, {b, v}, {g, basePin}}
			quiet := math.MaxInt
			for j, p := range pairs {
				shift, _ := p[0].unlike9(p[1], at, nil)
				if j != 1 && j != 2 {
					quiet = min(quiet, shift)
				}
				for a := at + 1; a <= min(p[0].last, p[1].last); a++ {
					x, ok := p[0].at[a][who]
					y, ok2 := p[1].at[a][who]
					if !ok || !ok2 {
						break
					}
					d := abs(x.turn-y.turn) / k.raz
					if a < shift {
						pre[j], npre[j] = pre[j]+d, npre[j]+1
						continue
					}
					t := float64(a-at) * k.raz
					for w := range 5 {
						if t >= cuts[w] && t < cuts[w+1] {
							sum[j][w] += d
							n[j][w]++
						}
					}
				}
			}
			for a := at + 1; a < min(quiet, b.last, g.last); a++ { // до сдвинутых родов: на сколько Г отличается от Б
				d := (b.at[a][who].turn - base.at[a][who].turn) / k.raz
				same += abs(d - (g.at[a][who].turn-basePin.at[a][who].turn)/k.raz)
				both += abs(d)
			}
		}
		t := fmt.Sprintf("Раз %v, след: %v; остановок %d из %d\n", k.raz, keep[i%len(keep)], stops, 3*moments)
		for j, name := range names {
			t += fmt.Sprintf("  %s: до сдвинутых родов %.3f; после, по отрезкам 0–2 2–4 4–8 8–16 дальше:", name, pre[j]/npre[j])
			for w := range 5 {
				t += fmt.Sprintf(" %.2f", sum[j][w]/n[j][w])
			}
			t += "\n"
		}
		text[i] = t + fmt.Sprintf("  до сдвинутых родов: |Б − Г| от |Б| — %.2g\n", same/both)
	})
	fmt.Fprint(out, strings.Join(text, ""))
}
