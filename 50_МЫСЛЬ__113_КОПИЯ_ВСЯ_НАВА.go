// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__113_КОПИЯ_ВСЯ_НАВА.go — блок 32 почты: порядок касаний читается не по одному ребёнку, а по всем сразу. Условия и числа —
// `50_МЫСЛЬ__99_ОТЧЁТ_НОЧЬ_3.md`, 32. Режим — «запись зеркал» из `110`; -rules "имя|имя|" — только эти правила.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strings"
)

var rules32 = flag.String("rules", "", "`110`: только эти правила, имена через «|», с «|» в конце; пусто — все")

func init() { modes["встаёт зеркала"] = stops32 }

// stops32 — где встаёт копия с правилами зеркала (27.3): то же, что «встаёт» в `103`, но с ключами из `110`.
func stops32(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		for _, h := range hows25 {
			if *rules32 != "" && !strings.Contains(*rules32, h.name+"|") {
				continue
			}
			k, _ := cfg18(base18(c, raz), "в + все")
			k = h.on(k)
			w := newWorld(k)
			why := w.run()
			fmt.Fprintf(out, "Раз %v, %s, этажей %d: акт %d, вложенных %d — %s\n", raz, h.name, k.lid, w.act, len(w.kids), why)
			out.Flush()
		}
	}
}

// draw32 — рисунки одного ребёнка при шести порядках касаний, минус двойник без касаний; из какого начала.
type draw32 struct {
	mum   string
	side  int
	start int
	look  [2][6][]float64
}

// sum32 — средний рисунок детей этих матерей при порядке m: сторона П, за ней сторона З.
func sum32(kids []draw32, start int, mums []string, l, m int) []float64 {
	out := make([]float64, 2*grid25)
	for i, side := range []int{1, -1} {
		n := 0.0
		for _, k := range kids {
			if k.start == start && k.side == side && slices.Contains(mums, k.mum) {
				n++
				for q, x := range k.look[l][m] {
					out[i*grid25+q] += x
				}
			}
		}
		for q := range grid25 {
			out[i*grid25+q] /= max(1, n)
		}
	}
	return out
}

// guess32 — сколько из шести порядков одной суммы узнано по шести суммам другой.
func guess32(kids []draw32, a int, ma []string, b int, mb []string, l int) (good int) {
	var known [6][]float64
	for m := range known {
		known[m] = sum32(kids, b, mb, l, m)
	}
	for j := range 6 {
		mine := sum32(kids, a, ma, l, j)
		best, near := -1, math.Inf(1)
		for m := range known {
			d := 0.0
			for q, x := range mine {
				d += (x - known[m][q]) * (x - known[m][q])
			}
			if d < near {
				best, near = m, d
			}
		}
		if best == j {
			good++
		}
	}
	return good
}

func read32(out *bufio.Writer, kids []draw32) {
	mums := map[int][]string{}
	last := 0
	for _, k := range kids {
		if !slices.Contains(mums[k.start], k.mum) {
			mums[k.start] = append(mums[k.start], k.mum)
		}
		last = max(last, k.start)
	}
	// split — общие матери двух начал делятся через одну.
	split := func(a, b int) (ma, mb []string) {
		shared := 0
		for _, m := range mums[a] {
			if !slices.Contains(mums[b], m) {
				ma = append(ma, m)
				continue
			}
			if shared++; shared%2 == 1 {
				ma = append(ma, m)
			}
		}
		for _, m := range mums[b] {
			if !slices.Contains(ma, m) {
				mb = append(mb, m)
			}
		}
		return ma, mb
	}
	for l, name := range []string{"по рождению", "по месту"} {
		// Строгое чтение: один ребёнок против средних от других матерей из других начал.
		hit := map[string][]float64{}
		for _, r := range kids {
			var known [6][]float64
			n := 0
			for m := range known {
				known[m] = make([]float64, grid25)
				n = 0
				for _, o := range kids {
					if o.mum != r.mum && o.start != r.start && o.side == r.side {
						n++
						for q, x := range o.look[l][m] {
							known[m][q] += x
						}
					}
				}
			}
			if n == 0 {
				continue
			}
			good := 0.0
			for j := range 6 {
				best, near := -1, math.Inf(1)
				for m := range known {
					d := 0.0
					for q, x := range r.look[l][j] {
						x -= known[m][q] / float64(n)
						d += x * x
					}
					if d < near {
						best, near = m, d
					}
				}
				if best == j {
					good += 1. / 6
				}
			}
			hit[r.mum] = append(hit[r.mum], good)
		}
		var x []float64
		for _, v := range hit {
			m, _ := mean(v)
			x = append(x, m)
		}
		m, sd := mean(x)
		se := sd / math.Sqrt(float64(max(1, len(x))))
		fmt.Fprintf(out, "   строго, %s: угадано %.3f ± %.3f, матерей %d (%+.1f погрешности);", name, m, se, len(x), (m-1./6)/se)

		good, all, pairs := 0, 0, 0
		few := math.MaxInt
		type pick struct {
			a, b   int
			ma, mb []string
		}
		var may []pick
		for a := 0; a <= last; a++ {
			for b := 0; b <= last; b++ {
				if a == b {
					continue
				}
				ma, mb := split(a, b)
				if len(ma) == 0 || len(mb) == 0 {
					continue
				}
				may = append(may, pick{a, b, ma, mb})
				if min(len(ma), len(mb)) < 6 {
					continue
				}
				few = min(few, len(ma), len(mb))
				good += guess32(kids, a, ma, b, mb, l)
				all += 6
				pairs++
			}
		}
		fmt.Fprintf(out, " вся Нава: %d из %d (случайно %d), пар начал %d; рост:", good, all, all/6, pairs)
		rnd := rand.New(rand.NewSource(1))
		for _, size := range []int{1, 2, 3, 4, 6, 8, 12} {
			good, all := 0, 0
			for range 40 {
				for _, p := range may {
					if min(len(p.ma), len(p.mb)) < size {
						continue
					}
					some := func(from []string) (to []string) {
						for _, i := range rnd.Perm(len(from))[:size] {
							to = append(to, from[i])
						}
						return to
					}
					good += guess32(kids, p.a, some(p.ma), p.b, some(p.mb), l)
					all += 6
				}
			}
			if all > 0 {
				fmt.Fprintf(out, " %d — %.2f", size, float64(good)/float64(all))
			}
		}
		fmt.Fprintln(out)
	}
	fmt.Fprint(out, "   матерей по началам:")
	for a := 0; a <= last; a++ {
		fmt.Fprintf(out, " %d", len(mums[a]))
	}
	fmt.Fprintln(out)
}
