// 50_МЫСЛЬ__29_8_120_КРАЙ_СЧЁТ.go — проверка решения автора к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.120. Не ядро и без ядра.
//
//	go run 50_МЫСЛЬ__29_8_120_КРАЙ_СЧЁТ.go
//
// Правила 8.118–8.119: чтение Б, перевес из самих различий, кругов и Поля нет. Форма ухода [Г] — Раз от остатка до края.
// Меняется край для различия внутри материи, ушедшего к З (у зеркала — к П):
//
//	старый — полная З (полная П); новый [Г, автор] — равенство П и З.
//
// Род передаётся от родителя явно. Программа его не чинит, а только считает, у кого знак перевеса с ним разошёлся.
package main

import (
	"fmt"
	"math"
)

type kid struct {
	y, size float64 // перевес; доля Пр родителя
	side    float64
}

type opt struct {
	even bool // край-равенство
	calm bool // материя не ходит (только для проверки переворота: путь к порогу у обоих родов один)
}

// born — дети сабита рода kind (0 пространство, 1 материя, −1 зеркало) с местом d.
func born(kind int, d, r, start float64, o opt) (ks []kid, whole float64) {
	edge := func(s float64) float64 {
		if o.even && kind != 0 && s*float64(kind) < 0 {
			return math.Abs(d)
		}
		return 1 - s*d
	}
	type lick struct{ side, size, g float64 }
	var in []lick
	g, off, out := 1.0, math.Abs(d), true
	// at — перевес различия, когда у родителя осталось g
	at := func(p lick, g float64) float64 { return d + p.side*edge(p.side)*(1-(1-r)*g/p.g) }
	put := func(x float64) {
		shift := start * r
		for _, p := range in {
			shift += p.size * (at(p, g) - d)
		}
		s := -1.0
		if shift < 0 {
			s = 1
		}
		in = append(in, lick{s, x, g})
		g -= x
	}
	put(r)
	past := func() bool {
		u := 1 - g
		switch {
		case o.calm || kind == 0:
			return u >= g
		case kind == 1:
			return u*(1+off) >= g
		}
		return u >= g*(1-off)
	}
	for !past() {
		if kind == 1 && !o.calm {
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
		put(r * g)
	}
	for _, s := range []float64{1, -1} {
		m, y := 0.0, 0.0
		for _, p := range in {
			if p.side == s {
				m += p.size
				y += p.size * at(p, g)
			}
		}
		whole += y / (1 - g)
		if m > 0 {
			ks = append(ks, kid{y / m, m / (1 - g), s})
		}
	}
	return
}

func sign(y float64) int {
	if y < 0 {
		return -1
	}
	return 1
}

type sums struct {
	all, turned [8]int
	shallow     int // дальний не глубже родителя
	near        int // ближе Раза к равенству
	worst       float64
}

// tree — потомки до глубины depth; gen — чьё это поколение (дети пространства — 1).
func tree(kind int, d, r float64, gen, depth int, o opt, t *sums) {
	if gen > depth {
		return
	}
	ks, whole := born(kind, d, r, math.Copysign(0.4, float64(kind)), o)
	back := 0.0
	for _, k := range ks {
		back += k.y * k.size
		t.all[gen]++
		if sign(k.y) != kind {
			t.turned[gen]++
			tree(sign(k.y), k.y, r, gen+1, depth, o, t) // старый край: дальше живёт по знаку
			continue
		}
		if k.side == float64(kind) && math.Abs(k.y) <= math.Abs(d) {
			t.shallow++
		}
		if math.Abs(k.y) < r {
			t.near++
		}
		tree(kind, k.y, r, gen+1, depth, o, t)
	}
	t.worst = math.Max(t.worst, math.Abs(back-whole))
}

func main() {
	razs := []float64{0.1, 0.034, 0.01, 0.0034}
	for _, even := range []bool{false, true} {
		fmt.Println("КРАЙ:", map[bool]string{false: "старый (полная З / полная П)", true: "равенство"}[even])
		for _, r := range razs {
			o := opt{even: even}
			ks, _ := born(0, 0, r, 0.4, o)
			t := &sums{}
			fmt.Printf("  Раз %-6g:", r)
			for _, k := range ks {
				g, _ := born(sign(k.y), k.y, r, math.Copysign(0.4, k.y), o)
				fmt.Printf(" %+.3f →", k.y)
				for _, q := range g {
					fmt.Printf(" %+.3f (Пр %.2f)", q.y, q.size)
				}
				fmt.Print(";")
				tree(sign(k.y), k.y, r, 2, 5, o, t)
			}
			fmt.Printf("\n      сменили род: внуки %d из %d, правнуки %d из %d, дальше %d из %d и %d из %d; дальний не глубже родителя %d; ближе Раза к равенству %d; части детей против целого %.0e\n",
				t.turned[2], t.all[2], t.turned[3], t.all[3], t.turned[4], t.all[4], t.turned[5], t.all[5], t.shallow, t.near, t.worst)
		}
	}
	o := opt{even: true}
	fmt.Println("НАЧАЛЬНОЕ СМЕЩЕНИЕ [Г] от −0,9 до 0,9 Раза, край-равенство: сменили род")
	for _, r := range razs {
		n, bad := 0, 0
		for _, d := range []float64{0.02, 0.1, 0.307, 0.5, 0.8} {
			for _, s := range []float64{-0.9, -0.4, 0.05, 0.4, 0.9} {
				for _, kd := range []int{1, -1} {
					ks, _ := born(kd, d*float64(kd), r, s, o)
					for _, k := range ks {
						n++
						if sign(k.y) != kd {
							bad++
						}
					}
				}
			}
		}
		fmt.Printf("  Раз %g: %d из %d\n", r, bad, n)
	}
	fmt.Println("ПЕРЕВОРОТ родителя 0,307 → −0,307, край-равенство: путь к порогу одинаков / у каждого рода свой")
	for _, r := range razs {
		for _, calm := range []bool{true, false} {
			c := opt{true, calm}
			a, _ := born(1, 0.307, r, 0.4, c)
			b, _ := born(-1, -0.307, r, -0.4, c)
			fmt.Printf("  Раз %-6g:", r)
			for _, k := range a {
				fmt.Printf(" %+.4f", k.y)
			}
			fmt.Print(" |")
			for i := len(b) - 1; i >= 0; i-- {
				fmt.Printf(" %+.4f", b[i].y)
			}
			fmt.Print("  ;")
		}
		fmt.Println()
	}
	fmt.Println("ВЕТВЬ К РАВЕНСТВУ: каждый раз ближний ребёнок; материя от 0,307 / от 0,8; зеркало от −0,307")
	for _, r := range razs {
		for _, d0 := range []float64{0.307, 0.8, -0.307} {
			fmt.Printf("  Раз %-6g:", r)
			d := d0
			for i := 0; i < 8; i++ {
				kd := sign(d0)
				ks, _ := born(kd, d, r, math.Copysign(0.4, d0), o)
				for _, k := range ks {
					if k.side != float64(kd) {
						d = k.y
					}
				}
				fmt.Printf(" %+.4f", d)
			}
			fmt.Println()
		}
	}
	fmt.Println("ВЕТВЬ ОТ РАВЕНСТВА: каждый раз дальний")
	for _, d0 := range []float64{0.307, -0.307} {
		d := d0
		for i := 0; i < 6; i++ {
			ks, _ := born(sign(d0), d, 0.0034, math.Copysign(0.4, d0), o)
			for _, k := range ks {
				if k.side == float64(sign(d0)) {
					d = k.y
				}
			}
			fmt.Printf(" %+.4f", d)
		}
		fmt.Println()
	}
}
