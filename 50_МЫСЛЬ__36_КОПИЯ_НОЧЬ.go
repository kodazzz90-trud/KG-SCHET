// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__36_КОПИЯ_НОЧЬ.go — к `50_МЫСЛЬ__35_ЗАДАНИЕ_НОЧЬ.md`; числа и выводы — `50_МЫСЛЬ__36_ОТЧЁТ_НОЧЬ.md`.
//
// Правила — те же, что в `50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go` на 8.133, но запись float64, а не 512 знаков, и без отчёта ядра. Звенья Навы, их волны и ответ
// Поля считаются здесь же, тем же правилом; с ядром сверено отдельно (режимы «роды» и «волны»). Сверх ядра, только на копии:
//
//   - конец вложенного (вместо остановки): осн, а, б, в — часть 2 задания;
//   - ответ Поля внутри носителя [Г] — часть 3в; складывать материи или всех; мера — остаток носителя или всё его место [Г].
//
// Мои [Г] в конце вложенного:
//   - кончившийся доживает акт: его последнее новое различие складывается целиком, и только потом он входит к матери;
//   - это идёт до родов того же акта: мать может родить, получив вернувшееся;
//   - кончились в одном акте мать и её ребёнок — сначала входит ребёнок, потом мать.
//
// Запуск:
//
//	go run 50_МЫСЛЬ__36_КОПИЯ_НОЧЬ.go -mode роды    -raz 0.01                 все роды строками ядра (сверка)
//	go run 50_МЫСЛЬ__36_КОПИЯ_НОЧЬ.go -mode волны   -raz 0.01                 волны звеньев и сумма Поля по актам (сверка)
//	go run 50_МЫСЛЬ__36_КОПИЯ_НОЧЬ.go -mode длинный -raz 0.01 -v б -field 1   один прогон до 8-го этажа или до остановки
//	go run 50_МЫСЛЬ__36_КОПИЯ_НОЧЬ.go -mode концы   -raz 0.01 -v осн -cut 4 -max 20000   каждый конец строкой; зеркала с 4-го этажа не вносить
//	go run 50_МЫСЛЬ__36_КОПИЯ_НОЧЬ.go -mode ритм                              часть 3б; так же -mode поле (3в) и -mode согл (3г)
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"
	"strings"
	"sync"
)

const (
	space  = 0
	matter = 1
	mirror = -1
)

func kindName(k int) string {
	return map[int]string{space: "пространство", matter: "материя", mirror: "зеркало"}[k]
}

type lick struct {
	size, y float64
	side    int
}

// link — звено Навы, ещё не сабит.
type link struct {
	face, p      float64
	above, below bool
}

type sab struct {
	id, born, floor int
	kind            int
	path            string // путь рождения: какие по счёту роды матери и сторона; одинаков при разных Разах
	up              *sab
	idx             int
	size            float64 // величина в мере матери; у носителя — что осталось от его звена
	face, p, moved  float64
	base, trace     float64
	out, low        bool
	licks, parts    []lick
	stone           float64
	births, from    int  // родов; акт, с которого идёт нынешняя жизнь
	gone, ate       bool // ate — принимал кончившегося
	nkids           int

	step, stepP, got, gave, in, far, upw, outw, S, place, T, part float64
	stones                                                        bool

	// С начала нынешней жизни: своё, пришло, отдано, ответ Поля Навы, ответ внутри носителя, вернулось от кончившихся.
	aOwn, aGot, aGave, aField, aIn, aBack float64
}

type cfg struct {
	raz      float64
	end      string // "": на первом конце встать, как ядро; осн, а, б, в; буквы можно вместе: бв
	field    int    // 0 — нет; 1 — складывать материи; 2 — складывать всех
	measure  int    // 0 — мера остатка носителя; 1 — всё его место, с вложенными
	floors   int    // дошли до этажа — закончить; 0 — нет
	acts     int
	alone    bool // чужого нет: ни волн, ни Поля (только замер)
	log      func(string)
	wave     func(m, nk int, pz bool, w float64)
	sum      func(s float64)
	maxAlive int
	cut      int             // [Г, только для счёта] зеркала этого этажа и глубже в список не вносить: иначе их ветвь забивает счёт; 0 — вносить всех
	tie      map[[2]int]bool // только для сверки: где ядро, стоя точно на месте, пошло вверх — от округления записи
}

// life — одна жизнь: от рождения до родов или от родов до родов.
type life struct {
	s                                 *sab
	id, mother, floor, kind, n        int
	path                              string
	act, acts                         int
	base, begin, place, share, inside float64 // место рождения; место в начале и в конце жизни; доля чужого; в ней — ответ внутри
}

type ending struct {
	act, floor, kind, motherKind int
	path                         string
	births, orphans              int
	lost, size                   float64 // перевес, пропавший при конце, в мере матери после него; величина кончившегося
	at, mother                   float64 // места кончившегося и матери
	age                          int
}

type world struct {
	cfg
	links []link
	car   *sab
	kids  []*sab
	act   int
	ids   int

	lives     []life
	ends      []ending
	floorAct  map[int]int
	floorWho  map[int]string
	firstWho  map[int]string // кто первым родил на каждом этаже
	bornKids  int
	gapMax    float64 // дети вместе минус мать, наибольшее, в Разах
	gapOver   int     // сколько родов вышло за Раз
	gapAct    int     // первые такие
	gapBirths int
	gapClean  float64 // то же у матерей, никого не принимавших
	worst     float64 // место и Г + Пр до и после конца, наибольшее относительное расхождение
	carBirths []int
}

type stop struct{ msg string }

func (s stop) Error() string { return s.msg }

func halt(format string, a ...any) { panic(stop{fmt.Sprintf(format, a...)}) }

func abs(x float64) float64 { return math.Abs(x) }

func sign(x float64) int {
	switch {
	case x > 0:
		return 1
	case x < 0:
		return -1
	}
	return 0
}

func toShare(x float64) float64 { return (1 + x) / 2 }

func (s *sab) over() float64 { return 2*s.p - 1 + abs(s.moved) }

func (s *sab) differed() float64 {
	if s.kind == matter {
		return s.face - s.moved
	}
	return s.face
}

func (s *sab) center() float64 { return 1 + s.moved - s.face }
func (s *sab) past() bool      { return s.face >= s.center() }

func (s *sab) had() float64 {
	t := 0.0
	for _, l := range s.licks {
		t += l.size
	}
	return t
}

func (s *sab) lean(from float64) float64 {
	t := 0.0
	for _, l := range s.licks {
		t += l.size * (l.y - from)
	}
	return t
}

func (s *sab) sum() float64 { return (1-s.had())*s.base + s.lean(0) }

func toward(y float64, side, kind int, keep float64) float64 {
	edge := float64(side)
	if kind == matter && side < 0 || kind == mirror && side > 0 {
		edge = 0
	}
	return edge + (y-edge)*keep
}

func kindSide(kind int) int {
	if kind == mirror {
		return -1
	}
	return 1
}

func (s *sab) name() string {
	if s.floor == 0 {
		return "носитель (пространство)"
	}
	return fmt.Sprintf("потомок %d (этаж %d, %s, путь %s)", s.id, s.floor, kindName(s.kind), s.path)
}

func (s *sab) ended(raz float64) bool {
	switch s.kind {
	case mirror:
		return s.p-s.moved/2 < raz
	case matter:
		return 1-s.p-s.moved/2 < raz
	}
	return false
}

func (s *sab) exchange() {
	if s.kind == space {
		return
	}
	had := abs(s.moved)
	own := s.face - had
	if s.kind == mirror {
		own = 1 - s.face
	}
	x := abs(s.over())*own - had
	s.p -= x / 2
	if s.kind == mirror {
		s.moved -= x
	} else {
		s.moved += x
		s.face += x
	}
}

func (w *world) start(s *sab, x float64) {
	s.face = w.raz
	s.p = toShare(x)
	side := kindSide(s.kind)
	if s.kind == space {
		if side = -sign(x); side == 0 {
			halt("пространство родилось точно на равенстве")
		}
	}
	s.licks = []lick{{s.face, toward(x, side, s.kind, 1-w.raz), side}}
	s.base = x
	if s.kind == space {
		s.p = toShare(s.sum())
		s.stone += s.p - toShare(x)
	}
	s.moved = 0
	s.exchange()
}

func (s *sab) home() float64 { return toShare(s.base) + s.trace }

func (w *world) swingP(s *sab) float64 {
	raz := w.raz
	if s.kind == space {
		return s.stone
	}
	q := toShare(s.over())
	if s.kind == mirror {
		if q >= .5 {
			halt("%s: зеркало не ниже равенства", s.name())
		}
		nq := q - raz*(.5-q)
		down := q - s.home() // точно на своём месте зеркало бывает в первый акт жизни: по букве правила («ниже — вверх, иначе вниз») — вниз
		if abs(down) < 1e-13 {
			down = 1
			if w.tie[[2]int{w.act, s.id}] {
				down = -1
			}
		}
		if down < 0 {
			nq = q + raz*q
		}
		s.p += nq - q
		return nq - q
	}
	if q <= .5 {
		halt("%s: материя не выше равенства", s.name())
	}
	base := toShare(s.base)
	fwd, back := q+raz*(1-q), q-raz*(q-.5)
	var nq float64
	up := false
	if s.out {
		if z := 1 - fwd; z < raz || z < fwd-base {
			nq, s.out = back, false
		} else {
			nq, up = fwd, true
			if s.low && fwd >= base {
				s.low = false
			}
		}
	} else if 2*back-1 < raz || back-.5 < base-back {
		nq, s.out, s.low, up = fwd, true, true, true
	} else {
		nq = back
	}
	for i := range s.licks {
		l := &s.licks[i]
		if up {
			l.y += raz * (1 - l.y)
		} else {
			l.y -= raz * l.y
		}
	}
	s.p += nq - q
	return nq - q
}

// swingLink — качание шага 6: false — ближе к нижнему краю, шаг вверх.
func swingLink(x, raz float64) float64 {
	if x < 1-x {
		return x + raz*x
	}
	return x - raz*(1-x)
}

// spread — круги одной оси, как в ядре (8.22, 8.75, 8.130). st — камни звеньев (последний — носителя, если он есть), pick — камень вложенного.
func (w *world) spread(st []float64, pz bool) (got, gave []float64) {
	m, raz := len(st), w.raz
	c := m - 1
	scale := func(j int) float64 {
		if w.car != nil && j == c {
			return w.car.size
		}
		return 1
	}
	above, below := make([]float64, m), make([]float64, m)
	for j := 1; j < m; j++ {
		above[j] = (above[j-1] + st[j-1]) * raz / w.links[j-1].face
	}
	if w.wave != nil {
		w.wave(m, len(w.kids), pz, above[c])
	}
	pick := func(k *sab) float64 {
		if pz {
			return k.stepP
		}
		return k.step
	}
	top := w.car
	if top != nil {
		top.S, top.upw, top.T, top.nkids = 0, 0, 0, 0
	}
	for _, k := range w.kids {
		k.S, k.upw, k.T, k.nkids = 0, 0, 0, 0
	}
	for i := len(w.kids) - 1; i >= 0; i-- {
		k := w.kids[i]
		k.place = (1 + k.S) * k.size
		k.up.S += k.place
		k.up.nkids++
		k.outw = (pick(k) + k.upw) * raz * k.size
		k.up.upw += k.outw
	}
	if top != nil {
		below[c] = top.upw
	}
	for j := m - 2; j >= 0; j-- {
		below[j] = (below[j+1] + st[j+1]) * raz * w.links[j].face * scale(j+1)
	}
	geo := func(n int) float64 { return raz * (1 - math.Pow(raz, float64(n))) / (1 - raz) }
	got, gave = make([]float64, m), make([]float64, m)
	for k := 0; k < m; k++ {
		g := geo(k) + geo(m-1-k)
		if len(w.kids) > 0 && k == c {
			g += raz
		}
		gave[k] = g * st[k]
		got[k] = above[k] + below[k]
	}
	if len(w.kids) > 0 {
		for _, k := range w.kids {
			k.part = 0
			if k.up.nkids > 1 {
				k.part = k.outw / (k.up.S - k.place)
				k.up.T += k.part
			}
		}
		top.in, top.far = above[c], geo(c)
		for _, k := range w.kids {
			b := k.up
			stone := st[c]
			if b != top {
				stone = pick(b)
			}
			k.in = stone*raz/b.S + b.in
			k.far = 1 + b.far
			if b.nkids > 1 {
				k.in += raz * (b.T - k.part)
				k.far += raz
			}
			k.far *= raz
			k.got = k.in + k.upw
			per := k.far
			if k.nkids > 0 {
				per += raz
			}
			k.gave = per * pick(k)
		}
	}
	return got, gave
}

func (w *world) trade(s *sab, got, gave float64) {
	net := got - gave
	s.p += net
	switch s.kind {
	case space:
		dx := 2 * net / s.had()
		for i := range s.licks {
			s.licks[i].y += dx
		}
	case matter:
		for i := range s.licks {
			s.licks[i].y += 2 * net
		}
	case mirror:
		s.trace += w.raz * got
	}
	s.exchange()
}

func (w *world) held(s *sab) {
	if s.kind == mirror && s.over() >= 0 || s.kind == matter && s.over() <= 0 {
		halt("%s: после кругов вышел из своей половины", s.name())
	}
}

func (w *world) settle(s *sab) {
	had := s.had()
	x, g := s.differed()-had, 1-had
	if x < 0 {
		halt("%s: новое различие меньше нуля (%.3g; своё %.3g, ответ внутри носителя за жизнь %.3g) (8.117)", s.name(), x, s.step, s.aIn)
	}
	if x >= g {
		halt("%s: новому различию не хватило своей Г", s.name())
	}
	beyond := func(when string) {
		for _, l := range s.licks {
			if abs(l.y) >= 1 {
				halt("%s: различие вышло за полную П или З %s (место %.5f, величина %.5f) (8.113, 8.131)", s.name(), when, l.y, l.size)
			}
		}
	}
	beyond("от волны")
	at, side := s.over(), 0
	switch s.kind {
	case space:
		if side = -sign(at); side == 0 {
			halt("%s: целое точно на равенстве", s.name())
		}
	case matter:
		side = -sign(s.lean(at))
	case mirror:
		at = s.base
		side = -sign(s.lean(at))
	}
	if side == 0 {
		side = kindSide(s.kind)
	}
	was := s.sum()
	keep := (g - x) / g
	for i := range s.licks {
		l := &s.licks[i]
		l.y = toward(l.y, l.side, s.kind, keep)
	}
	if x > 0 {
		s.licks = append(s.licks, lick{x, toward(at, side, s.kind, 1-w.raz), side})
	}
	if s.kind == space {
		s.stone = (s.sum() - was) / 2
		s.p += s.stone
	}
	s.exchange()
	beyond("после своего ухода")
}

// fieldInside — ответ Поля внутри каждого носителя [Г] (часть 3в): сумма величина · перевес его вложенных (один этаж, без внуков [Г]); ответ — Раз от
// неё, каждому вложенному в его мере один (8.27), знак по A19. Кого складывать и в какой мере — cfg.
func (w *world) fieldInside() {
	if w.field == 0 || w.car == nil {
		return
	}
	sum, place := map[*sab]float64{}, map[*sab]float64{}
	for i := len(w.kids) - 1; i >= 0; i-- {
		k := w.kids[i]
		place[k.up] += k.size * (1 + place[k])
		if w.field == 2 || k.kind == matter {
			sum[k.up] += k.size * (2*k.p - 1)
		}
	}
	for _, k := range w.kids {
		a := w.raz * sum[k.up]
		if w.measure == 1 {
			a /= 1 + place[k.up]
		}
		k.face -= a
		k.aIn -= a
	}
}

func (w *world) absorb(k *sab) {
	m := k.up
	if m == w.car {
		halt("кончился %s, мать — пространство", k.name())
	}
	totals := func() float64 { // место матери вместе со всеми, кто в ней, в мере её матери (8.19)
		for _, j := range w.kids {
			j.S = 0
		}
		for i := len(w.kids) - 1; i >= 0; i-- {
			j := w.kids[i]
			j.up.S += j.size * (1 + j.S)
		}
		return m.size * (1 + m.S)
	}
	p0, pr0 := totals(), m.had()+k.size*k.had()
	if strings.Contains(w.end, "в") {
		pr0 = m.had() + k.size // и Г ребёнка — прежними различиями
	}
	raz, sg, xm, xk := w.raz, k.size, m.over(), k.over()
	W := 1 + sg
	x := xm
	if strings.Contains(w.end, "б") {
		x = (xm + sg*xk) / W // целое до и после конца одно
	}
	lost := (xm+sg*xk)/W - x
	at := xm
	if m.kind == mirror {
		at = m.base
	}
	for i := range m.licks {
		m.licks[i].size /= W
		if m.kind == matter {
			m.licks[i].y += x - xm // как от волны (8.126); у зеркала волна различий не трогает
		}
	}
	if m.kind == mirror {
		m.trace += raz * (x - xm) / 2 // след от пришедшей волны (8.78)
	}
	back := 0.0
	add := func(l lick) {
		back += l.size
		m.licks = append(m.licks, l)
	}
	gk := 1.0
	for _, l := range k.licks {
		gk -= l.size
		if strings.Contains(w.end, "а") {
			if l.side = sign(l.y - at); l.side == 0 {
				l.side = kindSide(m.kind)
			}
		}
		l.size *= sg / W
		add(l)
	}
	if strings.Contains(w.end, "в") {
		all := 0.0
		for _, l := range k.parts {
			all += l.size
		}
		for _, l := range k.parts {
			l.size *= gk * sg / (W * all)
			add(l)
		}
	}
	n := 0
	for _, j := range w.kids {
		switch j.up {
		case m:
			j.size /= W
		case k:
			j.up, j.size = m, j.size*sg/W
			n++
		}
	}
	m.size *= W
	m.moved, m.face, m.p = 0, m.had(), toShare(x)
	m.aBack += back
	m.ate = true
	m.exchange()
	for i, j := range w.kids {
		if j == k {
			w.kids = append(w.kids[:i:i], w.kids[i+1:]...)
			break
		}
	}
	// Место цело; Пр (сумма различий) цел, значит, цела и Г: вместе они ровно 1 + sg в прежней мере матери, W — в новой.
	w.worst = max(w.worst, abs(totals()/p0-1), abs(m.had()*W/pr0-1))
	w.ends = append(w.ends, ending{w.act, k.floor, k.kind, m.kind, k.path, k.births, n, lost, sg, xk, xm, w.act - k.born})
}

func (w *world) deliver(s *sab) {
	raz := w.raz
	all, at := s.differed(), s.over()
	rest := 1 - all
	place := at
	if s.kind == mirror {
		place = 2*s.home() - 1
	}
	who := fmt.Sprintf("звено %d", len(w.links))
	if s != w.car {
		names := []string{"пространство", "ребёнок", "внук", "правнук", "праправнук"}
		f := fmt.Sprintf("этаж %d", s.floor)
		if s.floor < len(names) {
			f = names[s.floor]
		}
		who = fmt.Sprintf("потомок %d (%s, %s", s.id, f, kindName(s.kind))
		if s.up != w.car {
			who += fmt.Sprintf(", мать — потомок %d", s.up.id)
		}
		who += ")"
	}
	text := fmt.Sprintf("Роды — акт %d, %s, роды %d-е — мать (%s): место рождения %.5f, сейчас %.5f (до взятия), Пр из различий %.5f, взятое %.5f, различий %d; дети:",
		w.act, who, s.births+1, kindName(s.kind), s.base, at, all, abs(s.moved), len(s.licks))
	var kids []*sab
	lean := 0.0
	for _, side := range []int{1, -1} {
		var parts []lick
		size, sum := 0.0, 0.0
		for _, l := range s.licks {
			if l.side == side {
				parts = append(parts, l)
				size += l.size
				sum += l.size * l.y
			}
		}
		if len(parts) == 0 {
			continue
		}
		lean += sum
		y := sum / size
		kind := matter
		if y < 0 {
			kind = mirror
		}
		text += fmt.Sprintf(" [%s: перевес %.5f, Пр %.5f от матери, частей %d]", kindName(kind), y, size/all, len(parts))
		if s.kind != space && (kind != s.kind || y == 0) {
			halt("%s: ребёнок рода «%s» (место %.5f) — род сменился (8.120)", s.name(), kindName(kind), y)
		}
		if s.kind == space && abs(y) < raz {
			halt("ребёнок пространства ближе Раза к равенству")
		}
		k := &sab{born: w.act, from: w.act, floor: s.floor + 1, kind: kind, up: s, size: size / rest, out: true, parts: parts,
			path: s.path + fmt.Sprintf("%d%s", s.births+1, map[int]string{1: "+", -1: "-"}[side])}
		w.start(k, y)
		if k.past() {
			halt("%s: рождается уже за порогом, место %.5f, ближе Раза к краю: %v (8.94)", k.name(), y, k.ended(raz))
		}
		kids = append(kids, k)
	}
	gap := (lean/all - place) / raz
	text += fmt.Sprintf("; дети вместе минус мать: %.4f Раза", gap)
	if w.log != nil {
		w.log(text)
	}
	if len(kids) == 2 && kids[0].size == kids[1].size {
		halt("величины детей точно равны")
	}
	if s.kind != space {
		w.gapBirths++
		w.gapMax = max(w.gapMax, abs(gap))
		if !s.ate {
			w.gapClean = max(w.gapClean, abs(gap))
		}
		if abs(gap) > 1 {
			w.gapOver++
			if w.gapAct == 0 {
				w.gapAct = w.act
			}
		}
	} else {
		w.carBirths = append(w.carBirths, w.act)
	}
	mother := -1
	if s != w.car {
		mother = s.up.id
	}
	alien := s.aGot + abs(s.aField) + abs(s.aIn)
	begin := s.base
	if n := len(w.lives); n > 0 && s.births > 0 {
		for i := n - 1; i >= 0; i-- {
			if w.lives[i].s == s {
				begin = w.lives[i].place
				break
			}
		}
	}
	w.lives = append(w.lives, life{s: s, id: s.id, mother: mother, floor: s.floor, kind: s.kind, n: s.births + 1, path: s.path, act: w.act, acts: w.act - s.from,
		base: s.base, begin: begin, place: at, share: alien / all, inside: abs(s.aIn) / all})
	s.aOwn, s.aGot, s.aGave, s.aField, s.aIn, s.aBack = 0, 0, 0, 0, 0, 0
	s.from = w.act
	s.births++
	if w.firstWho[s.floor] == "" {
		w.firstWho[s.floor] = fmt.Sprintf("акт %d %s %s", w.act, kindName(s.kind), s.path)
	}

	base, from := s.base, at
	if s.kind == space {
		from = s.base
	}
	w.start(s, from)
	if s.kind == mirror {
		s.licks = []lick{{raz, toward(base, -1, mirror, 1-raz), -1}}
	}
	s.base = base
	for _, k := range w.kids {
		if k.up == s {
			k.size /= rest
		}
	}
	s.size *= rest
	for _, k := range kids {
		k.id = w.ids
		w.ids++
		if w.cut > 0 && k.kind == mirror && k.floor >= w.cut {
			continue
		}
		w.kids = append(w.kids, k)
	}
	w.bornKids += len(kids)
	if w.floorAct[s.floor+1] == 0 {
		w.floorAct[s.floor+1] = w.act
		w.floorWho[s.floor+1] = fmt.Sprintf("от %s %s", kindName(s.kind), s.path)
	}
}

func (w *world) hold() {
	raz := w.raz
	st, sp := make([]float64, 0, len(w.links)+1), make([]float64, 0, len(w.links)+1)
	for i := range w.links {
		l := &w.links[i]
		f, p := swingLink(l.face, raz), swingLink(l.p, raz)
		st = append(st, abs(f-l.face))
		sp = append(sp, p-l.p)
		l.face, l.p = f, p
	}
	own := func(s *sab) {
		s.step = raz * (1 - s.differed())
		s.stepP = w.swingP(s)
	}
	if w.car != nil {
		own(w.car)
		st, sp = append(st, w.car.step), append(sp, w.car.stepP)
	}
	for _, k := range w.kids {
		own(k)
	}
	mute := func() {
		if w.alone {
			for _, k := range append([]*sab{w.car}, w.kids...) {
				if k != nil {
					k.got, k.gave = 0, 0
				}
			}
		}
	}
	got, gave := w.spread(sp, true)
	c := len(st) - 1
	if w.car != nil {
		w.car.got, w.car.gave = got[c], gave[c]
	}
	mute()
	for i := range w.links {
		w.links[i].p += got[i] - gave[i]
	}
	if w.car != nil {
		w.trade(w.car, w.car.got, w.car.gave)
	}
	for _, k := range w.kids {
		w.trade(k, k.got, k.gave)
	}
	got, gave = w.spread(st, false)
	if w.car != nil {
		w.car.got, w.car.gave = got[c], gave[c]
	}
	mute()
	cast := func(s *sab) {
		s.face += s.got - s.gave
		s.aGot += s.got
		s.aGave += s.gave
	}
	gone := 0
	for _, k := range w.kids {
		cast(k)
		if k.ended(raz) {
			k.gone = true
			gone++
			continue
		}
		w.held(k)
	}
	for i := range w.links {
		l := &w.links[i]
		l.face += got[i] - gave[i]
		l.note()
	}
	if w.car != nil {
		cast(w.car)
	}
	if gone > 0 && w.end == "" {
		for _, k := range w.kids {
			if k.gone {
				halt("кончился %s: родился на акте %d на месте %.5f, перевес до взятия %.5f, сам рожал: %d", k.name(), k.born, k.base, k.over(), k.births)
			}
		}
	}

	// Ответ Поля на сумму всей Навы (A21, 8.27).
	F, S := 1.0, 0.0
	for i := range w.links {
		S += (2*w.links[i].p - 1) * F
		F *= w.links[i].face
	}
	if w.car != nil {
		F *= w.car.size
		S += (2*w.car.p - 1) * F
		w.car.T = F
		for _, k := range w.kids {
			k.T = k.up.T * k.size
			S += (2*k.p - 1) * k.T
		}
	}
	if w.sum != nil {
		w.sum(S)
	}
	a := raz * S
	for i := range w.links {
		w.links[i].face -= a
	}
	answer := func(s *sab) {
		if !w.alone {
			s.face -= a
			s.aField -= a
		}
	}
	if w.car != nil {
		answer(w.car)
	}
	for _, k := range w.kids {
		answer(k)
	}
	w.fieldInside()

	if w.car == nil {
		for i := range w.links {
			if l := w.links[i]; l.face >= 1-l.face {
				w.event(i)
			}
		}
		if w.car != nil {
			return
		}
		l := w.links[len(w.links)-1]
		l.face += raz * l.face
		l.note()
		w.links = append(w.links, l)
		if l.face >= 1-l.face {
			w.event(len(w.links) - 1)
		}
		return
	}
	each := func(s *sab) {
		s.face += s.step
		s.aOwn += s.step
		w.settle(s)
	}
	each(w.car)
	for _, k := range w.kids {
		each(k)
	}
	if gone > 0 { // конец вложенного: после его последнего различия, до родов; сначала глубокие
		for i := len(w.kids) - 1; i >= 0; i-- {
			if k := w.kids[i]; k.gone {
				w.absorb(k)
			}
		}
	}
	nk := len(w.kids)
	if w.car.past() {
		w.deliver(w.car)
	}
	for i := 0; i < nk; i++ {
		if w.kids[i].past() {
			w.deliver(w.kids[i])
		}
	}
}

func (l *link) note() {
	l.above = l.above || l.p > .5
	l.below = l.below || l.p < .5
}

func (w *world) event(i int) {
	if i != len(w.links)-1 {
		halt("первым инвертирует звено %d, а глубже есть ещё", i)
	}
	l := w.links[i]
	if !(l.above && l.below) {
		halt("первый сабит — не пространство")
	}
	w.links = w.links[:i]
	w.car = &sab{id: -1, born: w.act, from: w.act, kind: space, size: 1, out: true}
	w.start(w.car, 2*l.p-1)
}

func newWorld(c cfg) *world {
	return &world{cfg: c, links: []link{{face: c.raz, p: .5}}, floorAct: map[int]int{}, floorWho: map[int]string{}, firstWho: map[int]string{}}
}

// run — прогон до остановки, до этажа или до числа актов. Возвращает, почему кончил.
func (w *world) run() (why string) {
	defer func() {
		if r := recover(); r != nil {
			s, ok := r.(stop)
			if !ok {
				panic(r)
			}
			why = fmt.Sprintf("ВСТАЛО на акте %d: %s", w.act, s.msg)
		}
	}()
	for w.act < w.acts {
		w.act++
		w.hold()
		if w.floors > 0 && w.floorAct[w.floors] > 0 {
			return fmt.Sprintf("дошло до этажа %d на акте %d", w.floors, w.act)
		}
		if w.maxAlive > 0 && len(w.kids) > w.maxAlive {
			return fmt.Sprintf("акт %d: вложенных больше %d — предел прогона", w.act, w.maxAlive)
		}
	}
	return fmt.Sprintf("прошло %d актов — предел прогона", w.act)
}

var razes = []float64{.034, .02, .01, .007, .005, .0034}

func parallel(n int, f func(i int)) {
	var wg sync.WaitGroup
	lim := make(chan bool, 4)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			lim <- true
			f(i)
			<-lim
		}()
	}
	wg.Wait()
}

func mean(x []float64) (m, sd float64) {
	if len(x) == 0 {
		return math.NaN(), math.NaN()
	}
	for _, v := range x {
		m += v
	}
	m /= float64(len(x))
	for _, v := range x {
		sd += (v - m) * (v - m)
	}
	return m, math.Sqrt(sd / float64(len(x)))
}

func (w *world) report(why string) string {
	var b strings.Builder
	p := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }
	vn := w.end
	p("Раз %v, конец «%s», ответ внутри носителя %d (мера %d): %s", w.raz, vn, w.field, w.measure, why)
	p("  роды пространства: %v", w.carBirths)
	var fs []int
	for f := range w.floorAct {
		fs = append(fs, f)
	}
	sort.Ints(fs)
	for _, f := range fs {
		p("  этаж %d: первые на акте %d (%.2f/Раз), %s", f, w.floorAct[f], float64(w.floorAct[f])*w.raz, w.floorWho[f])
	}
	km, kz, orph, bore, toMir := 0, 0, 0, 0, 0
	lm, lsum := 0.0, 0.0
	for _, e := range w.ends {
		if e.kind == matter {
			km++
		} else {
			kz++
		}
		if e.motherKind == mirror {
			toMir++
		}
		orph += e.orphans
		if e.births > 0 {
			bore++
		}
		lm = max(lm, abs(e.lost))
		lsum += abs(e.lost)
	}
	p("  родилось %d, живёт %d, кончилось %d (%.3f): материй %d, зеркал %d; сами рожали %d, осиротевших внуков %d", w.bornKids, len(w.kids), len(w.ends),
		float64(len(w.ends))/float64(max(w.bornKids, 1)), km, kz, bore, orph)
	if n := len(w.ends); n > 0 {
		p("  первый конец: акт %d, путь %s; перевес, пропавший за один конец: наибольший %.4f оси = %.2f Раза, средний %.5f = %.3f Раза; место и Г+Пр сошлись до %.1g",
			w.ends[0].act, w.ends[0].path, lm, lm/w.raz, lsum/float64(n), lsum/float64(n)/w.raz, w.worst)
	}
	p("  дети минус мать: наибольшее %.3f Раза; больше Раза %d из %d родов, впервые на акте %d; у матерей, никого не принимавших, наибольшее %.3f", w.gapMax, w.gapOver, w.gapBirths, w.gapAct, w.gapClean)
	return b.String()
}

func main() {
	var c cfg
	mode := flag.String("mode", "длинный", "")
	flag.Float64Var(&c.raz, "raz", .01, "")
	flag.StringVar(&c.end, "v", "", "")
	flag.IntVar(&c.field, "field", 0, "")
	flag.IntVar(&c.measure, "measure", 0, "")
	flag.IntVar(&c.floors, "floors", 0, "")
	flag.IntVar(&c.acts, "acts", 20000, "")
	flag.IntVar(&c.maxAlive, "max", 60000, "")
	flag.IntVar(&c.cut, "cut", 0, "")
	tie := flag.String("tie", "", "файл для сверки: акт, номер, вверх ли")
	flag.Parse()
	if f, err := os.Open(*tie); err == nil {
		c.tie = map[[2]int]bool{}
		for {
			var act, id int
			var up bool
			if _, err := fmt.Fscan(f, &act, &id, &up); err != nil {
				break
			}
			c.tie[[2]int{act, id}] = up
		}
	}
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	switch *mode {
	case "роды":
		c.log = func(s string) { fmt.Fprintln(out, s) }
		w := newWorld(c)
		fmt.Fprintln(out, w.run())
	case "волны":
		c.wave = func(m, nk int, pz bool, x float64) { fmt.Fprintf(out, "W %d %d %.17g\n", m, nk, x) }
		c.sum = func(s float64) { fmt.Fprintf(out, "F %.17g\n", s) }
		newWorld(c).run()
	case "длинный":
		w := newWorld(c)
		fmt.Fprint(out, w.report(w.run()))
	case "концы": // каждый конец строкой; зеркала глубже -cut в счёт не идут
		w := newWorld(c)
		why := w.run()
		for _, e := range w.ends {
			fmt.Fprintf(out, "конец: акт %d, этаж %d, %s, прожил %.3f/Раз, рожал %d, внуков %d; величина %.4f, место %.4f, мать %.4f; пропало %+.5f оси = %+.3f Раза; путь %s\n",
				e.act, e.floor, kindName(e.kind), float64(e.age)*c.raz, e.births, e.orphans, e.size, e.at, e.mother, e.lost, e.lost/c.raz, e.path)
		}
		fmt.Fprint(out, w.report(why))
	case "ритм":
		rhythm(out)
	case "поле":
		fieldMode(out)
	case "согл":
		accord(out)
	}
}

// term — жизнь сабита без чужого, в мере акты · Раз, если порог пройден на месте x (перевес до взятия): своё новое — Раз от Г, Г убывает как
// exp(−t), порог — где Пр вместе со взятым равен Г. Это формула правил 8.94 и 8.111 [прочтение], ядро её не знает.
func term(kind int, x float64) float64 {
	switch kind {
	case matter:
		return math.Log((2 + x) / (1 + x))
	case mirror:
		return math.Log(2 - abs(x))
	}
	return math.Ln2
}

// rhythm — часть 3б: жизни при шести Разах; рядом — те же сабиты без чужого.
func rhythm(out *bufio.Writer) {
	type res struct {
		w, a   *world
		why    string
		byPath map[string]life
	}
	rs := make([]res, len(razes))
	parallel(len(razes), func(i int) {
		c := cfg{raz: razes[i], end: "осн", acts: int(5.8 / razes[i]), maxAlive: 30000}
		w := newWorld(c)
		why := w.run()
		c.alone = true
		a := newWorld(c)
		a.run()
		rs[i] = res{w, a, why, map[string]life{}}
		for _, l := range w.lives {
			rs[i].byPath[fmt.Sprint(l.path, "|", l.n)] = l
		}
	})
	fmt.Fprintf(out, "Жизнь = акты · Раз. Прогоны до 5,8/Раз актов.\n")
	for i, r := range rs {
		fmt.Fprintf(out, "Раз %v: %s; жизней %d\n", razes[i], r.why, len(r.w.lives))
	}
	show := func(path string, n int) {
		fmt.Fprintf(out, "путь «%s», жизнь %d:", path, n)
		for _, r := range rs {
			if l, ok := r.byPath[fmt.Sprint(path, "|", n)]; ok {
				fmt.Fprintf(out, "  %.3f (место %+.3f, по формуле %.3f)", float64(l.acts)*r.w.raz, l.place, term(l.kind, l.place))
			} else {
				fmt.Fprint(out, "  —")
			}
		}
		fmt.Fprintln(out)
	}
	for _, p := range []string{"", "1+", "1-", "2+", "2-", "1+1+", "1+1-", "1-1+", "1-1-", "1+1+1+", "1+1+1-", "1-1-1-", "1-1-1+"} {
		for n := 1; n <= 4; n++ {
			show(p, n)
		}
	}
	for i, r := range rs {
		raz := razes[i]
		alone := map[string]life{}
		for _, l := range r.a.lives {
			alone[fmt.Sprint(l.path, "|", l.n)] = l
		}
		for _, kind := range []int{space, matter, mirror} {
			var life, off, diff, share, acts []float64
			for _, l := range r.w.lives {
				if l.kind != kind {
					continue
				}
				t := float64(l.acts) * raz
				life = append(life, t)
				off = append(off, t-term(kind, l.place))
				acts = append(acts, abs(t-term(kind, l.place))/raz)
				share = append(share, l.share)
				if a, ok := alone[fmt.Sprint(l.path, "|", l.n)]; ok {
					diff = append(diff, abs(float64(a.acts-l.acts))*raz)
				}
			}
			ml, sl := mean(life)
			mo, so := mean(off)
			md, _ := mean(diff)
			ms, _ := mean(share)
			mx := 0.0
			for _, x := range acts {
				mx = max(mx, x)
			}
			fmt.Fprintf(out, "Раз %v, %s: жизней %d; жизнь в среднем %.3f, разброс %.4f; жизнь минус формула места %+.4f, разброс %.4f (наибольшее %.1f акта); доля чужого %.4f; без чужого те же жизни отличаются на %.4f\n",
				raz, kindName(kind), len(life), ml, sl, mo, so, mx, ms, md)
		}
	}
}

// fieldMode — часть 3в: доля чужого в Пр за жизнь, без ответа внутри носителя и с ним.
func fieldMode(out *bufio.Writer) {
	rz := []float64{.1, .034, .01, .0034}
	type key struct{ f, m, r int }
	got := map[key]*world{}
	why := map[key]string{}
	var ks []key
	for _, fm := range [][2]int{{0, 0}, {1, 0}, {1, 1}, {2, 0}, {2, 1}} {
		for r := range rz {
			ks = append(ks, key{fm[0], fm[1], r})
		}
	}
	var mu sync.Mutex
	parallel(len(ks), func(i int) {
		k := ks[i]
		w := newWorld(cfg{raz: rz[k.r], end: "осн", field: k.f, measure: k.m, floors: 8, acts: 20000, maxAlive: 20000})
		s := w.run()
		mu.Lock()
		got[k], why[k] = w, s
		mu.Unlock()
	})
	for _, k := range ks {
		w := got[k]
		fmt.Fprintf(out, "складывать: %s; мера: %s; Раз %v: %s\n", []string{"нет ответа", "материи", "всех"}[k.f], []string{"остаток носителя", "всё его место"}[k.m], rz[k.r], why[k])
		for _, p := range []string{"1+", "1-", "1+1+", "1-1-"} {
			for _, l := range w.lives {
				if l.path == p {
					fmt.Fprintf(out, "   «%s» жизнь %d: доля чужого %.4f (ответ внутри %.4f), акты·Раз %.3f, место %+.3f\n", p, l.n, l.share, l.inside, float64(l.acts)*w.raz, l.place)
				}
			}
		}
		for _, kind := range []int{matter, mirror} {
			var sh []float64
			for _, l := range w.lives {
				if l.kind == kind {
					sh = append(sh, l.share)
				}
			}
			m, _ := mean(sh)
			fmt.Fprintf(out, "   %s, все жизни (%d): доля чужого в среднем %.4f\n", kindName(kind), len(sh), m)
		}
	}
}

// accord — часть 3г, согласованность: разброс жизней вложенных одного носителя против таких же наборов того же этажа от разных матерей. Набор
// такой же: вместо каждого — случайный того же этажа, рода, стороны рождения и той же по счёту жизни. 400 перестановок.
func accord(out *bufio.Writer) {
	// Чтобы сравнивать одно и то же, берутся только этажи 2–4. Мера остатка сюда не входит: с ней ядро встаёт до вторых жизней (режим «поле»).
	// Два счёта: сама жизнь; жизнь минус то, что дано местом (term), — чтобы отделить общее место от общего Поля.
	type job struct {
		f, m, r int
		rest    bool
	}
	var js []job
	for _, rest := range []bool{false, true} {
		for _, fm := range [][2]int{{0, 0}, {1, 1}, {2, 1}} {
			for r := range razes {
				js = append(js, job{fm[0], fm[1], r, rest})
			}
		}
	}
	text := make([]string, len(js))
	parallel(len(js), func(i int) {
		j := js[i]
		raz := razes[j.r]
		w := newWorld(cfg{raz: raz, end: "осн", field: j.f, measure: j.m, acts: int(5.8 / raz), maxAlive: 20000, cut: 5})
		why := w.run()
		rnd := rand.New(rand.NewSource(1))
		type stratum struct {
			floor, kind, n int
			side           byte
		}
		pool := map[stratum][]float64{}
		type fam struct{ mother, kind int }
		type member struct {
			v float64
			s stratum
		}
		fams := map[fam][]member{}
		for _, l := range w.lives {
			if l.floor < 2 || l.floor > 4 {
				continue // у пространства один носитель на всех: сравнить не с кем
			}
			s := stratum{l.floor, l.kind, l.n, l.path[len(l.path)-1]}
			v := float64(l.acts) * raz
			if j.rest {
				v -= term(l.kind, l.place)
			}
			pool[s] = append(pool[s], v)
			f := fam{l.mother, l.kind}
			fams[f] = append(fams[f], member{v, s})
		}
		var order []fam
		for f, m := range fams {
			if len(m) >= 2 {
				order = append(order, f)
			}
		}
		sort.Slice(order, func(a, b int) bool { return order[a].mother < order[b].mother })
		b := fmt.Sprintf("%s; складывать %d, Раз %v: %s;", map[bool]string{false: "жизнь", true: "жизнь без места"}[j.rest], j.f, raz, why)
		// Сходятся ли со временем: разброс внутри семьи отдельно по номеру жизни.
		type at struct{ mother, kind, n int }
		by := map[at][]float64{}
		for f, ms := range fams {
			for _, m := range ms {
				a := at{f.mother, f.kind, m.s.n}
				by[a] = append(by[a], m.v)
			}
		}
		// То же по одним и тем же семьям: только тем, где четвёртую жизнь прожили хотя бы двое, и только по этим двоим (или больше).
		deep := map[int]int{}
		for _, l := range w.lives {
			deep[l.id] = max(deep[l.id], l.n)
		}
		same := map[at][]float64{}
		for _, l := range w.lives {
			if l.floor >= 2 && l.floor <= 4 && deep[l.id] >= 4 && l.n <= 4 {
				v := float64(l.acts) * raz
				if j.rest {
					v -= term(l.kind, l.place)
				}
				a := at{l.mother, l.kind, l.n}
				same[a] = append(same[a], v)
			}
		}
		for _, kind := range []int{matter, mirror} {
			b += fmt.Sprintf(" {одни и те же %s:", kindName(kind))
			for n := 1; n <= 4; n++ {
				t, u, c := 0.0, 0.0, 0
				for a, x := range same {
					if a.kind == kind && a.n == n && len(x) > 1 {
						m, sd := mean(x)
						t += sd
						u += m
						c++
					}
				}
				if c > 0 {
					b += fmt.Sprintf(" %.4f (средняя жизнь %.3f, разброс к ней %.3f)", t/float64(c), u/float64(c), t/u)
				}
				if n == 4 {
					b += fmt.Sprintf(", семей %d}", c)
				}
			}
		}
		for _, kind := range []int{matter, mirror} {
			for n := 1; n <= 4; n++ {
				t, c := 0.0, 0
				for a, x := range by {
					if a.kind == kind && a.n == n && len(x) > 1 {
						_, sd := mean(x)
						t += sd
						c++
					}
				}
				if c > 0 {
					b += fmt.Sprintf(" [%s, жизнь %d: %.4f, семей %d]", kindName(kind), n, t/float64(c), c)
				}
			}
		}
		for _, kind := range []int{matter, mirror} {
			spread := func(pick func(member) float64) float64 {
				t, n := 0.0, 0
				for _, f := range order {
					if f.kind != kind {
						continue
					}
					x := make([]float64, len(fams[f]))
					for i, m := range fams[f] {
						x[i] = pick(m)
					}
					_, sd := mean(x)
					t += sd
					n++
				}
				if n == 0 {
					return math.NaN()
				}
				return t / float64(n)
			}
			own := spread(func(m member) float64 { return m.v })
			var rs []float64
			less := 0
			for range 400 {
				s := spread(func(m member) float64 { p := pool[m.s]; return p[rnd.Intn(len(p))] })
				rs = append(rs, s)
				if s <= own {
					less++
				}
			}
			mr, sr := mean(rs)
			n := 0
			for _, f := range order {
				if f.kind == kind {
					n++
				}
			}
			b += fmt.Sprintf(" %s — семей %d, разброс %.4f, у случайных %.4f ± %.4f, отношение %.3f, случайных не больше: %d из 400;", kindName(kind), n, own, mr, sr, own/mr, less)
		}
		text[i] = b
	})
	for _, t := range text {
		fmt.Fprintln(out, t)
	}
}
