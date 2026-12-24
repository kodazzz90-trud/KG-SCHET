// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__74_ЛИНЕЙКА.go — блок 11 почты, п. 2 и п. 4: мера, которая не скачет от ничтожного толчка; что меняет каждое правило с 8.139 по
// 8.158; согласие только к Г. Условия и числа — `50_МЫСЛЬ__66_ОТЧЁТ_ДЕНЬ_2.md`, 11.2 и 11.4. Собирается вместе с `39`–`73`.
//
//	-mode линейка
package main

import (
	"bufio"
	"fmt"
	"math"
	"sort"
	"strings"
)

func init() { modes["линейка"] = rulerOf }

// back11 — место части с избытком, если круг обходить в другую сторону.
func (s *sab) back11() float64 {
	left := s.phase * s.weight
	n := len(s.parts)
	for i := range n {
		j := i
		if s.parts[0].side > 0 {
			j = n - 1 - i
		}
		if left -= s.parts[j].size; left < 0 || i == n-1 {
			return s.parts[j].y - s.base
		}
	}
	return 0
}

var marks11 = []string{"первые роды материи", "середина родов, 2-й этаж", "середина родов, 3-й этаж", "сколько вложенных (ln)",
	"жизнь от родов до родов", "доля чужого", "число согласия"}

// variants11 — первые три — порчи из `68`, которых первые роды не видели; дальше — правила 8.139–8.158 по одному и чтение п. 4.
var variants11 = [][2]string{
	{"след вдвое", "ПОРЧА: след зеркала вдвое"},
	{"братья", "ПОРЧА: круга между братьями нет"},
	{"вложенные не слышны", "ПОРЧА: Поле вложенных не слышит"},
	{"Поле внутри", "8.139 снято: ответа внутри матери нет"},
	{"обход стоит", "8.141 снято: обхода нет, избыток всегда в первой части"},
	{"обход в другую сторону", "8.143 снято: обход в другую сторону"},
	{"не слышен", "8.145 снято: материя звучит местом Г"},
	{"вес круга", "8.149 снято: круг снизу — в мере остатка"},
	{"части едут", "8.152 снято: части едут вместе с Г"},
	{"сторона начальная", "8.152 снято: сторона различия — начальная"},
	{"без связи", "8.156 снято: третьей связи нет"},
	{"только детям", "8.154, поправка 1 снята: матери прибавки нет"},
	{"ритм сейчас", "8.157 снято: ритм — от места Г сейчас"},
	{"одна Пр", "8.158 снято: от кончившегося возвращается по-прежнему"},
	{"только к Г", "ЧТЕНИЕ п. 4: согласие прибавляет только к Г"},
}

func only11(c *cfg) { // согласие прибавляет только там, где обычный ответ идёт к Г
	link := c.answer
	c.answer = func(w *world) {
		var held []*sab
		var was []float64
		for _, m := range append([]*sab{w.car}, w.kids...) {
			if a := m.all/(1+m.S) - w.voice(m); m.S > 0 && a < 0 { // −Раз·a к лицу: Пр растёт, Г убывает
				held, was = append(held, m), append(was, m.accord)
				m.accord = 0
			}
		}
		link(w)
		for i, m := range held {
			m.accord = was[i]
		}
	}
}

func set11(c cfg, name string) cfg {
	k := now9(c, keeping{"", false})
	switch name {
	case "":
	case "не слышен":
		k.mute = true
	case "вес круга":
		k.rest = true
	case "части едут":
		k.share = false
	case "сторона начальная":
		k.catch = false
	case "ритм сейчас":
		k.tempo = ""
	case "одна Пр":
		k.back = false
	case "без связи":
		linked(&k, "без третьей связи", 0)
	case "только детям":
		linked(&k, "свой возврат, только детям", 0)
	case "только к Г":
		only11(&k)
	default:
		k.swap = name
	}
	return k
}

func measure11(c cfg, name string, shift float64) ([]float64, string) {
	k := set11(c, name)
	at := map[int][]float64{}
	first := math.NaN()
	life, lives, alien, tune, tunes := 0.0, 0.0, 0.0, 0.0, 0.0
	from := map[*sab]int{}
	k.onLife = func(w *world, m *sab, a float64) {
		if b, ok := from[m]; ok && m.floor <= 2 {
			life += float64(w.act - b)
			alien += a
			lives++
		}
		from[m] = w.act
	}
	k.each = func(w *world) {
		for i := len(w.kids) - 1; i >= 0 && w.kids[i].born == w.act; i-- {
			s := w.kids[i]
			from[s] = w.act
			at[s.floor] = append(at[s.floor], float64(w.act))
			if s.floor == 2 && s.up.kind == matter && math.IsNaN(first) {
				first = float64(w.act)
			}
		}
		if w.act > w.acts*3/4 && w.act%5 == 0 {
			for _, s := range w.kids {
				if s.agree > 0 {
					tune += s.up.accord * s.agree
					tunes++
				}
			}
		}
	}
	w := newWorld(k)
	w.links[0].face *= 1 + shift
	why := w.run()
	mid := func(f int) float64 {
		if len(at[f]) == 0 {
			return math.NaN()
		}
		sort.Float64s(at[f])
		return at[f][len(at[f])/2]
	}
	return []float64{first, mid(2), mid(3), math.Log(float64(len(w.kids))), life / lives, alien / lives, tune / tunes}, why
}

func rulerOf(out *bufio.Writer, c cfg) {
	const many, few = 20, 5
	c.lid, c.floors, c.maxAlive = 0, 0, 0
	for i, raz := range []float64{.034, .01, .0034} {
		c.raz, c.acts = raz, []int{100, 520, 1700}[i]
		n := many + few*len(variants11)
		res, why := make([][]float64, n), make([]string, n)
		parallel(n, func(j int) {
			name, k := "", j
			if j >= many {
				name, k = variants11[(j-many)/few][0], (j-many)%few*4
			}
			d := float64(k/2 + 1)
			if k%2 == 1 {
				d = -d
			}
			if j >= many { // −3, −1, 1, 3, 5 тысячных
				d = float64((j-many)%few*2 - 3)
			}
			res[j], why[j] = measure11(c, name, d/1000)
		})
		stat := func(rs [][]float64, m int) (mid, dev float64, n int) {
			for _, r := range rs {
				if !math.IsNaN(r[m]) {
					mid += r[m]
					n++
				}
			}
			mid /= float64(n)
			for _, r := range rs {
				if !math.IsNaN(r[m]) {
					dev += (r[m] - mid) * (r[m] - mid)
				}
			}
			return mid, math.Sqrt(dev / float64(max(n-1, 1))), n
		}
		fmt.Fprintf(out, "Раз %v, до акта %d; начало сдвинуто на −10…10 тысячных\n", raz, c.acts)
		base, dev := make([]float64, len(marks11)), make([]float64, len(marks11))
		for m, name := range marks11 {
			base[m], dev[m], _ = stat(res[:many], m)
			fmt.Fprintf(out, "  %s: %.4g, разброс %.2g (%.2f %%)\n", name, base[m], dev[m], 100*dev[m]/abs(base[m]))
		}
		for _, y := range why[:many] {
			if strings.HasPrefix(y, "ВСТАЛО") {
				fmt.Fprintf(out, "    %s\n", y)
			}
		}
		for v, x := range variants11 {
			rs := res[many+v*few : many+(v+1)*few]
			fmt.Fprintf(out, "  %s — сдвиг, в разбросах:", x[1])
			for m := range marks11 {
				a, _, n := stat(rs, m)
				if n == 0 {
					fmt.Fprint(out, " —;")
					continue
				}
				fmt.Fprintf(out, " %+.1f;", (a-base[m])/max(dev[m], 1e-12))
			}
			for _, y := range why[many+v*few : many+(v+1)*few] {
				if strings.HasPrefix(y, "ВСТАЛО") {
					fmt.Fprintf(out, " [%s]", y)
					break
				}
			}
			fmt.Fprintln(out)
		}
	}
}

func init() { modes["линейка пара"] = pairOf }

// pairOf — снято правило или нет, при одном и том же начале: наибольшая разница по каждой мере, в долях самой меры. Ноль — правило в этом
// прогоне не сработало вовсе; не ноль, но меньше разброса — сработало, а от толчка неотличимо. 0,034 — дальше, чтобы были концы.
func pairOf(out *bufio.Writer, c cfg) {
	c.lid, c.floors, c.maxAlive = 0, 0, 0
	const n = 3
	for i, raz := range []float64{.034, .01, .0034} {
		c.raz, c.acts = raz, []int{122, 520, 1700}[i]
		names := []string{"", "след вдвое", "братья", "вложенные не слышны", "сторона начальная", "только детям", "одна Пр", "только к Г"}
		res := make([][]float64, n*len(names))
		why := make([]string, len(res))
		parallel(len(res), func(j int) { res[j], why[j] = measure11(c, names[j/n], float64(j%n*2-2)/1000) })
		fmt.Fprintf(out, "Раз %v, до акта %d (%s)\n", raz, c.acts, why[0])
		for v := 1; v < len(names); v++ {
			fmt.Fprintf(out, "  %s:", names[v])
			for m := range marks11 {
				d := 0.0
				for j := range n {
					d = max(d, abs(res[v*n+j][m]/res[j][m]-1))
				}
				fmt.Fprintf(out, " %.2g %%;", 100*d)
			}
			fmt.Fprintf(out, " (%s)\n", why[v*n])
		}
	}
}
