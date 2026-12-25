// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__110_КОПИЯ_ЗЕРКАЛО_ДЕРЖИТ.go — блок 25 почты: зеркало держит всё пришедшее и рождает от того, что держит. Условия и числа —
// `50_МЫСЛЬ__99_ОТЧЁТ_НОЧЬ_3.md`, 25. Собирать вместе с `39`–`109`. Ядро с 8.165 — ключи -firm абвм -nat глубже.
//
//	-mode "роды 25"        первые роды по этажам — сверка с `108`
//	-mode "запись зеркал"  25.2: порядок касаний по ребёнку-зеркалу
//	-mode "ход лада"       24.2: виден ли по частям новорождённого ход числа согласия у матери (без -nat)
//	-mode "зеркало держит" 25.3: наклон внутри пространства после одного касания
package main

import (
	"bufio"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
)

func init() {
	modes["роды 25"] = births25
	modes["запись зеркал"] = wrote25
	modes["зеркало держит"] = holds25
}

type how25 struct {
	name  string
	keeps string
	root  bool
}

var hows25 = []how25{{"держит З − П, новое от следа", "з", true}, {"держит З − П", "з", false}, {"новое от следа", "", true},
	{"держит всё, новое от следа", "всё", true}, {"держит всё", "всё", false}, {"как в ядре", "", false}}

func (h how25) on(k cfg) cfg {
	k.keeps, k.rooted = h.keeps, h.root
	if *hears117 != "" { // `117`
		k = knowing(k, *hears117, *voice117)
	}
	return k
}

func births25(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		for _, h := range hows25 {
			k, _ := cfg18(base18(c, raz), "в + все")
			k = h.on(k)
			first := map[int]int{}
			k.onDeliver = func(w *world, s *sab) {
				if _, ok := first[s.floor]; !ok {
					first[s.floor] = w.act
				}
			}
			why := newWorld(k).run()
			fmt.Fprintf(out, "Раз %v, %s: первые роды по этажам %v; %s\n", raz, h.name, first, why)
			out.Flush()
		}
	}
}

// ─── 25.2 ───

const grid25 = 60 // [Г, счёт]

// draw25 — рисунок ребёнка: место каждого различия, что его составило, от их середины; ширина — величина различия.
func draw25(parts []lick) []float64 {
	size, mid := 0.0, 0.0
	for _, l := range parts {
		size += l.size
		mid += l.size * l.y
	}
	mid /= size
	sq := 0.0
	for _, l := range parts {
		sq += l.size / size * (l.y - mid) * (l.y - mid)
	}
	a := make([]float64, grid25)
	for i := range a {
		x, j := (float64(i)+.5)/grid25*size, 0
		for j < len(parts)-1 && x > parts[j].size {
			x -= parts[j].size
			j++
		}
		a[i] = (parts[j].y - mid) / math.Sqrt(sq)
	}
	return a
}

func wrote25(out *bufio.Writer, c cfg) {
	marks := []string{"", "ППЗЗ", "ПЗПЗ", "ПЗЗП", "ЗППЗ", "ЗПЗП", "ЗЗПП"} // первый — двойник без касаний
	for _, raz := range razs18(c) {
		base := base18(c, raz)
		deep := max(1, c.floors) // блок 27: зеркала до этого этажа — и матери, и те, кого касаются; пусто — первый
		base.lid = max(base.lid, deep+1)
		gap := max(1, int(math.Round(.05/raz)))
		type key struct {
			mum  string
			side int
		}
		for _, h := range hows25 {
			if !strings.Contains(*rules32, h.name+"|") && *rules32 != "" {
				continue
			}
			k, _ := cfg18(base, "в + все")
			k = h.on(k)
			// Начала — от первых родов пространства, через 0,5/Раз: одно начало даёт слишком мало матерей [моё].
			w0 := newWorld(func() cfg { q := k; q.each = nil; return q }())
			var at []int
			w0.each = func(w *world) {
				if a := w.floorAct[1]; a > 0 && len(at) == 0 {
					for t := a + int(.3/raz); t+int(1.5/raz) < k.acts; t += int(.5 / raz) {
						at = append(at, t)
					}
				}
			}
			w0.run()
			starts := map[int]*world{}
			q, _ := cfg18(base, "в + все")
			q = h.on(q)
			q.each = func(w *world) {
				if slices.Contains(at, w.act) {
					starts[w.act] = w.clone(w.cfg)
				}
			}
			newWorld(q).run()
			type item struct {
				key
				look [2][6][]float64 // порядок частей: по рождению, по месту; шесть порядков касаний; против двойника
			}
			items := make([][]item, len(at))
			parallel(len(at), func(n int) {
				from := starts[at[n]]
				if from == nil {
					return
				}
				type child struct {
					act  int
					size float64
					draw [2][]float64
				}
				kids := make([]map[key]child, len(marks))
				last := at[n] + 3*gap // четвёртое касание
				for m, mark := range marks {
					kids[m] = map[key]child{}
					first := map[string]int{} // первые роды матери после начала
					own := map[string][]lick{}
					q, _ := cfg18(base, "в + все")
					q = h.on(q)
					q.acts = at[n] + int(1.5/raz)
					q.onDeliver = func(w *world, s *sab) {
						if s.kind == mirror && s.floor <= deep && first[s.path] == 0 {
							first[s.path] = w.act
							own[s.path] = slices.Clone(s.licks)
						}
					}
					sides := []rune(mark)
					hit := map[string]int{}
					touch := func(w *world) {
						i := (w.act - at[n]) / gap
						if len(sides) == 0 || (w.act-at[n])%gap != 0 || i > 3 {
							return
						}
						x := .03
						if sides[i] == 'З' {
							x = -x
						}
						for _, s := range w.kids {
							if s.kind == mirror && s.floor <= deep {
								w.trade(s, x, 0)
								hit[s.path]++
							}
						}
					}
					q.each = func(w *world) {
						touch(w)
						for _, s := range w.kids {
							if s.born != w.act || s.kind != mirror || s.floor > deep+1 || s.up.kind != mirror || first[s.up.path] != w.act || w.act <= last || len(s.parts) < 3 {
								continue
							}
							if mark != "" && hit[s.up.path] != 4 {
								continue
							}
							side := 1
							if strings.HasSuffix(s.path, "-1") {
								side = -1
							}
							var born []lick
							for _, l := range own[s.up.path] {
								for _, p := range s.parts {
									if p.size == l.size && p.y == l.y {
										born = append(born, p)
										break
									}
								}
							}
							if len(born) != len(s.parts) {
								panic("части ребёнка не нашлись среди различий матери")
							}
							kids[m][key{s.up.path, side}] = child{w.act, s.size, [2][]float64{draw25(born), draw25(s.parts)}}
						}
					}
					w := from.clone(q)
					touch(w) // первое касание — в сам акт начала
					w.run()
				}
				for who, calm := range kids[0] {
					it := item{key: who}
					ok := true
					for m := 1; m < len(marks); m++ {
						k, has := kids[m][who]
						if ok = ok && has; !ok {
							break
						}
						for l := range it.look {
							d := make([]float64, grid25)
							for i := range d {
								d[i] = k.draw[l][i] - calm.draw[l][i]
							}
							it.look[l][m-1] = d
						}
					}
					if ok {
						items[n] = append(items[n], it)
					}
				}
				sort.Slice(items[n], func(a, b int) bool {
					x, y := items[n][a].key, items[n][b].key
					return x.mum < y.mum || x.mum == y.mum && x.side < y.side
				})
			})
			var all []item
			for _, x := range items {
				all = append(all, x...)
			}
			fmt.Fprintf(out, "Раз %v, %s: начал %d, детей %d;", raz, h.name, len(at), len(all))
			for l, name := range []string{"по рождению", "по месту"} {
				hit := map[string][]float64{}
				for _, r := range all {
					good, n := 0.0, 0
					for j := range 6 {
						best, near := -1, math.Inf(1)
						for m := range 6 {
							mid := make([]float64, grid25)
							n = 0
							for _, o := range all {
								if o.mum != r.mum && o.side == r.side {
									n++
									for q, x := range o.look[l][m] {
										mid[q] += x
									}
								}
							}
							if n == 0 {
								break
							}
							d := 0.0
							for q, x := range r.look[l][j] {
								x -= mid[q] / float64(n)
								d += x * x
							}
							if d < near {
								best, near = m, d
							}
						}
						if best == j {
							good += 1. / 6
						}
					}
					if n > 0 {
						hit[r.mum] = append(hit[r.mum], good)
					}
				}
				var x []float64
				for _, v := range hit {
					m, _ := mean(v)
					x = append(x, m)
				}
				m, sd := mean(x)
				se := sd / math.Sqrt(float64(max(1, len(x))))
				fmt.Fprintf(out, " части %s: угадано %.3f ± %.3f, матерей %d (%+.1f погрешности);", name, m, se, len(x), (m-1./6)/se)
			}
			fmt.Fprintln(out)
			var same []draw32 // `113`: строгое чтение и вся Нава разом
			for n, x := range items {
				for _, it := range x {
					same = append(same, draw32{it.mum, it.side, n, it.look})
				}
			}
			read32(out, same)
			out.Flush()
		}
	}
}

// ─── 25.3 ───

func holds25(out *bufio.Writer, c cfg) {
	const touch, long = .05, 1.45
	looks := []float64{.3, .7, 1, 1.4}
	for _, raz := range razs18(c) {
		base := base18(c, raz)
		for _, h := range hows25 {
			var at []int
			starts := map[int]*world{}
			q, _ := cfg18(base, "в + все")
			q = h.on(q)
			q.each = func(w *world) {
				a := w.floorAct[1]
				if a > 0 && w.act >= a+int(.3/raz) && w.act+int(long/raz) < q.acts && (w.act-a-int(.3/raz))%int(.2/raz) == 0 {
					at = append(at, w.act)
					starts[w.act] = w.clone(w.cfg)
				}
			}
			newWorld(q).run()
			rows := make([][]float64, len(at)) // сдвиг наклона: первый акт после касания, затем looks — в долях касания
			whole := make([]float64, len(at))
			parallel(len(at), func(n int) {
				var tilt [3][]float64
				size, now := 0.0, 0.0 // now — наклон в самый миг касания, в тех же долях
				for m, x := range []float64{0, touch, -touch} {
					q, _ := cfg18(base, "в + все")
					q = h.on(q)
					q.acts = at[n] + int(long/raz)
					q.each = func(w *world) { // тот самый наклон, на который отвечает Поле внутри пространства (fieldInside)
						tilt[m] = append(tilt[m], w.car.all/(1+w.car.S)-w.voice(w.car))
					}
					w := starts[at[n]].clone(q)
					var big *sab
					for _, s := range w.kids {
						if s.kind == mirror && s.floor == 1 && (big == nil || s.size > big.size) {
							big = s
						}
					}
					if big == nil {
						return
					}
					size = big.size
					lean := func() float64 {
						all, S := 0.0, 0.0
						for i := len(w.kids) - 1; i >= 0; i-- {
							w.kids[i].S, w.kids[i].all = 0, w.voice(w.kids[i])
						}
						for i := len(w.kids) - 1; i >= 0; i-- {
							k := w.kids[i]
							if k.up == w.car {
								S += k.size * (1 + k.S)
								all += k.size * k.all
							} else {
								k.up.S += k.size * (1 + k.S)
								k.up.all += k.size * k.all
							}
						}
						return (w.voice(w.car) + all) / (1 + S)
					}
					if x != 0 {
						was := lean()
						w.trade(big, x, 0)
						now += (lean() - was) / x / size / 2
					}
					w.run()
				}
				far := int(1.4 / raz)
				for _, t := range tilt {
					if len(t) < far {
						return
					}
				}
				d := func(i int) float64 { return (tilt[1][i] - tilt[2][i]) / (2 * touch * size) }
				rows[n] = []float64{now, d(0)}
				for _, t := range looks {
					rows[n] = append(rows[n], d(int(t/raz)-1))
				}
				whole[n] = size
			})
			fmt.Fprintf(out, "Раз %v, %s:", raz, h.name)
			for i, name := range []string{"в миг касания", "в первый акт", "через 0,3", "через 0,7", "через 1", "через 1,4"} {
				var x []float64
				for _, r := range rows {
					if r != nil {
						x = append(x, r[i])
					}
				}
				fmt.Fprintf(out, " %s %s (%d);", name, pm(x), len(x))
			}
			fmt.Fprintln(out)
			out.Flush()
		}
	}
}

// ─── 24.2 ───

func init() { modes["ход лада"] = ladInKid24 }

// flat24 — ряд без своей прямой, с единичным размахом; нет хода — nil.
func flat24(x []float64) []float64 {
	n := float64(len(x))
	mx, mt := 0.0, (n-1)/2
	for _, v := range x {
		mx += v / n
	}
	a, b := 0.0, 0.0
	for i, v := range x {
		a += (float64(i) - mt) * (v - mx)
		b += (float64(i) - mt) * (float64(i) - mt)
	}
	y, sq := make([]float64, len(x)), 0.0
	for i, v := range x {
		y[i] = v - mx - a/b*(float64(i)-mt)
		sq += y[i] * y[i]
	}
	if sq < 1e-24 {
		return nil
	}
	for i := range y {
		y[i] /= math.Sqrt(sq)
	}
	return y
}

// at24 — ряд, пересчитанный на n точек ровными промежутками.
func at24(x []float64, n int) []float64 {
	y := make([]float64, n)
	for i := range y {
		t := float64(i) / float64(n-1) * float64(len(x)-1)
		j := min(int(t), len(x)-2)
		y[i] = x[j] + (t-float64(j))*(x[j+1]-x[j])
	}
	return y
}

func ladInKid24(out *bufio.Writer, c cfg) {
	const least = 5
	for _, raz := range razs18(c) {
		for _, nat := range []string{"в + все, нат", "в + все"} {
			k, _ := cfg18(base18(c, raz), nat)
			if k.nat == "" {
				k.nat = "запись"
			}
			type item struct {
				mum  string
				deep []float64
				kid  [2][]float64 // величины частей: по месту, по рождению
			}
			var all []item
			log := map[string][]float64{}
			k.onDeliver = func(w *world, s *sab) {
				if s.kind != matter {
					return
				}
				deep := append(log[s.path], s.deep)
				delete(log, s.path)
				if s.births == 0 || s.on == 0 || s.floor > 3 || len(deep) < least || flat24(deep) == nil {
					return
				}
				at := s.over()
				for _, side := range []int{1, -1} {
					var parts []lick
					for _, l := range s.licks {
						if sign(l.y-at) == side {
							parts = append(parts, l)
						}
					}
					if len(parts) < least {
						continue
					}
					it := item{mum: s.path, deep: deep}
					byPlace := slices.Clone(parts)
					// От края, куда части уходят, внутрь: старшие ушли дальше.
					sort.Slice(byPlace, func(a, b int) bool { return float64(side)*byPlace[a].y > float64(side)*byPlace[b].y })
					for i := range parts {
						it.kid[0], it.kid[1] = append(it.kid[0], byPlace[i].size), append(it.kid[1], parts[i].size)
					}
					all = append(all, it)
				}
			}
			k.each = func(w *world) {
				for _, s := range w.kids {
					if s.kind == matter && s.floor <= 3 && s.born != w.act {
						log[s.path] = append(log[s.path], s.deep)
					}
				}
			}
			newWorld(k).run()
			fmt.Fprintf(out, "Раз %v, %s: детей %d;", raz, nat, len(all))
			for l, name := range []string{"по месту", "по рождению"} {
				got := map[string][]float64{}
				own := 0.0
				for _, r := range all {
					kid := flat24(r.kid[l])
					if kid == nil {
						continue
					}
					like := func(d []float64) (x float64, ok bool) {
						m := flat24(at24(d, len(kid)))
						if m == nil {
							return 0, false
						}
						for i := range m {
							x += m[i] * kid[i]
						}
						return x, true
					}
					x, ok := like(r.deep)
					if !ok {
						continue
					}
					y, n := 0.0, 0
					for _, o := range all {
						if o.mum != r.mum {
							if v, ok := like(o.deep); ok {
								y, n = y+v, n+1
							}
						}
					}
					if n > 0 {
						got[r.mum] = append(got[r.mum], x-y/float64(n))
						own += x / float64(len(all))
					}
				}
				var x []float64
				for _, v := range got {
					m, _ := mean(v)
					x = append(x, m)
				}
				m, sd := mean(x)
				fmt.Fprintf(out, " %s: своё %.3f, своё − чужое %s, матерей %d (%+.1f погрешности);", name, own, pm(x), len(x), m/(sd/math.Sqrt(float64(max(1, len(x))))))
			}
			fmt.Fprintln(out)
			out.Flush()
		}
	}
}

// ─── 24.3 ───

func init() { modes["жить дольше"] = longer24 }

// longer24 — вся Нава, этажей не глубже -floors [Г, только для счёта], до -till; с 8.165. Прежняя остановка 0,034 — акт 151 (`99`, 24.3).
func longer24(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		for _, nat := range []string{"в + все, нат"} {
			q := base18(c, raz)
			q.lid, q.check = c.floors, true
			k, b := cfg18(q, nat)
			w := newWorld(k)
			why := w.run()
			fmt.Fprintf(out, "Раз %v, до этажа %d, %s: актов %d; %.160s; вложенных %d; отдано − дошло %.1g, части − место Г %.1g; прибавка от обычного %.3f\n",
				raz, c.floors, nat, w.act, why, len(w.kids), w.gapPay, w.gapMean, b.more/b.usual)
			out.Flush()
		}
	}
}
