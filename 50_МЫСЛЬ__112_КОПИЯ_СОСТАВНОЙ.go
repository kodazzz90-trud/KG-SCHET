// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__112_КОПИЯ_СОСТАВНОЙ.go — блок 29, п. 5: третий рождается, когда связь двоих замкнулась. Чтение — `50_МЫСЛЬ__111`, условия и числа —
// `50_МЫСЛЬ__99_ОТЧЁТ_НОЧЬ_3.md`, 29.5. Собирать вместе с `39`–`110`. Главное ядро в копии — -firm абвм -nat глубже, держит З − П, новое от следа.
//
//	-mode составной   без ключа и с ключом рядом; -raz, -till, -floors — предел глубины [Г, только для счёта]
package main

import (
	"bufio"
	"fmt"
	"math"
)

func init() { modes["составной"] = third29 }

// tie29 — связь двоих: с какой стороны от другого стоит внутренний; сколько проходов; сколько различий было у него при первом и при последнем.
type tie29 struct {
	side, times, first, last int
}

func (t *tie29) see(s, a *sab) {
	now := sign(s.over() - a.over())
	if now == 0 { // ровно на том же месте — ещё не прошёл (A01)
		return
	}
	if t.side != 0 && now != t.side {
		t.times++
		if t.times == 1 {
			t.first = len(s.licks)
		}
		t.last = len(s.licks)
	}
	t.side = now
}

func (t *tie29) closed() bool { return t != nil && t.times > 1 && t.last > t.first }

type book29 struct {
	own, other map[*sab]map[*sab]*tie29 // свои предки; чужой на место предка
	mate       map[*sab]map[*sab]*sab   // кто этот чужой
	births     int                      // родов у тех, у кого есть предок кроме пространства
	pairs      [2][3]int                // предки, чужие: пар к родам; прошли хоть однажды; замкнулись
	late       int                      // замкнулись в последней трети
	thirds     []*sab
	parents    map[*sab]*sab
	share      []float64       // какая доля нового роженицы ушла третьему
	kinds      map[int]*[3]int // по роду роженицы: пар с предком, прошли, замкнулись
	gap        float64         // вес всей Навы: до родов и после
	end        int
}

// total29 — вес всей Навы внутри пространства, в его мере. Пр здесь не сверить: в родах он становится детьми, а в них это уже их Г (A17);
// П − З сверяет сам код родов (8.137), третий туда входит.
func total29(w *world) (t float64) {
	size := map[*sab]float64{w.car: w.car.size}
	t = w.car.size
	for _, k := range w.kids {
		size[k] = size[k.up] * k.size
		t += size[k]
	}
	return t
}

func (b *book29) meet(w *world) {
	for _, s := range w.kids {
		if s.up == w.car {
			continue
		}
		own, other, mate := map[*sab]*tie29{}, map[*sab]*tie29{}, map[*sab]*sab{}
		for a := s.up; a != w.car; a = a.up {
			fresh := s.from >= w.act-1 || a.from >= w.act-1 // роды были в прошлом акте: СЕЙЧАС началось заново
			t := b.own[s][a]
			if t == nil || fresh {
				t = &tie29{}
			}
			t.see(s, a)
			own[a] = t
			o, u := b.mate[s][a], b.other[s][a]
			if fresh || o != nil && (o.gone || o.up != a.up) {
				o, u = nil, nil
			}
			if o == nil {
				for _, k := range w.kids {
					if k != a && k != s && k.up == a.up && k.kind == a.kind && !k.gone && (o == nil || abs(k.over()-a.over()) < abs(o.over()-a.over())) {
						o = k
					}
				}
				u = &tie29{}
			}
			if o != nil {
				if o.from >= w.act-1 {
					u = &tie29{}
				}
				u.see(s, o)
				mate[a], other[a] = o, u
			}
		}
		b.own[s], b.other[s], b.mate[s] = own, other, mate
	}
}

// tied — роды s: сосчитать пары; отдать третьему новое, что появилось, пока связь с ближайшим предком шла.
func (b *book29) tied(w *world, s *sab, act bool) (*sab, []bool) {
	if s.up == w.car {
		return nil, nil
	}
	b.births++
	var home *sab
	for a := s.up; a != w.car; a = a.up {
		if t := b.own[s][a]; t != nil {
			n := b.kinds[s.kind]
			n[0]++
			if t.times > 0 {
				n[1]++
			}
			if t.closed() {
				n[2]++
			}
		}
		if b.mate[s][a] == nil { // сравнивать только там, где есть и свой, и чужой
			if home == nil && b.own[s][a].closed() {
				home = a
			}
			continue
		}
		for i, t := range []*tie29{b.own[s][a], b.other[s][a]} {
			b.pairs[i][0]++
			if t != nil && t.times > 0 {
				b.pairs[i][1]++
			}
			if t.closed() {
				b.pairs[i][2]++
				if i == 0 && w.act > b.end*2/3 {
					b.late++
				}
			}
		}
		if home == nil && b.own[s][a].closed() {
			home = a
		}
	}
	if home == nil || !act {
		return nil, nil
	}
	t, his := b.own[s][home], make([]bool, len(s.licks))
	part, all := 0.0, 0.0
	for i, l := range s.licks {
		his[i] = i >= t.first && i < t.last
		all += l.size
		if his[i] {
			part += l.size
		}
	}
	b.share = append(b.share, part/all)
	return home, his
}

func third29(out *bufio.Writer, c cfg) {
	for _, raz := range razs18(c) {
		for _, on := range []bool{false, true} {
			q := base18(c, raz)
			q.lid, q.check = c.floors, true
			k, _ := cfg18(q, "в + все")
			k.keeps, k.rooted = "з", true
			b := &book29{own: map[*sab]map[*sab]*tie29{}, other: map[*sab]map[*sab]*tie29{}, mate: map[*sab]map[*sab]*sab{}, parents: map[*sab]*sab{}, end: k.acts, kinds: map[int]*[3]int{matter: {}, mirror: {}}}
			k.meet = b.meet
			k.tied = func(w *world, s *sab) (*sab, []bool) { return b.tied(w, s, on) }
			first := map[int]int{}
			ordinary := 0
			before := 0.0
			whole := false // дети не обрезаны пределом глубины: только тогда вес до и после — одно
			k.onDeliver = func(w *world, s *sab) {
				if first[s.floor] == 0 {
					first[s.floor] = w.act
				}
				if whole = s.floor < k.lid; whole {
					before = total29(w)
				}
			}
			seen := 0
			w := newWorld(k)
			w.each = func(w *world) {
				for _, s := range w.kids {
					if s.born != w.act {
						continue
					}
					if len(s.path) > 2 && s.path[len(s.path)-2:] == "+0" {
						b.thirds = append(b.thirds, s)
					} else {
						ordinary++
					}
				}
			}
			w.afterBirth = func(w *world) {
				if !whole {
					return
				}
				seen++
				b.gap = max(b.gap, math.Abs(total29(w)-before))
			}
			why := w.run()
			kinds, floors, alive, bore := map[string]int{}, map[int]int{}, 0, 0
			here := map[*sab]bool{}
			for _, s := range w.kids {
				here[s] = true
			}
			size := 0.0
			for _, s := range b.thirds {
				kinds[kindName(s.kind)]++
				floors[s.floor]++
				if here[s] {
					alive++
				}
				if s.births > 0 {
					bore++
				}
				size += s.size
			}
			share, _ := mean(b.share)
			fmt.Fprintf(out, "Раз %v, до этажа %d, ключ %v: %.150s; первые роды по этажам %v; вложенных %d; родов %d, до и после — %.1g; обычных детей %d\n",
				raz, c.floors, on, why, first, len(w.kids), seen, b.gap, ordinary)
			pc := func(i, j int) float64 { return 100 * float64(b.pairs[i][j]) / float64(b.pairs[i][0]) }
			fmt.Fprintf(out, "   родов с предком %d; пар %d: предок — прошёл %.1f%%, замкнулась %.1f%%; чужой — прошёл %.1f%%, замкнулась %.1f%%; в последней трети замкнулось %d\n",
				b.births, b.pairs[0][0], pc(0, 1), pc(0, 2), pc(1, 1), pc(1, 2), b.late)
			fmt.Fprintf(out, "   все пары с предком — было, прошло, замкнулось: материи %v, зеркала %v\n", *b.kinds[matter], *b.kinds[mirror])
			if on {
				fmt.Fprintf(out, "   третьих %d: %v, этажи %v; в конце есть %d, рожали сами %d; ушло третьему от нового роженицы %.2f; величина в мере предка %.2g\n",
					len(b.thirds), kinds, floors, alive, bore, share, size/float64(max(1, len(b.thirds))))
			}
			out.Flush()
		}
	}
}
