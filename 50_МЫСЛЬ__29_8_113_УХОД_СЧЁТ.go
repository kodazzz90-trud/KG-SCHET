// 50_МЫСЛЬ__29_8_113_УХОД_СЧЁТ.go — черновик к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.113. Не ядро и без ядра.
//
//	go run 50_МЫСЛЬ__29_8_113_УХОД_СЧЁТ.go
//
// Правило 8.112 (автор: да): уход материи сильнее всего у равенства и дальше слабеет; возврат прежний — Раз от перевеса. Уход и возврат
// идут по очереди, повороты — от своего места (8.66), как в swingMatter. Своё накопление — Раз от Г (8.111), обмен — как в ядре.
// Кругов, следа и ответа Поля нет.
//
// Форма ухода — [Г], в КГ её нет. x — остаток до края (З = 0), у равенства без обмена он 1. Перевес за акт растёт на Раз · g(x):
// «остаток» x; «круче» x²; «положе» 2x − x². «старая» — Раз от перевеса (8.45).
package main

import (
	"fmt"
	"math"
)

var names = []string{"старая", "остаток", "круче", "положе"}

func away(name string, dp, x float64) float64 {
	switch name {
	case "остаток":
		return x
	case "круче":
		return x * x
	case "положе":
		return 2*x - x*x
	}
	return dp
}

type matter struct {
	q, base       float64
	out, low      bool
	turns, rounds int
}

func (m *matter) step(r, e float64, name string) {
	dp := 2*m.q - 1
	fwd := m.q + r*away(name, dp, 1-dp-e)/2
	back := m.q - r*dp/2
	if m.out {
		if z := 1 - fwd - e/2; z < r || z < fwd-m.base {
			m.q, m.out = back, false
			m.turns++
			return
		}
		m.q = fwd
		if m.low && m.q >= m.base {
			m.low = false
			m.rounds++
		}
	} else if 2*back-1 < r || back-0.5 < m.base-back {
		m.q, m.out, m.low = fwd, true, true
		m.turns++
	} else {
		m.q = back
	}
}

func newMatter(b float64) matter { return matter{q: (1 + b) / 2, base: (1 + b) / 2, out: true} }

// full — актов в полном качании без порога и без обмена.
func full(b, r float64, name string) int {
	m := newMatter(b)
	n := 0
	for ; m.rounds == 0 && n < 100000000; n++ {
		m.step(r, 0, name)
	}
	if m.rounds == 0 {
		return 0
	}
	return n
}

// life — до порога: акты, повороты, перевес до взятого в конце, актов, где общий Пр вырос не больше основы.
func life(b, r float64, name string) (acts, turns, slow int, end float64) {
	own, e := r, b*r
	m := newMatter(b)
	m.q -= e / 2
	m.base = m.q
	for own+e < 1-own {
		acts++
		was := own + e
		m.step(r, e, name)
		x := (2*m.q-1+e)*own - e
		m.q -= x / 2
		e += x
		add := r * (1 - own)
		own += add
		// взятое к новому своему Пр приводится следующим актом, как в ядре
		if own+e-was <= add {
			slow++
		}
	}
	return acts, m.turns, slow, 2*m.q - 1 + e
}

// long — сто качаний без порога и без обмена: пределы и среднее перевеса за последние пятьдесят.
func long(b, r float64, name string) (lo, hi, mean float64) {
	m := newMatter(b)
	lo, n, sum := 9, 0, 0.0
	for m.rounds < 100 {
		m.step(r, 0, name)
		if m.rounds >= 50 {
			d := 2*m.q - 1
			lo, hi, sum, n = math.Min(lo, d), math.Max(hi, d), sum+d, n+1
		}
	}
	return lo, hi, sum / float64(n)
}

// both — уход и возврат в одном акте, складываются: так делать нельзя, посчитано для сравнения.
func both(b, r float64, name string) float64 {
	d := b
	for range int(100 / r) {
		d += r * (away(name, d, 1-d) - d)
	}
	return d
}

func main() {
	fmt.Println("доля полного качания до порога")
	for _, b := range []float64{0.1, 0.3, 0.5, 0.7, 0.9} {
		for _, r := range []float64{0.1, 0.034, 0.01, 0.0034, 1e-5} {
			fmt.Printf("  перевес %.1f Раз %-6g", b, r)
			for _, name := range names {
				f := full(b, r, name)
				n, t, slow, end := life(b, r, name)
				if f == 0 {
					fmt.Printf(" | %s: качание не замыкается", name)
					continue
				}
				fmt.Printf(" | %s: качание %.2f, до порога %.2f, доля %.3f, поворотов %d, конец %.3f, не быстрее основы %d", name, float64(f)*r, float64(n)*r, float64(n)/float64(f), t, end, slow)
			}
			fmt.Println()
		}
	}
	fmt.Println("две материи: сто качаний по очереди — от, до, среднее; в скобках — если складывать")
	for _, name := range names[1:] {
		for _, r := range []float64{0.034, 0.01, 0.0034} {
			fmt.Printf("  %s Раз %-6g", name, r)
			for _, b := range []float64{0.2, 0.6} {
				lo, hi, mean := long(b, r, name)
				fmt.Printf(" | место %.1f: %.3f–%.3f, среднее %.3f (%.4f)", b, lo, hi, mean, both(b, r, name))
			}
			fmt.Println()
		}
	}
}
