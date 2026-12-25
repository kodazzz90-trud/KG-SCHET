// Разбор записи KG_BIRTHS копии `126` (блок 42, `99`): роды и концы по этажам и родам, что множится быстрее, величины новорождённых, видит ли Поле дробление.
// Не ядро, правил нет: только считает строки.
//
//	go run 50_МЫСЛЬ__127_ЗАМЕР_РОСТА.go 0.034 файл
package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

type key struct {
	floor int
	kind  string
}

type group struct {
	living, born, ended     int
	lived                   float64 // сколько актов прожили все вместе
	births, kids, first     int
	wait, waitFirst         []float64
	own, nava               []float64
	early, late             float64 // прожито до середины по времени и после неё
	earlyBirths, lateBirths int
}

func num(s string) float64 {
	x, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic(err)
	}
	return x
}

func mid(x []float64) float64 {
	if len(x) == 0 {
		return math.NaN()
	}
	y := append([]float64{}, x...)
	sort.Float64s(y)
	return y[len(y)/2]
}

func main() {
	raz := num(os.Args[1])
	f, err := os.Open(os.Args[2])
	if err != nil {
		panic(err)
	}
	all := map[key]*group{}
	at := func(k key) *group {
		if all[k] == nil {
			all[k] = &group{}
		}
		return all[k]
	}
	half, last, field := 0, 0, []string{}
	var rows [][]string
	for sc := bufio.NewScanner(f); sc.Scan(); {
		w := strings.Fields(sc.Text())
		rows = append(rows, w)
		last = int(num(w[1]))
	}
	start := int(num(rows[0][1]))
	half = (start + last) / 2
	now := start
	at(key{0, "пространство"}).living = 1 // носитель
	pass := func(act int) {
		for ; now < act; now++ {
			for _, g := range all {
				g.lived += float64(g.living)
				if now < half {
					g.early += float64(g.living)
				} else {
					g.late += float64(g.living)
				}
			}
		}
	}
	for _, w := range rows {
		act := int(num(w[1]))
		pass(act)
		switch w[0] {
		case "роды":
			floor := int(num(w[2]))
			g := at(key{floor, w[3]})
			g.births++
			if act < half {
				g.earlyBirths++
			} else {
				g.lateBirths++
			}
			if was := num(w[5]); w[4] == "1" || was == 0 {
				g.first++
				g.waitFirst = append(g.waitFirst, (float64(act)-num(w[6]))*raz)
			} else {
				g.wait = append(g.wait, (float64(act)-was)*raz)
			}
			for i := 7; i < len(w); i += 4 {
				g.kids++
				c := at(key{floor + 1, w[i+1]})
				c.living++
				c.born++
				c.own = append(c.own, num(w[i+2]))
				c.nava = append(c.nava, num(w[i+3]))
			}
		case "конец": // дети кончившегося переходят этажом выше: здесь не учтено, концов мало
			c := at(key{int(num(w[2])), w[3]})
			c.living--
			c.ended++
		case "поле":
			if (act-start)%max(1, (last-start)/6) == 0 || act == last {
				field = append(field, fmt.Sprintf("  акт %s: вложенных %s, матерей %s, у носителя осталось %s его места, отход внутри него %s, актов к распаду %s, к совпадению %s", w[1], w[2], w[3], w[4], w[5], w[6], w[7]))
			}
		}
	}
	var keys []key
	for k := range all {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return keys[i].floor < keys[j].floor || keys[i].floor == keys[j].floor && keys[i].kind < keys[j].kind
	})
	total, ended := 0, 0
	for _, k := range keys {
		g := all[k]
		total += g.born
		ended += g.ended
		fmt.Printf("этаж %d, %s: родилось %d, кончилось %d, живёт %d\n", k.floor, k.kind, g.born, g.ended, g.living)
		if g.births > 0 {
			per := func(b int, l float64) float64 { return float64(b) / l / raz }
			fmt.Printf("  рожали %d, детей за роды %.2f; родов на одного живущего за 1 (акты · Раз): %.2f (первая половина %.2f, вторая %.2f)\n", g.births, float64(g.kids)/float64(g.births),
				per(g.births, g.lived), per(g.earlyBirths, g.early), per(g.lateBirths, g.late))
			fmt.Printf("  от рождения до первых родов %.3f (их %d), от родов до родов %.3f (их %d), середины\n", mid(g.waitFirst), g.first, mid(g.wait), len(g.wait))
		}
		if len(g.own) > 0 {
			sort.Float64s(g.own)
			sort.Float64s(g.nava)
			n, low := len(g.own), 0
			for _, x := range g.own {
				if x < raz {
					low++
				}
			}
			fmt.Printf("  величина при рождении в мере матери: %.3g … %.3g … %.3g, ниже Раза %d из %d; в мере носителя: %.3g … %.3g … %.3g\n", g.own[0], g.own[n/2], g.own[n-1], low, n, g.nava[0], g.nava[n/2], g.nava[n-1])
		}
	}
	fmt.Printf("всего родилось %d, кончилось %d, живёт %d\n", total, ended, total-ended)
	fmt.Println(strings.Join(field, "\n"))
}
