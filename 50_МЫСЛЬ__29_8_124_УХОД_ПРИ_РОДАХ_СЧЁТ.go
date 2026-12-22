// 50_МЫСЛЬ__29_8_124_УХОД_ПРИ_РОДАХ_СЧЁТ.go — к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.124. Не ядро и без ядра.
//
//	go run 50_МЫСЛЬ__29_8_124_УХОД_ПРИ_РОДАХ_СЧЁТ.go
//
// Материя к порогу сама уходит от места рождения. Едут ли с ней её собственные новые различия? Три счёта:
//
//	стоят  — как в 8.118–8.120: различие отсчитано от места рождения материи, её уход его не касается;
//	шаг    — каждое различие делает и шаг целого, и свой (так читаю находку автора);
//	доля   — различие держит свою долю пути от целого до края, а целое несёт его с собой.
//
// Правила 8.118–8.120: одна сторона — один ребёнок, перевес из самих различий, кругов и Поля нет. Формы [Г]: Раз от остатка до края.
// Первая сторона материи — своего рода [Г, автор]. Сторону считаем без ухода целого (8.116). Место первой материи — 0,307 (8.118).
package main

import (
	"fmt"
	"math"
)

const (
	stand = iota
	step
	part
)

var names = []string{"стоят", "шаг", "доля"}

type lick struct{ side, size, y, q float64 } // q — остаток своего пути до края, от целого

type kid struct{ side, size, y float64 }

type birth struct {
	kids     []kid
	own, off float64 // Пр из различий; перевес материи на пороге
	turned   bool    // успела повернуть
}

// born — дети сабита: kind 0 — пространство, 1 — материя. even — край к чужой стороне: равенство (иначе полная З).
func born(kind int, d, r float64, how int, even bool) birth {
	low := -1.0
	if kind == 1 && even {
		low = 0
	}
	var in []lick
	g, off, out, turned := 1.0, d, true, false
	place := func(p *lick) {
		if p.side > 0 {
			p.y = 1 - (1-off)*p.q
		} else {
			p.y = low + (off-low)*p.q
		}
	}
	put := func() {
		from := d // от чего считать сторону: место, а у едущих — целое без его ухода
		if how != stand {
			from = off
		}
		shift := 0.0
		if kind == 0 {
			shift = 0.4 * r
		}
		for _, p := range in {
			shift += p.size * (p.y - from)
		}
		s := 1.0
		if shift > 0 {
			s = -1
		}
		x := r * g
		keep := (g - x) / g
		for i := range in { // свой шаг прежних — по убыли Г (8.111)
			p := &in[i]
			p.q *= keep
			if p.side > 0 {
				p.y = 1 - (1-p.y)*keep
			} else {
				p.y = low + (p.y-low)*keep
			}
		}
		n := lick{side: s, size: x, q: 1 - r}
		if s > 0 {
			n.y = 1 - (1-from)*(1-r)
		} else {
			n.y = low + (from-low)*(1-r)
		}
		in = append(in, n)
		g -= x
	}
	put()
	for {
		u := 1 - g
		if kind == 0 && u >= g || kind == 1 && u*(1+off) >= g {
			break
		}
		if kind == 1 { // ход целого: повороты от своего места (8.66, 8.112)
			if out {
				if n := off + r*(1-off); 1-n < r || 1-n < n-d {
					out, turned = false, true
				}
			} else if n := off - r*off; n < r || n < d-n {
				out = true
			}
			if out {
				off += r * (1 - off)
			} else {
				off -= r * off
			}
			for i := range in {
				p := &in[i]
				switch {
				case how == part:
					place(p)
				case how == step && out:
					p.y += r * (1 - p.y)
				case how == step:
					p.y -= r * p.y
				}
			}
		}
		put()
	}
	b := birth{own: 1 - g, off: off, turned: turned}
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

type tally struct{ all, turned, few int }

// tree — по поколениям: доля Пр детей мельче своего родителя; смена рода.
func tree(d, r float64, how int, even bool, depth int, t *tally, small *[]float64, gen int) {
	if gen == depth {
		return
	}
	b := born(1, d, r, how, even)
	if len(b.kids) < 2 {
		t.few++
	}
	for _, k := range b.kids {
		t.all++
		if k.y < d {
			(*small)[gen] += k.size / math.Pow(2, float64(gen))
		}
		if k.y <= 0 {
			t.turned++
			continue
		}
		tree(k.y, r, how, even, depth, t, small, gen+1)
	}
}

func near(d, r float64, how int) float64 { return born(1, d, r, how, true).kids[0].y }

func main() {
	razs := []float64{0.1, 0.034, 0.01, 0.0034}
	fmt.Println("ПЕРВАЯ МАТЕРИЯ. Мать до родов → мать после, если П−З не пропало; пропажа, если мать осталась где была (в мере её целого)")
	for how := range names {
		for _, r := range razs {
			const d = 0.307 // 1 − ln 2, предел 8.118
			b := born(1, d, r, how, true)
			fmt.Printf("  %-6s Раз %-6g: место %.3f, порог %.3f, Пр из различий %.3f; дети", names[how], r, d, b.off, b.own)
			for _, k := range b.kids {
				fmt.Printf(" %.3f (Пр %.2f)", k.y, k.size)
			}
			after := (b.off - b.own*b.mean()) / (1 - b.own)
			fmt.Printf(", вместе %.3f; мать после %.3f; пропажа %.4f\n", b.mean(), after, b.own*(b.off-b.mean()))
		}
	}
	fmt.Println("ПЯТЬ ПОКОЛЕНИЙ от 0,307: доля Пр детей мельче родителя, среднее по родителям поколения; сменили род")
	for _, even := range []bool{true, false} {
		for how := range names {
			for _, r := range razs {
				t, small := &tally{}, make([]float64, 5)
				tree(0.307, r, how, even, 5, t, &small, 0)
				fmt.Printf("  край %-9s %-6s Раз %-6g:", map[bool]string{true: "равенство", false: "полная З"}[even], names[how], r)
				for _, s := range small {
					fmt.Printf(" %.2f", s)
				}
				fmt.Printf("; род сменили %d из %d; одиночных родов %d\n", t.turned, t.all, t.few)
			}
		}
	}
	fmt.Println("ВЕТВЬ БЛИЖНИХ от 0,05 / 0,307 / 0,8: Раз 0,0034")
	for how := range names {
		for _, d := range []float64{0.05, 0.307, 0.8} {
			fmt.Printf("  %-6s", names[how])
			for i := 0; i < 8; i++ {
				d = near(d, 0.0034, how)
				fmt.Printf(" %.3f", d)
			}
			fmt.Println()
		}
	}
	fmt.Println("НЕПОДВИЖНАЯ ТОЧКА ближней ветви (60 поколений)")
	for how := range names {
		fmt.Printf("  %-6s", names[how])
		for _, r := range []float64{0.034, 0.01, 0.0034, 0.001} {
			d := 0.307
			for i := 0; i < 60; i++ {
				d = near(d, r, how)
			}
			fmt.Printf(" %.4f", d)
		}
		fmt.Println()
	}
}
