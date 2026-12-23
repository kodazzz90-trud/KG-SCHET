// 50_МЫСЛЬ__29_8_142_ЗНАК_ЗАМЕР.go — замер к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.142. Не ядро: правил не меняет.
//
//	KG_RAZ=0.01 go run 50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go 50_МЫСЛЬ__29_8_142_ЗНАК_ЗАМЕР.go
//
// У каждой родившейся материи (до 6-го этажа): сторона матери, от которой она родилась (к П или от П — к равенству), и вид линии частей
// (крупные части дальше к П или ближе к равенству). Совпадает ли вид со стороной; сколько тех и других — у пространства и у материи.
// Крупные части — старшие: новое берётся от убывающей Г (8.111), поэтому вид линии показывает, куда различия у матери уходили.
package main

import (
	"fmt"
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
	type key struct {
		space bool // мать — пространство
		side  int
	}
	born, same, short, blur := map[key]int{}, map[key]int{}, 0, 0
	for act := 1; act < 20000 && n.floorAct[6] == 0; act++ {
		err := n.live(act)
		for i, k := range n.kids {
			s := k.sabit
			if s.born != act || s.kind != "материя" {
				continue
			}
			q := key{n.kidUp[i] < 0, s.parts[0].side}
			born[q]++
			if len(s.parts) < 3 {
				short++
				continue
			}
			line := 0 // пар частей, где дальше к П — больше, минус пар, где дальше к П — меньше
			for a := range s.parts {
				for b := a + 1; b < len(s.parts); b++ {
					line += s.parts[b].y.Cmp(s.parts[a].y) * s.parts[b].size.Cmp(s.parts[a].size)
				}
			}
			switch {
			case line == 0:
				blur++
			case line > 0 == (q.side > 0):
				same[q]++
			default:
				fmt.Printf("   не совпало: акт %d, %s: частей %d, сторона %d, линия %d\n", act, n.name(i), len(s.parts), q.side, line)
			}
		}
		if err != nil {
			fmt.Println("остановка:", err)
			break
		}
	}
	fmt.Printf("Раз %v. Частей меньше трёх — %d, линия не ясна — %d.\n", r, short, blur)
	for _, q := range []key{{true, 1}, {true, -1}, {false, 1}, {false, -1}} {
		mother, side := "материя", "к П"
		if q.space {
			mother = "пространство"
		}
		if q.side < 0 {
			side = "от П"
		}
		fmt.Printf("   мать — %s, сторона %s: родилось %d, вид линии совпал со стороной у %d.\n", mother, side, born[q], same[q])
	}
	os.Exit(0)
}
