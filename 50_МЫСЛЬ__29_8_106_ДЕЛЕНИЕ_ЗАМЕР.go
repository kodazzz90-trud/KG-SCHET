// 50_МЫСЛЬ__29_8_106_ДЕЛЕНИЕ_ЗАМЕР.go — замер к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.106. Не ядро: правил не меняет.
//
// Проверяет кандидата автора (ответ 8.105): родитель делится по стороне от равенства, по направлению и отдельно середина;
// Раз в делении не участвует. Берёт функции самого ядра, поэтому запускается вместе с ним:
//
//	KG_RAZS="0.1 0.034 0.01" go run 50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go 50_МЫСЛЬ__29_8_106_ДЕЛЕНИЕ_ЗАМЕР.go
//
// Печатает по строке на копию и чтение кандидата; первая строка копии — сам родитель до всякого деления.
package main

import (
	"fmt"
	"math"
	"math/big"
	"os"
	"sort"
	"strconv"
	"strings"
)

func f64(x *big.Float) float64 { f, _ := x.Float64(); return f }

func init() {
	for _, a := range strings.Fields(os.Getenv("KG_RAZS")) {
		v, err := strconv.ParseFloat(a, 64)
		if err != nil {
			fmt.Println("KG_RAZS:", err)
			os.Exit(1)
		}
		one(v)
	}
	os.Exit(0)
}

// one — копия до первой инверсии родителя: его состояния (ΔП), Пр в каждом, и место звена перед рождением сабита.
func one(v float64) {
	raz = num(v)
	n := newNava()
	n.checking = true
	var st, pr []*big.Float
	var last, prev *big.Float // доля П последнего звена: сейчас и актом раньше
	for act := 1; act < 20000; act++ {
		if s := n.levels[len(n.levels)-1].sabit; s != nil {
			st, pr = s.states, s.faces
		} else {
			prev = last
			last = zero().Set(n.levels[len(n.levels)-1].p)
		}
		err := n.live(act)
		if len(n.kids) > 0 {
			break
		}
		if err != nil {
			fmt.Printf("%v СТОП до рождения, акт %d: %.70s\n", v, act, err.Error())
			return
		}
	}
	s := n.levels[len(n.levels)-1].sabit
	d := []float64{}
	for _, p := range append(append([]*big.Float{}, st...), s.states[0]) {
		d = append(d, f64(zero().Sub(zero().Mul(num(2), p), whole)))
	}
	face := []float64{}
	for _, p := range pr {
		face = append(face, f64(p))
	}
	face = append(face, 1-s.rest) // Пр на пороге: носителю осталось rest = Г (8.19)
	if len(face) != len(d) {
		fmt.Printf("%v ОШИБКА ЗАМЕРА: состояний %d, Пр %d\n", v, len(d), len(face))
		return
	}
	// Направление, каким звено пришло в состояние рождения: от его места актом раньше.
	from := last
	if from.Cmp(st[0]) == 0 && prev != nil {
		from = prev
	}
	come := append([]float64{2*f64(from) - 1}, d...) // come[i] — откуда пришло в d[i]

	turns, cross, most, tot := 0, 0, 0., 0.
	for i := range d {
		most = math.Max(most, math.Abs(d[i]))
		tot += math.Abs(d[i])
		if i > 0 && d[i]*d[i-1] < 0 {
			cross++
		}
		if i > 1 && (d[i]-d[i-1])*(d[i-1]-d[i-2]) < 0 {
			turns++
		}
	}
	fmt.Printf("%v РОДИТЕЛЬ состояний %d разворотов %.3f переходов %.3f размах %.3f Раза\n", v, len(d),
		float64(turns)/float64(len(d)-2), float64(cross)/float64(len(d)-1), most/v)

	piece := make([]float64, len(d)) // новый Пр в каждом состоянии (8.28)
	high := 0.
	for i, f := range face {
		if f > high {
			piece[i], high = f-high, f
		}
	}
	for _, dir := range []string{"пришла", "уходит"} {
		for _, mid := range []string{"нет", "перешагнула", "обе стороны шага"} {
			cut(v, d, come, piece, tot, high, dir, mid)
		}
	}
}

// cut — одно чтение кандидата. dir: направление состояния — каким шагом в него пришли или каким из него ушли.
// mid: что считать серединой — ничего; состояние, в которое пришли шагом через равенство; оба конца такого шага.
func cut(v float64, d, come, piece []float64, tot, all float64, dir, mid string) {
	type part struct {
		n               int
		dev, sum, piece float64
		x               []float64
	}
	at := map[string]*part{}
	for i, x := range d {
		up := x > come[i]
		if dir == "уходит" && i+1 < len(d) { // последнее состояние никуда не ушло: ему — каким пришли
			up = d[i+1] > x
		}
		k := "З"
		if x > 0 {
			k = "М"
		}
		if up {
			k += "+"
		} else {
			k += "-"
		}
		over := x*come[i] < 0
		if mid == "обе стороны шага" && i+1 < len(d) {
			over = over || x*d[i+1] < 0
		}
		if mid != "нет" && over {
			k = "П"
		}
		p := at[k]
		if p == nil {
			p = &part{}
			at[k] = p
		}
		p.n++
		p.dev += math.Abs(x)
		p.sum += x
		p.piece += piece[i]
		p.x = append(p.x, math.Abs(x))
	}
	keys := []string{}
	for k := range at {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	given := 0.
	fmt.Printf("%v | %s | %s |", v, dir, mid)
	for _, k := range keys {
		p := at[k]
		given += p.piece
		sort.Float64s(p.x)
		span, c, was := p.x[len(p.x)-1]-p.x[0], 1, p.x[0]
		for _, y := range p.x {
			if y > was && y-was >= v*span {
				c++
				was = y
			}
		}
		none := ""
		if p.piece <= 0 {
			none = "!" // нового Пр нет — потомка нет (8.28)
		}
		fmt.Printf(" %s%s:%d:%d:%.3f:%.3f", k, none, p.n, c, p.dev/tot, p.piece/all)
	}
	fmt.Printf(" | роздано/Пр %.12f\n", given/all)
}
