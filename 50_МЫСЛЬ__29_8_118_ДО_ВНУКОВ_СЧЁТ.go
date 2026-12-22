// 50_МЫСЛЬ__29_8_118_ДО_ВНУКОВ_СЧЁТ.go — черновик к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.118. Не ядро и без ядра.
//
//	go run 50_МЫСЛЬ__29_8_118_ДО_ВНУКОВ_СЧЁТ.go
//
// Два чтения нарезки (автор, 8.117, п. 7), доведённые до внуков:
//
//	А — каждое различие родителя становится отдельным ребёнком;
//	Б — все различия одной стороны вместе становятся одним ребёнком.
//
// Правила: новое — Раз от Г (8.111, 8.113); сторона — против смещения целого от СВОЕГО места, без собственного ухода (8.109, 8.117);
// отклонение различия растёт с убылью Г; взятое — доля от своей модальности, доля — перевес (8.94), без «уплачено» (8.117).
// Кругов и ответа Поля НЕТ: сабиты друг на друга не действуют. П и З записаны перевесом y = П − З, от −1 до 1.
//
// [Г] Форма ухода — Раз от остатка до края. Перевес ребёнка — перевес его части как есть (это НЕ 8.52, где доля в целом неоднородности;
// 8.52 считается рядом). Смещение основания 0,4 Раза; у ребёнка — в его же сторону. Начальный Раз — первое различие.
package main

import (
	"fmt"
	"math"
	"sort"
)

type part struct{ side, size, y float64 }

type life struct {
	acts   int
	end    float64 // Г (вся глубина) в конце
	off    float64 // перевес самого сабита у порога
	parts  []part
	upMass float64 // доля Пр на стороне П
	bad    string
}

func kind(y, r float64) string {
	switch {
	case math.Abs(y) < r:
		return "пространство"
	case y > 0:
		return "материя"
	}
	return "зеркало"
}

// live — жизнь сабита со своим местом d от рождения до порога. wave — проба чужого: на сколько Разов от своего меняется новое, со сменой знака.
func live(d, r, start, wave float64) (o life) {
	type seed struct{ side, size, g float64 }
	k := kind(d, r)
	if k == "пространство" {
		d = 0
	}
	var in []seed
	edge := func(s float64) float64 { return 1 - s*d }
	g := 1.0
	s1, s2 := start*r, 0.0
	put := func(x float64) {
		whole := s1 - (1-r)*g*s2 // смещение целого от своего места
		s := -1.0
		if whole < 0 {
			s = 1
		}
		in = append(in, seed{s, x, g})
		s1 += s * x * edge(s)
		s2 += s * x * edge(s) / g
		g -= x
	}
	put(r)
	off, out := math.Abs(d), true
	past := func() bool {
		u := 1 - g
		switch k {
		case "материя":
			return u*(1+off) >= g
		case "зеркало":
			return u >= g*(1-off)
		}
		return u >= g
	}
	if past() {
		o.bad = "родился за порогом"
	}
	for !past() {
		o.acts++
		if k == "материя" { // уход и возврат по очереди (8.112), повороты от своего места (8.66)
			d0 := math.Abs(d)
			if out {
				if n := off + r*(1-off); 1-n < r || 1-n < n-d0 {
					out = false
				}
			} else if n := off - r*off; n < r || n < d0-n {
				out = true
			}
			if out {
				off += r * (1 - off)
			} else {
				off -= r * off
			}
		}
		x := r * g
		if wave != 0 {
			sg := 1.0
			if o.acts%3 == 0 {
				sg = -1
			}
			x *= 1 + sg*wave*r
		}
		put(x)
	}
	o.end, o.off = g, off
	for _, p := range in {
		y := d + p.side*edge(p.side)*(1-(1-r)*g/p.g)
		o.parts = append(o.parts, part{p.side, p.size, y})
		if p.side > 0 {
			o.upMass += p.size
		}
	}
	o.upMass /= 1 - g
	return
}

type kid struct{ y, size float64 } // size — доля Пр родителя

// cut — нарезка: А или Б.
func cut(l life, both bool) (ks []kid) {
	tot := 1 - l.end
	if !both {
		for _, p := range l.parts {
			ks = append(ks, kid{p.y, p.size / tot})
		}
		return
	}
	for _, s := range []float64{1, -1} {
		m, y := 0.0, 0.0
		for _, p := range l.parts {
			if p.side == s {
				m += p.size
				y += p.size * p.y
			}
		}
		if m > 0 {
			ks = append(ks, kid{y / m, m / tot})
		}
	}
	return
}

func startOf(y float64) float64 { return math.Copysign(0.4, y) }

func treeB(y, r, start, wave float64, depth int, pad string) {
	l := live(y, r, start, wave)
	fmt.Printf("%s%s, перевес %+.4f: актов %d, путь %.3f/Раз; к П ушло %.3f Пр; частей %d %s\n", pad, kind(y, r), y, l.acts, float64(l.acts)*r, l.upMass, len(l.parts), l.bad)
	if depth == 0 || l.bad != "" {
		return
	}
	for _, k := range cut(l, true) {
		treeB(k.y, r, startOf(k.y), wave, depth-1, pad+"    ")
	}
}

type tally struct {
	n             map[string]int
	mass          map[string]float64
	ys            []kid
	same          int
	gap, tot, bad float64
}

func (t *tally) add(k kid, r, w float64) {
	if t.n == nil {
		t.n, t.mass = map[string]int{}, map[string]float64{}
	}
	q := kind(k.y, r)
	t.n[q]++
	t.mass[q] += k.size * w
	t.ys = append(t.ys, kid{k.y, k.size * w})
	t.tot += k.size * w
}

func (t *tally) show(name string) {
	sort.Slice(t.ys, func(i, j int) bool { return t.ys[i].y < t.ys[j].y })
	t.gap = math.Inf(1)
	q := []float64{0.1, 0.25, 0.5, 0.75, 0.9}
	var at []float64
	c := 0.0
	for i, k := range t.ys {
		if i > 0 {
			if k.y == t.ys[i-1].y {
				t.same++
			}
			t.gap = math.Min(t.gap, k.y-t.ys[i-1].y)
		}
		c += k.size
		for len(at) < len(q) && c >= q[len(at)]*t.tot {
			at = append(at, k.y)
		}
	}
	fmt.Printf("    %s: всего %d (материй %d, зеркал %d, пространств %d); по Пр: материи %.3f, зеркала %.3f, пространства %.4f; перевесы от %+.3f до %+.3f, по Пр 10/25/50/75/90%%: %+.3f; точных копий %d\n",
		name, len(t.ys), t.n["материя"], t.n["зеркало"], t.n["пространство"], t.mass["материя"]/t.tot, t.mass["зеркало"]/t.tot, t.mass["пространство"]/t.tot,
		t.ys[0].y, t.ys[len(t.ys)-1].y, at, t.same)
}

func main() {
	razs := []float64{0.1, 0.034, 0.01, 0.0034, 0.001}
	fmt.Println("ЧТЕНИЕ Б: одна сторона — один ребёнок; дети, внуки, правнуки")
	for _, r := range razs {
		fmt.Printf("  Раз %g\n", r)
		treeB(0, r, 0.4, 0, 3, "    ")
	}
	fmt.Println("ЧТЕНИЕ А: каждое различие — ребёнок")
	for _, r := range razs {
		p := live(0, r, 0.4, 0)
		var a, b, bm, bs tally
		dead := 0
		for _, k := range cut(p, false) {
			a.add(k, r, 1)
			l := live(k.y, r, startOf(k.y), 0)
			if l.bad != "" {
				dead++
				continue
			}
			for _, g := range cut(l, false) {
				b.add(g, r, k.size)
				if kind(k.y, r) == "материя" {
					bm.add(g, r, k.size)
				} else if kind(k.y, r) == "зеркало" {
					bs.add(g, r, k.size)
				}
			}
		}
		fmt.Printf("  Раз %g; частей у ребёнка от рождения — 1; родились за порогом %d\n", r, dead)
		a.show("дети")
		b.show("внуки")
		bm.show("внуки от материй")
		bs.show("внуки от зеркал")
	}
	fmt.Println("Б: зависит ли ребёнок-материя от родителя-пространства (перевес материи / зеркала)")
	for _, r := range razs {
		fmt.Printf("  Раз %-6g:", r)
		for _, s := range []float64{0.4, -0.4, 0.05, 0.9} {
			k := cut(live(0, r, s, 0), true)
			fmt.Printf(" | смещение %+.2f: %+.4f / %+.4f", s, k[0].y, k[1].y)
		}
		k := cut(live(0, r, 0.4, 2), true)
		fmt.Printf(" | с чужим в 2 Раза от своего: %+.4f / %+.4f\n", k[0].y, k[1].y)
	}
	fmt.Println("Б, мельче Раз: внуки; начальное смещение у ребёнка в его сторону / в обратную")
	for _, r := range []float64{0.034, 0.01, 0.0034, 0.001, 0.0001, 0.00001} {
		fmt.Printf("  Раз %-7g:", r)
		for _, f := range []float64{1, -1} {
			for _, k := range cut(live(0, r, 0.4, 0), true) {
				g := cut(live(k.y, r, f*startOf(k.y), 0), true)
				fmt.Printf(" %+.4f → %+.4f (%s) и %+.4f (%s);", k.y, g[0].y, kind(g[0].y, r), g[1].y, kind(g[1].y, r))
			}
			fmt.Print("  |")
		}
		fmt.Println()
	}
	fmt.Println("8.52 рядом: перевес ребёнка — доля отклонения его части в целой неоднородности (родитель — пространство)")
	for _, r := range razs {
		p := live(0, r, 0.4, 0)
		sum, top, up := 0.0, 0.0, 0.0
		for _, q := range p.parts {
			v := math.Abs(q.y) * q.size
			sum += v
			top = math.Max(top, v)
			if q.side > 0 {
				up += v
			}
		}
		fmt.Printf("  Раз %-6g: А — наибольший перевес ребёнка %.5f, это %.2f Раза; Б — %+.4f и %+.4f\n", r, top/sum, top/sum/r, up/sum, up/sum-1)
	}
}
