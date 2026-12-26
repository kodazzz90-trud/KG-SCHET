// ЗАМЕР, НЕ ЯДРО (блок 44, п. 6). Правил здесь нет: читает записи всех родов из файла состояния.
//
//	go build -o круговорот 50_МЫСЛЬ__129_ЗАМЕР_КРУГОВОРОТА.go 50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go 50_МЫСЛЬ__69_СОСТОЯНИЕ.go
//	KG_RAZ=0.01 KG_TURN=файл круговорот
//
// Состояние копии `126` поднимает только сборка с `126` вместо ядра, с KG_WAY=Б. Воплощение — зеркало родило материю, уход в зеркало — материя родила
// зеркало. Место — перевес П − З: ноль — равенство, ±1 — края.
package main

import (
	"cmp"
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func init() {
	name := os.Getenv("KG_TURN")
	if name == "" {
		return
	}
	if x, err := strconv.ParseFloat(os.Getenv("KG_RAZ"), 64); err == nil {
		raz = num(x)
	}
	s, err := raise(name)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	turns(s.nava)
	os.Exit(0)
}

type turnKid struct {
	floor           int
	kind, mother    string
	at, y, size, st float64 // место матери и ребёнка, доля Пр матери; st — насколько ребёнок ушёл от места матери к равенству (минус — к краю)
	act             int
}

func turns(n *Nava) {
	head := regexp.MustCompile(`^акт (\d+), (?:потомок \d+ \(([^,]+), )?.*?мать \((.*?)\): место рождения (-?[0-9.]+), сейчас (-?[0-9.]+)`)
	kid := regexp.MustCompile(`\[(материя|зеркало): перевес (-?[0-9.]+), Пр ([0-9.]+)`)
	float := func(s string) float64 { x, _ := strconv.ParseFloat(s, 64); return x }
	floors := map[string]int{}
	for f := range 64 {
		floors[floorName(f+1)] = f + 1
	}
	var all []turnKid
	for _, line := range n.bornAt {
		m := head.FindStringSubmatch(line)
		if m == nil || m[3] == "пространство" {
			continue
		}
		act, _ := strconv.Atoi(m[1])
		at := float(m[5])
		for _, k := range kid.FindAllStringSubmatch(line, -1) {
			y := float(k[2])
			st := at - y
			if at < 0 {
				st = -st
			}
			all = append(all, turnKid{floors[m[2]], k[1], m[3], at, y, float(k[3]), st, act})
		}
	}
	r, _ := raz.Float64()
	fmt.Printf("Раз %.4f, живущих %d, детей у материй и зеркал %d\n", r, len(n.kids), len(all))
	table := func(title string, key func(turnKid) string) {
		fmt.Println(title)
		type sum struct{ kids, turned int }
		got := map[string]*sum{}
		for _, k := range all {
			q := key(k)
			if q == "" {
				continue
			}
			if got[q] == nil {
				got[q] = &sum{}
			}
			got[q].kids++
			if k.kind != k.mother {
				got[q].turned++
			}
		}
		var names []string
		for q := range got {
			names = append(names, q)
		}
		slices.SortFunc(names, cmp.Compare[string])
		for _, q := range names {
			fmt.Printf("  %s: детей %d, другого рода %d, %.2f из ста\n", q, got[q].kids, got[q].turned, 100*float64(got[q].turned)/float64(got[q].kids))
		}
	}
	table("По роду матери", func(k turnKid) string { return k.mother })
	table("По этажу матери", func(k turnKid) string { return fmt.Sprintf("%s, этаж %2d", k.mother, k.floor) })
	table("По месту матери, расстояние от равенства", func(k turnKid) string {
		return fmt.Sprintf("%s, от %.1f", k.mother, math.Floor(math.Abs(k.at)*10)/10)
	})
	side := func(k turnKid) string {
		if k.st > 0 {
			return "к равенству"
		}
		return "к краю"
	}
	for _, mother := range []string{"материя", "зеркало"} {
		for _, s := range []string{"к равенству", "к краю"} {
			var step, size []float64
			for _, k := range all {
				if k.mother == mother && side(k) == s {
					step, size = append(step, math.Abs(k.st)), append(size, k.size)
				}
			}
			fmt.Printf("%s, ребёнок %s: %d; ушёл от места матери — %s; доля Пр матери — %s\n", mother, s, len(step), spreadOut(step), spreadOut(size))
		}
	}
	// К краю. Порог при рождении (8.94) — только у зеркала: взятое снимается с его Г, и дальше (1 − 2·Раз)/(1 − Раз) от равенства оно родилось бы уже
	// за порогом. У материи взятое прибавляется к обеим сторонам, порога так близко нет. Рядом — кто родился ближе Раза к краю, долей П или З до взятия.
	over, worst, last := map[string]int{}, map[string]float64{}, map[int]int{}
	for _, k := range all {
		worst[k.kind] = max(worst[k.kind], math.Abs(k.y))
		if (1-math.Abs(k.y))/2 < r {
			over[k.kind]++
			last[k.act]++
		}
	}
	fmt.Printf("Порог зеркала при рождении: %.5f от равенства; дальше всех родились: материя %.5f, зеркало %.5f; ближе Раза к краю родилось: материй %d, зеркал %d\n",
		(1-2*r)/(1-r), worst["материя"], worst["зеркало"], over["материя"], over["зеркало"])
	var acts []int
	for a := range last {
		acts = append(acts, a)
	}
	slices.Sort(acts)
	var b strings.Builder
	for _, a := range acts {
		fmt.Fprintf(&b, " %d:%d", a, last[a])
	}
	fmt.Println("  по актам:", b.String())
}

// spreadOut — десятая часть, середина и девять десятых.
func spreadOut(x []float64) string {
	if len(x) == 0 {
		return "нет"
	}
	slices.Sort(x)
	return fmt.Sprintf("%.3f / %.3f / %.3f", x[len(x)/10], x[len(x)/2], x[len(x)*9/10])
}
