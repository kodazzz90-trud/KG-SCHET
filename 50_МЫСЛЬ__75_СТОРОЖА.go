// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__75_СТОРОЖА.go — блок 11 почты, п. 3: проверки того, что текст КГ говорит, а сторожа в ядре нет. Строки и числа —
// `50_МЫСЛЬ__76_КГ38_И_ЯДРО.md`. Собирается вместе с `39`–`74`. Правил не меняет: только смотрит.
//
//	-mode сторожа
package main

import (
	"bufio"
	"fmt"
	"math"
	"sort"
)

func init() { modes["сторожа"] = guards11 }

var kinds11 = map[int]string{space: "пространство", matter: "материя", mirror: "зеркало"}

func guards11(out *bufio.Writer, c cfg) {
	razs, acts := []float64{.1, .034, .01, .0034}, []int{23, 122, 560, 1900}
	text := make([]string, len(razs))
	parallel(len(razs), func(i int) {
		k := c
		k.raz, k.acts, k.floors, k.maxAlive, k.lid = razs[i], acts[i], 0, 0, 0
		k = now9(k, keeping{"", false})
		type old struct{ p, face, base, took float64 }
		was := map[*sab]old{}
		still, stillG, looked, baseMoved, baseTook, wrongKind, sameTempo, big := 0, 0, 0, 0, 0, 0, 0, 0
		sway, swayLow := map[int]float64{}, 0
		bigBorn, bigAll, stillTxt := 0, 0, ""
		pairs := 0
		// Первая жизнь по родам: сколько актов от рождения до первых родов и какая была Пр (без взятого).
		wait := map[int][]float64{}
		late := map[int]int{}
		inner := k.onBirth
		k.onBirth = func(w *world, m *sab) {
			if m.births <= 1 && m.floor > 0 && m.born < w.acts/2+w.acts/4 && m != w.car {
				wait[m.kind] = append(wait[m.kind], float64(w.act-m.born))
			}
			if inner != nil {
				inner(w, m)
			}
		}
		k.each = func(w *world) {
			now := map[*sab]old{}
			tempos := map[*sab]map[float64]bool{}
			all := w.kids
			if w.car != nil {
				all = append([]*sab{w.car}, all...)
			}
			for _, s := range all {
				o := old{s.p, s.face, s.base, s.weight}
				now[s] = o
				if b, ok := was[s]; ok {
					looked++
					if b.p == o.p {
						still++
					}
					if b.face == o.face {
						stillG++
						if stillG == 1 {
							stillTxt = fmt.Sprintf("; первый: %s, рождён на акте %d, акт %d, Пр %.6f, взято %.3g, шаг %.3g, пришло %.3g, отдано %.3g", s.name(), s.born, w.act, s.face, s.moved, s.step, s.got, s.gave)
						}
					}
					if b.base != o.base {
						if s.from == w.act || b.took != o.took {
							baseTook++
						} else {
							baseMoved++
						}
					}
				}
				if s.up != nil && s.size >= 1 && s.born == w.act {
					bigBorn++
				}
				if s.up != nil && s.size/(1+s.up.S) >= 1 {
					bigAll++
				}
				if s.up != nil && s.size >= 1 {
					big++
				}
				x := 2*s.p - 1
				if s.kind == matter && x <= 0 || s.kind == mirror && x >= 0 {
					wrongKind++
				}
				if s.kind == space {
					sway[0] = max(sway[0], abs(x))
					if abs(x) > w.raz {
						swayLow++
					}
					pairs++
				}
				if s.kind == matter && s.on > 0 && s.born < w.act { // у рождённого в этот акт обхода ещё не было
					if tempos[s.up] == nil {
						tempos[s.up] = map[float64]bool{}
					}
					if tempos[s.up][s.tempo] {
						sameTempo++
					}
					tempos[s.up][s.tempo] = true
				}
			}
			was = now
		}
		w := newWorld(k)
		why := w.run()
		for _, s := range w.kids { // не родившие до конца прогона из тех, у кого время было
			if s.births == 0 && s.born < w.acts/2+w.acts/4 {
				late[s.kind]++
			}
		}
		t := fmt.Sprintf("Раз %v, %s; вложенных %d, просмотрено сабит-актов %d\n", razs[i], why, len(w.kids), looked)
		t += fmt.Sprintf("  покой (A05, A10): место П/З точно то же — %d, Пр точно та же — %d%s\n", still, stillG, stillTxt)
		t += fmt.Sprintf("  место рождения изменилось само (A16, A25) — %d; в роды или с принятием — %d\n", baseMoved, baseTook)
		t += fmt.Sprintf("  ребёнок не меньше остатка матери (A12, A13) — %d, из них в миг рождения %d; не меньше матери со всеми детьми — %d; род не по П/З (A28) — %d; двое с одним темпом круга в одной матери (A01, A21) — %d\n", big, bigBorn, bigAll, wrongKind, sameTempo)
		t += fmt.Sprintf("  пространство, П ≈ З (A28, A29): дальше всего от равенства %.3f; дальше Раза %d из %d\n", sway[0], swayLow, pairs)
		for _, kd := range []int{space, matter, mirror} {
			a := wait[kd]
			if len(a) == 0 {
				continue
			}
			sort.Float64s(a)
			mean, dev := 0.0, 0.0
			for _, x := range a {
				mean += x / float64(len(a))
			}
			for _, x := range a {
				dev += (x - mean) * (x - mean)
			}
			t += fmt.Sprintf("  от рождения до первых родов (A32), %s: середина %.0f, среднее %.1f ± %.1f актов, родивших %d; не родили %d\n",
				kinds11[kd], a[len(a)/2], mean, math.Sqrt(dev)/float64(len(a)), len(a), late[kd])
		}
		// A04, A20: толчок одному — меняются ли все. Одно касание первой материи; сколько сабитов не сдвинулось через один акт и через двадцать.
		at := acts[i] * 3 / 4
		both := [2]map[string][2]float64{}
		for j := range 2 {
			q := c
			q.raz, q.acts, q.floors, q.maxAlive, q.lid = razs[i], at+1, 0, 0, 0
			q = now9(q, keeping{"", false})
			link := q.before
			q.before = func(w *world) {
				if j == 1 && w.act == at {
					for n := len(w.kids) - 1; n >= 0; n-- { // самый глубокий из материй
						if w.kids[n].kind == matter {
							w.trade(w.kids[n], .1*w.raz, 0)
							break
						}
					}
				}
				link(w)
			}
			u := newWorld(q)
			u.run()
			both[j] = map[string][2]float64{"пространство": {u.car.p, u.car.face}}
			for _, s := range u.kids {
				both[j][s.path] = [2]float64{s.p, s.face}
			}
		}
		same := 0
		for p, a := range both[0] {
			if b, ok := both[1][p]; ok && a == b {
				same++
			}
		}
		t += fmt.Sprintf("  толчок самому глубокому (A04, A20): через акт не сдвинулись %d из %d (в пределах float64)\n", same, len(both[0]))
		text[i] = t
	})
	for _, t := range text {
		fmt.Fprint(out, t)
	}
}

func init() { modes["ноль согласия"] = zero11 }

// zero11 — A07, A21: «нет нуля». Сколько кругов с хотя бы одним соседом имеют согласие ровно ноль; и обе ли стороны обхода есть (`11` ш. 5).
func zero11(out *bufio.Writer, c cfg) {
	razs, acts := []float64{.1, .034, .01, .0034}, []int{23, 122, 560, 1900}
	text := make([]string, 4)
	parallel(4, func(i int) {
		k := c
		k.raz, k.acts, k.floors, k.maxAlive, k.lid = razs[i], acts[i], 0, 0, 0
		k = now9(k, keeping{"", false})
		none, all := 0, 0
		k.each = func(w *world) {
			for _, ch := range choirs(w) {
				if len(ch.rs) < 2 {
					continue
				}
				for _, s := range ch.rs {
					if s != ch.m && s.born < w.act {
						all++
						if ch.m.accord*s.agree == 0 {
							none++
						}
					}
				}
			}
		}
		w := newWorld(k)
		w.run()
		side := map[bool]int{}
		for _, s := range w.kids {
			if s.on > 0 {
				side[s.parts[0].side > 0]++
			}
		}
		text[i] = fmt.Sprintf("Раз %v: согласие ровно ноль у %d из %d; кругов в одну сторону %d, в другую %d\n", razs[i], none, all, side[true], side[false])
	})
	for _, t := range text {
		fmt.Fprint(out, t)
	}
}

func init() { modes["жизнь по этажам"] = lives11 }

// lives11 — A20: «чем глубже — тем устойчивее». Жизнь от родов до родов по этажам; и неподвижная Пр — у кого.
func lives11(out *bufio.Writer, c cfg) {
	razs, acts := []float64{.1, .034, .01, .0034}, []int{23, 122, 560, 1900}
	text := make([]string, 4)
	parallel(4, func(i int) {
		k := c
		k.raz, k.acts, k.floors, k.maxAlive, k.lid = razs[i], acts[i], 0, 0, 0
		k = now9(k, keeping{"", false})
		last, face := map[*sab]int{}, map[*sab]float64{}
		sum, n := map[int]float64{}, map[int]int{}
		still, bore := 0, 0
		deep := 0
		edge := acts[i] - []int{8, 26, 110, 330}[i] // больше двух жизней верхних этажей
		k.onLife = func(w *world, m *sab, _ float64) {
			if b, ok := last[m]; ok && b < edge { // только жизни, у которых было время кончиться: иначе у поздних видны одни короткие
				sum[m.floor] += float64(w.act - b)
				n[m.floor]++
				deep = max(deep, m.floor)
			}
			last[m] = w.act
		}
		k.each = func(w *world) {
			for _, s := range w.kids {
				if _, ok := last[s]; !ok {
					last[s] = s.born
				}
				if x, ok := face[s]; ok && x == s.face {
					still++
					if s.births > 0 && s.from == w.act {
						bore++
					}
				}
				face[s] = s.face
			}
		}
		newWorld(k).run()
		t := fmt.Sprintf("Раз %v: Пр та же — %d, из них в акт своих родов — %d; жизнь по этажам:", razs[i], still, bore)
		for f := 1; f <= deep; f++ {
			if n[f] > 0 {
				t += fmt.Sprintf(" %.1f (%d);", sum[f]/float64(n[f]), n[f])
			}
		}
		text[i] = t
	})
	for _, t := range text {
		fmt.Fprintln(out, t)
	}
}
