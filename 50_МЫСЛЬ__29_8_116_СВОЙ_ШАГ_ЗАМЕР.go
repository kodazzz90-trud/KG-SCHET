// 50_МЫСЛЬ__29_8_116_СВОЙ_ШАГ_ЗАМЕР.go — замер к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.116. Не ядро: правил не меняет.
//
//		KG_RAZ=0.01 go run 50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go 50_МЫСЛЬ__29_8_116_СВОЙ_ШАГ_ЗАМЕР.go
//
//	 1. Нынешнее ядро: из чего складывается Пр первого сабита от рождения до его инверсии — своё накопление, свой шаг качания Г/Пр,
//	    круги (пришло, отдано), ответ Поля; сколько было шагов вниз и сколько актов, где Пр в итоге убыл.
//	 2. Арифметика: если при новом правиле (своё — Раз от Г) шаг качания (Раз от Пр) оставить, чему равно каждое новое различие.
package main

import (
	"fmt"
	"math"
	"math/big"
	"os"
	"strconv"
)

func init() {
	r := 0.01
	if f, err := strconv.ParseFloat(os.Getenv("KG_RAZ"), 64); err == nil && f > 0 && f < 1 {
		r = f
	}
	raz = num(r)
	n := newNava()
	var birth, own, got, field, face, was float64
	var s *Sabit
	acts, fell, up, down := 0, 0, 0, 0 // up, down — актов, где Поле прибавило и убавило Пр
	least := 0.0
	val := func(x *big.Float) float64 { f, _ := x.Float64(); return f }
	for act := 1; act < 20000 && len(n.kids) == 0; act++ {
		err := n.live(act)
		if len(n.kids) > 0 {
			break
		}
		if err != nil {
			fmt.Println("остановка до рождения вложенных:", err)
			break
		}
		d := n.levels[len(n.levels)-1]
		if d.sabit == nil {
			continue
		}
		if s == nil {
			s = d.sabit
			s.initLink()
			birth = val(d.face)
			own, got, field = val(s.own), val(s.got), val(s.field)
			face = birth
			continue
		}
		acts++
		was, face = face, val(d.face)
		if face < was {
			fell++
		}
		f := val(s.field)
		if f > field {
			up++
		} else {
			down++
		}
		least = math.Min(least, f-field)
		own, got, field = val(s.own), val(s.got), f
	}
	fmt.Printf("Раз %g: %s, актов %d (последний, акт самой инверсии, не записан)\n", r, s.kind, acts)
	fmt.Printf("  Пр: при рождении %.4f, в конце %.4f\n", birth, face)
	fmt.Printf("  своё накопление %.4f; пришло кругами %.4f; Поле в сумме %+.4f (прибавило в %d актах, убавило в %d; самое большое убавление за акт %.2f Раза)\n",
		own, got, field, up, down, -least/r)
	fmt.Printf("  свой шаг качания за вычетом отданного кругами: %.4f; шагов вверх %d, вниз %d; актов, где Пр в итоге убыл: %d\n",
		face-birth-own-got-field, s.ups, s.downs, fell)

	lo, hi, k := 2.0, 0.0, 0
	for pr := r; pr < 1-pr; k++ {
		x := r*(1-pr) + r*pr
		lo, hi = math.Min(lo, x), math.Max(hi, x)
		pr += x
	}
	fmt.Printf("  новое правило вместе с шагом качания: различий %d, размер от %.6f до %.6f Раза\n", k, lo/r, hi/r)
	os.Exit(0)
}
