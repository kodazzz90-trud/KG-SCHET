// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__78_КОПИЯ_ЗАПАС_2.go — новые пункты «Запаса» (`64`): материя и зеркало порознь (A38), отклик по глубине (A20), множество глубоких
// вместе (A16), кто родится первым при неровном начале. Условия и числа — `50_МЫСЛЬ__66_ОТЧЁТ_ДЕНЬ_2.md`. Собирается вместе с `39`–`77`.
//
//	-mode порознь | глубина | множество | начало | тройной
package main

import (
	"bufio"
	"fmt"
	"math"
	"sort"
)

func init() {
	modes["порознь"] = apartOf
	modes["глубина"] = depthOf
	modes["множество"] = manyDeep
	modes["начало"] = firstBorn
	modes["тройной"] = triple
}

// toEdge — сколько осталось до своего предела: у материи — З, у зеркала — П; место — вместе со взятым в паре.
func toEdge(s *sab) float64 {
	if s.kind == matter {
		return (1 - s.over()) / 2
	}
	return (1 + s.over()) / 2
}

func apartOf(out *bufio.Writer, c cfg) {
	razs := []float64{.034, .01, .0034}
	names := []string{"оба рода", "только материи", "только зеркала"}
	text := make([]string, len(razs)*3)
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.lid, k.maxAlive, k.floors = razs[i/3], 2, 0, 0
		k.acts = int(15 / k.raz)
		k = now9(k, keeping{"", false})
		switch i % 3 {
		case 1:
			k.cut = 1
		case 2:
			k.bare = true
		}
		sum, low, n, all, ends := map[int]float64{}, map[int]float64{matter: 1, mirror: 1}, map[int]int{}, map[int]int{}, map[int]int{}
		seen := map[*sab]bool{}
		k.each = func(w *world) {
			now := map[*sab]bool{}
			for _, s := range w.kids {
				now[s] = true
				if !seen[s] {
					all[s.kind]++
				}
				d := toEdge(s)
				sum[s.kind] += d
				n[s.kind]++
				low[s.kind] = min(low[s.kind], d)
			}
			for s := range seen {
				if !now[s] {
					ends[s.kind]++
				}
			}
			seen = now
		}
		why := newWorld(k).run()
		t := fmt.Sprintf("Раз %v, %s (%.60s):", k.raz, names[i%3], why)
		for _, kd := range []int{matter, mirror} {
			if n[kd] > 0 {
				t += fmt.Sprintf(" %s — было %d, кончилось %d, до предела в среднем %.4f, ближе всего %.4f;", kinds11[kd], all[kd], ends[kd], sum[kd]/float64(n[kd]), low[kd])
			}
		}
		text[i] = t
	})
	for _, t := range text {
		fmt.Fprintln(out, t)
	}
}

func middle(a []float64) float64 {
	if len(a) == 0 {
		return math.NaN()
	}
	sort.Float64s(a)
	return a[len(a)/2]
}

func depthOf(out *bufio.Writer, c cfg) {
	razs, acts := []float64{.034, .01, .0034}, []int{95, 500, 1650}
	for i, raz := range razs {
		for _, after := range []int{0, 1, 5} {
			type spot struct {
				p, face, size float64
				floor         int
				births        int
			}
			var got [2]map[string]spot
			parallel(2, func(j int) {
				k := c
				k.raz, k.lid, k.maxAlive, k.floors, k.acts = raz, 0, 0, 0, acts[i]+after
				k = now9(k, keeping{"", false})
				if j == 1 {
					k.touch = map[int]float64{acts[i]: raz / 10} // целый Раз при 0,034 выводит пространство за край
				}
				w := newWorld(k)
				if why := w.run(); why[:2] == "В" {
					halt("%s", why)
				}
				got[j] = map[string]spot{}
				mes := map[*sab]float64{w.car: 1}
				for _, s := range w.kids { // мать в списке раньше ребёнка
					mes[s] = mes[s.up] * s.size
					got[j][s.path] = spot{s.p, s.face, mes[s], s.floor, s.births}
				}
			})
			own, whole, zero := map[int][]float64{}, map[int][]float64{}, map[int]int{}
			for p, a := range got[0] {
				b, ok := got[1][p]
				if !ok || a.births != b.births { // роды сдвинулись — это уже не отклик
					continue
				}
				d := abs(b.p-a.p) / raz
				if d == 0 {
					zero[a.floor]++
				}
				own[a.floor] = append(own[a.floor], d)
				whole[a.floor] = append(whole[a.floor], d*a.size)
			}
			fmt.Fprintf(out, "Раз %v, толчок на акте %d, спустя %d; сдвиг П/З в Разах, середина по этажу, своя мера / мера пространства (сколько):", raz, acts[i], after)
			for f := 1; f <= 8; f++ {
				if n := len(own[f]); n > 0 {
					fmt.Fprintf(out, " %.4f / %.2g (%d, ноль у %d);", middle(own[f]), middle(whole[f]), n, zero[f])
				}
			}
			fmt.Fprintln(out)
		}
	}
	// Реже ли кончаются глубокие: 0,034 — там концов много.
	k := c
	k.raz, k.lid, k.maxAlive, k.floors, k.acts = .034, 0, 0, 0, 122
	k = now9(k, keeping{"", false})
	seen, aged, ends := map[*sab]bool{}, map[int]int{}, map[int]int{}
	k.each = func(w *world) {
		now := map[*sab]bool{}
		for _, s := range w.kids {
			now[s] = true
			aged[s.floor]++
		}
		for s := range seen {
			if !now[s] {
				ends[s.floor]++
			}
		}
		seen = now
	}
	newWorld(k).run()
	fmt.Fprint(out, "0,034 до акта 122, концов на тысячу сабит-актов по этажам:")
	for f := 1; f <= 20; f++ {
		if aged[f] > 0 {
			fmt.Fprintf(out, " %.1f (%d);", 1000*float64(ends[f])/float64(aged[f]), ends[f])
		}
	}
	fmt.Fprintln(out)
}

func manyDeep(out *bufio.Writer, c cfg) {
	razs, acts := []float64{.034, .01, .0034}, []int{118, 550, 1880}
	const deep = 9
	text := make([]string, len(razs))
	parallel(len(razs), func(i int) {
		k := c
		k.raz, k.lid, k.maxAlive, k.floors, k.acts = razs[i], 0, 0, 0, acts[i]
		k = now9(k, keeping{"", false})
		var m *sab
		type row struct {
			ring, field [deep + 1]float64
			one         [deep + 1]float64 // наибольший вклад одного
			count       [deep + 1]int
			own, net    float64 // net — все глубже первого, со знаком
			acts        int
		}
		var rows [4]row
		first := 0
		k.answer = func(link func(*world)) func(*world) {
			return func(w *world) {
				link(w)
				if m == nil {
					for _, s := range w.kids {
						if s.kind == matter && s.floor == 1 {
							m, first = s, w.act
							break
						}
					}
				}
				if m == nil || m.gone {
					return
				}
				r := &rows[min(3, 4*(w.act-first)/(w.acts-first+1))]
				r.acts++
				r.own += m.step
				var ring, field [deep + 1]float64
				for _, s := range w.kids {
					d := s.floor - 1
					if d < 1 || d > deep {
						continue
					}
					up, place, u := s.step, m.size, s
					for u != m && u != w.car {
						up *= w.raz * u.size / (1 + u.up.S)
						place *= u.size
						u = u.up
					}
					if u != m {
						continue
					}
					x := w.raz * place * w.voice(s) / (1 + w.car.S) * w.hears(m)
					if w.firm.gpr { // `80`: принято материей
						up *= m.open
					}
					ring[d] += up
					field[d] += x
					r.one[d] = max(r.one[d], (abs(up)+abs(x))/m.step)
					r.count[d]++
				}
				net := 0.0
				for d := 2; d <= deep; d++ {
					net += ring[d] + field[d]
				}
				r.net += abs(net)
				for d := range ring {
					r.ring[d] += ring[d]
					r.field[d] += abs(field[d])
				}
			}
		}(k.answer)
		why := newWorld(k).run()
		t := fmt.Sprintf("Раз %v (%.50s), первая материя с акта %d\n", razs[i], why, first)
		for q, r := range rows {
			t += fmt.Sprintf("  четверть %d, доля от своего шага, круги / Поле (сколько их; наибольшее от одного):", q+1)
			ring, field := 0.0, 0.0
			for d := 1; d <= deep; d++ {
				if r.count[d] == 0 {
					continue
				}
				a, b := r.ring[d]/r.own, r.field[d]/r.own
				if d > 1 {
					ring, field = ring+a, field+b
				}
				t += fmt.Sprintf(" %d-й под ней %.5f / %.5f (%.0f; %.1g);", d, a, b, float64(r.count[d])/float64(r.acts), r.one[d])
			}
			t += fmt.Sprintf(" глубже первого вместе — %.5f / %.5f, со знаком %.5f\n", ring, field, r.net/r.own)
		}
		text[i] = t
	})
	for _, t := range text {
		fmt.Fprint(out, t)
	}
}

func firstBorn(out *bufio.Writer, c cfg) {
	for _, raz := range []float64{.1, .034, .01, .0034} {
		fmt.Fprintf(out, "Раз %v:", raz)
		for _, d := range []float64{0, .001, .01, .1, .3, 1} {
			for _, side := range []float64{1, -1} {
				if d == 0 && side < 0 {
					continue
				}
				k := c
				k.raz, k.lid, k.maxAlive, k.floors, k.acts = raz, 1, 0, 0, int(12/raz)
				k = now9(k, keeping{"", false})
				t := ""
				was := 0
				k.each = func(w *world) {
					for ; was < len(w.kids); was++ {
						t += fmt.Sprintf(" %s %d", kinds11[w.kids[was].kind], w.act)
					}
					if len(w.kids) >= 2 {
						panic(stop{"есть"})
					}
				}
				w := newWorld(k)
				w.links[0].p = .5 + side*d*raz/2
				why := w.run()
				if was == 0 {
					t = why
				}
				fmt.Fprintf(out, " П−З = %+g Раза:%s;", side*d, t)
			}
		}
		fmt.Fprintln(out)
	}
}

// triple — сумма смещений трёх родов, как её складывает Поле, и порог пространства с вложенными и без них.
func triple(out *bufio.Writer, c cfg) {
	razs := []float64{.034, .01, .0034}
	names := []string{"все три", "без зеркал", "без материй", "одно пространство"}
	text := make([]string, len(razs)*len(names))
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.lid, k.maxAlive, k.floors = razs[i/4], 2, 0, 0
		k.acts = int(8 / k.raz)
		k = now9(k, keeping{"", false})
		if i%4&1 != 0 {
			k.cut = 1
		}
		k.bare = i%4 >= 2
		var part [3]float64
		var net, mod, wave float64
		var births []int
		var alien []float64
		n := 0
		k.onLife = func(w *world, s *sab, x float64) {
			if s == w.car {
				births, alien = append(births, w.act), append(alien, x)
			}
		}
		k.each = func(w *world) {
			if w.car == nil || w.car.births == 0 {
				return
			}
			v := [3]float64{}
			mes := map[*sab]float64{w.car: 1}
			v[0] = 2*w.car.p - 1
			for _, s := range w.kids {
				mes[s] = mes[s.up] * s.size
				at := 0
				if s.kind == matter {
					at = 1
				} else if s.kind == mirror {
					at = 2
				}
				v[at] += w.voice(s) * mes[s]
			}
			for j := range part {
				part[j] += v[j]
			}
			sum := v[0] + v[1] + v[2]
			net += sum
			wave += abs(sum)
			mod += abs(v[0]) + abs(v[1]) + abs(v[2])
			n++
		}
		why := newWorld(k).run()
		t := fmt.Sprintf("Раз %v, %s (%.40s): смещения пространство/материи/зеркала %+.5f %+.5f %+.5f; сумма %+.5f, по модулю в среднем %.5f, доля от суммы модулей %.4f; родов пространства %d, первые %v;", k.raz, names[i%4], why,
			part[0]/float64(n), part[1]/float64(n), part[2]/float64(n), net/float64(n), wave/float64(n), wave/mod, len(births), births[:min(6, len(births))])
		t += " чужого в Пр за жизнь:"
		for _, x := range alien[:min(6, len(alien))] {
			t += fmt.Sprintf(" %.2f", x)
		}
		text[i] = t
	})
	for _, t := range text {
		fmt.Fprintln(out, t)
	}
}
