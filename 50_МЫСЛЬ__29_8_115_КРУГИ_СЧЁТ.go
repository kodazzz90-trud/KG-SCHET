// 50_МЫСЛЬ__29_8_115_КРУГИ_СЧЁТ.go — черновик к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.114–8.115. Не ядро: правил не меняет.
//
//	KG_RAZ=0.01 go run 50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go 50_МЫСЛЬ__29_8_115_КРУГИ_СЧЁТ.go
//
// Из нынешнего ядра берётся одно: сколько Пр приходило кругами к первому сабиту в каждом акте до его инверсии. Дальше счёт
// отдельный, по правилам 8.111–8.114: своё новое — Раз от Г, отклонение долей — Раз-форма «остаток до края», расхождение на Пр не влияет.
// Пришедшее берёт из той же Г. Три чтения, куда оно ложится:
//
//	"отдельно" — ещё одно новое различие, встаёт против смещения целого;
//	"вместе"   — одно новое на акт: своё и пришедшее одним размером;
//	"в прежние" — новых от него нет, прежние различия вырастают по величине.
//
// Не учтено: что сам сабит отдаёт кругам, ответ Поля, волна по П/З, свой шаг качания Г/Пр (8.79).
package main

import (
	"fmt"
	"math"
	"math/big"
	"os"
	"strconv"
)

func f64(x *big.Float) float64 { f, _ := x.Float64(); return f }

// waves — пришедшее кругами к первому сабиту по актам, от его рождения до инверсии.
func waves() (w []float64, kind string) {
	n := newNava()
	last := zero()
	for act := 1; act < 20000; act++ {
		s := n.levels[len(n.levels)-1].sabit
		if s != nil && len(n.kids) == 0 && s.got != nil {
			last = zero().Set(s.got)
		}
		err := n.live(act)
		now := n.levels[len(n.levels)-1].sabit
		if now != nil && s == now && now.got != nil {
			w = append(w, f64(zero().Sub(now.got, last)))
			kind = now.kind
		}
		if len(n.kids) > 0 {
			return
		}
		if err != nil {
			fmt.Println("ядро остановилось до рождения вложенных:", err)
			return
		}
	}
	return
}

type part struct {
	side, size, rest float64 // rest — остаток до края; перевес — 1 − rest
	own              bool
}

type result struct {
	acts, bigger, ownBigger, over, still, slow, short int
	came, top, up, down, near, most, spread           float64
	least                                             float64
}

func run(r float64, w []float64, how string, apart bool) (o result) {
	start := 0.4 * r // смещение основания [Г], как в 8.109–8.114
	in := []part{{-1, r, 1 - r, true}}
	g, pr, prev, prevOwn := 1-r, r, r, r
	whole := func() float64 {
		s := start
		for _, p := range in {
			s += p.side * p.size * (1 - p.rest)
		}
		return s
	}
	was := whole()
	o.least = math.Inf(1)
	put := func(size float64, own bool) {
		s := 1.0
		if whole() > 0 {
			s = -1
		}
		in = append(in, part{s, size, 1 - r, own})
		if size >= prev {
			o.bigger++
		}
		prev = size
	}
	for pr < g {
		c := 0.0
		if o.acts < len(w) {
			c = w[o.acts]
		} else if len(w) > 0 {
			o.short++
		}
		o.acts++
		own := r * g
		if own >= prevOwn {
			o.ownBigger++
		}
		prevOwn = own
		if c >= g {
			o.over++
		}
		o.top = math.Max(o.top, c/own)
		if apart {
			for i := range in {
				in[i].rest *= 1 - (own+c)/g
			}
		}
		switch {
		case how == "вместе":
			put(own+c, true)
		case c == 0:
			put(own, true)
		case how == "отдельно":
			put(own, true)
			put(c, false)
		default:
			for i := range in {
				in[i].size *= 1 + c/pr
			}
			put(own, true)
		}
		o.came += c
		g -= own + c
		pr += own + c
		now := whole()
		d := math.Abs(now - was)
		if d < 1e-6*r*r {
			o.still++
		}
		if d < 0.05*r*r { // почти стоит: ход мельче двадцатой доли Раза от Раза
			o.slow++
		}
		o.least = math.Min(o.least, d/(r*r))
		o.most = math.Max(o.most, math.Abs(now))
		was = now
	}
	lo, hi := math.Inf(1), 0.0
	for _, p := range in {
		switch {
		case 1-p.rest <= 0.1:
			o.near += p.size / pr
		case p.side > 0:
			o.up += p.size / pr
		default:
			o.down += p.size / pr
		}
		if p.own { // на сколько каждое своё сдвигает целое за акт — в отношении к другим своим
			lo, hi = math.Min(lo, p.size*p.rest), math.Max(hi, p.size*p.rest)
		}
	}
	o.came /= pr
	o.spread = hi / lo
	return
}

func init() {
	r := 0.01
	if f, err := strconv.ParseFloat(os.Getenv("KG_RAZ"), 64); err == nil && f > 0 && f < 1 {
		r = f
	}
	raz = num(r)
	w, kind := waves()
	lo, hi, sum := math.Inf(1), 0.0, 0.0
	for _, x := range w {
		lo, hi, sum = math.Min(lo, x), math.Max(hi, x), sum+x
	}
	fmt.Printf("Раз %g: первый сабит — %s; актов с кругами %d; пришло за акт от %.3g до %.3g Раза, в среднем %.3g Раза\n", r, kind, len(w), lo/r, hi/r, sum/float64(len(w))/r)
	a, b := run(r, w, "отдельно", true), run(r, w, "отдельно", false)
	fmt.Printf("  проверка 8.114: актов до порога с расхождением %d, без него %d\n", a.acts, b.acts)
	show := func(name string, o result) {
		fmt.Printf("  %s: актов %d (не хватило записи %d); пришедшее — %.4f всего Пр, к своему того же акта до %.4f; новое не меньше прежнего %d, среди своих %d; больше основания %d; к П %.3f, к З %.3f, у равенства %.3f; стояло %d, почти стояло %d, наименьший ход %.2g Раза·Раз; целое не дальше %.4f; сдвиг от своих: наибольший к наименьшему %.6f\n",
			name, o.acts, o.short, o.came, o.top, o.bigger, o.ownBigger, o.over, o.up, o.down, o.near, o.still, o.slow, o.least, o.most, o.spread)
	}
	if os.Getenv("KG_SMALL") != "" { // Разы мельче, чем посильно ядру: волна взята ровной, Раз от Раза, — как её дало ядро при 0,0034
		for _, s := range []float64{0.0034, 0.001, 0.0003, 0.0001} {
			flat := make([]float64, int(1/s))
			for i := range flat {
				flat[i] = s * s
			}
			for _, how := range []string{"отдельно", "вместе", "в прежние"} {
				show(fmt.Sprintf("ровная волна, Раз %g, %s", s, how), run(s, flat, how, true))
			}
		}
	}
	show("без кругов", run(r, nil, "отдельно", true))
	for _, how := range []string{"отдельно", "вместе", "в прежние"} {
		show(how, run(r, w, how, true))
	}
	os.Exit(0)
}
