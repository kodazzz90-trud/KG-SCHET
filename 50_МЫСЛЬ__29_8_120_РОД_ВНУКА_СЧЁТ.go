// 50_МЫСЛЬ__29_8_120_РОД_ВНУКА_СЧЁТ.go — черновик к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.120. Не ядро и без ядра.
//
//	go run 50_МЫСЛЬ__29_8_120_РОД_ВНУКА_СЧЁТ.go
//
// Правила — как в 8.118 (чтение Б, перевес «как есть», до взятия; кругов и Поля нет). Меняется одно: форма ухода [Г].
// x — остаток до края в долях пути от места; за акт остаток убывает на Раз от f(x): x, x² (круче), 2x − x² (положе).
// Так уходят и различия внутри, и сама материя (A34).
//
// Вопросы: где стоит БЛИЖНИЙ внук (от материи — ушедший к З, от зеркала — к П) и при каком перевесе родителя он переходит равенство; держится ли его сторона при ином начальном смещении [Г];
// и сходится ли перевес родителя с перевесами детей, взятыми по их Пр (уточнение автора к 8.119, п. 3).
package main

import (
	"fmt"
	"math"
)

type form struct {
	name string
	f    func(x float64) float64
}

type lick struct{ side, size, rest float64 } // rest — остаток пути до края; при рождении уже отошло на Раз (8.118)

// born — дети сабита с местом d: перевес ушедших к П и к З, доля Пр у ушедших к П, и перевес самих различий вместе.
func born(d, r, start float64, f func(float64) float64) (up, down, share, whole float64) {
	edge := func(s float64) float64 { return 1 - s*d }
	at := func(p lick) float64 { return d + p.side*edge(p.side)*(1-p.rest) }
	var in []lick
	g, off, out := 1.0, math.Abs(d), true
	put := func(x float64) {
		shift := start * r // смещение целого от своего места
		for i := range in {
			in[i].rest -= r * f(in[i].rest)
			shift += in[i].size * (at(in[i]) - d)
		}
		s := -1.0
		if shift < 0 {
			s = 1
		}
		in = append(in, lick{s, x, 1 - r*f(1)})
		g -= x
	}
	put(r)
	past := func() bool {
		u := 1 - g
		switch {
		case d >= r:
			return u*(1+off) >= g
		case d <= -r:
			return u >= g*(1-off)
		}
		return u >= g
	}
	for !past() {
		if d >= r { // материя: уход и возврат по очереди, повороты от своего места
			d0 := d
			if out {
				if n := off + r*f(1-off); 1-n < r || 1-n < n-d0 {
					out = false
				}
			} else if n := off - r*off; n < r || n < d0-n {
				out = true
			}
			if out {
				off += r * f(1-off)
			} else {
				off -= r * off
			}
		}
		put(r * g)
	}
	for i := range in {
		in[i].rest -= r * f(in[i].rest)
	}
	var mu, md float64
	for _, p := range in {
		whole += p.size * at(p)
		if p.side > 0 {
			mu += p.size
			up += p.size * at(p)
		} else {
			md += p.size
			down += p.size * at(p)
		}
	}
	return up / mu, down / md, mu / (mu + md), whole / (mu + md)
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

func main() {
	forms := []form{
		{"остаток x", func(x float64) float64 { return x }},
		{"круче, x²", func(x float64) float64 { return x * x }},
		{"положе, 2x − x²", func(x float64) float64 { return 2*x - x*x }},
	}
	worst, single := 0.0, 0
	for _, w := range forms {
		fmt.Println("Форма ухода:", w.name)
		for _, r := range []float64{0.1, 0.034, 0.01, 0.0034, 0.001, 0.0003, 0.0001} {
			m, z, _, _ := born(0, r, 0.4, w.f)
			fmt.Printf("  Раз %-6g: дети %+.4f / %+.4f", r, m, z)
			for _, d := range []float64{m, z} {
				far, near := 0.0, [2]float64{2, -2} // ближний — наименьшее и наибольшее по начальному смещению [Г]
				var at04 float64
				for _, s := range []float64{0.4, 0.05, 0.2, 0.6, 0.9, -0.2, -0.4} {
					up, down, share, whole := born(d, r, math.Copysign(s, s*d), w.f)
					if share == 0 || share == 1 { // к одной стороне не ушло ничего: ребёнок один
						single++
						continue
					}
					worst = math.Max(worst, math.Abs(up*share+down*(1-share)-whole))
					n, f := down, up
					if d < 0 {
						n, f = up, down
					}
					if s == 0.4 {
						far, at04 = f, n
					}
					near[0], near[1] = math.Min(near[0], n), math.Max(near[1], n)
				}
				fmt.Printf(" | от %s: дальний %+.3f, ближний %+.4f (%s), при ином смещении от %+.3f до %+.3f", kind(d, r), far, at04, kind(at04, r), near[0], near[1])
			}
			fmt.Println()
		}
		r := 0.0003
		fmt.Printf("  Ближний ребёнок по перевесу родителя (Раз %g):", r)
		for _, d := range []float64{0.05, 0.1, 0.2, 0.3, 0.4, 0.5, 0.7} {
			_, a, _, _ := born(d, r, 0.4, w.f)
			b, _, _, _ := born(-d, r, -0.4, w.f)
			fmt.Printf(" ±%.2f: %+.3f / %+.3f;", d, a, b)
		}
		fmt.Println(" (от материи / от зеркала)")
	}
	fmt.Printf("Дети вместе против различий родителя: наибольшее расхождение %.1e; случаев с одним ребёнком: %d\n", worst, single)
	// Предел Раз → 0 для формы x по формуле: ближний = d − (1+d)·h, h = 1 − g·ln(1/g)/(1−g), g — Г у порога.
	d := 1 - math.Ln2
	lim := func(g float64) float64 { return d - (1+d)*(1-g*math.Log(1/g)/(1-g)) }
	fmt.Printf("Предел, форма x: дети ±%.4f; ближний от материи (порог при её перевесе 0,576) %+.4f; от зеркала %+.4f\n", d, lim(1.576/2.576), -lim(1/(2-d)))
}
