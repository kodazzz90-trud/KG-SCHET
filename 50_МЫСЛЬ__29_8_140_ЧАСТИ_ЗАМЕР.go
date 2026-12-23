// 50_МЫСЛЬ__29_8_140_ЧАСТИ_ЗАМЕР.go — замер к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.140. Не ядро: правил не меняет.
//
//	KG_RAZ=0.01 go run 50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go 50_МЫСЛЬ__29_8_140_ЧАСТИ_ЗАМЕР.go
//
// Вопрос замера: есть ли у частей материи вторая мера, своя, а не тот же порядок рождения. Часть — различие матери, вошедшее в ребёнка при
// рождении (8.103, 8.118): у неё место П/З и величина (сколько Пр она принесла). В 8.136 сказано: величины идут ровно по порядку рождения,
// поэтому места и величины — одна линия. С тех пор в сабит входит чужое, не уходящее с Разом (8.139). Смотрим заново, у каждой родившейся материи:
//   - частей; сколько пар частей стоит «наоборот»: по месту дальше к П, а по величине меньше (0 — одна линия);
//   - наибольший такой разрыв, доля от разброса величин;
//   - четверти вокруг своего места материи: дальше или ближе её места × больше или меньше средней величины. Для круга нужны все четыре;
//   - отход частей от места материи: по весу вместе — ноль (арифметика 8.119).
package main

import (
	"fmt"
	"math"
	"math/big"
	"os"
	"sort"
	"strconv"
)

func init() {
	r := 0.01
	if f, err := strconv.ParseFloat(os.Getenv("KG_RAZ"), 64); err == nil && f > 0 && f < 1 {
		r = f
	}
	raz = num(r)
	val := func(x *big.Float) float64 { f, _ := x.Float64(); return f }
	n := newNava()
	type row struct {
		who                 string
		parts, four         int
		wrong, gap, up, off float64
	}
	var rows []row
	for act := 1; act < 20000 && n.floorAct[6] == 0; act++ {
		err := n.live(act)
		for i, k := range n.kids {
			s := k.sabit
			if s.born != act || s.kind != "материя" || len(s.parts) == 0 {
				continue
			}
			type pt struct{ y, size float64 }
			var ps []pt
			lo, hi, all, sum, upper := math.Inf(1), 0.0, 0.0, 0.0, 0.0
			base := val(s.base)
			for _, l := range s.parts {
				p := pt{val(l.y), val(l.size)}
				ps = append(ps, p)
				lo, hi = math.Min(lo, p.size), math.Max(hi, p.size)
				all += p.size
				sum += p.size * (p.y - base)
				if p.y > base {
					upper += p.size
				}
			}
			sort.Slice(ps, func(a, b int) bool { return ps[a].y < ps[b].y })
			wrong, pairs, gap := 0, 0, 0.0
			quarter := map[[2]bool]bool{}
			mean := all / float64(len(ps))
			for a := range ps {
				quarter[[2]bool{ps[a].y > base, ps[a].size > mean}] = true
				for b := a + 1; b < len(ps); b++ {
					pairs++
					if ps[b].size < ps[a].size { // дальше к П, а величина меньше
						wrong++
						gap = math.Max(gap, ps[a].size-ps[b].size)
					}
				}
			}
			w := row{who: fmt.Sprintf("акт %d, %s", act, n.name(i)), parts: len(ps), four: len(quarter), up: upper / all, off: math.Abs(sum) / all}
			if pairs > 0 && hi > lo {
				w.wrong, w.gap = float64(wrong)/float64(pairs), gap/(hi-lo)
			}
			rows = append(rows, w)
		}
		if err != nil {
			fmt.Println("остановка:", err)
			break
		}
	}
	fmt.Printf("Раз %v. Родилось материй: %d.\n", r, len(rows))
	four := 0
	for j, w := range rows {
		if w.four == 4 {
			four++
		}
		if j < 8 {
			fmt.Printf("   %s: частей %d; пар «наоборот» %.3f; наибольший разрыв %.3f разброса; четвертей занято %d; Пр дальше своего места %.3f; отход вместе %.1g\n",
				w.who, w.parts, w.wrong, w.gap, w.four, w.up, w.off)
		}
	}
	few, some, wr := 0, 0, 0.0
	for _, w := range rows {
		if w.parts < 3 {
			few++
			continue
		}
		some++
		wr += w.wrong
	}
	fmt.Printf("   Всего: частей меньше трёх — у %d; у остальных %d пар «наоборот» в среднем %.3f; все четыре четверти заняты у %d.\n", few, some, wr/math.Max(1, float64(some)), four)
	os.Exit(0)
}
