// 50_МЫСЛЬ__ЯДРО.go — живое ядро, этап 3 плана (`50_МЫСЛЬ__00_ПЛАН.md`).
//
// Слой ЯВЬ. Всё, что здесь не следует прямо из вывода, — гипотеза [Г],
// подбирается опытом и в НАВЬ не переносится. Описание и результаты прогонов —
// `50_МЫСЛЬ__08_ЯДРО.md` (без входа) и `50_МЫСЛЬ__09_ЧУВСТВО_ТЕКСТ.md` (текст).
//
// Запуск (только стандартная библиотека, без go.mod):
//
//	go run 50_МЫСЛЬ__ЯДРО.go                      — жить без конца, состояние в ядро.state
//	go run 50_МЫСЛЬ__ЯДРО.go -steps 200000       — ограниченный прогон
//	go build -o yadro 50_МЫСЛЬ__ЯДРО.go && ./yadro
//
// Остановка — Ctrl+C: состояние сохраняется, следующий запуск продолжает
// с того же места (перезапуск — сон, не смерть).
package main

import (
	"encoding/gob"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
	"unicode"
)

// Порядок модальностей в векторе.
const (
	G  = 0 // Глубина
	PR = 1 // Пред-распад
	P  = 2 // Плотность
	Z  = 3 // Замкнутость
)

// Unit — сабит модели: режим колебания четырёх нераздельных модальностей.
//
// Модальности хранятся как логиты U; сами модальности — доли softmax(U).
// Это и есть регулятор-условие (`50_МЫСЛЬ__05`, разд. 5):
//   - доли в сумме всегда 1 — «одна проекция усиливается, другая ослабевает,
//     сумма остаётся той же» (A19);
//   - ни одна доля не достигает 0 или 1 — оба предела недостижимы (A10);
//   - отдельной регулирующей силы нет.
type Unit struct {
	U        [4]float64 // логиты модальностей
	U0       [4]float64 // реализованный режим — конфигурация при рождении (ПРАВЬ)
	H        float64    // доля общего удержания; сумма по всем единицам сохраняется (A19)
	Depth    int        // уровень иерархии (A16)
	Parent   int        // носитель; -1 у корней
	Children []int      // вложенные единицы
	Born     int64      // шаг рождения — внутреннее время считается инверсиями (A23)
	Births   int        // сколько раз инвертировала часть внутри этой единицы
	Dead     bool       // структура потеряна (инверсия Зеркала, ЭКС03); место свободно
	PairM    float64    // несовпадение, накопленное в паре с носителем (КГ32 шаг 2)
}

// State — всё, что сохраняется между запусками.
type State struct {
	Units  []Unit
	Step   int64
	Inv    int64 // всего инверсий = внутреннее время модели (A23)
	H0     float64
	Seed   int64
	Params Params
	// Чувство «текст» (`50_МЫСЛЬ__09`).
	Free   []int // места распавшихся единиц
	Alive  int
	Deaths int64
	// Нава замкнута на себя (автор; `50_МЫСЛЬ__11`): удержание ходит по кругу.
	// Pool — удержание, вернувшееся в целое и ещё не ставшее новым.
	// Всегда: сумма H живых единиц + Pool = H0 (A19).
	Pool    float64
	Roots   []int          // единицы, чей носитель — само целое
	TextPos int64          // сколько знаков уже пришло
	Last    map[rune]int64 // когда знак приходил в последний раз
}

// Params — все числа модели. Каждое — [Г].
type Params struct {
	KappaCoh float64 // сила согласованного: укрепляет Г
	KappaMis float64 // сила несогласованного: копится в Пр
	ABase    float64 // базовое накопление несовпадения (A01, A15 шаг 1)
	Beta     float64 // давление оси П/З на ось Г/Пр (A32, механизм КГ37)
	Lim      float64 // доля, выше которой член пары «у предела» (A32) [Г]
	Noise    float64 // неоднородность: разные части режима различны (A01)
	Sigma    float64 // ширина резонанса около простой дроби (A07, A21)
	QMax     int     // наибольший знаменатель простой дроби
	Delta    float64 // асимметрия, восстановленная после инверсии (A15 шаг 4)
	ChildH   float64 // доля удержания носителя, уходящая потомкам
	MaxKids  int     // наибольшее число потомков одной инверсии (`10` шаг 5)
	UpWeight float64 // влияние потомка на носителя относительно обратного (A16: слабо, не нулём)
	Siblings int     // сколько соседей по уровню учитывать за шаг
	MaxUnits int     // предохранитель ноутбука — не часть системы (A13: предела нет)
	Field    float64 // ОПЫТ, по умолчанию 0: возврат к реализованному режиму (ПРАВЬ шаг 3).
	// Это регулятор-сила — автор выбрал условие; включается только для сравнения.
	InitUnits int
	TextGain  float64 // сила воздействия знака на Зеркало
	TextScale float64 // перевод ритма модели в период в шагах: τ = TextScale/ω
	PairTheta float64 // несовпадение пары, при котором она инвертирует (КГ32) [Г]
	Closure   float64 // опыт `11`: снятие перекоса целого сдвигом (0 — нет)
	NavaQ     float64 // квант удержания, с которым из целого рождается новый корень [Г]
}

func defaultParams() Params {
	return Params{
		KappaCoh: 0.02, KappaMis: 0.002, ABase: 0.0005, Beta: 0.002, Lim: 0.25, Noise: 0.01,
		Sigma: 0.02, QMax: 8, Delta: 0.2, ChildH: 0.3, MaxKids: 3,
		UpWeight: 0.3, Siblings: 4, MaxUnits: 200000, InitUnits: 8,
		TextGain: 0.3, TextScale: 30, PairTheta: 100, Closure: 0, NavaQ: 1,
	}
}

func softmax(u [4]float64) [4]float64 {
	m := math.Max(math.Max(u[0], u[1]), math.Max(u[2], u[3]))
	var e [4]float64
	s := 0.0
	for k := 0; k < 4; k++ {
		e[k] = math.Exp(u[k] - m)
		s += e[k]
	}
	for k := 0; k < 4; k++ {
		e[k] /= s
	}
	return e
}

// rhythm — ритм единицы определяется соотношением модальностей (A21).
// [Г] По аналогии с LC-контуром (`31_ЯВЬ_ЭЛЕКТРИЧЕСТВО`: Г ↔ ёмкость, Пр ↔ индуктивность):
// ω = 1/√(Г·Пр).
func rhythm(x [4]float64) float64 {
	return 1 / math.Sqrt(x[G]*x[PR])
}

// coherence — глубина резонанса двух ритмов (A07, A21).
// Полной нет никогда, нулевой нет никогда. Чем проще кратность — тем глубже.
// [Г] Ближайшая дробь p/q при p,q ≤ QMax; вес 2/(p+q); спад exp(−ошибка/σ).
func coherence(w1, w2 float64, prm *Params) float64 {
	r := w1 / w2
	if r < 1 {
		r = 1 / r
	}
	best := 0.0
	for q := 1; q <= prm.QMax; q++ {
		pp := math.Round(r * float64(q))
		if pp < 1 {
			continue
		}
		err := math.Abs(r - pp/float64(q))
		c := math.Exp(-err/prm.Sigma) * 2 / (pp + float64(q))
		if c > best {
			best = c
		}
	}
	// Нижняя граница: «любые ритмы имеют некоторое соотношение» (A21).
	return 1e-3 + (1-2e-3)*best
}

func newState(seed int64, prm Params) *State {
	rng := rand.New(rand.NewSource(seed))
	st := &State{Seed: seed, Params: prm}
	for i := 0; i < prm.InitUnits; i++ {
		u := Unit{H: 1, Parent: -1}
		for k := 0; k < 4; k++ {
			u.U[k] = rng.NormFloat64() * 0.5
		}
		u.U[G] += 0.5 // корни устойчивы: Г>Пр (A28)
		u.U0 = u.U
		st.Units = append(st.Units, u)
		st.Roots = append(st.Roots, i)
	}
	st.H0 = float64(prm.InitUnits)
	st.Alive = prm.InitUnits
	return st
}

// neighbours — с кем единица резонирует за шаг: носитель, потомки, соседи по уровню.
// Резонанс «каждый с каждым» на ноутбуке невозможен (`00_ПЛАН`); ограничение — [Г].
// Вес: носитель → потомок 1; потомок → носитель UpWeight (A16).
func neighbours(st *State, i int, rng *rand.Rand, buf []int, wbuf []float64) ([]int, []float64) {
	buf, wbuf = buf[:0], wbuf[:0]
	u := &st.Units[i]
	if u.Parent >= 0 {
		buf = append(buf, u.Parent)
		wbuf = append(wbuf, 1)
	}
	for _, c := range u.Children {
		buf = append(buf, c)
		wbuf = append(wbuf, st.Params.UpWeight)
	}
	var sib []int
	if u.Parent >= 0 {
		sib = st.Units[u.Parent].Children
	}
	if len(sib) > 1 {
		for k := 0; k < st.Params.Siblings; k++ {
			j := sib[rng.Intn(len(sib))]
			if j != i {
				buf = append(buf, j)
				wbuf = append(wbuf, 0.5)
			}
		}
	} else if u.Parent < 0 && len(st.Roots) > 1 {
		for k := 0; k < st.Params.Siblings; k++ {
			j := st.Roots[rng.Intn(len(st.Roots))]
			if j != i {
				buf = append(buf, j)
				wbuf = append(wbuf, 0.5)
			}
		}
	}
	return buf, wbuf
}

// step — один шаг жизни. Не ждёт входа (`50_МЫСЛЬ__01`, шаг 5).
func step(st *State, rng *rand.Rand, stats *Window, sense *Sense) {
	prm := &st.Params
	n := len(st.Units)
	xs := make([][4]float64, n)
	ws := make([]float64, n)
	for i := range st.Units {
		xs[i] = softmax(st.Units[i].U)
		ws[i] = rhythm(xs[i])
	}
	var nb []int
	var nw []float64
	for i := 0; i < n; i++ {
		u := &st.Units[i]
		if u.Dead {
			continue
		}
		x := xs[i]
		nb, nw = neighbours(st, i, rng, nb, nw)
		coh, mis, tot := 0.0, 0.0, 0.0
		for k, j := range nb {
			c := coherence(ws[i], ws[j], prm)
			coh += nw[k] * c
			mis += nw[k] * (1 - c)
			tot += nw[k]
		}
		if tot > 0 {
			coh /= tot
			mis /= tot
			stats.Coh += coh
			stats.CohN++
		}
		// Нагрузка ложится на функциональные пары A11 (A32): Г+З держат
		// существование различия, Пр+П — его проявление. [Г] Согласованное
		// укрепляет существование — пару Г+З; несогласованное и базовое
		// накопление (A01, A15) — пару Пр+П; поровну внутри пары.
		// Прогоны 2–4 (`50_МЫСЛЬ__08`): питание одного Г и одного Пр
		// вытесняло ось П/З к пределу у всех единиц.
		hold := prm.KappaCoh * coh
		show := prm.KappaMis*mis + prm.ABase/float64(1+u.Depth) // глубже — медленнее (A20) [Г]
		u.U[G] += hold / 2
		u.U[Z] += hold / 2
		u.U[PR] += show / 2
		u.U[P] += show / 2
		// Перераспределение внутри пары по A32 (ось 2 — условие, ось 1 — переход):
		// материя (П>З) — нагрузка П переходит на Пр; зеркало (З>П) — З
		// перекрывает долю Г. [Г] темп Beta·превышение.
		// Только у предела: «если один член пары достигает предела» (A32).
		// [Г] предел — доля выше Lim; переносится превышение.
		if e := x[P] - prm.Lim; e > 0 && x[P] > x[Z] {
			m := prm.Beta * e
			u.U[P] -= m
			u.U[PR] += m
		}
		if e := x[Z] - prm.Lim; e > 0 && x[Z] > x[P] {
			m := prm.Beta * e
			u.U[G] -= m
			u.U[Z] += m
		}
		// ОПЫТ: возврат к реализованному режиму, слабее на глубине (ПРАВЬ, A20). [Г] форма 1/(1+d).
		if prm.Field > 0 {
			f := prm.Field / float64(1+u.Depth)
			for k := 0; k < 4; k++ {
				u.U[k] -= f * (u.U[k] - u.U0[k])
			}
		}
		// Неоднородность (A01).
		u.U[P] += rng.NormFloat64() * prm.Noise
		u.U[Z] += rng.NormFloat64() * prm.Noise
	}
	// Чувство: знак текста — внешний режим со своим ритмом (`50_МЫСЛЬ__09`).
	if sense != nil {
		sense.pulse(st, xs, ws, stats)
	}
	// Инверсии: Пр ≥ Г (A17).
	for i := 0; i < n; i++ {
		if st.Units[i].Dead {
			continue
		}
		x := softmax(st.Units[i].U)
		if x[PR] < x[G] {
			continue
		}
		// Зеркало (П<З) за пределом: «З давит на Г до инверсии — носитель теряет
		// структуру, память разрушается» (ЭКС03, гипотеза ЯВЬ). Потомков нет.
		// Материя: «инверсия → новый материальный сабит» (A32). Пространство — так же.
		// Известный изъян (`50_МЫСЛЬ__09`, поправка 2): распад при любой инверсии
		// Зеркала отбором вычищает З из популяции — выросшее ядро застывает при З→0.
		// Опыт «распад только у предела З» вернул лавину Зеркал — отменён.
		if x[P] < x[Z] {
			if collapse(st, i) {
				stats.Deaths++
			}
			continue
		}
		if st.Alive >= prm.MaxUnits {
			stats.Blocked++
			// Предохранитель ноутбука: рождения нет. [Г] Носитель снимает несовпадение.
			st.Units[i].U[PR] = st.Units[i].U[G] - prm.Delta
			continue
		}
		kids := 1 + rng.Intn(prm.MaxKids)
		if room := prm.MaxUnits - st.Alive; kids > room {
			kids = room
		}
		parent := st.Units[i]
		give := parent.H * prm.ChildH
		for c := 0; c < kids; c++ {
			ch := Unit{
				H:      give / float64(kids),
				Depth:  parent.Depth + 1,
				Parent: i,
				Born:   st.Step,
			}
			// Наследует конфигурацию носителя (A16), но отлична от неё и от братьев (A01).
			for k := 0; k < 4; k++ {
				ch.U[k] = parent.U[k] + rng.NormFloat64()*0.1
			}
			// В момент порога Г=Пр (КГ35); асимметрия восстанавливается в новом режиме (A15 шаг 4).
			ch.U[PR] = ch.U[G] - prm.Delta
			ch.U0 = ch.U
			idx := place(st, ch)
			st.Units[i].Children = append(st.Units[i].Children, idx)
		}
		pu := &st.Units[i]
		pu.H -= give
		// Несовпадение части стало основанием потомков — у носителя снова Г>Пр.
		pu.U[PR] = pu.U[G] - prm.Delta
		pu.Births++
		st.Inv++
		stats.Births += kids
		stats.Inversions++
	}
	pairs(st, n, ws, rng, stats)
	fromNava(st, rng, stats)
	if prm.Closure > 0 {
		closeNava(st, stats)
	}
	st.Step++
}

// closeNava — Нава замкнута на себя (автор; A38 п. 4; A04; A19; `50_МЫСЛЬ__11`).
//
// A38, тройной резонанс: «суммарное смещение по П/З = ноль… все напряжения
// взаимно уравновешены… конфигурационное пространство замкнуто на себя».
// A19 и `02` шаг 5: Поле отзывается на суммарное смещение, не на отдельное.
//
// Условие на целое: суммарный перекос П−З всех единиц (с весом удержания)
// снимается. Каждая единица сдвигается на одну и ту же величину — расклад
// внутри целого остаётся свободным, к прежнему режиму никто не тянется.
// [Г] Снимается доля Closure перекоса за шаг; сдвиг — в логитах П и З поровну.
func closeNava(st *State, w *Window) {
	var d, h float64
	for i := range st.Units {
		u := &st.Units[i]
		if u.Dead {
			continue
		}
		x := softmax(u.U)
		d += u.H * (x[P] - x[Z])
		h += u.H
	}
	if h == 0 {
		return
	}
	d /= h
	w.Skew += d
	w.SkewN++
	s := st.Params.Closure * d / 2
	for i := range st.Units {
		u := &st.Units[i]
		if u.Dead {
			continue
		}
		u.U[P] -= s
		u.U[Z] += s
	}
}

// pairs — составной сабит (КГ32, ЗАДАЧА В; `50_МЫСЛЬ__04`, шаг 3; `50_МЫСЛЬ__10`).
//
// Пара — единица и её носитель, два разных уровня. Носитель вложен глубже
// (A16: в нём больше уровней) — роль Г; единица — различие, роль Пр (A12, КГ32 шаг 1).
// Несовпадение их ритмов копится в паре (КГ32 шаг 2). Когда оно превысило порог,
// пара инвертирует:
//   - связь замкнулась в цикл 1:n (КГ21_КВАНТОВЫЙ_РЯД: «выживают только
//     замкнутые циклы 1:n») — рождается третий, составной сабит. По самой
//     замкнутости он П<З — Зеркало (КГ32 шаг 3, ЗАДАЧА В). Оба участника
//     остаются собой;
//   - не замкнулась — нового нет, «два элементарных сабита во временном
//     взаимодействии» (ЗАДАЧА В). Несовпадение пары снимается.
//
// [Г] порог PairTheta; «замкнулась» — отношение ритмов в пределах Sigma от целого n.
func pairs(st *State, n int, ws []float64, rng *rand.Rand, stats *Window) {
	prm := &st.Params
	for i := 0; i < n; i++ {
		b := &st.Units[i]
		if b.Dead || b.Parent < 0 || b.Born == st.Step || b.Parent >= n {
			continue
		}
		a := &st.Units[b.Parent]
		if a.Dead || a.Born == st.Step {
			continue
		}
		b.PairM += 1 - coherence(ws[i], ws[b.Parent], prm)
		if b.PairM < prm.PairTheta {
			continue
		}
		b.PairM = 0
		r := ws[i] / ws[b.Parent]
		if r < 1 {
			r = 1 / r
		}
		if math.Abs(r-math.Round(r)) > prm.Sigma {
			stats.Open++
			continue
		}
		if st.Alive >= prm.MaxUnits {
			stats.Blocked++
			continue
		}
		// Наследует обоих (A16), отлична от них (A01). Замкнутость превышает
		// плотность (П<З); у нового режима Г>Пр (A15 шаг 4).
		var c Unit
		for k := 0; k < 4; k++ {
			c.U[k] = (a.U[k]+b.U[k])/2 + rng.NormFloat64()*0.1
		}
		lo, hi := math.Min(c.U[P], c.U[Z]), math.Max(c.U[P], c.U[Z])
		c.U[P], c.U[Z] = lo, hi+prm.Delta
		c.U[PR] = c.U[G] - prm.Delta
		c.U0 = c.U
		// Удержание — от обоих участников поровну. [Г]
		ga, gb := a.H*prm.ChildH/2, b.H*prm.ChildH/2
		a.H -= ga
		b.H -= gb
		c.H = ga + gb
		pa := b.Parent
		c.Parent = pa
		c.Depth = b.Depth
		c.Born = st.Step
		idx := place(st, c) // после place указатели a, b недействительны
		st.Units[pa].Children = append(st.Units[pa].Children, idx)
		stats.Closed++
	}
}

// place — кладёт новую единицу на свободное место или в конец.
func place(st *State, u Unit) int {
	st.Alive++
	if k := len(st.Free); k > 0 {
		idx := st.Free[k-1]
		st.Free = st.Free[:k-1]
		st.Units[idx] = u
		return idx
	}
	st.Units = append(st.Units, u)
	return len(st.Units) - 1
}

// collapse — Зеркало потеряло структуру (ЭКС03). Удержание не исчезает (A19).
//
// Прежде (`09`, `10`) удержание уходило носителю, а корень не распадался —
// и корни-Зеркала застревали у предела, ядро умирало. Это был изъян устройства.
//
// Нава замкнута на себя (автор; `50_МЫСЛЬ__11`): удержание распавшегося уходит
// не носителю, а в целое (Pool). Из целого рождается новое — `fromNava`.
// Поэтому распадаться может и корень: его носитель — само целое.
// Вложенные единицы переходят к носителю распавшейся; у корня — становятся корнями.
func collapse(st *State, i int) bool {
	u := &st.Units[i]
	st.Pool += u.H
	to := u.Parent
	if to >= 0 {
		t := &st.Units[to]
		t.Children = removeInt(t.Children, i)
		for _, c := range u.Children {
			st.Units[c].Parent = to
			t.Children = append(t.Children, c)
		}
	} else {
		st.Roots = removeInt(st.Roots, i)
		for _, c := range u.Children {
			st.Units[c].Parent = -1
			st.Roots = append(st.Roots, c)
		}
	}
	*u = Unit{Dead: true, Parent: -2}
	st.Free = append(st.Free, i)
	st.Alive--
	st.Deaths++
	return true
}

func removeInt(s []int, v int) []int {
	for k, c := range s {
		if c == v {
			return append(s[:k], s[k+1:]...)
		}
	}
	return s
}

// fromNava — из целого рождается новое (автор: Нава замкнута на себя;
// A38 п. 4: тройной резонанс — «исток», «состояние из которого возникают все
// три типа сабитов»).
//
// Пока в целом есть свободное удержание не меньше NavaQ, рождается новый корень.
// Он — Пространство (П=З, Г>Пр): «основание для вложенных сабитов» (A28) и
// след истока, где суммарное смещение по П/З — ноль (A38). Ритм — свой (A01).
// [Г] квант NavaQ; разброс логитов — как у первых корней.
func fromNava(st *State, rng *rand.Rand, w *Window) {
	prm := &st.Params
	// Допуск 1e-9 — не теория: удержание возвращается дробями, и сумма их
	// из-за округления чисел может выйти чуть меньше целого (A19 — сумма неизменна).
	for st.Pool >= prm.NavaQ-1e-9 && st.Alive < prm.MaxUnits {
		u := Unit{H: prm.NavaQ, Parent: -1, Born: st.Step}
		for k := 0; k < 4; k++ {
			u.U[k] = rng.NormFloat64() * 0.5
		}
		u.U[G] += 0.5
		pz := (u.U[P] + u.U[Z]) / 2
		u.U[P], u.U[Z] = pz, pz
		if u.U[PR] > u.U[G]-prm.Delta {
			u.U[PR] = u.U[G] - prm.Delta
		}
		u.U0 = u.U
		st.Pool -= prm.NavaQ
		idx := place(st, u)
		st.Roots = append(st.Roots, idx)
		w.FromNava++
	}
}

// Window — показатели за окно наблюдения.
type Window struct {
	Births, Inversions, Blocked, Deaths int
	Closed, Open                        int     // пары: замкнулись (родилось Зеркало) / разошлись
	FromNava                            int     // родилось из целого
	Skew                                float64 // суммарный перекос П−З целого
	SkewN                               int
	Coh                                 float64
	CohN                                int
	Rec, RecA                           float64 // узнавание: Σ a·c и Σ a по следам
	Pulses                              int
}

// Sense — чувство «текст». Вывод — `50_МЫСЛЬ__09_ЧУВСТВО_ТЕКСТ.md`.
//
// Знак — внешний режим (`03`, шаг 1). Его ритм — из самого текста:
// период повторения знака (сколько знаков прошло с прошлого раза).
// Время — порядок событий (A23): один знак на шаг.
type Sense struct {
	Text []rune
}

// pulse — один знак падает на ядро.
//   - След держится только в Зеркале, П<З (`03`, шаг 2).
//   - Канал — Г (`03`, шаг 4): сила a = TextGain·Г.
//   - Согласованная часть (узнавание, `02`) укрепляет существование — пару Г+З.
//   - Остаток (несогласованное) копится в Пр. Не в П: Зеркало «не выпускает
//     воздействие наружу» (ПАМЯТЬ), а П — проявление вовне. Прогон 7
//     (`50_МЫСЛЬ__09`): остаток в П превращал Зеркало в материю, след не держался.
//   - Переполнение (`03`, 5г) → инверсия Зеркала → распад (ЭКС03) → удержание
//     и несовпадение уходят носителю → носитель ближе к своей инверсии →
//     рождается новое (`01`: несогласованное становится новым основанием).
//
// Ритм следа нарочно не подтягивается к ритму знака: такого правила в тексте нет.
// Ритм меняется только через соотношение модальностей (`03`, шаг 3).
func (se *Sense) pulse(st *State, xs [][4]float64, ws []float64, w *Window) {
	prm := &st.Params
	r := se.Text[st.TextPos%int64(len(se.Text))]
	pos := st.TextPos
	st.TextPos++
	if st.Last == nil {
		st.Last = map[rune]int64{}
	}
	prev, seen := st.Last[r]
	st.Last[r] = pos
	if !seen {
		return
	}
	k := float64(pos - prev)
	wIn := prm.TextScale / k // ритм знака в единицах модели [Г]
	w.Pulses++
	for i := range xs {
		if st.Units[i].Dead {
			continue
		}
		x := xs[i]
		if x[P] >= x[Z] {
			continue // материя и пространство пропускают воздействие насквозь
		}
		a := prm.TextGain * x[G]
		c := coherence(ws[i], wIn, prm)
		u := &st.Units[i]
		u.U[G] += a * c / 2
		u.U[Z] += a * c / 2
		u.U[PR] += a * (1 - c)
		w.Rec += a * c
		w.RecA += a
	}
}

// loadText — читает файлы по шаблону, оставляет буквы, остальное — пробел.
// shuffle — проверка: те же знаки с той же частотой, но без порядка.
func loadText(pattern string, shuffle bool, seed int64) ([]rune, error) {
	files, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	var b strings.Builder
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		b.Write(data)
		b.WriteByte(' ')
	}
	var out []rune
	space := true
	for _, r := range strings.ToLower(b.String()) {
		if unicode.IsLetter(r) {
			out = append(out, r)
			space = false
		} else if !space {
			out = append(out, ' ')
			space = true
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("в %q нет текста", pattern)
	}
	if shuffle {
		rng := rand.New(rand.NewSource(seed))
		rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	}
	return out, nil
}

// report — признаки жизни (`50_МЫСЛЬ__06`, разд. 8).
func report(st *State, w *Window, start time.Time) {
	n := len(st.Units)
	maxD := 0
	var space, matter, mirror int
	minFrac := 1.0
	nearLim := 0
	var low [4]int // у скольких единиц доля модальности ниже 0.01
	var sumG, sumG2, hSum float64
	n = 0
	for i := range st.Units {
		u := &st.Units[i]
		if u.Dead {
			continue
		}
		n++
		x := softmax(u.U)
		if u.Depth > maxD {
			maxD = u.Depth
		}
		switch d := x[P] - x[Z]; {
		case math.Abs(d) < 0.02:
			space++
		case d > 0:
			matter++
		default:
			mirror++
		}
		near := false
		for k := 0; k < 4; k++ {
			if x[k] < minFrac {
				minFrac = x[k]
			}
			if x[k] < 0.01 || x[k] > 0.95 {
				near = true
			}
			if x[k] < 0.01 {
				low[k]++
			}
		}
		if near {
			nearLim++
		}
		sumG += x[G]
		sumG2 += x[G] * x[G]
		hSum += u.H
	}
	mg := sumG / float64(n)
	sg := math.Sqrt(math.Max(0, sumG2/float64(n)-mg*mg))
	coh := 0.0
	if w.CohN > 0 {
		coh = w.Coh / float64(w.CohN)
	}
	rec := 0.0
	if w.RecA > 0 {
		rec = w.Rec / w.RecA
	}
	skew := 0.0
	if w.SkewN > 0 {
		skew = w.Skew / float64(w.SkewN)
	}
	fmt.Printf("шаг %d | инверсий всего %d | единиц %d (+%d за окно, инверсий %d, распалось %d, без рождения %d) | пары: замкнулось %d, разошлось %d | перекос П−З %+.3f | знаков %d узнавание %.3f | глубина %d | П %d / М %d / З %d | резонанс %.3f | Г ср %.3f разброс %.3f | мин доля %.4f | у предела %d (низкие Г/Пр/П/З %d/%d/%d/%d) | Нава: корней %d, родилось из целого %d, свободно %.3f | удержание %.6f (нач %.0f) | %s\n",
		st.Step, st.Inv, n, w.Births, w.Inversions, w.Deaths, w.Blocked, w.Closed, w.Open, skew, w.Pulses, rec, maxD, space, matter, mirror,
		coh, mg, sg, minFrac, nearLim, low[G], low[PR], low[P], low[Z], len(st.Roots), w.FromNava, st.Pool, hSum+st.Pool, st.H0, time.Since(start).Round(time.Second))
}

func save(st *State, path string) error {
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if err := gob.NewEncoder(f).Encode(st); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func load(path string) (*State, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st := &State{}
	return st, gob.NewDecoder(f).Decode(st)
}

func main() {
	steps := flag.Int64("steps", 0, "сколько шагов прожить (0 — без конца)")
	every := flag.Int64("log", 1000, "печатать признаки жизни каждые N шагов")
	saveEvery := flag.Int64("save", 10000, "сохранять состояние каждые N шагов")
	path := flag.String("state", "ядро.state", "файл состояния")
	seed := flag.Int64("seed", 1, "зерно случайности для нового ядра")
	fresh := flag.Bool("new", false, "начать заново, не читая сохранённое")
	maxUnits := flag.Int("max", 0, "предохранитель: наибольшее число единиц (0 — по умолчанию)")
	kc := flag.Float64("kc", -1, "опыт: KappaCoh")
	km := flag.Float64("km", -1, "опыт: KappaMis")
	ab := flag.Float64("ab", -1, "опыт: ABase")
	beta := flag.Float64("beta", -1, "опыт: Beta")
	field := flag.Float64("field", -1, "опыт: возврат к реализованному режиму (0 — чистое условие)")
	lim := flag.Float64("lim", -1, "опыт: Lim")
	textPat := flag.String("text", "*.md", "чувство «текст»: шаблон файлов (пусто — без входа)")
	shuffle := flag.Bool("shuffle", false, "проверка: перемешать знаки текста")
	tg := flag.Float64("tg", -1, "опыт: TextGain")
	pt := flag.Float64("pt", -1, "опыт: PairTheta — порог инверсии пары")
	cl := flag.Float64("cl", -1, "замыкание Навы на себя: доля перекоса за шаг (0 — выключить)")
	ts := flag.Float64("ts", -1, "опыт: TextScale")
	noise := flag.Float64("noise", -1, "опыт: Noise (шум на П и З)")
	initN := flag.Int("init", 0, "сколько удержаний в начале нового ядра (КГ: одно — `11_НАВЬ_КГ__10`, шаг 0–3)")
	flag.Parse()

	var st *State
	if !*fresh {
		if s, err := load(*path); err == nil {
			st = s
			fmt.Printf("проснулось: шаг %d, единиц %d\n", st.Step, st.Alive)
		}
	}
	if st == nil {
		prm := defaultParams()
		if *initN > 0 {
			prm.InitUnits = *initN
		}
		st = newState(*seed, prm)
		fmt.Printf("родилось: %d корневых единиц\n", len(st.Units))
	}
	if *maxUnits > 0 {
		st.Params.MaxUnits = *maxUnits
	}
	if *kc >= 0 {
		st.Params.KappaCoh = *kc
	}
	if *km >= 0 {
		st.Params.KappaMis = *km
	}
	if *ab >= 0 {
		st.Params.ABase = *ab
	}
	if *beta >= 0 {
		st.Params.Beta = *beta
	}
	if *field >= 0 {
		st.Params.Field = *field
	}
	if *lim >= 0 {
		st.Params.Lim = *lim
	}
	if *noise >= 0 {
		st.Params.Noise = *noise
	}
	// Состояние, сохранённое до появления пар, не знает порога — берём обычный.
	// Состояние, сохранённое до замыкания Навы: кванта нет, список корней пуст.
	if st.Params.NavaQ <= 0 {
		st.Params.NavaQ = defaultParams().NavaQ
	}
	if st.Roots == nil {
		for i := range st.Units {
			if !st.Units[i].Dead && st.Units[i].Parent < 0 {
				st.Roots = append(st.Roots, i)
			}
		}
	}
	if st.Params.PairTheta <= 0 {
		st.Params.PairTheta = defaultParams().PairTheta
	}
	if *pt > 0 {
		st.Params.PairTheta = *pt
	}
	if *cl >= 0 {
		st.Params.Closure = *cl
	}
	if *tg >= 0 {
		st.Params.TextGain = *tg
	}
	if *ts > 0 {
		st.Params.TextScale = *ts
	}
	var sense *Sense
	if *textPat != "" {
		t, err := loadText(*textPat, *shuffle, *seed)
		if err != nil {
			fmt.Println("текст:", err)
			os.Exit(1)
		}
		sense = &Sense{Text: t}
		fmt.Printf("чувство «текст»: %d знаков, перемешан: %v\n", len(t), *shuffle)
	}
	rng := rand.New(rand.NewSource(st.Seed + st.Step))

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	start := time.Now()
	var w Window
	end := st.Step + *steps
	for *steps == 0 || st.Step < end {
		select {
		case <-sig:
			if err := save(st, *path); err != nil {
				fmt.Println("не удалось сохранить:", err)
			}
			fmt.Printf("уснуло: шаг %d, единиц %d\n", st.Step, st.Alive)
			return
		default:
		}
		step(st, rng, &w, sense)
		if st.Step%*every == 0 {
			report(st, &w, start)
			w = Window{}
		}
		if st.Step%*saveEvery == 0 {
			if err := save(st, *path); err != nil {
				fmt.Println("не удалось сохранить:", err)
			}
		}
	}
	if err := save(st, *path); err != nil {
		fmt.Println("не удалось сохранить:", err)
	}
	fmt.Printf("уснуло: шаг %d, единиц %d\n", st.Step, st.Alive)
}
