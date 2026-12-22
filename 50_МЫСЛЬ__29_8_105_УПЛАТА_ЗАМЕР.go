// 50_МЫСЛЬ__29_8_105_УПЛАТА_ЗАМЕР.go — замер к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.105. Не ядро: правил не меняет.
//
// Берёт функции самого ядра, поэтому запускается вместе с ним:
//
//	KG_RAZ=0.01 go run 50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go 50_МЫСЛЬ__29_8_105_УПЛАТА_ЗАМЕР.go   (KG_PARTS=1 — только участки при рождении)
//
// Показывает: уплачено / взятое у каждого зеркала к остановке; то же ли основание, что при рождении; числа зеркал;
// остановки и число частей в участке каждой материи и каждого зеркала, если целое — то, что занимают сами состояния.
package main

import (
	"fmt"
	"math"
	"math/big"
	"os"
	"sort"
	"strconv"
)

func f64(x *big.Float) float64 { f, _ := x.Float64(); return f }

// noted — всё, что пришло в Пр зеркала по записям ядра: волны других, своё накопление, ответ Поля.
func noted(s *Sabit) *big.Float {
	x := zero()
	for _, y := range []*big.Float{s.got, s.own, s.field} {
		if y != nil {
			x.Add(x, y)
		}
	}
	return x
}

func init() {
	v, err := strconv.ParseFloat(os.Getenv("KG_RAZ"), 64)
	if err != nil {
		fmt.Println("нужен KG_RAZ")
		os.Exit(1)
	}
	raz = num(v)
	n := newNava()
	n.checking = true
	var before []*big.Float                                        // состояния носителя до его инверсии
	base, face := map[*Sabit]*big.Float{}, map[*Sabit]*big.Float{} // при рождении: основание; Пр без пришедшего
	most := map[*Sabit]float64{}                                   // наибольшее за жизнь уплачено / взятое
	for act := 1; act < 20000; act++ {
		if s := n.levels[len(n.levels)-1].sabit; s != nil && len(n.kids) == 0 {
			before = s.states
		}
		had := len(n.kids)
		err := n.live(act)
		if had == 0 && len(n.kids) > 0 {
			parts(v, append(append([]*big.Float{}, before...), n.levels[len(n.levels)-1].sabit.states[0]))
			fmt.Printf("  Раз %v, потомки:", v)
			for _, k := range n.kids {
				base[k.sabit] = zero().Set(k.sabit.baseP)
				face[k.sabit] = zero().Sub(k.face, noted(k.sabit))
				fmt.Printf(" %s", k.sabit.kind)
			}
			fmt.Println()
			if os.Getenv("KG_PARTS") != "" {
				os.Exit(0)
			}
		}
		for _, k := range n.kids {
			if s := k.sabit; mirror(k) && s.moved.Sign() != 0 {
				most[s] = math.Max(most[s], f64(s.paid)/math.Abs(f64(s.moved)))
			}
		}
		if err != nil {
			fmt.Printf("Раз %v: остановка, акт %d: %.90s…\n", v, act, err.Error())
			break
		}
	}
	for i, k := range n.kids {
		s := k.sabit
		if !mirror(k) {
			continue
		}
		pp, zz := k.pz()
		fmt.Printf("  Раз %v, зеркало %d: уплачено %.6f, взятое %.6f, отношение %.5f, наибольшее за жизнь %.5f; основание то же: %v; Г %.5f Пр %.5f П %.5f З %.5f; Пр, не объяснённый рождением, волнами других, своим накоплением и ответом Поля: %.1g\n",
			v, i, f64(s.paid), -f64(s.moved), f64(s.paid)/-f64(s.moved), most[s], base[s] != nil && base[s].Cmp(s.baseP) == 0,
			f64(k.tension().center), f64(k.face), f64(pp), f64(zz),
			f64(zero().Sub(zero().Sub(k.face, face[s]), noted(s))))
	}
	os.Exit(0)
}

// parts — участки носителя (как в event: сторона и полосы ΔП шириной Раз); части в каждом — различимые Разом от занятого.
func parts(v float64, st []*big.Float) {
	at := map[[2]int][]float64{}
	for _, p := range st {
		dp := 2*f64(p) - 1
		key := [2]int{1, int(math.Abs(dp) / v)}
		if dp < 0 {
			key[0] = -1
		}
		at[key] = append(at[key], math.Abs(dp))
	}
	keys := make([][2]int, 0)
	for k := range at {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(a, b int) bool {
		return keys[a][0] > keys[b][0] || keys[a][0] == keys[b][0] && keys[a][1] < keys[b][1]
	})
	fmt.Printf("  Раз %v, частей в участке:", v)
	for _, k := range keys {
		x := at[k]
		sort.Float64s(x)
		span, c, last := x[len(x)-1]-x[0], 1, x[0]
		for _, y := range x {
			if y > last && y-last >= v*span {
				c++
				last = y
			}
		}
		side := "выше равенства"
		if k[0] < 0 {
			side = "ниже равенства"
		}
		fmt.Printf(" [%s, полоса %d: состояний %d, частей %d]", side, k[1], len(x), c)
	}
	fmt.Println()
}
