// 50_МЫСЛЬ__29_8_144_СЛЫШЕН_ЧЕРНОВИК.go — черновик к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.144. Не ядро: ждёт ответа автора.
//
// Запуск — на копии ядра, в стороне от него:
//
//	cp 50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go КОПИЯ/core.go; cp этот файл КОПИЯ/hear.go
//	patch КОПИЯ/core.go < 50_МЫСЛЬ__29_8_144_СЛЫШЕН_ЧЕРНОВИК.patch
//	KG_HEAR=1 KG_RAZ=0.01 KG_CHECK=1 KG_FLOORS=6 KG_TICKS=20000 go run core.go hear.go
//
// KG_HEAR: 0 — как в ядре; 1 — в суммах Поля у материи место части с избытком вместо места Г; 2 — и отход внутри матери меряется от него же.
// В поток ошибок печатается каждый новый наименьший вклад материи.
package main

import (
	"fmt"
	"math/big"
	"os"
	"strconv"
)

var hearMode, _ = strconv.Atoi(os.Getenv("KG_HEAR"))
var hearLow = 9.0

// hear — вклад сабита d: x — его П − З после взятия, как в ядре. at = 1 — вклад в суммы; at = 2 — место матери, от которого меряется отход.
// Место части — на нынешнем месте Г (сдвиг с рождения у всех частей один), поэтому разница — место части минус место рождения, весом Г.
func hear(d Difference, x *big.Float, at int) *big.Float {
	s := d.sabit
	if at > hearMode || s == nil || s.kind != "материя" || s.on == 0 {
		return x
	}
	j := s.on - 1
	if s.parts[0].side < 0 {
		j = len(s.parts) - s.on
	}
	dy := zero().Sub(s.parts[j].y, s.base)
	x.Add(x, dy.Mul(dy, s.depth()))
	if f, _ := x.Float64(); f < hearLow {
		hearLow = f
		fmt.Fprintf(os.Stderr, "наименьший вклад материи %.4f: часть %d из %d, место Г %s, родилась на акте %d\n", f, s.on, len(s.parts), s.ground.Text('f', 4), s.born)
	}
	return x
}
