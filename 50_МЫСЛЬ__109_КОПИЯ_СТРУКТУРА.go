// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__109_КОПИЯ_СТРУКТУРА.go — блок 21 почты: другая мера лада и сходство структур. Условия и числа — `50_МЫСЛЬ__99_ОТЧЁТ_НОЧЬ_3.md`, блок 21.
// Собирается вместе с `39`–`107`. Ключ -lad — буквы: р — сила возврата в целых оборотах вернувшихся; в — вес голоса есть сам отход, не квадрат; с — склад.
//
//	-mode "мера 21"       сверка меры: ряд простых отношений, быстрый счёт против прямого
//	-mode "структура"     различает ли мерка (21.2, п. 1)
//	-mode "запись 21"     читается ли порядок касаний по структуре (п. 3); п. 2 — в -mode "два места"
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
	"sync"
)

var lad21 = flag.String("lad", "", "`109`: поправки к мере лада — буквы р, в, с; пусто — как в ядре")

func init() {
	modes["мера 21"] = check21
	modes["структура"] = tell21
	modes["запись 21"] = wrote21
}

var even21 = flag.Bool("even", false, "`109`, запись 21: смотреть все прогоны сцены в один и тот же акт, а не каждый — вскоре после своих родов")

func lad(c string) bool { return strings.Contains(*lad21, c) }

// weigh21 — вес голоса по квадрату его отхода.
func weigh21(e float64) float64 {
	if lad("в") {
		return math.Sqrt(e)
	}
	return e
}

// ─── склад двух кругов, с памятью ───

const small21 = 60 // [Г, счёт] круг — в стольких точках

var draws21, folds21 sync.Map

func small(s *sab) *[small21]float64 {
	key := &s.self[0]
	if d, ok := draws21.Load(key); ok {
		return d.(*[small21]float64)
	}
	var a [small21]float64
	for i, x := range drawn(s) {
		a[i*small21/turnGrid] += x * small21 / turnGrid
	}
	sq := 0.0
	for _, x := range a {
		sq += x * x / small21
	}
	for i := range a {
		a[i] /= math.Sqrt(sq)
	}
	draws21.Store(key, &a)
	return &a
}

type two21 struct{ a, b *float64 }

func fold21(a, b *sab) float64 {
	a.curve()
	b.curve()
	k := two21{&a.self[0], &b.self[0]}
	if k.a == k.b {
		return 1
	}
	if x, ok := folds21.Load(k); ok {
		return x.(float64)
	}
	x, y, best := small(a), small(b), 0.0
	for d := range small21 {
		t := 0.0
		for i := range x {
			t += x[i] * y[(i+d)%small21]
		}
		best = max(best, t/small21)
	}
	folds21.Store(k, best)
	folds21.Store(two21{k.b, k.a}, best)
	return best
}

// ─── мера ───

// number21 — число каждого при ключах «р» и «с»; без них — то же, что ownNumber (сверка — -mode "мера 21").
func number21(rs []*sab, e []float64, quick bool) []float64 {
	mean21, fold := lad("р"), lad("с")
	n := len(rs)
	mid, all, lo, hi := 0.0, 0.0, math.Inf(1), 0.0
	order := make([]int, n)
	for j, r := range rs {
		mid += r.tempo / float64(n)
		all += e[j]
		lo, hi = min(lo, r.tempo), max(hi, r.tempo)
		order[j] = j
	}
	sort.Slice(order, func(a, b int) bool { return e[order[a]] > e[order[b]] })
	p, on := make([]float64, n), make([]float64, n)
	over := func(s float64) float64 { // сила возврата не больше
		if mean21 {
			return 1 / max(1, s*lo-.5) // у самого медленного из вернувшихся — не меньше стольких целых
		}
		return 1 / (s * mid)
	}
	if quick && mean21 && !fold { // `119`: тот же перебор, но возврат бросается, как только видно, что ничьего числа он не поднимет
		open := append([]int(nil), order...) // чьё число ещё может вырасти
		for k := 1.0; k < 2000 && len(open) > 0; k++ {
			most, still := over(k/hi), open[:0]
			for _, j := range open {
				if p[j] < most {
					still = append(still, j)
				}
			}
			open = still
			for i := range rs {
				rest, s := all-e[i], k/rs[i].tempo
				top := over(s)
				if rest <= 0 {
					continue
				}
				lie := func(j int) (y, m float64) {
					t := s * rs[j].tempo
					m = math.Round(t + 1e-9)
					if m == 0 || m == k && !(abs(t-k) < k*rs[j].same) {
						return 0, 0
					}
					return rs[j].lies(t), m
				}
				need := math.Inf(1) // какое v нужно, чтобы хоть чьё-то число выросло
				for _, j := range open {
					if p[j] >= top {
						continue
					}
					if j == i {
						need = min(need, p[j])
					} else if y, _ := lie(j); y > 0 {
						need = min(need, p[j]/y)
					}
				}
				if need >= top {
					continue
				}
				x, left, turns, back := 0.0, rest, k, 1.0
				skip := false
				for _, j := range order {
					if j == i {
						continue
					}
					if (x+left)/rest*top <= need {
						skip = true
						break
					}
					left -= e[j]
					y, m := lie(j)
					if on[j] = y; y > 0 {
						turns, back = turns+m, back+1
					}
					x += e[j] * y
				}
				if skip || x <= 0 {
					continue
				}
				on[i] = 1
				v := x / rest * back / turns
				for j := range p {
					p[j] = max(p[j], v*on[j])
				}
			}
		}
		return p
	}
	for i := range rs {
		rest := all - e[i]
		if rest <= 0 {
			continue
		}
		for k := 1.0; k < 2000; k++ {
			s := k / rs[i].tempo
			top, low := over(s), math.Inf(1)
			for _, x := range p {
				low = min(low, x)
			}
			if quick && low >= top {
				break
			}
			x, left, turns, back := 0.0, rest, k, 1.0
			skip := false
			for _, j := range order {
				if j == i {
					continue
				}
				if quick && (x+left)/rest*top <= low {
					skip = true
					break
				}
				left -= e[j]
				on[j] = 0
				t := s * rs[j].tempo
				m := math.Round(t + 1e-9)
				if m == 0 || m == k && !(abs(t-k) < k*rs[j].same) {
					continue
				}
				y := rs[j].lies(t)
				if y > 0 { // обороты — у вернувшихся; кто лёг против, вычитается (блок 26; прежде при «р» он выпадал совсем)
					turns, back = turns+m, back+1
				}
				if fold {
					y *= fold21(rs[i], rs[j])
				}
				on[j] = y
				x += e[j] * y
			}
			if skip || x <= 0 {
				continue
			}
			v := x / rest
			if mean21 {
				v *= back / turns
			} else {
				v /= s * mid
			}
			on[i] = 1
			for j := range p {
				p[j] = max(p[j], v*on[j])
			}
		}
	}
	return p
}

// check21 — ряд простых отношений на одинаковых кругах и сверка быстрого счёта с прямым.
func check21(out *bufio.Writer, c cfg) {
	k, _ := cfg18(base18(c, .034), "в + все")
	k.acts = int(5 / k.raz)
	w := newWorld(k)
	w.run()
	var all []*sab
	for _, s := range w.kids {
		if s.on > 0 && s.tempo > 0 {
			s.curve()
			all = append(all, s)
		}
	}
	r := rand.New(rand.NewSource(1))
	was := *lad21
	defer func() { *lad21 = was }()
	for _, l := range []string{"", "р", "с", "рс"} {
		*lad21 = l
		fmt.Fprintf(out, "«%s»: ", l)
		for _, q := range [][2]float64{{100, 101}, {1, 2}, {2, 3}, {3, 4}, {1, 20}} {
			a, b := *all[0], *all[0]
			a.tempo, b.tempo = q[0]/1000, q[1]/1000
			p := number21([]*sab{&a, &b}, []float64{1, 1}, true)
			fmt.Fprintf(out, "%v:%v — %.4f / %.4f; ", q[0], q[1], p[0], p[1])
		}
		worst, top := 0.0, 0.0
		for range 60 {
			n := 2 + r.Intn(9)
			rs, e := []*sab{}, []float64{}
			for _, i := range r.Perm(len(all))[:n] {
				rs, e = append(rs, all[i]), append(e, math.Pow(r.Float64(), 3))
			}
			p, q := number21(rs, e, true), number21(rs, e, false)
			if l == "" {
				q = ownNumber(rs, e, true)
			}
			for j := range p {
				worst, top = max(worst, abs(p[j]-q[j])), max(top, p[j])
			}
		}
		fmt.Fprintf(out, "кругов %d; быстрый против прямого %.2g; наибольшее %.4f\n", len(all), worst, top)
	}
}

// ─── структура ───

// voice21 — круг внутри X: темп — в темпах X, вес — в мере X.
type voice21 struct {
	s *sab
	e float64
	c bool // это новорождённый (-mode "запись 21")

	raw, own, when float64 // темп его и темп X, как есть; акт, в который смотрим
}

// sift21 — сходство по одному из слагаемых мерки; проверка, что именно несёт запись.
func sift21(how string, a, b []voice21) float64 {
	if how == "" {
		return cross21(a, b)
	}
	if how == "темп матери" {
		return a[0].own * b[0].own
	}
	if how == "акт родов" {
		return a[0].when * b[0].when
	}
	t := 0.0
	for _, x := range a {
		for _, y := range b {
			z := x.e * y.e
			if how == "темпы без темпа матери" || how == "темпы" {
				u, v := *x.s, *y.s
				if how != "темпы" {
					u.tempo, v.tempo = x.raw, y.raw
				}
				p := ownNumber([]*sab{&u, &v}, []float64{1, 1}, true)
				z *= max(p[0], p[1])
			}
			if how == "склад" || how == "темпы без темпа матери" {
				z *= fold21(x.s, y.s)
			}
			t += z
		}
	}
	return t
}

func struct21(w *world, x *sab, child string) (vs []voice21) {
	if x == nil || x.tempo <= 0 {
		return
	}
	for _, k := range w.kids {
		if k.on == 0 || k.tempo == 0 || k.gone {
			continue
		}
		size, m := k.size, k.up
		for ; m != nil && m != x; m = m.up {
			size *= m.size
		}
		if m != x {
			continue
		}
		k.curve()
		t := *k
		t.tempo /= x.tempo
		vs = append(vs, voice21{&t, size * (1 - k.had()) * k.fade * math.Sqrt(k.self0), child != "" && strings.HasPrefix(k.path+"/", child+"/"), k.tempo, x.tempo, float64(w.act)})
	}
	return
}

func cross21(a, b []voice21) float64 {
	t := 0.0
	for _, x := range a {
		for _, y := range b {
			p := ownNumber([]*sab{x.s, y.s}, []float64{1, 1}, true)
			t += x.e * y.e * max(p[0], p[1]) * fold21(x.s, y.s)
		}
	}
	return t
}

func alike21(a, b []voice21) float64 {
	x := cross21(a, a) * cross21(b, b)
	if x <= 0 {
		return math.NaN()
	}
	return cross21(a, b) / math.Sqrt(x)
}

func tell21(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		k, _ := cfg18(base18(c, raz), "в + все")
		w := newWorld(k)
		w.run()
		var ms [][]voice21
		inside := 0
		for _, s := range w.kids {
			if s.on > 0 && s.tempo > 0 {
				if vs := struct21(w, s, ""); len(vs) >= 2 {
					ms = append(ms, vs)
					inside += len(vs)
				}
			}
		}
		n := len(ms)
		sim := make([][]float64, n)
		for i := range sim {
			sim[i] = make([]float64, n)
		}
		parallel(n, func(i int) {
			for j := i + 1; j < n; j++ {
				sim[i][j] = alike21(ms[i], ms[j])
			}
		})
		var xs, best []float64
		for i := range n {
			b := 0.0
			for j := range n {
				if j > i {
					xs = append(xs, sim[i][j])
				} else {
					sim[i][j] = sim[j][i]
				}
			}
			at := rand.New(rand.NewSource(int64(i))).Perm(n)
			seen := 0
			for _, j := range at {
				if j != i && seen < 20 {
					b = max(b, sim[i][j])
					seen++
				}
			}
			best = append(best, b)
		}
		sort.Float64s(xs)
		sort.Float64s(best)
		if len(xs) == 0 {
			continue
		}
		q := func(x []float64, f float64) float64 { return x[int(f*float64(len(x)-1))] }
		fmt.Fprintf(out, "Раз %v: акт %d, матерей %d, кругов внутри в среднем %.1f; любые двое — середина %.3f, десятая доля снизу %.3f и сверху %.3f, наибольшее %.3f; лучший из двадцати — середина %.3f\n",
			raz, w.act, n, float64(inside)/float64(n), q(xs, .5), q(xs, .1), q(xs, .9), xs[len(xs)-1], q(best, .5))
		out.Flush()
	}
}

// wrote21 — та же проба, что 19.2, но порядок касаний угадывается по структуре матери после родов: ближайшая к середине той же метки у других матерей.
// Всё — против двойника без касаний, как в 19.2; расстояния — через ту же мерку сходства.
func wrote21(out *bufio.Writer, c cfg) {
	marks := []string{"", "ППЗЗ", "ПЗПЗ", "ПЗЗП", "ЗППЗ", "ЗПЗП", "ЗЗПП"}
	for _, raz := range razs18(c) {
		k := base18(c, raz)
		ls := lives18(k, "в + все", 2)
		type scene struct {
			path     string
			n        int
			from, to int
		}
		var scenes []scene
		for _, p := range paths18(ls) {
			l := ls[p]
			for n := 1; n+1 < len(l.act); n++ {
				if l.act[n+1]-l.act[n] >= int(.34/raz) && l.act[n+1]+int(.3/raz) < k.acts {
					scenes = append(scenes, scene{p, n + 2, l.act[n], l.act[n+1]})
					break
				}
			}
		}
		found := len(scenes)
		scenes = some18(scenes, *scenes18)
		at := map[int]bool{}
		for _, s := range scenes {
			at[s.from] = true
		}
		ws := forks(k, "в + все", at)
		run := func(sc scene, mark string) (vs []voice21) {
			q, _ := cfg18(k, "в + все")
			q.acts = sc.to + soon + 2
			if *even21 {
				q.acts += int(.1 / raz)
			}
			child := fmt.Sprintf("%s/%d+1", sc.path, sc.n)
			sides, failed := []rune(mark), false
			q.each = func(w *world) {
				for i, s := range sides {
					if w.act == sc.from+int(math.Round(float64(sc.to-sc.from)*float64(i+1)/5)) {
						x := raz
						if s == 'З' {
							x = -x
						}
						failed = failed || !touch18(w, sc.path, x)
					}
				}
				if vs == nil && (!*even21 || w.act == q.acts-1) {
					if s := w.find(child); s != nil && s.on > 0 && s.tempo > 0 {
						vs = struct21(w, w.find(sc.path), child)
					}
				}
			}
			ws[sc.from].clone(q).run()
			if failed || len(vs) < 2 {
				return nil
			}
			return
		}
		all := make([][7][]voice21, len(scenes))
		parallel(len(scenes), func(i int) {
			for j, m := range marks {
				if all[i][j] = run(scenes[i], m); all[i][j] == nil {
					all[i][0] = nil
					return
				}
			}
		})
		var good [][7][]voice21
		inside := 0
		for _, r := range all {
			if r[0] != nil {
				good = append(good, r)
				inside += len(r[0])
			}
		}
		fmt.Fprintf(out, "Раз %v: матерей %d из %d взятых, найдено %d, кругов внутри в среднем %.1f; случайно — 0.167\n", raz, len(good), len(scenes), found, float64(inside)/float64(max(1, len(good))))
		names := []string{"вся структура", "без новорождённого", "один новорождённый"}
		hows := []string{"", "", ""}
		for _, h := range []string{"темп матери", "темпы без темпа матери", "темпы", "склад", "веса", "акт родов"} {
			names, hows = append(names, "без новорождённого, только: "+h), append(hows, h)
		}
		for part, name := range names {
			how := hows[part]
			part := min(part, 3)
			if part == 3 {
				part = 1
			}
			cross21 := func(a, b []voice21) float64 { return sift21(how, a, b) }
			n := 0
			var use [][7][]voice21
			for _, g := range good {
				var r [7][]voice21
				ok := true
				for j := range g {
					for _, v := range g[j] {
						if part == 0 || (part == 2) == v.c {
							r[j] = append(r[j], v)
						}
					}
					ok = ok && len(r[j]) > 0
				}
				if ok {
					use = append(use, r)
					n++
				}
			}
			if n < 3 {
				fmt.Fprintf(out, "  %s: матерей %d — мало\n", name, n)
				continue
			}
			N := 7 * n
			S, self := make([][]float64, N), make([]float64, N)
			parallel(N, func(i int) {
				if self[i] = 1; how != "темп матери" && how != "веса" && how != "акт родов" { // это сами числа, а не сходства: делить не на что
					self[i] = math.Sqrt(cross21(use[i/7][i%7], use[i/7][i%7]))
				}
			})
			for i := range S {
				S[i] = make([]float64, N)
			}
			parallel(N, func(i int) {
				for j := i; j < N; j++ {
					S[i][j] = cross21(use[i/7][i%7], use[j/7][j%7]) / self[i] / self[j]
				}
			})
			for i := range S {
				for j := range i {
					S[i][j] = S[j][i]
				}
			}
			D := func(a, i, b, j int) float64 { // оба — против своих двойников
				return S[7*a+i][7*b+j] - S[7*a][7*b+j] - S[7*a+i][7*b] + S[7*a][7*b]
			}
			var hit, moved []float64
			for a := range n {
				var own [7]float64 // длина середины метки, без этой матери
				for m := 1; m < 7; m++ {
					for b := range n {
						for d := range n {
							if b != a && d != a {
								own[m] += D(b, m, d, m) / float64((n-1)*(n-1))
							}
						}
					}
				}
				h := 0.0
				for j := 1; j < 7; j++ {
					best, near := -1, math.Inf(1)
					for m := 1; m < 7; m++ {
						x := own[m]
						for b := range n {
							if b != a {
								x -= 2 * D(a, j, b, m) / float64(n-1)
							}
						}
						if x < near {
							best, near = m, x
						}
					}
					if best == j {
						h += 1. / 6
					}
					moved = append(moved, 1-S[7*a+j][7*a])
				}
				hit = append(hit, h)
			}
			m, sd := mean(hit)
			se := sd / math.Sqrt(float64(n))
			mv, _ := mean(moved)
			fmt.Fprintf(out, "  %s: матерей %d, угадано %.3f ± %.3f (%+.1f погрешности сверх случайного); отличие от двойника %.4f\n", name, n, m, se, (m-1./6)/se, mv)
		}
		out.Flush()
	}
}

func init() { modes["лучший один"] = alone21 }

// alone21 — если бы каждый слышал одного, с кем в самом глубоком ладу (блок 21, п. 3): середина такого числа рядом с нынешним, по мере роста Навы.
func alone21(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		k, b := cfg18(base18(c, raz), "в + все")
		k.each = func(w *world) {
			if w.act%max(1, k.acts/8) != 0 {
				return
			}
			var all []*sab
			for _, s := range w.kids {
				if s.on > 0 && s.tempo > 0 {
					s.curve()
					all = append(all, s)
				}
			}
			if len(all) < 2 {
				return
			}
			now := map[*sab]float64{}
			for _, h := range b.now {
				for _, v := range h.vs {
					now[v.s] = max(now[v.s], v.num)
				}
			}
			best, is := make([]float64, len(all)), []float64{}
			parallel(len(all), func(i int) {
				for j := range all {
					if j != i {
						best[i] = max(best[i], ownNumber([]*sab{all[i], all[j]}, []float64{1, 1}, true)[0])
					}
				}
			})
			for _, s := range all {
				is = append(is, now[s])
			}
			sort.Float64s(best)
			sort.Float64s(is)
			n := len(all)
			fmt.Fprintf(out, "Раз %v, акт %d, материй %d: лучший один — середина %.3f, наименьшее %.3f; нынешнее — середина %.3f, от %.3f до %.3f\n", raz, w.act, n, best[n/2], best[0], is[n/2], is[0], is[n-1])
		}
		newWorld(k).run()
		out.Flush()
	}
}
