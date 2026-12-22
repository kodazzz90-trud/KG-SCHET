// 50_МЫСЛЬ__29_8_101_ЗЕРКАЛО_ЗАМЕР.go — замеры к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.101–8.103. Не ядро: правил не меняет.
//
// Берёт функции самого ядра, поэтому запускается вместе с ним:
//
//	KG_RAZ=0.01 go run 50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go 50_МЫСЛЬ__29_8_101_ЗЕРКАЛО_ЗАМЕР.go
//
// Что меряет:
//
//  1. Один сабит без кругов и Поля: обмен → отдал кругам → следующий обмен. Все четыре модальности и их сумма.
//  2. Полное ядро: сколько каждый вложенный отдал кругам и сколько из этого осталось в его записях.
//  3. Сколько различимых состояний носителя лежит в части, из которой родился вложенный.
//  4. Собственные состояния материи: сколько их различимых и та же ли Пр на пути туда и обратно.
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

func init() {
	if f, err := strconv.ParseFloat(os.Getenv("KG_RAZ"), 64); err == nil && f > 0 && f < 1 {
		raz = num(f)
	}
	fmt.Printf("Раз %.4g\n", f64(raz))
	alone()
	if err := full(); err != nil {
		fmt.Println("сбой:", err)
		os.Exit(1)
	}
	os.Exit(0)
}

func four(d Difference) [5]float64 { // Г, Пр, П, З, сумма
	pp, zz := d.pz()
	g := d.tension().center
	s := zero().Add(zero().Add(g, d.face), zero().Add(pp, zz))
	return [5]float64{f64(g), f64(d.face), f64(pp), f64(zz), f64(s)}
}

func alone() {
	for _, kind := range []string{"материя", "зеркало"} {
		for _, took := range []bool{true, false} {
			p, w := 0.7, 0.05 // дальше от равенства — пара берёт
			if kind == "зеркало" {
				p, w = 0.3, -0.05
			}
			if !took {
				w = -w
			}
			d := Difference{face: num(0.2), p: num(p), sabit: &Sabit{kind: kind}}
			exchange(&d)
			d.p = zero().Add(d.p, num(w))
			stone, _ := exchange(&d)
			a := four(d)
			gave := zero().Mul(raz, stone)
			pay(&d, gave)
			b := four(d)
			exchange(&d) // П/З сам не двигался: только восполнение взятого
			c := four(d)
			fmt.Printf("  %s, пара взяла: %v; отдано %.6g. Изменение в долях отданного (Г, Пр, П, З, сумма четырёх):\n", kind, d.sabit.took || took, f64(gave))
			for i, x := range [][5]float64{b, c} {
				fmt.Printf("    %s:", []string{"сразу после отдачи   ", "после следующего обмена"}[i])
				for j := range x {
					fmt.Printf(" %+.4f", (x[j]-a[j])/f64(gave))
				}
				fmt.Println()
			}
		}
	}
}

func full() error {
	n := newNava()
	n.checking = true
	var states, faces []*big.Float
	for act := 1; act < 20000; act++ {
		if s := n.levels[len(n.levels)-1].sabit; s != nil && len(n.kids) == 0 {
			states, faces = s.states, s.faces
		}
		had := len(n.kids)
		err := n.live(act)
		if had == 0 && len(n.kids) > 0 {
			parts(n, states, faces)
		}
		if _, stop := err.(errNext); stop {
			fmt.Printf("  остановка: акт %d\n", act)
			break
		} else if err != nil {
			return err
		}
	}
	for i, k := range n.kids {
		s := k.sabit
		if !paired(k) {
			continue
		}
		fmt.Printf("  вложенный %d (%s): отдал кругам %.6g; из них списано с него %.6g; пришло к нему кругами %.6g; Пр сейчас %.5f\n",
			i, s.kind, f64(s.sent), f64(zero().Add(s.lost, s.paid)), f64(s.got), f64(k.face))
		if matter(k) {
			own(i, s)
		}
	}
	return nil
}

// parts — то же деление, что в event (8.54–8.59): по стороне и полосами ΔП шириной Раз. Считает состояния в каждой части.
func parts(n *Nava, states, faces []*big.Float) {
	s := n.levels[len(n.levels)-1].sabit
	st := append(append([]*big.Float{}, states...), s.states[0])
	fc := append(append([]*big.Float{}, faces...), num(1-s.rest))
	type part struct {
		dp    []float64
		at    []int
		piece float64
	}
	all := map[[2]int]*part{}
	high := 0.0
	for i, p := range st {
		dp := 2*f64(p) - 1
		key := [2]int{1, int(math.Abs(dp) / f64(raz))}
		if dp < 0 {
			key[0] = -1
		}
		if all[key] == nil {
			all[key] = &part{}
		}
		q := all[key]
		q.dp, q.at = append(q.dp, math.Abs(dp)), append(q.at, i)
		if i < len(fc) && f64(fc[i]) > high {
			q.piece += f64(fc[i]) - high
			high = f64(fc[i])
		}
	}
	keys := make([][2]int, 0)
	for k := range all {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(a, b int) bool {
		return keys[a][0] < keys[b][0] || keys[a][0] == keys[b][0] && keys[a][1] < keys[b][1]
	})
	for _, k := range keys {
		q := all[k]
		fmt.Printf("  часть носителя (сторона %+d, полоса %d): состояний %d; ΔП от %.4f до %.4f Раза; различимых между собой: Разом от самой ΔП — %d, "+
			"в своей мере (целое — ширина участка) — %d, (целое — занятое состояниями) — %d; новый Пр есть: %v\n",
			k[0], k[1], len(q.dp), low(q.dp)/f64(raz), -low(neg(q.dp))/f64(raz), distinct(q.dp),
			apart(q.dp, f64(raz)), apart(q.dp, -low(neg(q.dp))-low(q.dp)), q.piece > 0)
	}
}

func neg(x []float64) []float64 {
	y := make([]float64, len(x))
	for i := range x {
		y[i] = -x[i]
	}
	return y
}

func low(x []float64) float64 {
	m := x[0]
	for _, v := range x {
		m = math.Min(m, v)
	}
	return m
}

// apart — сколько значений различимо в мере, где целое — unit: отличие не меньше Раза от этого целого (8.104, вопрос автора «в чьей мере?»).
func apart(x []float64, unit float64) int {
	y := append([]float64{}, x...)
	sort.Float64s(y)
	c, last := 1, y[0]
	for _, v := range y {
		if v-last >= f64(raz)*unit && v > last {
			c++
			last = v
		}
	}
	return c
}

// distinct — сколько значений остаётся, если отличающиеся меньше Раза от себя считать одним.
func distinct(x []float64) int {
	y := append([]float64{}, x...)
	sort.Float64s(y)
	c, last := 1, y[0]
	for _, v := range y {
		if v-last >= f64(raz)*last {
			c++
			last = v
		}
	}
	return c
}

// own — собственные состояния материи от рождения: различимых и Пр на одном и том же П по дороге вверх и вниз.
func own(i int, s *Sabit) {
	dp := make([]float64, len(s.states))
	top := 0
	for j, p := range s.states {
		dp[j] = 2*f64(p) - 1
		if dp[j] > dp[top] {
			top = j
		}
	}
	fmt.Printf("    её состояний %d, различимых Разом от самой ΔП — %d, качаний %d", len(dp), distinct(dp), s.mSwings)
	lo, hi, m := math.Inf(1), 0.0, 0
	for j := top + 1; j < len(dp); j++ { // путь вниз: ближайшее по П состояние пути вверх
		if dp[j] < dp[0] || j > top+1 && dp[j] > dp[j-1] {
			break
		}
		b := 0
		for u := 0; u <= top; u++ {
			if math.Abs(dp[u]-dp[j]) < math.Abs(dp[b]-dp[j]) {
				b = u
			}
		}
		r := f64(s.faces[j]) / f64(s.faces[b])
		lo, hi, m = math.Min(lo, r), math.Max(hi, r), m+1
	}
	if m > 0 {
		fmt.Printf("; на обратном пути при том же П её Пр больше прежней в отношении от %.3f до %.3f", lo, hi)
	}
	fmt.Println()
}
