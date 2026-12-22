// 50_МЫСЛЬ__29_8_125_КАК_ЕДУТ_СЧЁТ.go — к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.125. Не ядро и без ядра.
//
//	go run 50_МЫСЛЬ__29_8_125_КАК_ЕДУТ_СЧЁТ.go
//
// Новые различия материи едут с ней (автор, 8.124). Как именно — три записи [Г]:
//
//	шаг   — каждое делает шаг матери тем же правилом (уход: Раз от своего остатка до края; возврат: Раз от своего перевеса);
//	доля  — каждое держит свою долю пути от матери до края;
//	сдвиг — каждое сдвигается ровно на столько же, на сколько мать.
//
// Свой уход различия во всех трёх один: по убыли Г, от остатка до края (8.111, 8.120). Сторона — без ухода матери (8.116).
// slow — во сколько раз замедлено накопление. Только проверка (автор, 8.124): в ядро не вписывать.
package main

import (
	"fmt"
	"math"
)

const (
	step = iota
	part
	shift
)

var names = []string{"шаг", "доля", "сдвиг"}

type lick struct{ side, size, y, q float64 }

type kid struct{ side, size, y float64 }

type birth struct {
	kids   []kid
	own    float64 // Пр из различий на пороге
	off    float64 // где мать на пороге
	turns  int     // сколько поворотов успела
	lo, hi float64 // ближние различия на пороге: от и до
	beyond bool    // различие вышло за край (полная П или равенство)
}

func matter(d, r float64, how int, slow float64) birth {
	var in []lick
	b := birth{}
	g, off, out := 1.0, d, true
	put := func() {
		sum := 0.0
		for _, p := range in {
			sum += p.size * (p.y - off)
		}
		s := 1.0 // смещения нет — сторона своего рода [Г, автор]
		if sum > 0 {
			s = -1
		}
		x := r / slow * g
		keep := (g - x) / g
		for i := range in {
			p := &in[i]
			p.q *= keep
			if p.side > 0 {
				p.y = 1 - (1-p.y)*keep
			} else {
				p.y *= keep
			}
		}
		n := lick{side: s, size: x, q: 1 - r, y: off * (1 - r)}
		if s > 0 {
			n.y = 1 - (1-off)*(1-r)
		}
		in = append(in, n)
		g -= x
	}
	put()
	for (1-g)*(1+off) < g {
		was := off
		if out {
			if n := off + r*(1-off); 1-n < r || 1-n < n-d {
				out = false
				b.turns++
			}
		} else if n := off - r*off; n < r || n < d-n {
			out = true
			b.turns++
		}
		if out {
			off += r * (1 - off)
		} else {
			off -= r * off
		}
		for i := range in {
			p := &in[i]
			switch {
			case how == shift:
				p.y += off - was
			case how == part && p.side > 0:
				p.y = 1 - (1-off)*p.q
			case how == part:
				p.y = off * p.q
			case out:
				p.y += r * (1 - p.y)
			default:
				p.y -= r * p.y
			}
			if p.y >= 1 || p.y <= 0 {
				b.beyond = true
			}
		}
		put()
	}
	b.own, b.off = 1-g, off
	b.lo = 1
	for _, p := range in {
		if p.side < 0 {
			b.lo, b.hi = math.Min(b.lo, p.y), math.Max(b.hi, p.y)
		}
	}
	for _, s := range []float64{-1, 1} {
		m, y := 0.0, 0.0
		for _, p := range in {
			if p.side == s {
				m, y = m+p.size, y+p.size*p.y
			}
		}
		if m > 0 {
			b.kids = append(b.kids, kid{s, m / b.own, y / m})
		}
	}
	return b
}

func (b birth) mean() (y float64) {
	for _, k := range b.kids {
		y += k.size * k.y
	}
	return
}

// line — потомство по поколениям: среднее место (вес — Пр) и доля родившихся ближе Раза к полной П (они рожать не могут).
// half — чем мерить край: перевесом (1 − перевес < Раз) или самой З, как в ядре (`ended`: З < Раз, то есть 1 − перевес < 2 Раза).
func line(d, r, w float64, how, gen int, half bool, place, dead []float64) {
	if gen == len(place) {
		return
	}
	edge := r
	if half {
		edge = 2 * r
	}
	for _, k := range matter(d, r, how, 1).kids {
		v := w * k.size
		if 1-k.y < edge {
			for i := gen; i < len(place); i++ {
				place[i] += v * k.y
				dead[i] += v
			}
			continue
		}
		place[gen] += v * k.y
		line(k.y, r, v, how, gen+1, half, place, dead)
	}
}

func main() {
	razs := []float64{0.1, 0.034, 0.01, 0.0034}
	starts := []float64{0.1, 0.307, 0.5, 0.8}
	fmt.Println("ПРОВЕРКИ 1–3. Место 0,307. Мать на пороге; дети; «дети вместе минус мать»; скачок матери при родах, если П−З не терять")
	for how := range names {
		for _, slow := range []float64{1, 2, 3, 10} {
			for _, r := range razs {
				b := matter(0.307, r, how, slow)
				fmt.Printf("  %-6s медленнее в %-3g Раз %-6g: мать %.3f, поворотов %d; дети", names[how], slow, r, b.off, b.turns)
				for _, k := range b.kids {
					fmt.Printf(" %.3f (Пр %.2f)", k.y, k.size)
				}
				gap := b.mean() - b.off
				fmt.Printf("; разница %+.4f; скачок %+.4f; за край: %v\n", gap, -b.own*gap/(1-b.own), b.beyond)
			}
		}
	}
	fmt.Println("НАИБОЛЬШАЯ РАЗНИЦА по местам 0,1 / 0,307 / 0,5 / 0,8 и замедлениям 1, 2, 3, 10; сколько раз из 16 различие вышло за край")
	for how := range names {
		fmt.Printf("  %-6s", names[how])
		for _, r := range razs {
			worst, over := 0.0, 0
			for _, d := range starts {
				for _, slow := range []float64{1, 2, 3, 10} {
					b := matter(d, r, how, slow)
					worst = math.Max(worst, math.Abs(b.mean()-b.off))
					if b.beyond {
						over++
					}
				}
			}
			fmt.Printf("  Раз %g: %.4f, за край %d;", r, worst, over)
		}
		fmt.Println()
	}
	fmt.Println("ТО ЖЕ БЕЗ ЗАМЕДЛЕНИЯ; и где стоят на пороге сами ближние различия (место 0,307)")
	for how := range names {
		fmt.Printf("  %-6s", names[how])
		for _, r := range razs {
			worst := 0.0
			for _, d := range starts {
				b := matter(d, r, how, 1)
				worst = math.Max(worst, math.Abs(b.mean()-b.off))
			}
			b := matter(0.307, r, how, 1)
			fmt.Printf("  Раз %g: %.4f, ближние %.2f–%.2f;", r, worst, b.lo, b.hi)
		}
		fmt.Println()
	}
	fmt.Println("НАСКОЛЬКО РАЗНЫ ДВОЕ ДЕТЕЙ (дальний минус ближний), место 0,307, замедление 1 / 2 / 3 / 10 / 30")
	for how := range names {
		for _, r := range []float64{0.01, 0.0034} {
			fmt.Printf("  %-6s Раз %-6g:", names[how], r)
			for _, slow := range []float64{1, 2, 3, 10, 30} {
				ks := matter(0.307, r, how, slow).kids
				fmt.Printf(" %.3f", ks[len(ks)-1].y-ks[0].y)
			}
			fmt.Println()
		}
	}
	fmt.Println("БЛИЖНИЕ ДЕТИ матерей с местами 0,1 и 0,8: разница")
	for how := range names {
		fmt.Printf("  %-6s", names[how])
		for _, r := range razs {
			fmt.Printf(" %.3f", matter(0.8, r, how, 1).kids[0].y-matter(0.1, r, how, 1).kids[0].y)
		}
		fmt.Println()
	}
	fmt.Println("ПОТОМСТВО от 0,307 по поколениям: среднее место / доля Пр, родившаяся ближе Раза к полной П")
	for i := 0; i < 2*len(names); i++ {
		how, half := i/2, i%2 == 1
		for _, r := range razs[1:] {
			place, dead := make([]float64, 8), make([]float64, 8)
			line(0.307, r, 1, how, 0, half, place, dead)
			fmt.Printf("  %-6s мера %s Раз %-6g: место", names[how], map[bool]string{false: "перевес", true: "З (ядро)"}[half], r)
			for _, p := range place {
				fmt.Printf(" %.3f", p)
			}
			fmt.Print("; у края")
			for _, p := range dead {
				fmt.Printf(" %.2f", p)
			}
			fmt.Println()
		}
	}
}
