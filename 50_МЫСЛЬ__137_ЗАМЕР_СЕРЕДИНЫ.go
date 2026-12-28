// 50_МЫСЛЬ__137_ЗАМЕР_СЕРЕДИНЫ.go — замер блока 66: дети и внуки пространства, рождённого из середины (`29` 8.201). Правил здесь нет, в ядро не входит.
//
// Собирать третьим файлом с копией ядра, где перед строкой отчёта «Шаг 3. Удержание» стоит вызов look(n):
//
//	go build -o замер ядро_с_вызовом.go 50_МЫСЛЬ__69_СОСТОЯНИЕ.go 50_МЫСЛЬ__137_ЗАМЕР_СЕРЕДИНЫ.go
//	KG_RAZ=0.01 KG_TICKS=470 ./замер | grep -i середин
//
// Ребёнок из середины узнаётся по частям: только у него они с обеих сторон от равенства.

package main

import "fmt"

// look — живущие в конце прогона дети из середины и все, кто внутри них.
func look(n *Nava) {
	r, _ := raz.Float64()
	knee, root, mids := map[int]int{}, map[int]int{}, 0
	for i, d := range n.kids {
		s := d.sabit
		x, _ := d.over().Float64()
		up, down := false, false
		for _, l := range s.parts {
			up, down = up || l.side > 0, down || l.side < 0
		}
		if up && down {
			home, _ := s.base.Float64()
			size, _ := n.kidSize[i].Float64()
			knee[i], root[i] = 0, i
			mids++
			fmt.Printf("Середина, %s: акт %d, частей %d, место рождения %.4f Раза, сейчас %.4f Раза (%.4f оси), величина %.4g, родов %d.\n",
				n.name(i), s.born, len(s.parts), home/r, x/r, x, size, s.births)
			continue
		}
		if k, ok := knee[n.kidUp[i]]; ok && n.kidUp[i] >= 0 {
			knee[i], root[i] = k+1, root[n.kidUp[i]]
			fmt.Printf("  внутри середины %d, колено %d: %s, акт %d, место %.3f Раза (%.4f оси), родов %d.\n", root[i], k+1, s.kind, s.born, x/r, x, s.births)
		}
	}
	fmt.Printf("Середина: живёт %d, внутри них %d.\n", mids, len(knee)-mids)
}
