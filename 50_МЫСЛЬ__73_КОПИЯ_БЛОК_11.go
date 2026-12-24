// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__73_КОПИЯ_БЛОК_11.go — блок 11 почты, п. 1: помнит ли Нава порядок касаний. Условия и числа — `50_МЫСЛЬ__66_ОТЧЁТ_ДЕНЬ_2.md`, 11.1.
// Собирается вместе с `39`, `41`, `43`, `45`, `46`, `48`, `50`, `53`, `57`, `59`, `65`, `67`:
//
//	-mode истории     восемь троек касаний, прямо материи и через пространство: сколько семей различимо; сторона по первому ребёнку
//	-mode порядок     два касания, (П, З) и (З, П), в одной жизни и в разных; что держит порядок: снимать по одному
//	-mode внуки11     отличие по поколениям
package main

import (
	"bufio"
	"fmt"
	"math"
	"sort"
	"strings"
)

func init() {
	modes["истории"] = histories
	modes["порядок"] = orderOf
	modes["внуки11"] = downOf
}

// push — касание: волна П/З (доля П) в начале акта. direct — прямо первой материи; иначе — снаружи пространству.
type push struct {
	act int
	x   float64
}

type baby struct {
	base float64
	act  int
	sum  float64 // место рождения, посчитанное снова в конце прогона
}

type family11 struct {
	kids   map[string]*baby // по пути: чей, от каких родов, с какой стороны
	born   int              // когда родилась первая материя
	who    string
	births []int
	why    string
	missed int
}

func life11(c cfg, pushes []push, direct bool, lead *lead11, births int) *family11 {
	k := now9(c, keeping{"", false})
	f := &family11{kids: map[string]*baby{}, who: "?"}
	k.lead = lead
	var first *sab
	inner := k.before
	k.before = func(w *world) {
		if direct && first != nil {
			for _, p := range pushes {
				if p.act == w.act {
					x := p.x
					if w.firm.pz { // `80`: и это касание принято на свою долю
						x *= first.opened()
					}
					w.trade(first, x, 0)
				}
			}
		}
		if inner != nil {
			inner(w)
		}
	}
	if !direct {
		k.touch = map[int]float64{}
		for _, p := range pushes {
			k.touch[p.act] += p.x
		}
	}
	k.each = func(w *world) {
		for i := len(w.kids) - 1; i >= 0 && w.kids[i].born == w.act; i-- { // новые — в конце списка
			s := w.kids[i]
			if s.kind == matter && s.floor == 1 && first == nil {
				first, f.who, f.born = s, s.path, w.act
				if lead != nil {
					lead.who = s.path
				}
			}
			f.kids[s.path] = &baby{base: s.base, act: w.act}
		}
		if first == nil {
			return
		}
		if first.births > 0 && first.from == w.act {
			f.births = append(f.births, w.act)
			if len(f.births) >= births {
				for _, s := range w.kids {
					f.kids[s.path].sum = s.base
				}
				panic(stop{"конец замера"})
			}
		}
	}
	k.maxAlive, k.acts = 0, int(12/k.raz)
	f.why = newWorld(k).run()
	if lead != nil {
		f.missed = lead.missed
	}
	return f
}

func (f *family11) ok() bool { return strings.Contains(f.why, "конец замера") }

// far — отличие двух семей: наибольшее расхождение места рождения у одного и того же ребёнка, в Разах; дети — на глубину deep от материи.
func (f *family11) far(g *family11, deep int, raz float64) (most, middle float64, n int) {
	var all []float64
	for p, a := range f.kids {
		b := g.kids[p]
		if b == nil || !strings.HasPrefix(p, f.who+"/") || strings.Count(p[len(f.who):], "/") != deep {
			continue
		}
		all = append(all, abs(a.base-b.base)/raz)
	}
	if len(all) == 0 {
		return math.NaN(), math.NaN(), 0
	}
	sort.Float64s(all)
	return all[len(all)-1], all[len(all)/2], len(all)
}

func histories(out *bufio.Writer, c cfg) {
	c.lid = 2
	for _, raz := range []float64{.034, .01, .0034} {
		c.raz = raz
		base := life11(c, nil, true, nil, 6)
		if !base.ok() {
			fmt.Fprintf(out, "Раз %v: без касаний — %s\n", raz, base.why)
			continue
		}
		edge := append([]int{base.born}, base.births...)
		at := []int{(edge[0] + edge[1]) / 2, (edge[1] + edge[2]) / 2, (edge[2] + edge[3]) / 2}
		fmt.Fprintf(out, "Раз %v: материя родилась на акте %d, её роды %v; касания на актах %v\n", raz, base.born, base.births, at)
		for _, direct := range []bool{true, false} {
			for _, size := range []float64{1, 3} {
				fs := make([]*family11, 8)
				parallel(8, func(i int) {
					var ps []push
					for j, a := range at {
						x := size * raz
						if i>>(2-j)&1 == 1 {
							x = -x
						}
						ps = append(ps, push{a, x})
					}
					fs[i] = life11(c, ps, direct, nil, 6)
				})
				name := map[bool]string{true: "прямо ей", false: "через пространство"}[direct]
				near, close, lost := 0, math.Inf(1), 0
				pair := ""
				names := []string{"ППП", "ППЗ", "ПЗП", "ПЗЗ", "ЗПП", "ЗПЗ", "ЗЗП", "ЗЗЗ"}
				moved, right := 0, make([]int, 6)
				count := make([]int, 6)
				for i, f := range fs {
					if !f.ok() {
						lost++
						fmt.Fprintf(out, "    %s: %s\n", names[i], f.why)
						continue
					}
					if fmt.Sprint(f.births) != fmt.Sprint(base.births) {
						moved++
					}
					for p, b := range f.kids {
						if b.sum != 0 && b.sum != b.base {
							fmt.Fprintf(out, "    %s: место рождения %s переписано\n", names[i], p)
						}
					}
					// Сторона касания по детям каждых родов: средний сдвиг места против прогона без касаний.
					for n := range 3 {
						d := 0.0
						for _, side := range []string{"+1", "-1"} {
							p := fmt.Sprintf("%s/%d%s", f.who, n+1, side)
							if a, b := f.kids[p], base.kids[p]; a != nil && b != nil {
								d += a.base - b.base
							}
						}
						count[n]++
						if (d > 0) == (names[i][n*2:n*2+2] == "П") {
							right[n]++
						}
					}
					for j := range i {
						if !fs[j].ok() {
							continue
						}
						m, _, _ := f.far(fs[j], 1, raz)
						if m < 1 {
							near++
						}
						if m < close {
							close, pair = m, names[j]+"–"+names[i]
						}
					}
				}
				fmt.Fprintf(out, "  %s, касание в %v Раза: пар ближе Раза %d из 28, ближайшие %s — %.3f; роды сдвинулись у %d из 8; не дошли %d; сторону верно показали дети родов 1/2/3: %d %d %d из %d\n",
					name, size, near, pair, close, moved, lost, right[0], right[1], right[2], count[0])
			}
		}
	}
}

func orderOf(out *bufio.Writer, c cfg) {
	c.lid = 2
	ways := []struct {
		name       string
		turn, step bool
	}{{"как есть", false, false}, {"разворот — из записи", true, false}, {"сдвиг не убывает", false, true}, {"через пространство", false, false}}
	for _, raz := range []float64{.034, .01, .0034} {
		c.raz = raz
		rec := &lead11{rec: true, went: map[int]went11{}, left: map[int][]float64{}}
		base := life11(c, nil, true, rec, 6)
		edge := append([]int{base.born}, base.births...)
		in := func(life int, part float64) int {
			return edge[life] + int(math.Round(part*float64(edge[life+1]-edge[life])))
		}
		fmt.Fprintf(out, "Раз %v: материя родилась на акте %d, её роды %v\n", raz, base.born, base.births)
		type pt struct {
			life int
			part float64
		}
		groups := []struct {
			name  string
			pairs [][2]pt
		}{
			{"в разных жизнях, 1-й и 2-й", [][2]pt{{{0, .5}, {1, .5}}, {{0, .25}, {1, .5}}, {{0, .5}, {1, .75}}}},
			{"обе в первой", [][2]pt{{{0, .25}, {0, .75}}, {{0, .33}, {0, .67}}, {{0, .25}, {0, .5}}, {{0, .5}, {0, .75}}}},
			{"обе во второй", [][2]pt{{{1, .25}, {1, .75}}, {{1, .33}, {1, .67}}, {{1, .25}, {1, .5}}, {{1, .5}, {1, .75}}}},
		}
		for _, way := range ways {
			for _, g := range groups {
				fmt.Fprintf(out, "  %s; %s:", way.name, g.name)
				rs := make([]*family11, 2*len(g.pairs))
				parallel(len(rs), func(i int) {
					p := g.pairs[i/2]
					x := raz
					if i%2 == 1 {
						x = -x
					}
					var l *lead11
					if way.turn || way.step {
						l = &lead11{turn: way.turn, step: way.step, went: rec.went, left: rec.left}
					}
					rs[i] = life11(c, []push{{in(p[0].life, p[0].part), x}, {in(p[1].life, p[1].part), -x}}, way.name != "через пространство", l, 6)
				})
				for i := 0; i < len(rs); i += 2 {
					a, b := rs[i], rs[i+1]
					if !a.ok() || !b.ok() {
						fmt.Fprintf(out, " не дошло (%s / %s);", a.why, b.why)
						continue
					}
					most, _, _ := a.far(b, 1, raz)
					p := g.pairs[i/2]
					first := 0.0 // только у детей ближайших родов после второго касания
					for _, side := range []string{"+1", "-1"} {
						q := fmt.Sprintf("%s/%d%s", a.who, p[1].life+1, side)
						if x, y := a.kids[q], b.kids[q]; x != nil && y != nil {
							first = max(first, abs(x.base-y.base)/raz)
						}
					}
					txt := ""
					if p[0].life == p[1].life {
						end := edge[p[0].life+1]
						q := func(q pt) float64 { return math.Pow(1-raz, float64(end-in(q.life, q.part))) }
						txt = fmt.Sprintf(", по убыванию %.2f", 4*(q(p[1])-q(p[0])))
					}
					same := "роды те же"
					if fmt.Sprint(a.births) != fmt.Sprint(b.births) {
						same = fmt.Sprintf("роды %v / %v", a.births, b.births)
					}
					miss := ""
					if a.missed+b.missed > 0 {
						miss = fmt.Sprintf(", записи не хватило %d / %d актов", a.missed, b.missed)
					}
					fmt.Fprintf(out, " [%.2f, ближайшие роды %.2f%s; %s%s]", most, first, txt, same, miss)
				}
				fmt.Fprintln(out)
			}
		}
	}
}

func downOf(out *bufio.Writer, c cfg) {
	c.lid = 4
	for _, raz := range []float64{.034, .01, .0034} {
		c.raz = raz
		base := life11(c, nil, true, nil, 8)
		edge := append([]int{base.born}, base.births...)
		a := (edge[0] + edge[1]) / 2
		rs := make([]*family11, 2)
		parallel(2, func(i int) { rs[i] = life11(c, []push{{a, raz * float64(1-2*i)}}, true, nil, 8) })
		fmt.Fprintf(out, "Раз %v, одно касание на акте %d (%s; %s; %s)\n", raz, a, base.why, rs[0].why, rs[1].why)
		for _, t := range []struct {
			name string
			x, y *family11
		}{{"к П против без касания", rs[0], base}, {"к З против без касания", rs[1], base}, {"к П против к З", rs[0], rs[1]}} {
			fmt.Fprintf(out, "  %s — середина / наибольшее / сколько:", t.name)
			for d := 1; d <= 3; d++ {
				m, mid, n := t.x.far(t.y, d, raz)
				fmt.Fprintf(out, " поколение %d: %.3f / %.3f / %d;", d, mid, m, n)
			}
			fmt.Fprintln(out)
		}
	}
}

func init() {
	modes["шум11"] = selfNoise
	modes["семьи"] = familyDraw // -mode семьи > файл.svg
}

// familyDraw — рисунок: слева история (три касания), справа её семья — места детей первых трёх родов. 0,01, касание в три Раза.
func familyDraw(out *bufio.Writer, c cfg) {
	c.lid, c.raz = 2, .01
	base := life11(c, nil, true, nil, 6)
	edge := append([]int{base.born}, base.births...)
	fs := make([]*family11, 8)
	parallel(8, func(i int) {
		var ps []push
		for j := range 3 {
			x := 3 * c.raz
			if i>>(2-j)&1 == 1 {
				x = -x
			}
			ps = append(ps, push{(edge[j] + edge[j+1]) / 2, x})
		}
		fs[i] = life11(c, ps, true, nil, 6)
	})
	lo, hi := math.Inf(1), math.Inf(-1)
	place := func(f *family11, birth int, side string) (float64, bool) {
		b := f.kids[fmt.Sprintf("%s/%d%s", f.who, birth, side)]
		if b == nil {
			return 0, false
		}
		return b.base, true
	}
	for _, f := range fs {
		for b := 1; b <= 3; b++ {
			for _, side := range []string{"+1", "-1"} {
				if y, ok := place(f, b, side); ok {
					lo, hi = min(lo, y), max(hi, y)
				}
			}
		}
	}
	const w, row = 1200, 100
	fmt.Fprintf(out, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="1010" viewBox="0 0 %d 1010" font-family="DejaVu Sans, Arial, sans-serif"><rect width="%d" height="1010" fill="#fbfaf6"/>`, w, w, w)
	fmt.Fprint(out, `<text x="190" y="70" text-anchor="middle" font-size="42" font-weight="700" fill="#333">касания</text><text x="800" y="70" text-anchor="middle" font-size="42" font-weight="700" fill="#333">где родились дети</text>`)
	ink := []string{"#2f7d4f", "#8a4fbf", "#c2410c"}
	for i, f := range fs {
		y := 145 + i*row
		if i%2 == 0 {
			fmt.Fprintf(out, `<rect x="20" y="%d" width="1160" height="%d" rx="14" fill="#f1eee4"/>`, y-row/2, row)
		}
		for j := range 3 {
			x, up := 90+j*100, i>>(2-j)&1 == 0
			if up {
				fmt.Fprintf(out, `<path d="M%d %d l30 52 h-60 z" fill="#e07a1f"/>`, x, y-28)
			} else {
				fmt.Fprintf(out, `<path d="M%d %d l30 -52 h-60 z" fill="#2b6cb0"/>`, x, y+28)
			}
		}
		fmt.Fprintf(out, `<line x1="430" y1="%d" x2="1150" y2="%d" stroke="#cfc9b8" stroke-width="4"/>`, y, y)
		for b := 1; b <= 3; b++ {
			for _, side := range []string{"+1", "-1"} {
				if v, ok := place(f, b, side); ok {
					fmt.Fprintf(out, `<circle cx="%.1f" cy="%d" r="17" fill="%s" fill-opacity="0.85"/>`, 450+680*(v-lo)/(hi-lo), y, ink[b-1])
				}
			}
		}
	}
	fmt.Fprint(out, `<path d="M60 938 l20 35 h-40 z" fill="#e07a1f"/><text x="95" y="972" font-size="32" fill="#333">к П</text><path d="M210 973 l20 -35 h-40 z" fill="#2b6cb0"/><text x="245" y="972" font-size="32" fill="#333">к З</text>`)
	for b, name := range []string{"первые роды", "вторые", "третьи"} {
		x := []int{470, 760, 960}[b]
		fmt.Fprintf(out, `<circle cx="%d" cy="960" r="15" fill="%s"/><text x="%d" y="972" font-size="32" fill="#333">%s</text>`, x, ink[b], x+26, name)
	}
	fmt.Fprintln(out, `</svg>`)
}

// selfNoise — та же история, но каждое касание чуть другое (на сотую и на десятую): насколько семья отличается сама от себя, рядом — от
// ближайшей чужой истории. Без этого «различимы» ничего не значит: малый толчок сам сдвигает роды.
func selfNoise(out *bufio.Writer, c cfg) {
	c.lid = 2
	for _, raz := range []float64{.034, .01, .0034} {
		c.raz = raz
		base := life11(c, nil, true, nil, 6)
		edge := append([]int{base.born}, base.births...)
		at := []int{(edge[0] + edge[1]) / 2, (edge[1] + edge[2]) / 2, (edge[2] + edge[3]) / 2}
		for _, size := range []float64{1, 3} {
			eps := []float64{0, .01, -.01, .1, -.1}
			fs := make([]*family11, 8*len(eps))
			parallel(len(fs), func(n int) {
				i, e := n/len(eps), eps[n%len(eps)]
				var ps []push
				for j, a := range at {
					x := size * raz * (1 + e)
					if i>>(2-j)&1 == 1 {
						x = -x
					}
					ps = append(ps, push{a, x})
				}
				fs[n] = life11(c, ps, true, nil, 6)
			})
			var self [2][]float64
			own, tried := 0, 0
			for n, f := range fs {
				i, e := n/len(eps), n%len(eps)
				if e == 0 || !f.ok() || !fs[i*len(eps)].ok() {
					continue
				}
				m, _, _ := f.far(fs[i*len(eps)], 1, raz)
				self[(e-1)/2] = append(self[(e-1)/2], m)
				if e > 2 {
					continue
				}
				tried++
				best, who := math.Inf(1), -1
				for j := range 8 { // к какой из восьми историй ближе
					if g := fs[j*len(eps)]; g.ok() {
						if m, _, _ := f.far(g, 1, raz); m < best {
							best, who = m, j
						}
					}
				}
				if who == i {
					own++
				}
			}
			var other []float64
			for i := range 8 {
				for j := range i {
					if a, b := fs[i*len(eps)], fs[j*len(eps)]; a.ok() && b.ok() {
						m, _, _ := a.far(b, 1, raz)
						other = append(other, m)
					}
				}
			}
			for _, l := range [][]float64{self[0], self[1], other} {
				sort.Float64s(l)
			}
			fmt.Fprintf(out, "Раз %v, касание в %v Раза. Сама от себя, касание другое на 0,01: середина %.2f, наибольшее %.2f; на 0,1: %.2f, %.2f. Разные истории: наименьшее %.2f, середина %.2f. Узнана своя история (на 0,01): %d из %d\n",
				raz, size, quant(self[0], .5), self[0][len(self[0])-1], quant(self[1], .5), self[1][len(self[1])-1], other[0], quant(other, .5), own, tried)
		}
	}
}
