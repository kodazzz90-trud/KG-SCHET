// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__106_КОПИЯ_ПОСЛЕДСТВИЯ.go — блок 19 почты: что происходит после резонанса. Условия и числа — `50_МЫСЛЬ__99_ОТЧЁТ_НОЧЬ_3.md`, 19.
// Собирается вместе с `39`–`104`; правила ядра сейчас — ключ -firm абвм.
//
//	-mode "последствие"   19.1: X с прибавкой и без неё; та же добавка чужому
package main

import (
	"bufio"
	"fmt"
	"math"
	"sort"
	"strings"
)

func init() { modes["последствие"] = after19 }

// child19 — ребёнок в миг рождения: место, где взят ритм, и рисунок круга.
type child19 struct {
	place float64
	draw  []float64
}

// turn19 — один прогон от копии мира: когда рожали все и каким вышел ребёнок того, за кем смотрят.
type turn19 struct {
	births map[string][]int
	kids   map[string]child19
	first  int // ближайшие роды того, за кем смотрят
	got    []float64
	ok     bool
}

func after19(out *bufio.Writer, c cfg) {
	for _, raz := range three18(c) {
		k := base18(c, raz)
		tail := int(4 / raz)
		type life struct {
			path       string
			from, to   int
			size, num  float64
			toG, toPr  float64
			kids       bool
			sings, bad bool
		}
		// Один прогон ради сцен: жизни материй и число согласия у матери в начале каждой.
		var lives []*life
		now := map[string]*life{}
		q, b := cfg18(k, "в + все")
		q.onDeliver = func(w *world, s *sab) {
			if s.kind != matter {
				return
			}
			if l := now[s.path]; l != nil {
				l.to = w.act
				lives = append(lives, l)
			}
			now[s.path] = &life{path: s.path, from: w.act, size: size18(s)}
		}
		var side [2][2]float64 // дети пространства, дети материи: к Г, к Пр
		b.gave = func(w *world, m, s *sab, a, num float64) {
			j := 1
			if s.up == w.car {
				j = 0
			}
			if a > 0 {
				side[j][0] += a
			} else {
				side[j][1] -= a
			}
		}
		q.each = func(w *world) {
			for _, h := range b.now {
				for _, v := range h.vs {
					if l := now[v.s.path]; l != nil && v.s.up == h.m && w.act == l.from+2 {
						l.num, l.sings = v.num, true
					}
				}
			}
		}
		newWorld(q).run()
		var all []*life
		for _, l := range lives {
			if l.sings && l.to > l.from+4 && l.from+2+tail < k.acts && strings.Count(l.path, "/") < max(2, c.lid) {
				all = append(all, l)
			}
		}
		sort.SliceStable(all, func(i, j int) bool { return all[i].num < all[j].num })
		low, high := all[:len(all)/4], all[len(all)-len(all)/4:]
		type scene struct {
			x, y *life
			t    int
		}
		var scenes []scene
		for _, x := range high {
			var y *life
			t := x.from + 2
			for _, l := range low {
				r := l.size / x.size
				if l.path == x.path || r < .5 || r > 2 || t < l.from+2 || float64(t-l.from) > float64(l.to-l.from)/3 {
					continue
				}
				if y == nil || abs(math.Log(r)) < abs(math.Log(y.size/x.size)) {
					y = l
				}
			}
			if y != nil {
				scenes = append(scenes, scene{x, y, t})
			}
		}
		found := len(scenes)
		scenes = some18(scenes, *scenes18)
		at := map[int]bool{}
		for _, s := range scenes {
			at[s.t] = true
		}
		ws := forks(k, "в + все", at)
		// run — watch: за кем смотреть; deaf: до него прибавка не доходит; more: добавка ему, акт за актом.
		run := func(sc scene, watch string, deaf bool, more []float64) *turn19 {
			q, b := cfg18(k, "в + все")
			q.acts = sc.t + tail
			r := &turn19{births: map[string][]int{}, kids: map[string]child19{}}
			if deaf {
				b.deaf = func(w *world, s *sab) bool { return r.first == 0 && s.path == watch }
			}
			sum := 0.0
			b.gave = func(w *world, m, s *sab, a, num float64) {
				if r.first == 0 && s.path == watch {
					sum += a
				}
			}
			old := q.answer
			q.answer = func(w *world) {
				sum = 0
				old(w)
				if r.first == 0 {
					r.got = append(r.got, sum)
					if i := w.act - sc.t - 1; i >= 0 && i < len(more) {
						give(w.find(watch), more[i])
					}
				}
			}
			q.onDeliver = func(w *world, s *sab) {
				r.births[s.path] = append(r.births[s.path], w.act)
				if s.path == watch && r.first == 0 {
					r.first = w.act
				}
			}
			q.each = func(w *world) {
				if r.first != w.act {
					return
				}
				for _, s := range w.kids {
					if s.up.path == watch && s.born == w.act && s.on > 0 && s.up != w.car {
						r.kids[s.path] = child19{s.stand, drawn(s)}
					}
				}
			}
			why := ws[sc.t].clone(q).run()
			r.ok = r.first > 0 && strings.Contains(why, "предел")
			return r
		}
		type res struct {
			ok                 bool
			shift, place, draw [2]float64 // X без прибавки; чужой с добавкой
			kids               [2]float64
			moved, there       [2][3][4]float64 // чей прогон; срок; кто: предки, дети, братья, чужие
			got                float64
		}
		rs := make([]res, len(scenes))
		parallel(len(scenes), func(i int) {
			sc := scenes[i]
			is := run(sc, sc.x.path, false, nil)
			if !is.ok {
				return
			}
			calm := run(sc, sc.y.path, false, nil) // тот же ход, но смотрят за Y
			mute := run(sc, sc.x.path, true, nil)
			more := run(sc, sc.y.path, false, is.got)
			if !calm.ok || !mute.ok || !more.ok {
				return
			}
			r := &rs[i]
			for _, a := range is.got {
				r.got += abs(a) / raz
			}
			for j, p := range [2][2]*turn19{{mute, is}, {more, calm}} {
				r.shift[j] = abs(float64(p[0].first-p[1].first)) * raz
				for path, kid := range p[1].kids {
					if twin, ok := p[0].kids[path]; ok {
						r.kids[j]++
						r.place[j] += abs(kid.place-twin.place) / raz
						r.draw[j] += 1 - fits18(kid.draw, twin.draw)
					}
				}
				if r.kids[j] == 0 {
					return
				}
				r.place[j] /= r.kids[j]
				r.draw[j] /= r.kids[j]
				who := sc.x.path
				if j == 1 {
					who = sc.y.path
				}
				for h, span := range []float64{1, 2, 4} {
					end := sc.t + int(span/raz)
					cut := func(a []int) string {
						t := ""
						for _, x := range a {
							if x <= end {
								t += fmt.Sprint(x, " ")
							}
						}
						return t
					}
					for path, a := range p[1].births {
						if path == who || path == "" || cut(a) == "" {
							continue
						}
						kin := 3
						switch {
						case strings.HasPrefix(who, path+"/"):
							kin = 0
						case strings.HasPrefix(path, who+"/"):
							kin = 1
						case path[:strings.LastIndex(path, "/")+1] == who[:strings.LastIndex(who, "/")+1]:
							kin = 2
						}
						r.there[j][h][kin]++
						if cut(a) != cut(p[0].births[path]) {
							r.moved[j][h][kin]++
						}
					}
				}
			}
			r.ok = true
		})
		n := 0
		var shift, place, draw [2][]float64
		var more [3][]float64
		var moved, there [2][3][4]float64
		var got []float64
		for _, r := range rs {
			if !r.ok {
				continue
			}
			n++
			got = append(got, r.got)
			for j := range 2 {
				shift[j], place[j], draw[j] = append(shift[j], r.shift[j]), append(place[j], r.place[j]), append(draw[j], r.draw[j])
				for h := range 3 {
					for q := range 4 {
						moved[j][h][q] += r.moved[j][h][q]
						there[j][h][q] += r.there[j][h][q]
					}
				}
			}
			more[0], more[1], more[2] = append(more[0], r.shift[0]-r.shift[1]), append(more[1], r.place[0]-r.place[1]), append(more[2], r.draw[0]-r.draw[1])
		}
		g, _ := mean(got)
		fmt.Fprintf(out, "Раз %v: сцен %d из %d взятых, найдено %d; прибавка за жизнь — %.3f Раза\n", raz, n, len(scenes), found, g)
		for j, t := range []string{"согласный без прибавки", "чужой с той же добавкой"} {
			fmt.Fprintf(out, "  %s: роды сдвинулись на %s (акты · Раз); ребёнок: место на %s Раза, рисунок круга на %s\n", t, pm(shift[j]), pm(place[j]), pm(draw[j]))
			for h, span := range []int{1, 2, 4} {
				fmt.Fprintf(out, "    через %d: рожали иначе — предки %.0f из %.0f, дети %.0f из %.0f, братья %.0f из %.0f, чужие %.0f из %.0f\n", span,
					moved[j][h][0], there[j][h][0], moved[j][h][1], there[j][h][1], moved[j][h][2], there[j][h][2], moved[j][h][3], there[j][h][3])
			}
		}
		fmt.Fprintf(out, "  согласный больше чужого: роды на %s, место на %s, рисунок на %s\n", pm(more[0]), pm(more[1]), pm(more[2]))
		for j, t := range []string{"дети пространства", "дети материи и глубже"} {
			fmt.Fprintf(out, "  прибавка, %s: к глубине %.3f, к пред-распаду %.3f\n", t, side[j][0]/(side[j][0]+side[j][1]), side[j][1]/(side[j][0]+side[j][1]))
		}
		out.Flush()
	}
}
