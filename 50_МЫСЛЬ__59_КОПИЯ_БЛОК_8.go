// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__59_КОПИЯ_БЛОК_8.go — блок 8 почты: память и проверка на прочность. Условия и числа — `50_МЫСЛЬ__56_ОТЧЁТ_НОЧЬ_3.md`.
// Собирается вместе с `39`, `41`, `43`, `45`, `46`, `48`, `50`, `53`, `57`:
//
//	-mode предок -raz 0.01    структурная память: узнаётся ли свой предок среди чужих того же этажа и рода
//	-mode след -raz 0.01      зеркальная память: пробная волна в зеркало, вторая такая же, обратная
//	-mode замены              первые роды и доля чужого при каждом заменённом допущении
//	-mode замены2 -raz 0.01   жизнь и голос при каждом заменённом допущении
package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
)

func init() {
	modes["предок"] = ancestors
	modes["след"] = traces
	modes["замены"] = swapsFirst
	modes["замены2"] = swapsLife
}

// swaps — допущение [Г] или прочтение и чем оно заменено. Замены выбраны по тексту или по снятым решениям, не по числам.
var swaps = [][2]string{
	{"", "ни одно не заменено"},
	{"взятое", "взятое в паре — не доля ΔП, а её квадрат (Задача З: у равенства ноль, на краю всё — и так тоже)"},
	{"порог", "порог: Пр вместе со взятым сравнялся с Г"},
	{"новое", "своё новое — Раз от уже различённого, а не от Г"},
	{"уход различий", "различия уходят к краям вдвое сильнее"},
	{"уход материи", "уход материи — Раз от перевеса, а не от остатка до края"},
	{"граница", "через границу проходит половина Раза"},
	{"вес круга", "круг снизу мерится остатком матери, а не всем её местом"},
	{"Поле Навы", "общий ответ Поля до сабитов не доходит"},
	{"Поле внутри", "ответа Поля внутри матери нет"},
	{"конец", "кончился, только дойдя до самого края"},
	{"первое", "первое различие у материи и зеркала — к другой стороне"},
	{"не слышен", "материя звучит местом Г, а не частью, где избыток"},
	{"без связи", "третьей связи нет"},
}

func swapped(c cfg, name string) cfg {
	c.share, c.catch = true, true
	link := "свой возврат"
	switch name {
	case "вес круга":
		c.rest = true
	case "не слышен":
		c.mute = true
	case "без связи":
		link = "без третьей связи"
	default:
		c.swap = name
	}
	linked(&c, link, 0)
	return c
}

func swapsFirst(out *bufio.Writer, c cfg) {
	razs := razsOf(c)
	n := len(razs)
	text := make([]string, len(swaps)*n)
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.floors, k.check, k.maxAlive, k.acts = razs[i%n], 6, true, 60000, int(40/razs[i%n])
		w := newWorld(swapped(k, swaps[i/n][0]))
		why := w.run()
		if strings.HasPrefix(why, "дошло") {
			why = ""
		}
		kinds := map[int]int{}
		for _, s := range w.kids {
			kinds[s.kind]++
		}
		text[i] = fmt.Sprintf("  Раз %v: первые роды %s; доля чужого %.3f; материй %d, зеркал %d; концов %d; отдано минус дошло %.1g; %s\n",
			k.raz, w.firsts(), w.alien1, kinds[matter], kinds[mirror], w.ends, w.gapPay, why)
	})
	for i, s := range swaps {
		fmt.Fprintf(out, "%s\n%s", s[1], strings.Join(text[i*n:i*n+n], ""))
	}
}

// swapsLife — жизнь материи от родов до родов и голос: насколько место части с избытком отходит от места Г, весом Г.
func swapsLife(out *bufio.Writer, c cfg) {
	if c.till == 0 {
		c.till = 16
	}
	c.lid, c.mild, c.maxAlive, c.acts = 2, true, 0, int(c.till/c.raz)
	text := make([]string, len(swaps))
	parallel(len(swaps), func(i int) {
		k := swapped(c, swaps[i][0])
		var first, later []float64
		var loud, seen [4]float64 // возраст, акты · Раз: 0–2, 2–4, 4–8, 8–12
		k.each = func(w *world) {
			for _, s := range w.kids {
				if s.kind != matter {
					continue
				}
				if s.births > 0 && s.from == w.act {
					if s.births == 1 {
						first = append(first, float64(s.last)*w.raz)
					} else {
						later = append(later, float64(s.last)*w.raz)
					}
				}
				if s.on == 0 {
					continue
				}
				q, age := -1, float64(w.act-s.born)*w.raz
				for j, top := range []float64{2, 4, 8, 12} {
					if age < top {
						q = j
						break
					}
				}
				if q >= 0 {
					loud[q] += abs(s.off() * (1 - s.had()))
					seen[q]++
				}
			}
		}
		w := newWorld(k)
		why := w.run()
		a, _ := mean(first)
		b, sd := mean(later)
		text[i] = fmt.Sprintf("%s: %s; жизнь до первых родов %.2f (%d), между родами %.2f, разброс %.2f (%d); голос по возрасту 0–2, 2–4, 4–8, 8–12: %.4f %.4f %.4f %.4f; вкладов не выше равенства %d\n",
			swaps[i][1], why, a, len(first), b, sd, len(later), loud[0]/seen[0], loud[1]/seen[1], loud[2]/seen[2], loud[3]/seen[3], w.mildN)
	})
	fmt.Fprintf(out, "Раз %v, два этажа, до %v\n%s", c.raz, c.till, strings.Join(text, ""))
}

// ancestors — структурная память. У каждого родившегося запоминается его мать при рождении. Похожесть: место рождения; и рисунок частей — как отходят
// места частей от места Г по кругу (доля круга — вес части), в долях наибольшего отхода. Вопрос: ближе ли свой предок, чем чужой того же этажа и рода.
// 0,5 — не ближе, чем чужой; 1 — всегда ближе всех чужих.
func ancestors(out *bufio.Writer, c cfg) {
	c.maxAlive = 12000
	c = swapped(c, "")
	type rec struct {
		s     *sab
		up    *rec
		base  float64
		shape []float64
		act   int
	}
	all := map[*sab]*rec{}
	byFloor := map[[2]int][]*rec{}
	c.each = func(w *world) {
		for _, s := range w.kids {
			if s.born != w.act || all[s] != nil {
				continue
			}
			r := &rec{s: s, up: all[s.up], base: s.base, act: w.act}
			if len(s.parts) >= 2 {
				r.shape = drawing(s)
			}
			all[s] = r
			q := [2]int{s.floor, s.kind}
			byFloor[q] = append(byFloor[q], r)
		}
	}
	w := newWorld(c)
	fmt.Fprintf(out, "Раз %v: %s; родилось %d\n", c.raz, w.run(), len(all))
	rnd := rand.New(rand.NewSource(3))
	type key struct{ kind, back int }
	// Место; место — против чужих, родившихся рядом по времени; рисунок; рисунок — против них же. Сперва среднее по потомкам одного предка: они не независимы.
	var res [4]map[key]map[*rec][]float64
	for i := range res {
		res[i] = map[key]map[*rec][]float64{}
	}
	var list []*rec
	for _, r := range all {
		list = append(list, r)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].s.id < list[j].s.id })
	for _, r := range list {
		p := r.up
		for back := 1; back <= 4 && p != nil; back, p = back+1, p.up {
			pool := byFloor[[2]int{p.s.floor, p.s.kind}]
			if len(pool) < 8 {
				continue
			}
			k := key{r.s.kind, back}
			var win, n [4]float64
			for range 24 {
				o := pool[rnd.Intn(len(pool))]
				if o == p {
					continue
				}
				if o.act > r.act { // чужой должен уже быть: будущего предка не бывает
					continue
				}
				put := func(i int, own, alien float64) {
					n[i]++
					switch {
					case own < alien:
						win[i]++
					case own == alien:
						win[i] += .5
					}
				}
				near := abs(float64(o.act-p.act))*c.raz < .5
				put(0, abs(r.base-p.base), abs(r.base-o.base))
				if near {
					put(1, abs(r.base-p.base), abs(r.base-o.base))
				}
				if r.shape != nil && p.shape != nil && o.shape != nil {
					x, y := unlike(r.shape, p.shape), unlike(r.shape, o.shape)
					put(2, x, y)
					if near {
						put(3, x, y)
					}
				}
			}
			for i := range n {
				if n[i] > 0 {
					if res[i][k] == nil {
						res[i][k] = map[*rec][]float64{}
					}
					res[i][k][p] = append(res[i][k][p], win[i]/n[i])
				}
			}
		}
	}
	for i, name := range []string{"место рождения", "место рождения, чужие — рядом по времени", "рисунок частей", "рисунок частей, чужие — рядом по времени"} {
		for _, kind := range []int{matter, mirror} {
			fmt.Fprintf(out, "  %s, %s: свой ближе чужого —", name, kindName(kind))
			for back := 1; back <= 4; back++ {
				var x []float64
				for _, v := range res[i][key{kind, back}] {
					a, _ := mean(v)
					x = append(x, a)
				}
				sort.Float64s(x)
				m, sd := mean(x)
				fmt.Fprintf(out, " %s %.3f ± %.3f (%d);", []string{"мать", "бабка", "прабабка", "ещё выше"}[back-1], m, sd/math.Sqrt(float64(len(x))), len(x))
			}
			fmt.Fprintln(out)
		}
	}
}

func drawing(s *sab) []float64 {
	t := *s
	t.weight = 0
	for _, l := range s.parts {
		t.weight += l.size
	}
	a, top := make([]float64, 64), 0.0
	for i := range a {
		t.phase = (float64(i) + .5) / float64(len(a))
		t.excess()
		a[i] = t.dy
		top = max(top, abs(t.dy))
	}
	for i := range a {
		a[i] /= top
	}
	return a
}

func unlike(a, b []float64) float64 {
	d := 0.0
	for i := range a {
		d += (a[i] - b[i]) * (a[i] - b[i])
	}
	return d
}

// traces — зеркальная память. Две одинаковые Навы; в одной в зеркало пришла пробная волна [Г, только для замера]: Раз · его расстояние до равенства.
// Разность двух прогонов и есть всё, что от волны осталось. Случайности нет, поэтому без волны прогоны совпадают точно.
func traces(out *bufio.Writer, c cfg) {
	c.lid, c.maxAlive, c.till = 2, 0, 24
	c.acts = int(c.till / c.raz)
	at := int(4 / c.raz)
	type shot struct{ trace, over, ground, base, pot float64 }
	run := func(waves map[int]float64) (log map[int]shot, births []int, start int, size, path float64) {
		k := swapped(c, "")
		log = map[int]shot{}
		var m *sab
		k.extra = func(w *world, pz bool) {
			if !pz || w.lone {
				return
			}
			if m == nil {
				for _, s := range w.kids {
					if s.kind == mirror && s.floor == 1 && !s.gone {
						m, start = s, w.act
						break
					}
				}
			}
			if m == nil {
				return
			}
			path += abs(w.raz * m.got)
			if x, ok := waves[w.act-start]; ok {
				if size == 0 {
					size = w.raz * (.5 - toShare(m.over()))
				}
				m.got += x * size
			}
		}
		k.each = func(w *world) {
			if m != nil {
				log[w.act-start] = shot{m.trace, m.over(), m.ground, m.base, m.home()}
				if m.births > 0 && m.from == w.act {
					births = append(births, w.act-start)
				}
			}
		}
		w := newWorld(k)
		w.run()
		return
	}
	names := []string{"без волны", "одна волна", "две одинаковые", "волна и обратная", "вдвое сильнее", "две разные: 1 и 2"}
	plans := []map[int]float64{{}, {at: 1}, {at: 1, at + at/4: 1}, {at: 1, at + at/4: -1}, {at: 2}, {at: 1, at + at/4: 2}}
	logs := make([]map[int]shot, len(plans))
	births := make([][]int, len(plans))
	sizes := make([]float64, len(plans))
	paths := make([]float64, len(plans))
	parallel(len(plans), func(i int) { logs[i], births[i], _, sizes[i], paths[i] = run(plans[i]) })
	last := 0
	for a := range logs[0] {
		last = max(last, a)
	}
	fmt.Fprintf(out, "Раз %v: первое зеркало, волна на его акте %d; величина волны %.3g; роды зеркала: %v\n", c.raz, at, sizes[1], births[0])
	end := logs[0][last]
	fmt.Fprintf(out, "  без пробной волны: след всех своих волн к концу %.3g, пройдено следом туда и обратно %.3g — сумма хранит долю %.2f; отход места рождения от равенства %.3g\n",
		end.trace, paths[0], abs(end.trace)/paths[0], abs(end.base)/2)
	for i := 1; i < len(plans); i++ {
		fmt.Fprintf(out, "  %s — след, в долях Раз · волна:", names[i])
		var after []int
		for _, d := range []int{0, at / 8, at / 4, at / 2, at, 2 * at, last - at} {
			after = append(after, at+d)
		}
		for _, a := range after {
			fmt.Fprintf(out, " %.4f", (logs[i][a].trace-logs[0][a].trace)/(c.raz*sizes[1]))
		}
		fmt.Fprintf(out, "; место, где стоит (среднее за Раз⁻¹ актов), в долях волны:")
		for _, a := range after {
			sum, n := 0.0, 0.0
			for q := a; q < a+int(1/c.raz) && q <= last; q++ {
				sum, n = sum+(logs[i][q].over-logs[0][q].over)/2, n+1
			}
			fmt.Fprintf(out, " %.4f", sum/n/sizes[1])
		}
		fmt.Fprintf(out, "; роды %v\n", births[i])
	}
}
