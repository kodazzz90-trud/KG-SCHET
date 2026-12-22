// 50_МЫСЛЬ__29_8_112_ОТ_ОСНОВАНИЯ_СЧЁТ.go — черновик к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.112. Не ядро и без ядра.
//
//	go run 50_МЫСЛЬ__29_8_112_ОТ_ОСНОВАНИЯ_СЧЁТ.go
//
// Правило 8.111 (автор: да): новое различие — Раз от Г, от ещё не различившегося; было — Раз от всего Пр. Одна материя, одно зеркало,
// одно пространство; кругов, следа и ответа Поля нет. Мера у каждого своя, целое — 1.
//
//   - Материя, зеркало: качание и обмен — как в ядре (swingMatter, swingMirror, exchange). У материи Г обменом не тронута.
//   - Зеркало: часть Г перешла в З. «до» — своё берётся от Г до этой убыли, «после» — от оставшейся. Не выбрано [Г], считаются оба.
//   - Пространство: счёт 8.109–8.110. Отклонение доли растёт от убыли Г (доля, на которую Г убыла за акт), а не от номера акта;
//     у равенства сильнее всего. [Г] форма и остановка (½ или ⅓), начальное смещение основания 0,4 Раза, черта середины 0,1.
package main

import (
	"fmt"
	"math"
)

var razs = []float64{0.1, 0.034, 0.01, 0.0034}

// ─── материя ───

type swing struct {
	q, base        float64
	away, low      bool
	turns, rounds  int
	leastG, taken  float64
	slower, bigger int
}

func (w *swing) step(r, e float64) {
	s := r * (2*w.q - 1) / 2
	fwd, back := w.q+s, w.q-s
	if w.away {
		if z := 1 - fwd - e/2; z < r || z < fwd-w.base {
			w.q, w.away = back, false
			w.turns++
			return
		}
		w.q = fwd
		if w.low && w.q >= w.base {
			w.low = false
			w.rounds++
		}
	} else if 2*back-1 < r || back-0.5 < w.base-back {
		w.q, w.away, w.low = fwd, true, true
		w.turns++
	} else {
		w.q = back
	}
}

// full — актов в одном полном качании, если порога нет и Пр не растёт.
func full(b, r float64) int {
	w := swing{q: (1 + b) / 2, base: (1 + b) / 2, away: true}
	n := 0
	for ; w.rounds == 0 && n < 10000000; n++ {
		w.step(r, 0)
	}
	return n
}

func matter(b, r float64, ground bool) (acts int, w swing) {
	own, e := r, b*r
	q := (1 + b - e) / 2
	w = swing{q: q, base: q, away: true}
	last := own
	for own+e < 1-own {
		acts++
		w.step(r, e)
		x := (2*w.q-1+e)*own - e
		w.q -= x / 2
		e += x
		add := r * (own + e)
		if ground {
			add = r * (1 - own)
			if x+add*(1+2*w.q-1+e) <= add { // весь Пр за акт вырос не больше, чем вырос бы без обмена
				w.slower++
			}
		}
		if add >= last {
			w.bigger++
		}
		last = add
		own += add
	}
	w.taken = e
	return
}

// ─── зеркало ───

func mirror(b, r float64, rule string) (acts, turns, bigger int, own, taken float64) {
	own = r
	had := b * (1 - own)
	basis := (1 - b) / 2
	p := basis - had/2
	up, last := true, own
	for own < 1-own-had {
		acts++
		home := basis - b*(1-own)/2
		was := up
		if p < home {
			p += r * (p + had/2)
			up = true
		} else {
			p -= r * (0.5 - p)
			up = false
		}
		if acts > 1 && was != up {
			turns++
		}
		x := math.Abs(2*p-1+had)*(1-own) - had
		p -= x / 2
		had += x
		add := 0.0
		switch rule {
		case "Пр":
			add = r * own
		case "до":
			add = r * (1 - own)
		case "после":
			add = r * (1 - own - had)
		}
		if add >= last {
			bigger++
		}
		last = add
		own += add
	}
	return acts, turns, bigger, own, had
}

// ─── пространство ───

type lik struct{ side, size, off float64 }

type picture struct {
	up, down, near, end, most, least float64
	n, cross, still, ties            int
	sides                            []float64
}

// space: split — на сколько равных заменено каждое новое; acts — актов в группе одновременных; fall — группа, пока Г не убыла
// в столько-то; grow — группа, пока Пр не вырос в столько-то.
func space(r, stop, start float64, split, acts int, fall, grow float64) (o picture) {
	start *= r
	var in []lik
	whole := func() float64 {
		s := start
		for _, l := range in {
			s += l.side * l.size * l.off
		}
		return s
	}
	g, pr := 1.0, 0.0
	seen, fromG, fromPr, count := whole(), g, r, 0
	add := func(size float64) {
		fresh := acts > 0 && count >= acts || fall > 0 && fromG >= g*fall || grow > 0 && pr >= fromPr*grow
		if fresh {
			fromG, fromPr, count = g, pr, 0
		}
		count++
		for i := range split {
			if fresh || acts == 1 && i > 0 {
				seen = whole()
			}
			if seen == 0 {
				o.ties++
			}
			s := -1.0
			if seen < 0 {
				s = 1
			}
			in = append(in, lik{s, size / float64(split), r})
			o.sides = append(o.sides, s)
		}
		g -= size
		pr += size
	}
	add(r)
	was := whole()
	o.least = 9
	for pr < g {
		size := r * g
		part := size / g // доля, на которую убывает Г
		for i := range in {
			in[i].off += part * (1 - in[i].off/stop)
		}
		add(size)
		now := whole()
		if now == was {
			o.still++
		}
		if (now > 0) != (was > 0) {
			o.cross++
		}
		o.least = math.Min(o.least, math.Abs(now-was)/(r*r))
		if pr > 0.25 {
			o.most = math.Max(o.most, math.Abs(now)/r)
		}
		was = now
	}
	all := 0.0
	for _, l := range in {
		all += l.size
		switch {
		case l.off <= 0.1:
			o.near += l.size
		case l.side > 0:
			o.up += l.size
		default:
			o.down += l.size
		}
	}
	o.up, o.down, o.near, o.end, o.n = o.up/all, o.down/all, o.near/all, whole()/r, len(in)
	return
}

func main() {
	fmt.Println("МАТЕРИЯ: сколько полного качания проходит до порога")
	for _, b := range []float64{0.1, 0.3, 0.5, 0.7, 0.9} {
		for _, r := range append(razs, 1e-4, 1e-6) {
			f := full(b, r)
			n0, w0 := matter(b, r, false)
			n1, w1 := matter(b, r, true)
			fmt.Printf("  перевес %.1f Раз %-6g качание %.2f/Раз | было: %.2f/Раз, доля %.2f, поворотов %d, качаний %d | стало: %.2f/Раз, доля %.3f, поворотов %d; взято %.3f; не меньше прежнего %d; актов, где Пр растёт не быстрее основы, %d из %d\n",
				b, r, float64(f)*r, float64(n0)*r, float64(n0)/float64(f), w0.turns, w0.rounds,
				float64(n1)*r, float64(n1)/float64(f), w1.turns, w1.taken, w1.bigger, w1.slower, n1)
		}
	}
	fmt.Println("ЗЕРКАЛО")
	for _, b := range []float64{0.1, 0.3, 0.5, 0.7, 0.9} {
		for _, r := range razs {
			fmt.Printf("  перевес %.1f Раз %-6g", b, r)
			for _, rule := range []string{"Пр", "до", "после"} {
				n, t, big, own, had := mirror(b, r, rule)
				fmt.Printf(" | от %s: актов %d (%.2f/Раз), смен «сжал — отпустил» %d, Пр %.3f, взято %.3f, не меньше прежнего %d", rule, n, float64(n)*r, t, own, had, big)
			}
			fmt.Println()
		}
	}
	fmt.Println("ПРОСТРАНСТВО: картина в долях Пр")
	show := func(name string, r float64, o picture) {
		fmt.Printf("  %s Раз %-6g: к П %.3f, к З %.3f, у равенства %.3f; целое в конце %+.3f Раза, наибольшее %.3f Раза (%.4f оси); различий %d, целое перешло равенство %d, стояло %d, наименьший ход %.2g Раза·Раз, ничьих %d\n",
			name, r, o.up, o.down, o.near, o.end, o.most, o.most*r, o.n, o.cross, o.still, o.least, o.ties)
	}
	for _, stop := range []float64{0.5, 1.0 / 3} {
		for _, r := range razs {
			for _, split := range []int{1, 2} {
				show(fmt.Sprintf("остановка %.2f, на %d,", stop, split), r, space(r, stop, 0.4, split, 1, 0, 0))
			}
		}
	}
	fmt.Println(" переворот смещения основания")
	for _, r := range razs {
		a, b := space(r, 0.5, 0.4, 1, 1, 0, 0), space(r, 0.5, -0.4, 1, 1, 0, 0)
		same := 0
		for i := range a.sides {
			if a.sides[i] == b.sides[i] {
				same++
			}
		}
		fmt.Printf("  Раз %-6g: не перевернулось %d из %d; %.3f/%.3f/%.3f → %.3f/%.3f/%.3f\n", r, same, len(a.sides), a.up, a.down, a.near, b.up, b.down, b.near)
	}
	fmt.Println(" одновременные: по актам")
	for _, k := range []int{2, 4, 8} {
		for _, r := range razs {
			show(fmt.Sprintf("по %d,", k), r, space(r, 0.5, 0.4, 1, k, 0, 0))
		}
	}
	fmt.Println(" одновременные: пока Г не убыла в столько-то")
	for _, f := range []float64{1.05, 1.1, 1.25, 1.5, 1e9} {
		for _, r := range razs {
			show(fmt.Sprintf("Г в %.4g,", f), r, space(r, 0.5, 0.4, 1, 0, f, 0))
		}
	}
	fmt.Println(" одновременные: пока Пр не вырос в столько-то")
	for _, f := range []float64{1.1, 1.25, 1.5, 2} {
		for _, r := range razs {
			show(fmt.Sprintf("Пр в %.4g,", f), r, space(r, 0.5, 0.4, 1, 0, 0, f))
		}
	}
}
