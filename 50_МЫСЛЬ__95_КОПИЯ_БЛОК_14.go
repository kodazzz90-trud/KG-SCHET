// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__95_КОПИЯ_БЛОК_14.go — блок 14 почты: счёт на копии. Условия и числа — `50_МЫСЛЬ__66_ОТЧЁТ_ДЕНЬ_2.md`, 14.1–14.5.
// Собирается вместе с `39`–`92`; правило — ключ -firm.
//
//	-mode "роды абв"   первые роды с третьей связью и без неё; доля чужого у первой материи и в ней ответ внутри
//	-mode "кто первый"      чьи роды открывают этаж и из чего сложен Пр
//	-mode "история абв"     своя история: «пусто» и «абв»
//	-mode "касание бабки"   A24: что видно у внуков, слышат дети (а) и слышат все (в)
//	-mode "сумма предков"   ПАМЯТЬ: скачок суммы по предкам против суммы по детям одной матери
//	-mode "след к внукам"   8.124: видно ли касание зеркала на местах его детей; след — никакой, нынешний, вся волна
//	-mode "всё вместе"      «абв» и «слышат все», долго
package main

import (
	"bufio"
	"fmt"
	"math"
	"sort"
	"strings"
)

func init() { modes["роды абв"] = firstFirm }

func firstFirm(out *bufio.Writer, c cfg) {
	razs, ways := []float64{.034, .01, .0034}, []string{"", "а", "б", "в", "абв", "абвм"}
	text := make([]string, len(razs)*len(ways)*2)
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.floors, k.maxAlive, k.acts, k.check = razs[i/2/len(ways)], 6, 0, int(8/razs[i/2/len(ways)]), true
		way := ways[i/2%len(ways)]
		k.firm = firmOf(way)
		link := "с третьей связью"
		if i%2 == 1 {
			link = "без неё"
			k.tempo, k.back = "жизнь", true
			k = swapped(k, "без связи")
		} else {
			k = now9(k, keeping{})
		}
		inner := 0.0
		k.onDeliver = func(w *world, s *sab) {
			if s.kind == matter && s.floor == 1 && s.births == 0 && inner == 0 {
				inner = abs(s.aIn) / s.differed()
			}
		}
		w := newWorld(k)
		why := w.run()
		text[i] = fmt.Sprintf("Раз %v, %-5q %s: %s; чужого у первой материи %.3f, из него ответ внутри %.3f; %.60s\n", k.raz, way, link, w.firsts(), w.alien1, inner, why)
	})
	fmt.Fprint(out, strings.Join(text, ""))
}

func init() { modes["кто первый"] = whoFirst }

// whoFirst — чьи роды открывают этаж: кто родил, на каком акте, какова его величина и из чего сложен Пр к родам.
func whoFirst(out *bufio.Writer, c cfg) {
	for _, way := range []string{"", "б", "в", "абв"} {
		k := now9(c, keeping{})
		k.floors, k.maxAlive, k.acts, k.firm = 4, 0, int(8/c.raz), firmOf(way)
		seen := map[int]int{}
		k.onDeliver = func(w *world, s *sab) {
			if seen[s.floor] >= 4 {
				return
			}
			seen[s.floor]++
			up := "пространство"
			if s.up != nil {
				up = fmt.Sprintf("%v, рождён %d", s.up.kind, s.up.born)
			}
			fmt.Fprintf(out, "%-4q этаж %d, акт %d: %v, рождён %d, роды %d, величина %.3f; мать — %s; Пр из различий %.4f, круги %.4f, Поле %.4f, ответ внутри %.4f\n",
				way, s.floor, w.act, s.kind, s.born, s.births+1, s.size, up, s.differed(), s.aGot, s.aField, s.aIn)
		}
		w := newWorld(k)
		w.run()
	}
}

func init() {
	modes["история абв"] = func(out *bufio.Writer, c cfg) { storyWays = []string{"абв"}; ownStory(out, c) }
	modes["касание бабки"] = granny
	modes["касание бабки, чужие"] = func(out *bufio.Writer, c cfg) { alienKin = true; granny(out, c) }
	modes["сумма предков"] = ancestry
}

// heard14 — ядро нынешнее, а третья связь — в чтении how (`67`): "а" — слышны дети, "в" — все, кто внутри, и прибавка каждому.
func heard14(c cfg, how string) (cfg, *kinBook) {
	k := now9(c, keeping{})
	how, same, _ := strings.Cut(how, " + ") // `102`: «в + все», «в + ближе», и «…, не тем»
	b := kin(&k, how)
	curves(&k)
	abreast(&k, same)
	return k, b
}

// ─── A24 ───

// alienKin — смотреть не внуков, а чужих того же этажа: сдвигает ли касание всех подряд.
var alienKin bool

// grannyHows — в каких чтениях слышат; в блоке 17 — "а" и "т".
var grannyHows = []string{"а", "в"}

// grannyRazs — при каких Разах; grannyAll — доли по сценам, всех Разов вместе.
var (
	grannyRazs = []float64{.034, .01}
	grannyAll  = map[string][]float64{}
)

func granny(out *bufio.Writer, c cfg) {
	type birth struct {
		act  int
		over float64
	}
	for _, raz := range grannyRazs {
		for _, how := range grannyHows {
			k := c
			k.raz, k.lid, k.floors, k.maxAlive, k.mild = raz, 3, 0, 0, true
			k.acts = int(7 / raz)
			lives := map[string][]int{}
			b, _ := heard14(k, how)
			b.onDeliver = func(w *world, s *sab) {
				if s.kind == matter && s.floor == 1 {
					lives[s.path] = append(lives[s.path], w.act)
				}
			}
			newWorld(b).run()
			type scene struct {
				path string
				act  int
			}
			var scenes []scene
			window := int(1.5 / raz)
			for p, l := range lives {
				for n := 2; n < len(l); n++ { // от третьей жизни и дальше, в её середине
					if mid := (l[n-1] + l[n]) / 2; mid+window <= k.acts {
						scenes = append(scenes, scene{p, mid})
					}
				}
			}
			sort.Slice(scenes, func(i, j int) bool {
				return scenes[i].path < scenes[j].path || scenes[i].path == scenes[j].path && scenes[i].act < scenes[j].act
			})
			if len(scenes) > 30 { // [Г, только для счёта] каждая n-я, без выбора; прежде 60 и 10/Раз — не уместилось во время
				var some []scene
				for i := range 30 {
					some = append(some, scenes[i*len(scenes)/30])
				}
				scenes = some
			}
			run := func(sc scene, x float64) (map[string]birth, bool) {
				q := k
				q.acts = sc.act + window
				r, _ := heard14(q, how)
				inner := r.before
				r.before = func(w *world) {
					if w.act == sc.act+1 && x != 0 {
						for _, s := range w.kids {
							if s.path == sc.path {
								w.trade(s, x, 0)
							}
						}
					}
					inner(w)
				}
				next := map[string]birth{}
				r.onDeliver = func(w *world, s *sab) {
					if w.act > sc.act && s.born < sc.act && s.floor == 3 && s.up.up.path == sc.path != alienKin {
						if _, ok := next[s.path]; !ok {
							next[s.path] = birth{w.act, s.over()}
						}
					}
				}
				why := newWorld(r).run()
				return next, strings.Contains(why, "предел")
			}
			type found struct{ n, act, far, lost, late float64 }
			fs := make([]found, len(scenes))
			parallel(len(scenes), func(i int) {
				zero, ok := run(scenes[i], 0)
				if !ok {
					return
				}
				for _, x := range []float64{raz, -raz} {
					other, ok := run(scenes[i], x)
					if !ok {
						continue
					}
					for p, a := range zero {
						b, ok := other[p]
						if !ok {
							fs[i].lost++
							continue
						}
						fs[i].n++
						if a.act != b.act {
							fs[i].act++
							fs[i].late += math.Abs(float64(a.act-b.act)) * raz
						}
						fs[i].far += math.Abs(a.over-b.over) / raz
					}
				}
			})
			var all found
			var shares, fars []float64
			for _, f := range fs {
				all.lost += f.lost
				if f.n == 0 {
					continue
				}
				all.n += f.n
				shares, fars = append(shares, f.act/f.n), append(fars, f.far/f.n)
			}
			grannyAll[how] = append(grannyAll[how], shares...)
			m1, e1 := mean(shares)
			m2, e2 := mean(fars)
			d := math.Sqrt(float64(max(1, len(shares))))
			fmt.Fprintf(out, "Раз %v, (%s): бабок %d, внуков %.0f, не нашлось %.0f; роды сдвинулись у %.3f ± %.3f; место матери в миг родов ушло на %.3f ± %.3f Раза\n", raz, how, len(shares), all.n, all.lost, m1, e1/d, m2, e2/d)
			out.Flush()
		}
	}
}

// ─── ПАМЯТЬ ───

func ancestry(out *bufio.Writer, c cfg) {
	razs := []float64{.034, .01, .0034}
	text := make([]string, len(razs))
	parallel(len(razs), func(i int) {
		k := c
		k.raz, k.lid, k.floors, k.maxAlive, k.mild = razs[i], 4, 0, 0, true
		k.acts = int(c.till / k.raz)
		r, b := heard14(k, "в")
		type acc struct{ one, sum, mid, n float64 }
		up, side := map[int]*acc{}, map[int]*acc{}
		add := func(m map[int]*acc, x, old []float64) {
			if len(x) != len(old) || len(x) == 0 {
				return
			}
			s, d, a := 0.0, 0.0, m[len(x)]
			if a == nil {
				a = &acc{}
				m[len(x)] = a
			}
			for j := range x {
				s += x[j]
				d += x[j] - old[j]
				a.one += math.Abs(x[j] - old[j])
			}
			a.sum, a.mid, a.n = a.sum+math.Abs(d), a.mid+s, a.n+1
		}
		type seat struct{ s, m *sab }
		pre := map[seat]float64{}
		r.each = func(w *world) {
			if w.since() < 3 {
				return
			}
			now := map[seat]float64{}
			byS, oldS := map[*sab][]float64{}, map[*sab][]float64{}
			for _, h := range b.now {
				var x, old []float64
				same := true
				for _, v := range h.vs {
					if v.back == 0 {
						continue
					}
					was, ok := pre[seat{v.s, h.m}]
					now[seat{v.s, h.m}] = v.num
					byS[v.s] = append(byS[v.s], v.num)
					if ok {
						oldS[v.s] = append(oldS[v.s], was)
					}
					if v.back == 1 {
						x, old, same = append(x, v.num), append(old, was), same && ok
					}
				}
				if same && len(x) > 1 {
					add(side, x, old)
				}
			}
			for s, x := range byS {
				if len(x) > 1 {
					add(up, x, oldS[s])
				}
			}
			pre = now
		}
		why := newWorld(r).run()
		t := fmt.Sprintf("Раз %v (%.60s)\n", k.raz, why)
		for j, m := range []map[int]*acc{up, side} {
			t += []string{"  предки одного круга", "  дети одной матери"}[j] + " — скольких слышно: скачок суммы, доля её; у одного; отношение (случаев):"
			ns := []int{}
			for n := range m {
				ns = append(ns, n)
			}
			sort.Ints(ns)
			for _, n := range ns {
				if a := m[n]; a.n >= 100 && a.mid > 0 && n < 9 {
					t += fmt.Sprintf(" %d: %.4f; %.4f; %.2f (%.0f);", n, a.sum/a.mid, a.one/a.mid, a.sum/a.one, a.n)
				}
			}
			t += "\n"
		}
		text[i] = t
	})
	fmt.Fprint(out, strings.Join(text, ""))
}

// ─── след зеркала и внуки (8.124) ───

func init() { modes["след к внукам"] = printOn }

func printOn(out *bufio.Writer, c cfg) {
	for _, raz := range []float64{.034, .01} {
		for _, way := range []string{"нет", "", "всё", "з", "з, от следа"} { // какой след: никакого; Раз от волны; вся волна; З − П (8.166); то же и рождает от следа (8.167)
			k := c
			k.raz, k.lid, k.floors, k.maxAlive, k.mild = raz, 3, 0, 0, true
			set := func(acts int) cfg {
				q := k
				q.acts = acts
				if way == "нет" {
					q.pinned = true
					return now9(q, keeping{})
				}
				if way == "з, от следа" {
					q.rooted = true
					return now9(q, keeping{"з", false})
				}
				return now9(q, keeping{way, false})
			}
			births := map[string][]int{}
			born := map[string]int{}
			b := set(int(8 / raz))
			b.onDeliver = func(w *world, s *sab) {
				if s.kind == mirror && s.floor <= 2 {
					births[s.path], born[s.path] = append(births[s.path], w.act), s.born
					if s.births == 0 {
						born[s.path+"!"] = s.born
					}
				}
			}
			newWorld(b).run()
			var who []string
			for p, l := range births {
				if len(l) >= 3 && born[p+"!"] <= int(4/raz) {
					who = append(who, p)
				}
			}
			sort.Strings(who)
			type seen struct {
				base map[string]float64
				act  []int
				ok   bool
			}
			run := func(p string, x float64) seen {
				first := born[p+"!"]
				at := (first + births[p][0]) / 2
				r := set(min(int(8/raz), births[p][2]+int(.3/raz)))
				inner := r.before
				r.before = func(w *world) {
					if w.act == at && x != 0 {
						for _, s := range w.kids {
							if s.path == p {
								w.trade(s, x, 0)
							}
						}
					}
					if inner != nil {
						inner(w)
					}
				}
				f := seen{base: map[string]float64{}}
				r.onDeliver = func(w *world, s *sab) {
					if s.path == p {
						f.act = append(f.act, w.act)
					}
				}
				r.each = func(w *world) {
					for i := len(w.kids) - 1; i >= 0 && w.kids[i].born == w.act; i-- {
						if s := w.kids[i]; s.up.path == p {
							f.base[s.path] = s.base
						}
					}
				}
				f.ok = strings.Contains(newWorld(r).run(), "предел")
				return f
			}
			far := make([][3][]float64, len(who))
			late := make([][3][]float64, len(who))
			parallel(len(who), func(i int) {
				zero := run(who[i], 0)
				for _, x := range []float64{raz, -raz} {
					f := run(who[i], x)
					if !zero.ok || !f.ok {
						continue
					}
					for n := range 3 {
						most, any := 0.0, false
						for _, side := range []string{"+1", "-1"} {
							p := fmt.Sprintf("%s/%d%s", who[i], n+1, side)
							a, ok := zero.base[p]
							b, ok2 := f.base[p]
							if ok && ok2 {
								most, any = max(most, abs(a-b)/raz), true
							}
						}
						if any && len(f.act) > n && len(zero.act) > n {
							far[i][n] = append(far[i][n], most)
							late[i][n] = append(late[i][n], math.Abs(float64(f.act[n]-zero.act[n])))
						}
					}
				}
			})
			fmt.Fprintf(out, "Раз %v, след %q: зеркал %d", raz, way, len(who))
			for n := range 3 {
				var a, t, still []float64
				for i := range who {
					a, t = append(a, far[i][n]...), append(t, late[i][n]...)
					for j, x := range far[i][n] {
						if late[i][n][j] == 0 {
							still = append(still, x)
						}
					}
				}
				if len(a) == 0 {
					continue
				}
				sort.Float64s(a)
				sort.Float64s(still)
				mt, _ := mean(t)
				fmt.Fprintf(out, "; роды %d (%d): место детей ушло — середина %.3f, девять десятых до %.3f, наибольшее %.2f Раза; роды сдвинулись на %.2f акта", n+1, len(a), quant(a, .5), quant(a, .9), a[len(a)-1], mt)
				if len(still) > 0 {
					fmt.Fprintf(out, ", в тот же акт (%d) — до %.3f", len(still), still[len(still)-1])
				}
			}
			fmt.Fprintln(out)
			out.Flush()
		}
	}
}

// ─── всё вместе, долго ───

func init() { modes["всё вместе"] = allTogether }

// allTogether — «абвм» (в блоке 14 было «абв») и «слышат все» порознь и вместе: полная глубина и два этажа до 20 (акты · Раз; до 40 — не уместилось во время). Две стороны следа хода не меняют (13.1), в копии их нет.
func allTogether(out *bufio.Writer, c cfg) {
	type way struct{ firm, how string }
	ways := []way{{"", "а"}, {"абвм", "а"}, {"", "в"}, {"абвм", "в"}}
	type run struct {
		raz  float64
		acts int
		lid  int
	}
	for _, r := range []run{{.034, 126, 0}, {.01, 555, 0}, {.0034, 1880, 0}, {.034, 588, 2}, {.01, 2000, 2}} {
		type point struct{ born, ends int }
		lines := make([][]point, len(ways))
		says := make([]string, len(ways))
		parallel(len(ways), func(i int) {
			k := c
			k.raz, k.acts, k.lid, k.floors, k.maxAlive, k.check, k.firm = r.raz, r.acts, r.lid, 0, 0, true, firmOf(ways[i].firm)
			q, b := heard14(k, ways[i].how)
			q.each = func(w *world) { lines[i] = append(lines[i], point{w.bornKids, w.ends}) }
			w := newWorld(q)
			why := w.run()
			says[i] = fmt.Sprintf("%.90s; отдано − дошло %.1g, части − место Г %.1g; рождено %d, концов %d; прибавка от обычного %.3f", why, w.gapPay, w.gapMean, w.bornKids, w.ends, b.more/b.usual)
		})
		same := math.MaxInt
		for _, l := range lines {
			if len(l) > 0 {
				same = min(same, l[len(l)-1].born)
			}
		}
		for i, l := range lines {
			ends := 0.0
			for j, p := range l { // за акт рождаются тысячи: между актами — по прямой
				if p.born >= same && j > 0 {
					was := l[j-1]
					ends = float64(was.ends) + float64(p.ends-was.ends)*float64(same-was.born)/float64(max(1, p.born-was.born))
					break
				}
			}
			fmt.Fprintf(out, "Раз %v, этажей %d, %q, (%s): %s; при рождённых %d концов %.0f\n", r.raz, r.lid, ways[i].firm, ways[i].how, says[i], same, ends)
		}
		out.Flush()
	}
}
