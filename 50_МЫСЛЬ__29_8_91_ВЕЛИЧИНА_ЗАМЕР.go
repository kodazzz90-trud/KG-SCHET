// 50_МЫСЛЬ__29_8_91_ВЕЛИЧИНА_ЗАМЕР.go — черновик к `29` 8.91–8.93: один сабит, без кругов и Поля; старт одинаков.
// Величины взятого:
//
//	Раз  — Раз от перевеса, взятого у целого (как в ядре сейчас);
//	доля — перевес как доля самой модальности (Пр у материи, Г у зеркала); перевес — до снятия взятого.
//
// Правила качания — ядра (`swingMatter`; зеркало стоит у своего места). Это арифметика правил, а не находка ядра.
package main

import (
	"fmt"
	"math"
)

// matter — актов до порога, обходов до него и ход темпа: рост Пр за акт в Разах, наименьший и наибольший.
func matter(b, r float64, share bool, none bool) (acts, rounds int, lo, hi float64) {
	take := func(off, own float64) float64 { // off — перевес до снятия взятого, own — Пр без взятого
		switch {
		case none:
			return 0
		case share:
			return off * own
		}
		return r * off / (1 + r)
	}
	own := r
	e := take(b, own)
	q := (1 + b - e) / 2 // место на оси П/З: половина целого + половина П − З
	base := q
	away, low := true, false
	lo, hi = math.Inf(1), 0
	for {
		acts++
		s := r * (2*q - 1) / 2
		fwd, back := q+s, q-s
		if away {
			if z := 1 - fwd - e/2; z < r || z < fwd-base {
				q, away = back, false
			} else {
				q = fwd
				if low && q >= base {
					low = false
					rounds++
				}
			}
		} else if 2*back-1 < r || back-0.5 < base-back {
			q, away, low = fwd, true, true
		} else {
			q = back
		}
		was := own + e
		x := take(2*q-1+e, own) - e
		q -= x / 2
		e += x
		own += r * (own + e) // своё — от всего Пр (решение 8.90)
		g := ((own+e)/was - 1) / r
		lo, hi = math.Min(lo, g), math.Max(hi, g)
		if own+e >= 1-own { // Г у материи обмен не трогает: Г = целое − Пр без взятого
			return
		}
	}
}

// mirror — актов до порога у зеркала, стоящего на своём месте, и Г при рождении.
func mirror(b, r float64, share bool, none bool) (acts int, g0 float64) {
	taken := func(pr float64) float64 {
		switch {
		case none:
			return 0
		case share:
			return b * (1 - pr)
		}
		return r * b / (1 - r)
	}
	pr := r
	g0 = 1 - pr - taken(pr)
	for pr < 1-pr-taken(pr) {
		pr += r * pr
		acts++
	}
	return
}

func main() {
	razes := []float64{0.034, 0.0034, 1e-3, 1e-4, 1e-5, 1e-6}
	fmt.Println("МАТЕРИЯ: обходы до порога; выигрыш против пути без обмена (акты × Раз); рост Пр за акт, в Разах")
	for _, b := range []float64{0.1, 0.3, 0.44, 0.7} {
		for _, r := range razes {
			n0, k0, _, _ := matter(b, r, false, true)
			n1, k1, l1, h1 := matter(b, r, false, false)
			n2, k2, l2, h2 := matter(b, r, true, false)
			fmt.Printf("перевес %.2f Раз %-7g без: %d обх %d | Раз: %d обх %d выигрыш %.3f рост %.4f–%.4f | доля: %d обх %d выигрыш %.3f рост %.4f–%.4f\n",
				b, r, n0, k0, n1, k1, float64(n0-n1)*r, l1, h1, n2, k2, float64(n0-n2)*r, l2, h2)
		}
	}
	fmt.Println("ЗЕРКАЛО: выигрыш против пути без обмена (акты и акты × Раз); Г при рождении")
	for _, b := range []float64{0.12, 0.38, 0.7, 0.99} {
		for _, r := range razes {
			n0, _ := mirror(b, r, false, true)
			n1, g1 := mirror(b, r, false, false)
			n2, g2 := mirror(b, r, true, false)
			fmt.Printf("перевес %.2f Раз %-7g без: %d | Раз: на %d актов (×Раз %.6f) Г0 %.5f | доля: на %d актов (×Раз %.3f) Г0 %.5f\n",
				b, r, n0, n0-n1, float64(n0-n1)*r, g1, n0-n2, float64(n0-n2)*r, g2)
		}
	}
	fmt.Println("ЗЕРКАЛО, доля: какой перевес брать. Взятое при рождении, Г до снятия = целое − Раз")
	for _, b := range []float64{0.12, 0.38} {
		for _, r := range []float64{0.034, 0.0034, 1e-4} {
			g := 1 - r
			fmt.Printf("перевес %.2f Раз %-7g до снятия: %.4f | вместе со взятым: %.4f (больше всей Г: %v)\n", b, r, b*g, b*g/(1-g), b*g/(1-g) > g)
		}
	}
}
