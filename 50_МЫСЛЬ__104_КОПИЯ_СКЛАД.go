// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__104_КОПИЯ_СКЛАД.go — блок 18 почты, пп. 2 и 3. Хода не меняет, только мерит. Условия и числа — `50_МЫСЛЬ__99_ОТЧЁТ_НОЧЬ_3.md`, 18.2, 18.3.
// Собирается вместе с `39`–`103`; правила ядра сейчас — ключ -firm абвм.
//
//	-mode "склад"      п. 2: мать с ребёнком и бабка с внуком против чужих той же величины; ритм и склад — на одних ли указывают
//	-mode "движутся"   п. 3: повороты и полупериоды П − З у пространства и зеркала
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
)

func init() {
	modes["склад"] = fold18
	modes["движутся"] = moving18
}

const turnGrid = 240

// drawn — круг: отход места избытка от места Г при рождении, по долям оборота, делённый на свой размах (средний квадрат — целое).
func drawn(s *sab) []float64 {
	a, sq := make([]float64, turnGrid), 0.0
	t := *s
	for i := range a {
		t.phase = (float64(i) + .5) / turnGrid
		t.excess()
		a[i] = t.dy
		sq += a[i] * a[i] / turnGrid
	}
	for i := range a {
		a[i] /= math.Sqrt(sq)
	}
	return a
}

// fits18 — насколько один круг ложится на другой при лучшем повороте: 1 — точно.
func fits18(a, b []float64) float64 {
	best := -1.0
	for d := range turnGrid {
		x := 0.0
		for i := range a {
			x += a[i] * b[(i+d)%turnGrid]
		}
		best = max(best, x/turnGrid)
	}
	return best
}

// pair18 — три числа для двоих: нынешнее (8.153, 8.164, поровну весом); склад; рознь отношений Г к Пр и П к З.
func pair18(a, b *sab, draw map[*sab][]float64) [4]float64 {
	of := func(s *sab) []float64 {
		if draw[s] == nil {
			s.curve()
			draw[s] = drawn(s)
		}
		return draw[s]
	}
	x, y := of(a), of(b)
	p := ownNumber([]*sab{a, b}, []float64{1, 1}, true)
	gp := func(s *sab) float64 { return math.Log(s.center() / s.face) }
	pz := func(s *sab) float64 { return math.Log(s.p / (1 - s.p)) }
	return [4]float64{max(p[0], p[1]), fits18(x, y), -abs(gp(a) - gp(b)), -abs(pz(a) - pz(b))}
}

var pairNames = [4]string{"нынешнее число", "склад", "близость Г к Пр", "близость П к З"}

// size18 — величина в мере Навы.
func size18(s *sab) float64 {
	x := 1.0
	for m := s; m != nil; m = m.up {
		x *= m.size
	}
	return x
}

// kinds — на сколько поколений вверх смотреть: два (18.2) или все пять (A31, спираль).
const gens = 5

var (
	kinds    = 2
	kinNames = []string{"мать — ребёнок", "бабка — внук", "через два", "через три", "через четыре"}
)

func init() {
	modes["предки"] = func(out *bufio.Writer, c cfg) { kinds, c.lid = gens, 7; fold18(out, c) }
}

func fold18(out *bufio.Writer, c cfg) {
	for _, raz := range three18(c) {
		k, _ := cfg18(base18(c, raz), "в + все")
		type sum struct {
			d [4]float64
			n float64
		}
		diffs := [gens]map[string]*sum{{}, {}, {}, {}, {}} // по старшей из двух: её пары — не разные случаи
		var all [2][]float64
		var level [gens + 1][4]float64 // среднее: родные по поколениям и чужие
		var cnt [gens + 1]float64
		asked := map[[2]int]bool{}
		k.each = func(w *world) {
			if w.act%int(.5/raz) != 0 {
				return
			}
			var ms []*sab
			for _, s := range w.kids {
				if s.kind == matter && s.on > 0 && s.tempo > 0 {
					ms = append(ms, s)
				}
			}
			sort.SliceStable(ms, func(i, j int) bool { return size18(ms[i]) < size18(ms[j]) })
			draw := map[*sab][]float64{}
			line := func(a, b *sab) bool { // один внутри другого или общая мать, кроме пространства в корне
				for m := a; m != nil; m = m.up {
					if m == b {
						return true
					}
				}
				for m := b; m != nil; m = m.up {
					if m == a {
						return true
					}
				}
				return a.up == b.up
			}
			root := func(s *sab) *sab {
				for s.up != nil && s.up.up != nil {
					s = s.up
				}
				return s
			}
			for i, s := range ms {
				old := s.up
				for g := range kinds {
					if old == nil || old.up == nil {
						break
					}
					a := old
					old = old.up
					if a.kind != matter || a.on == 0 || a.tempo == 0 || asked[[2]int{a.id, s.id}] {
						continue
					}
					var other *sab // чужой, ближайший величиной к младшему
					for d := 1; d < len(ms) && other == nil; d++ {
						for _, j := range []int{i - d, i + d} {
							if j >= 0 && j < len(ms) && !line(a, ms[j]) && root(a) != root(ms[j]) {
								other = ms[j]
								break
							}
						}
					}
					if other == nil {
						continue
					}
					if r := size18(other) / size18(s); r < .5 || r > 2 {
						continue
					}
					asked[[2]int{a.id, s.id}] = true // пара — однажды
					x, y := pair18(a, s, draw), pair18(a, other, draw)
					e := diffs[g][a.path]
					if e == nil {
						e = &sum{}
						diffs[g][a.path] = e
					}
					e.n++
					cnt[g]++
					cnt[gens]++
					for l := range 4 {
						e.d[l] += x[l] - y[l]
						level[g][l] += x[l]
						level[gens][l] += y[l]
					}
					all[0], all[1] = append(all[0], x[0], y[0]), append(all[1], x[1], y[1])
				}
			}
		}
		w := newWorld(k)
		why := w.run()
		fmt.Fprintf(out, "Раз %v (%s): пар мать — ребёнок %.0f у %d матерей, бабка — внук %.0f у %d бабок\n", raz, why, cnt[0], len(diffs[0]), cnt[1], len(diffs[1]))
		for l := range 4 {
			fmt.Fprintf(out, "  %s: мать — ребёнок %.4f, бабка — внук %.4f, чужие %.4f;", pairNames[l], level[0][l]/cnt[0], level[1][l]/cnt[1], level[gens][l]/cnt[gens])
			for g, name := range kinNames[:kinds] {
				var x []float64
				for _, p := range sorted18(diffs[g]) {
					x = append(x, diffs[g][p].d[l]/diffs[g][p].n)
				}
				m, sd := mean(x)
				se := sd / math.Sqrt(float64(max(1, len(x))))
				fmt.Fprintf(out, " %s ближе чужих на %+.4f ± %.4f (%+.1f погрешности);", name, m, se, m/se)
			}
			fmt.Fprintln(out)
		}
		fmt.Fprintf(out, "  ранговая связь нынешнего числа и склада: %.3f (пар %d)\n", rank18(all[0], all[1]), len(all[0]))
		out.Flush()
	}
}

func sorted18[T any](m map[string]T) []string {
	ps := make([]string, 0, len(m))
	for p := range m {
		ps = append(ps, p)
	}
	sort.Strings(ps)
	return ps
}

// three18 — три Раза; с ключом -raz иным — только он.
func three18(c cfg) []float64 {
	if c.raz != .01 {
		return []float64{c.raz}
	}
	return []float64{.034, .01, .0034}
}

// rank18 — ранговая связь (Спирмен).
func rank18(x, y []float64) float64 {
	order := func(v []float64) []float64 {
		idx := make([]int, len(v))
		for i := range idx {
			idx[i] = i
		}
		sort.SliceStable(idx, func(i, j int) bool { return v[idx[i]] < v[idx[j]] })
		r := make([]float64, len(v))
		for i := 0; i < len(idx); {
			j := i
			for j < len(idx) && v[idx[j]] == v[idx[i]] {
				j++
			}
			for q := i; q < j; q++ {
				r[idx[q]] = float64(i+j-1) / 2
			}
			i = j
		}
		return r
	}
	a, b := order(x), order(y)
	ma, sa := mean(a)
	mb, sb := mean(b)
	s := 0.0
	for i := range a {
		s += (a[i] - ma) * (b[i] - mb)
	}
	return s / float64(max(1, len(a))) / sa / sb
}

// ─── п. 3 ───

// trail18 — П − З от своего места за одну жизнь, от родов до родов.
type trail18 struct {
	born int
	x    []float64
}

func moving18(out *bufio.Writer, c cfg) {
	for _, raz := range three18(c) {
		k, _ := cfg18(base18(c, raz), "в + все")
		now := map[*sab]*trail18{}
		done := map[int][]*trail18{}
		keep := func(w *world, s *sab) {
			if s.kind == matter {
				return
			}
			t := now[s]
			if t == nil {
				t = &trail18{born: w.act}
				now[s] = t
			}
			own := s.base
			if s.kind == mirror {
				own = 2*s.home() - 1
			}
			t.x = append(t.x, s.over()-own)
		}
		k.onDeliver = func(w *world, s *sab) {
			if t := now[s]; t != nil {
				done[s.kind] = append(done[s.kind], t)
			}
			delete(now, s)
		}
		k.each = func(w *world) {
			if w.car != nil {
				keep(w, w.car)
			}
			for _, s := range w.kids {
				keep(w, s)
			}
		}
		w := newWorld(k)
		why := w.run()
		fmt.Fprintf(out, "Раз %v (%s)\n", raz, why)
		for _, kind := range []int{space, mirror} {
			var lifeLen, turnsN, crossN []float64
			for how, name := range []string{"поворот", "переход через своё место"} {
				lives, few, even := 0, 0, 0
				var half, ratio []float64
				for _, t := range done[kind] {
					var at []int
					for i := 1; i < len(t.x); i++ {
						if how == 0 {
							if i+1 < len(t.x) && (t.x[i]-t.x[i-1])*(t.x[i+1]-t.x[i]) < 0 {
								at = append(at, i)
							}
						} else if t.x[i]*t.x[i-1] < 0 {
							at = append(at, i)
						}
					}
					lives++
					if how == 0 {
						lifeLen, turnsN = append(lifeLen, float64(len(t.x))), append(turnsN, float64(len(at)))
					} else {
						crossN = append(crossN, float64(len(at)))
					}
					if len(at) < 4 { // меньше трёх полупериодов — сравнивать нечего
						few++
						continue
					}
					lo, hi, s := math.Inf(1), 0.0, 0.0
					for i := 1; i < len(at); i++ {
						h := float64(at[i] - at[i-1])
						lo, hi, s = min(lo, h), max(hi, h), s+h/float64(len(at)-1)
					}
					half, ratio = append(half, s), append(ratio, hi/lo)
					if hi/lo < 2 {
						even++
					}
				}
				if how == 0 {
					l, _ := mean(lifeLen)
					n, _ := mean(turnsN)
					fmt.Fprintf(out, "  %s: жизней %d, длина жизни %.1f акта (%.3f актов · Раз), поворотов за жизнь %.1f\n", kindName(kind), lives, l, l*raz, n)
				} else {
					n, _ := mean(crossN)
					fmt.Fprintf(out, "    переходов через своё место за жизнь %.2f\n", n)
				}
				h, _ := mean(half)
				fmt.Fprintf(out, "    %s: жизней с тремя полупериодами %d; полупериод в среднем %.2f акта (%.4f актов · Раз), посередине списка %.2f; самый длинный к самому короткому — посередине %.1f; меньше чем вдвое разнятся у %d из %d\n",
					name, lives-few, h, h*raz, quant(half, .5), quant(ratio, .5), even, lives-few)
			}
		}
		out.Flush()
	}
}

// core18 — ключ -core: прежние пробы с третьей связью нынешнего ядра (8.163, 8.164).
var core18 = flag.Bool("core", false, "")

func init() { modes["к равенству"] = towards18 }

// towards18 — A38, две строки: «толкает к П=З» и «удерживает от нарастания». Жизнь от родов до родов: сколько актов перевес шёл к равенству и сколько от него,
// где он в начале, у дальнего края и в конце; и по жизням одного и того же — растёт ли он.
func towards18(out *bufio.Writer, c cfg) {
	for _, raz := range three18(c) {
		k, _ := cfg18(base18(c, raz), "в + все")
		type trip struct {
			x []float64
		}
		now, lives := map[*sab]*trip{}, map[*sab][]*trip{}
		k.onDeliver = func(w *world, s *sab) {
			if t := now[s]; t != nil && len(t.x) > 1 {
				lives[s] = append(lives[s], t)
			}
			delete(now, s)
		}
		k.each = func(w *world) {
			for _, s := range w.kids {
				if s.kind == space {
					continue
				}
				if now[s] == nil {
					now[s] = &trip{}
				}
				now[s].x = append(now[s].x, abs(s.over()))
			}
		}
		w := newWorld(k)
		why := w.run()
		fmt.Fprintf(out, "Раз %v (%s)\n", raz, why)
		for _, kind := range []int{matter, mirror} {
			var to, from, start, far, end, grow float64
			var first, last []float64
			n, higher := 0.0, 0.0
			for _, s := range w.kids {
				if s.kind != kind {
					continue
				}
				for _, t := range lives[s] {
					top := 0.0
					for i, x := range t.x {
						top = max(top, x)
						if i > 0 && x < t.x[i-1] {
							to++
						} else if i > 0 && x > t.x[i-1] {
							from++
						}
					}
					n++
					start, far, end = start+t.x[0], far+top, end+t.x[len(t.x)-1]
					if t.x[len(t.x)-1] > t.x[0] {
						higher++
					}
				}
				if l := lives[s]; len(l) > 2 {
					first, last = append(first, l[0].x[0]), append(last, l[len(l)-1].x[0])
					if last[len(last)-1] > first[len(first)-1] {
						grow++
					}
				}
			}
			a, _ := mean(first)
			b, _ := mean(last)
			fmt.Fprintf(out, "  %s: жизней %.0f; актов к равенству %.3f, от него %.3f; перевес в начале жизни %.3f, самый большой %.3f, в конце %.3f; к концу больше, чем в начале, у %.3f жизней; рожавшие трижды и больше: перевес в первой жизни %.3f, в последней %.3f, вырос у %.0f из %d\n",
				kindName(kind), n, to/(to+from), from/(to+from), start/n, far/n, end/n, higher/n, a, b, grow, len(first))
		}
		out.Flush()
	}
}

func init() { modes["спираль"] = spiral18 }

// spiral18 — A31: возвращаются ли места, в которых рожает одна и та же материя.
func spiral18(out *bufio.Writer, c cfg) {
	for _, raz := range three18(c) {
		ls := lives18(base18(c, raz), "в + все", 3)
		const lags = 6
		var got, dice, n [lags + 1]float64
		rows := 0
		shuffle := rand.New(rand.NewPCG(18, 31)) // [Г, только для счёта] зерно постоянное
		for _, p := range paths18(ls) {
			g := ls[p].g
			if len(g) < 8 {
				continue
			}
			rows++
			m := float64(len(g))
			// без среднего и наклона
			var st, sg, stt, stg float64
			for i, x := range g {
				t := float64(i)
				st, sg, stt, stg = st+t, sg+x, stt+t*t, stg+t*x
			}
			b := (m*stg - st*sg) / (m*stt - st*st)
			a := (sg - b*st) / m
			y := make([]float64, len(g))
			sq := 0.0
			for i, x := range g {
				y[i] = x - a - b*float64(i)
				sq += y[i] * y[i] / m
			}
			tie := func(y []float64, l int) (s float64) {
				for i := l; i < len(y); i++ {
					s += y[i] * y[i-l] / sq
				}
				return
			}
			for l := 1; l <= lags; l++ {
				got[l] += tie(y, l)
				n[l] += float64(len(y) - l)
			}
			const tries = 200
			for range tries {
				z := append([]float64(nil), y...)
				shuffle.Shuffle(len(z), func(i, j int) { z[i], z[j] = z[j], z[i] })
				for l := 1; l <= lags; l++ {
					dice[l] += tie(z, l) / tries
				}
			}
		}
		fmt.Fprintf(out, "Раз %v: материй с восемью родами %d;", raz, rows)
		for l := 1; l <= lags; l++ {
			d := (got[l] - dice[l]) / n[l]
			fmt.Fprintf(out, " через %d — %+.3f ± %.3f;", l, d, 1/math.Sqrt(n[l]))
		}
		fmt.Fprintln(out)
		out.Flush()
	}
}

func init() { modes["избыток"] = excess18 }

// excess18 — `06`, `07`: к чему ведёт избыток глубины, плотности и замкнутости.
func excess18(out *bufio.Writer, c cfg) {
	for _, raz := range three18(c) {
		k, _ := cfg18(base18(c, raz), "в + все")
		type act struct{ g, step float64 }
		type life struct {
			p, n float64 // П в начале; сколько актов
			dead bool
		}
		acts, lives := map[int][]act{}, map[int][]life{}
		type mem struct {
			p, g float64
			life life
		}
		was := map[*sab]*mem{}
		fresh := map[*sab]bool{}
		k.onDeliver = func(w *world, s *sab) { fresh[s] = true }
		k.each = func(w *world) {
			now := map[*sab]bool{}
			for _, s := range w.kids {
				if s.kind == space {
					continue
				}
				now[s] = true
				m := was[s]
				if m != nil && fresh[s] {
					lives[s.kind] = append(lives[s.kind], m.life)
					m = nil
				}
				if m == nil {
					was[s] = &mem{s.p, 1 - s.face, life{p: s.p}}
					continue
				}
				acts[s.kind] = append(acts[s.kind], act{m.g, abs(s.p - m.p)})
				m.p, m.g = s.p, 1-s.face
				m.life.n++
			}
			for s, m := range was {
				if !now[s] {
					m.life.dead = true
					lives[s.kind] = append(lives[s.kind], m.life)
					delete(was, s)
				}
			}
			clear(fresh)
		}
		why := newWorld(k).run()
		fmt.Fprintf(out, "Раз %v (%s)\n", raz, why)
		for _, kind := range []int{matter, mirror} {
			a := acts[kind]
			sort.SliceStable(a, func(i, j int) bool { return a[i].g < a[j].g })
			q := len(a) / 4
			move := func(a []act) (float64, float64) {
				var x []float64
				for _, v := range a {
					x = append(x, v.step/raz)
				}
				m, sd := mean(x)
				return m, sd / math.Sqrt(float64(max(1, len(x))))
			}
			lo, le := move(a[:q])
			hi, he := move(a[len(a)-q:])
			l := lives[kind]
			sort.SliceStable(l, func(i, j int) bool {
				if kind == mirror { // избыток З — малая П
					return l[i].p > l[j].p
				}
				return l[i].p < l[j].p
			})
			q = len(l) / 4
			fate := func(l []life) (dead, long, n float64) {
				born := 0.0
				for _, v := range l {
					n++
					if v.dead {
						dead++
					} else {
						born++
						long += v.n * raz
					}
				}
				return dead, long / max(1, born), n
			}
			d1, t1, n1 := fate(l[:q])
			d2, t2, n2 := fate(l[len(l)-q:])
			fmt.Fprintf(out, "  %s: П/З за акт, в Разах, — при малой Г %.4f ± %.4f, при большой %.4f ± %.4f (актов %d); жизни с малым избытком — кончились %.0f из %.0f, до родов %.3f; с большим — %.0f из %.0f, до родов %.3f\n",
				kindName(kind), lo, le, hi, he, len(a), d1, n1, t1, d2, n2, t2)
		}
		out.Flush()
	}
}
