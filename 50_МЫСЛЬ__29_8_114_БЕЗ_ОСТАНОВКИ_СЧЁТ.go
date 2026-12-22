// 50_МЫСЛЬ__29_8_114_БЕЗ_ОСТАНОВКИ_СЧЁТ.go — черновик к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.114. Не ядро и без ядра.
//
//	go run 50_МЫСЛЬ__29_8_114_БЕЗ_ОСТАНОВКИ_СЧЁТ.go
//
// Правила: новое — Раз от Г (8.111), у зеркала — от всей глубины, Г до убыли (8.113); взятое — доля от неё же (8.94), поэтому новое
// уменьшает обе её части; камень платит за волну (8.104). Чужих кругов, следа и ответа Поля нет. Целое у каждого — 1.
//
// [Г] Форма ухода: Раз от остатка до края. В счёте пространства отклонение доли растёт от убыли Г; «остановки» больше нет, вместо неё
// охрана: ближе Раза к краю — остановиться. Плата зеркала — Раз от камня, как соседу через одну границу.
package main

import (
	"fmt"
	"math"
	"sort"
)

var razs = []float64{0.1, 0.034, 0.01, 0.0034}
var births = []float64{0.1, 0.3, 0.5, 0.7, 0.9}

// ─── зеркало ───

type glass struct {
	acts, bigger                      int
	own, taken, paid, worst           float64
	shareMin, shareMax, sum, homeMove float64
	end                               string
}

// mirror: q — П до снятия взятого, b — перевес при рождении.
func mirror(b, r float64) (o glass) {
	own, paid := r, 0.0
	base := (1 - b) / 2
	q := base
	had := b * (1 - own)
	home := func() float64 { return base - (b*(1-own)-paid)/2 }
	first := home()
	o.shareMin, o.shareMax = b, b
	last := own
	o.end = "порог"
	if own >= 1-own-had {
		o.end = "родилось за порогом"
	}
	for own < 1-own-had {
		o.acts++
		if q-had/2 < home() {
			q += r * q
		} else {
			q -= r * (0.5 - (q - had/2))
		}
		if q < r {
			o.end = "схлопнулось"
			break
		}
		share := 1 - 2*q
		o.shareMin, o.shareMax = math.Min(o.shareMin, share), math.Max(o.shareMax, share)
		x := share*(1-own) - paid - had
		had += x
		gave := r * math.Abs(x)
		paid += gave
		had -= gave
		if had <= 0 {
			o.end = "уплатило всё взятое"
			break
		}
		o.worst = math.Max(o.worst, paid/(had+paid))
		add := r * (1 - own) // от всей глубины; из Г уходит (1 − share), из ушедшего в З — share
		had -= share * add
		own += add
		if add >= last {
			o.bigger++
		}
		last = add
	}
	o.own, o.taken, o.paid, o.homeMove = own, had, paid, home()-first
	return
}

// ─── материя (как в 8.113, форма «остаток»; stay — без ухода и возврата, перевес стоит) ───

func matter(b, r float64, stay bool) (acts int, end float64) {
	own, e := r, b*r
	q := (1 + b - e) / 2
	base, out := q, true
	for own+e < 1-own {
		acts++
		dp := 2*q - 1
		fwd, back := q+r*(1-dp-e)/2, q-r*dp/2
		switch {
		case stay:
		case out:
			if z := 1 - fwd - e/2; z < r || z < fwd-base {
				q, out = back, false
			} else {
				q = fwd
			}
		case 2*back-1 < r || back-0.5 < base-back:
			q, out = fwd, true
		default:
			q = back
		}
		d := 2*q - 1 + e
		if stay {
			d = b
		}
		x := d*own - e
		q -= x / 2
		e += x
		own += r * (1 - own)
	}
	if stay {
		return acts, b
	}
	return acts, 2*q - 1 + e
}

// ─── пространство ───

type lik struct{ side, size, off float64 }

type picture struct {
	up, down, near, end, most, earliest, latest, crowd float64
	n, cross, same, still                              int
	sides                                              []float64
	edge                                               bool
}

func space(r, stop, start float64, split int, fall float64, all bool, form string) (o picture) {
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
	seen, fromG := whole(), g
	add := func(size float64) {
		if fall > 0 && fromG >= g*fall {
			seen, fromG = whole(), g
		}
		for range split {
			if fall == 0 && !all {
				seen = whole()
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
	for pr < g {
		part := r // Г убывает на Раз от себя
		for i := range in {
			x := 1 - in[i].off // остаток до края
			switch {
			case stop > 0:
				in[i].off += part * (1 - in[i].off/stop)
			case form == "круче":
				in[i].off += part * x * x
			case form == "положе":
				in[i].off += part * (2*x - x*x)
			default:
				in[i].off += part * x
			}
			if 1-in[i].off < r {
				o.edge = true
				return
			}
		}
		add(r * g)
		now := whole()
		if math.Abs(now-was) < 1e-6*r*r { // стоит: ход мельче миллионной доли обычного
			o.still++
		}
		if (now > 0) != (was > 0) {
			o.cross++
		}
		if pr > 0.25 {
			o.most = math.Max(o.most, math.Abs(now)/r)
		}
		was = now
	}
	total := 0.0
	for _, l := range in {
		total += l.size
		switch {
		case l.off <= 0.1:
			o.near += l.size
		case l.side > 0:
			o.up += l.size
		default:
			o.down += l.size
		}
	}
	o.up, o.down, o.near, o.end, o.n = o.up/total, o.down/total, o.near/total, whole(), len(in)
	o.earliest, o.latest = in[0].off, in[len(in)-1].off
	// теснота: наибольшая доля Пр, лежащая в полосе перевеса шириной 0,05 на одной стороне
	for _, side := range []float64{1, -1} {
		var s []lik
		for _, l := range in {
			if l.side == side {
				s = append(s, l)
			}
		}
		sort.Slice(s, func(i, j int) bool { return s[i].off < s[j].off })
		j, sum := 0, 0.0
		for i := range s {
			if i > 0 && s[i].off == s[i-1].off {
				o.same++
			}
			sum += s[i].size
			for s[i].off-s[j].off > 0.05 {
				sum -= s[j].size
				j++
			}
			o.crowd = math.Max(o.crowd, sum/total)
		}
	}
	return
}

func main() {
	fmt.Println("ЗЕРКАЛО: новое от всей глубины")
	for _, b := range births {
		for _, r := range razs {
			m := mirror(b, r)
			fmt.Printf("  перевес %.1f Раз %-6g: %s; путь %.3f/Раз; Пр %.4f, взято %.4f, уплачено %.5f (наибольшее отношение %.4f); доля ходила %.4f–%.4f; место сдвинулось %+.4f; новое не меньше прежнего %d\n",
				b, r, m.end, float64(m.acts)*r, m.own, m.taken, m.paid, m.worst, m.shareMin, m.shareMax, m.homeMove, m.bigger)
		}
	}
	fmt.Println(" самые слабые перевесы, в Разах")
	for _, k := range []float64{1.01, 1.5, 2, 3, 5} {
		for _, r := range []float64{0.034, 0.01, 0.0034, 0.0001} {
			m := mirror(k*r, r)
			fmt.Printf("  перевес %.2f Раза, Раз %-6g: %s; акт %d; наибольшее уплачено к взятому %.4f\n", k, r, m.end, m.acts, m.worst)
		}
	}
	fmt.Println(" самые сильные: с какого перевеса рождается за порогом; П при этом в Разах")
	for _, r := range razs {
		b := (1 - 2*r) / (1 - r)
		fmt.Printf("  Раз %-6g: перевес %.4f, П %.3f Раза; чуть меньше — %s, на нём — %s\n", r, b, (1-b)/2/r, mirror(b-0.02*r, r).end, mirror(b+1e-9, r).end)
	}

	fmt.Println("КТО РАНЬШЕ при том же перевесе рождения: путь до порога на Раз")
	for _, b := range []float64{0.05, 0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.9} {
		fmt.Printf("  перевес %.2f:", b)
		for _, r := range append(razs, 1e-4) {
			s, _ := matter(b, r, true)
			w, _ := matter(b, r, false)
			m := mirror(b, r)
			if m.end != "порог" || b < r {
				fmt.Printf(" | Раз %g: зеркало порога не достигает или ближе Раза к равенству", r)
				continue
			}
			fmt.Printf(" | Раз %g: материя стоит %.3f, уходит %.3f, зеркало %.3f", r, float64(s)*r, float64(w)*r, float64(m.acts)*r)
		}
		fmt.Println()
	}
	for _, r := range []float64{0.01, 0.0034, 1e-4, 1e-5} {
		b := 0.05
		for ; b < 0.9; b += 0.005 {
			if w, _ := matter(b, r, false); mirror(b, r).acts < w {
				break
			}
		}
		fmt.Printf("  Раз %g: зеркало раньше уходящей материи начиная с перевеса %.3f\n", r, b)
	}

	fmt.Println("ДВЕ МАТЕРИИ: разница перевесов у порога, делённая на разницу при рождении")
	for _, p := range [][2]float64{{0.1, 0.9}, {0.2, 0.6}, {0.1, 0.2}, {0.3, 0.4}, {0.3, 0.31}} {
		fmt.Printf("  %.2f и %.2f:", p[0], p[1])
		for _, r := range append(razs, 1e-4, 1e-5) {
			_, a := matter(p[0], r, false)
			_, b := matter(p[1], r, false)
			fmt.Printf(" | %g: %.3f и %.3f, осталось %.2f", r, a, b, (b-a)/(p[1]-p[0]))
		}
		fmt.Println()
	}

	fmt.Println("ПРОСТРАНСТВО")
	show := func(name string, r float64, o picture) {
		if o.edge {
			fmt.Printf("  %s Раз %-6g: ОХРАНА — подошло к краю\n", name, r)
			return
		}
		fmt.Printf("  %s Раз %-6g: к П %.3f, к З %.3f, у равенства %.3f; перевес от %.4f (последнее) до %.4f (первое); теснота %.3f; одинаковых %d из %d; целое в конце %+.4f оси, наибольшее %.4f; переходов %d, стояло %d\n",
			name, r, o.up, o.down, o.near, o.latest, o.earliest, o.crowd, o.same, o.n, o.end, o.most*r, o.cross, o.still)
	}
	for _, r := range append(razs, 0.0005) {
		show("без остановки,", r, space(r, 0, 0.4, 1, 0, false, ""))
		show("  на два,", r, space(r, 0, 0.4, 2, 0, false, ""))
		show("  круче, x²,", r, space(r, 0, 0.4, 1, 0, false, "круче"))
		show("  положе, 2x−x²,", r, space(r, 0, 0.4, 1, 0, false, "положе"))
		show("  было ½,", r, space(r, 0.5, 0.4, 1, 0, false, ""))
		show("  было ⅓,", r, space(r, 1.0/3, 0.4, 1, 0, false, ""))
	}
	for _, r := range razs {
		a, b := space(r, 0, 0.4, 1, 0, false, ""), space(r, 0, -0.4, 1, 0, false, "")
		same := 0
		for i := range a.sides {
			if a.sides[i] == b.sides[i] {
				same++
			}
		}
		fmt.Printf("  переворот, Раз %-6g: не перевернулось %d из %d\n", r, same, len(a.sides))
	}
	for _, f := range []float64{1.1, 1.5} {
		for _, r := range razs {
			show(fmt.Sprintf("одновременные, пока Г в %.1f,", f), r, space(r, 0, 0.4, 1, f, false, ""))
		}
	}
	for _, r := range razs {
		show("все одновременно,", r, space(r, 0, 0.4, 1, 0, true, ""))
	}
}
