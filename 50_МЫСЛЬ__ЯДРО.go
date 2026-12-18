// 50_МЫСЛЬ__ЯДРО.go — живое ядро, написано заново после `50_МЫСЛЬ__12`.
//
// Слой ЯВЬ. Каждое правило — со ссылкой на текст КГ. Всё, чего в тексте нет, помечено [Г]
// (моё допущение, в КГ этого нет). Числа [Г] задают темп, а не то, куда идёт система.
//
// Что взято из прочтения КГ (`50_МЫСЛЬ__12`, раздел «Поправка после чтения»):
//  1. Начало — одна Нава (`11_НАВЬ_КГ__10`, шаг 0–3). Удержание — не число у единицы
//     (A19: «не движение удержания как объекта»), поэтому числа H больше нет.
//     Нава даёт первый сабит, когда в ней всё: живых нет.
//  2. Порог один — Пр ≥ Г (A17), отношение, не число. Пути к нему (A32, A19) целы:
//     сдвиг к совпадению усиливает Пр, сдвиг к распаду усиливает Г (A19);
//     нагрузка пары делится долями (A32) — без моего порога Lim и без перекачки.
//  3. Пределы удерживаются взаимно в резонансе (A38): путь к пределу оси П/З
//     определяется суммарным смещением резонирующих, а не одной единицей (A37).
//  4. Форма резонанса — по конфигурации сабита (A37, КГ21): Зеркало узнаёт только 1:n.
//     ⚠️ КГ21 опирается на отменённое «Г+З=const» (Задача К) — опыт, не вывод.
//
// Запуск: go run 50_МЫСЛЬ__ЯДРО.go -steps 100000 -log 10000
// Ctrl+C — сон: состояние сохраняется, следующий запуск продолжает с того же шага.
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

// Модальности (A08): ось 1 — Г/Пр, ось 2 — П/З.
const (
	G  = 0 // глубина
	PR = 1 // пред-распад
	P  = 2 // плотность
	Z  = 3 // замкнутость
)

// Unit — сабит: режим колебания модальностей (A15).
// U — логиты; доли модальностей — softmax(U). Доли в сумме 1: модальности — способы
// распределения одного удержания (`06`), изменение одной меняет остальные.
type Unit struct {
	U        [4]float64
	Depth    int
	Parent   int // носитель; -1 — корень (носитель — сама Нава)
	Children []int
	Born     int64
	Dead     bool
	PairM    float64 // накопленное несовпадение пары «единица — носитель» (КГ32)
}

type Params struct {
	Kappa     float64 // [Г] темп: согласованное → пара Г+З (A11)
	KappaMis  float64 // [Г] темп: несогласованное → пара Пр+П (A11)
	ABase     float64 // [Г] темп: базовое накопление несовпадения (A01, A15)
	Turn      float64 // [Г] темп перераспределения по A19 внутри оси Г/Пр
	Noise     float64 // [Г] неоднородность на П и З (A01)
	Sigma     float64 // [Г] допуск совпадения кратности
	QMax      int     // [Г] наибольший знаменатель кратности
	Delta     float64 // [Г] асимметрия нового режима: Г−Пр после инверсии (A15 шаг 4)
	MaxKids   int     // [Г] сколько потомков от одной инверсии (`10` шаг 5: множество)
	Siblings  int     // [Г] сколько соседей по уровню за шаг
	UpWeight  float64 // [Г] вес влияния глубокого на раннего (A16: слабо, не нулём)
	TextGain  float64 // [Г] сила знака
	TextScale float64 // [Г] перевод периода знака в ритм модели
	PairTheta float64 // [Г] порог инверсии пары (КГ32)
	MaxUnits  int     // предохранитель машины, не теория

	MirrorInverts bool // опыт: Зеркало при инверсии рождает (A17), а не распадается (ЭКС03)
	AxisField     bool // опыт: прежнее прочтение A19 (сдвиг по оси Г/Пр у всех к Г=Пр, ядро `13`)
	RhythmLC      bool // опыт: прежний ритм 1/√(Г·Пр) вместо Θ
}

func defaultParams() Params {
	return Params{
		Kappa: 0.02, KappaMis: 0.002, ABase: 0.0005, Turn: 0.002,
		Noise: 0.01, Sigma: 0.02, QMax: 8, Delta: 0.2, MaxKids: 3, Siblings: 4,
		UpWeight: 0.3, TextGain: 0.3, TextScale: 30, PairTheta: 100, MaxUnits: 200000,
	}
}

type State struct {
	Units    []Unit
	Free     []int
	Roots    []int
	Alive    int
	Step     int64
	Seed     int64
	Params   Params
	Inv      int64 // инверсий всего
	Deaths   int64
	Restarts int64 // сколько раз Нава давала первый сабит
	TextPos  int64
	Last     map[rune]int64
}

func softmax(u [4]float64) [4]float64 {
	m := u[0]
	for k := 1; k < 4; k++ {
		if u[k] > m {
			m = u[k]
		}
	}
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

// mirror — Зеркало: З превышает П (A28).
func mirror(x [4]float64) bool { return x[P] < x[Z] }

// shift — смещение по оси 1 «Сохранение ↔ Изменение» (A08) от её равновесия Г=Пр
// (КГ35: в точке порога Г=Пр=0,5). > 0 — перевес сохранения: «избыток глубины —
// застывание» (`06`), сторона совпадения; < 0 — перевес изменения, сторона распада.
func shift(x [4]float64) float64 { return x[G] - x[PR] }

// theta — Θ, скорость времени сабита = степень самоудержания = натяжение струны
// (манифест Ⅴ; решение автора: «натянутая струна», «обе пары сразу»).
// Отношение проявления (Пр+П) к существованию (Г+З) (A11) — мера-отношение (`00_СЧЁТ`).
// Рост П ускоряет, рост Г замедляет (подтверждено словами Оскара, Ⅴ.2).
func theta(x [4]float64) float64 { return (x[PR] + x[P]) / (x[G] + x[Z]) }

// rhythm — ритм сабита (A21).
// По умолчанию — Θ: натяжение струны задаёт её тон. [Г] то, что ритм резонанса равен Θ, —
// моё прочтение образа струны, в тексте КГ прямо этого нет.
// Опыт -rhythm lc: прежняя аналогия с LC-контуром 1/√(Г·Пр) [Г].
func rhythm(x [4]float64, lc bool) float64 {
	if lc {
		return 1 / math.Sqrt(x[G]*x[PR])
	}
	return theta(x)
}

// sameness — насколько два сабита совпадают: 1 − половина суммы разностей долей
// по всем четырём модальностям (ничего не исключать). 1 — неразличимы (A01), 0 — нет общего.
func sameness(a, b [4]float64) float64 {
	d := 0.0
	for k := 0; k < 4; k++ {
		d += math.Abs(a[k] - b[k])
	}
	return 1 - d/2
}

// coherence — глубина резонанса (A07, A21): полной нет, нулевой нет никогда.
// Форма — по конфигурации того, кто узнаёт (A37, КГ21_ТРИ_РЕЗОНАНСА):
//   - Зеркало: только 1:n (КГ21_КВАНТОВЫЙ_РЯД, ⚠️ см. шапку);
//   - Материя и Пространство: любая дробь p/q, чем проще — тем глубже.
//     [Г] Пространство («любая кратность, без фильтра») здесь не отделено от Материи.
//
// [Г] вес 2/(p+q), спад exp(−ошибка/σ).
func coherence(w1, w2 float64, mir bool, prm *Params) float64 {
	r := w1 / w2
	if r < 1 {
		r = 1 / r
	}
	best := 0.0
	if mir {
		n := math.Round(r)
		if n >= 1 && n <= float64(prm.QMax) {
			best = math.Exp(-math.Abs(r-n)/prm.Sigma) * 2 / (1 + n)
		}
	} else {
		for q := 1; q <= prm.QMax; q++ {
			p := math.Round(r * float64(q))
			if p < 1 {
				continue
			}
			c := math.Exp(-math.Abs(r-p/float64(q))/prm.Sigma) * 2 / (p + float64(q))
			if c > best {
				best = c
			}
		}
	}
	return 1e-3 + (1-2e-3)*best
}

// firstSabit — Нава даёт первый сабит (`10` шаг 0–3).
// Он — Пространство: П=З, Г>Пр, «основание для вложенных сабитов» (A28, A29);
// след истока, где суммарное смещение по П/З — ноль (A38 п. 4).
// [Г] разброс логитов 0.5; Г на 0.5 выше.
func firstSabit(st *State, rng *rand.Rand) {
	u := Unit{Parent: -1, Born: st.Step}
	for k := 0; k < 4; k++ {
		u.U[k] = rng.NormFloat64() * 0.5
	}
	u.U[G] += 0.5
	pz := (u.U[P] + u.U[Z]) / 2
	u.U[P], u.U[Z] = pz, pz
	if u.U[PR] > u.U[G]-st.Params.Delta {
		u.U[PR] = u.U[G] - st.Params.Delta
	}
	st.Roots = append(st.Roots, place(st, u))
	st.Restarts++
}

func newState(seed int64, prm Params) *State {
	st := &State{Seed: seed, Params: prm}
	firstSabit(st, rand.New(rand.NewSource(seed)))
	return st
}

func place(st *State, u Unit) int {
	st.Alive++
	if k := len(st.Free); k > 0 {
		i := st.Free[k-1]
		st.Free = st.Free[:k-1]
		st.Units[i] = u
		return i
	}
	st.Units = append(st.Units, u)
	return len(st.Units) - 1
}

func removeInt(s []int, v int) []int {
	for k, c := range s {
		if c == v {
			return append(s[:k], s[k+1:]...)
		}
	}
	return s
}

// neighbours — с кем сабит резонирует за шаг: носитель, вложенные, соседи по уровню.
// Вес: раннее на глубокое — 1, глубокое на раннее — UpWeight (A16).
// [Г] «каждый с каждым» машине не по силам — соседей по уровню берём выборкой.
func neighbours(st *State, i int, rng *rand.Rand, buf []int, wb []float64) ([]int, []float64) {
	buf, wb = buf[:0], wb[:0]
	u := &st.Units[i]
	if u.Parent >= 0 {
		buf = append(buf, u.Parent)
		wb = append(wb, 1)
	}
	for _, c := range u.Children {
		buf = append(buf, c)
		wb = append(wb, st.Params.UpWeight)
	}
	sib := st.Roots
	if u.Parent >= 0 {
		sib = st.Units[u.Parent].Children
	}
	if len(sib) > 1 {
		for k := 0; k < st.Params.Siblings; k++ {
			if j := sib[rng.Intn(len(sib))]; j != i {
				buf = append(buf, j)
				wb = append(wb, 0.5)
			}
		}
	}
	return buf, wb
}

// step — один шаг жизни. Не ждёт входа (`50_МЫСЛЬ__01`, шаг 5).
func step(st *State, rng *rand.Rand, w *Window, sense *Sense) {
	prm := &st.Params
	n := len(st.Units)
	xs := make([][4]float64, n)
	ws := make([]float64, n)
	for i := 0; i < n; i++ {
		if !st.Units[i].Dead {
			xs[i] = softmax(st.Units[i].U)
			ws[i] = rhythm(xs[i], prm.RhythmLC)
		}
	}
	var nb []int
	var nw []float64
	for i := 0; i < n; i++ {
		u := &st.Units[i]
		if u.Dead {
			continue
		}
		x := xs[i]
		mir := mirror(x)
		nb, nw = neighbours(st, i, rng, nb, nw)
		coh, mis, tot := 0.0, 0.0, 0.0
		// Поле реагирует на суммарное состояние резонирующих, не на одного (A37, A38).
		// D — суммарное смещение по оси П/З; S — по оси Г/Пр (прежнее прочтение).
		// Свой вклад — 1, чужой — вес связи × глубина резонанса.
		dsum, ssum, dw := x[P]-x[Z], shift(x), 1.0
		same, sw := 0.0, 0.0
		for k, j := range nb {
			c := coherence(ws[i], ws[j], mir, prm)
			coh += nw[k] * c
			mis += nw[k] * (1 - c)
			tot += nw[k]
			dsum += nw[k] * c * (xs[j][P] - xs[j][Z])
			ssum += nw[k] * c * shift(xs[j])
			dw += nw[k] * c
			same += nw[k] * c * sameness(x, xs[j])
			sw += nw[k] * c
		}
		// Совпадение с резонирующими. Один, без других, — совпадает с Навой, в которой
		// различия нет: 1. Так `10` шаг 2: одинокий первый сабит Поле ведёт к инверсии.
		if sw > 0 {
			same /= sw
		} else {
			same = 1
		}
		w.Same += same
		w.SameN++
		if tot > 0 {
			coh /= tot
			mis /= tot
			w.Coh += coh
			w.CohN++
		}
		D, S := dsum/dw, ssum/dw

		// Нагрузка на функциональные пары A11: Г+З держат существование различия,
		// Пр+П — его проявление. [Г] Согласованное укрепляет существование,
		// несогласованное и базовое накопление (A01, A15; глубже — медленнее, A20) —
		// проявление.
		//
		// A32 — как делится нагрузка внутри пары. Материя: «при П→max нагрузка пары
		// не исчезает, а переходит на Пр». Зеркало: «Г несёт меньшую долю функции,
		// так как З её перекрывает изнутри пары». Это деление входящей нагрузки,
		// не перекачка накопленного. Чем сильнее перевес оси П/З — тем больше доля.
		// A38: перевес — суммарный у резонирующих (D); Зеркало среди Материи
		// к пределу не идёт. Пространство (D≈0) — поровну.
		// [Г] доля 1/2 + |D|/2 (D — разность долей, |D| < 1).
		hold := prm.Kappa * coh
		show := prm.KappaMis*mis + prm.ABase/float64(1+u.Depth)
		toPR, toZ := 0.5, 0.5
		if D > 0 {
			toPR += D / 2
		} else {
			toZ -= D / 2
		}
		u.U[G] += hold * (1 - toZ)
		u.U[Z] += hold * toZ
		u.U[PR] += show * toPR
		u.U[P] += show * (1 - toPR)

		// A19: перераспределение «всегда направлено против текущего смещения
		// от равновесия»: к совпадению — усиливает Пр, к распаду — усиливает Г.
		// «Одна проекция усиливается — другая ослабевает» — перенос внутри оси Г/Пр.
		// `10` шаг 2 прямо: «Поле Парадокса… при смещении к совпадению — усиливает
		// пред-распад. Несовпадение накапливается неизбежно. При достаточном накоплении —
		// пред-распад превышает глубину». Пока Г>Пр, Поле ведёт к инверсии (A17:
		// «неизбежно»); застывшему (избыток Г) — сильнее всего.
		// Смещение — суммарное у резонирующих (S выше; A37, A38).
		// Прежнее прочтение (перевес пар Г+З над П+Пр) отброшено: одинокий сабит
		// с З→0 считался «смещённым к распаду», Поле копило ему Г, и он застывал
		// навсегда — против `10` шаг 2. [Г] темп Turn.
		//
		// Новое прочтение (по умолчанию) — коридор существования (Оскар, Ⅱ; `50_МЫСЛЬ__15`).
		// У A19 два направления и два предела: «к совпадению» — это предел равенства
		// (A01: всё совпало — различие исчезло; «каждое удержание удерживает невозможность
		// быть тем, чем является другой»), «к распаду» — предел Пр ≥ Г (A17).
		// Натяжение к совпадению — совпадение с резонирующими (same, 0…1);
		// натяжение к распаду — Пр/Г (0…1). Смещение — их разность. Поле действует против
		// смещения: ближе к совпадению — усиливает Пр, ближе к распаду — усиливает Г.
		// Равновесие у каждого своё — там, где два натяжения равны (ПРАВЬ: своё для режима).
		// Никого не гонят к одной точке: отличный от соседей и далёкий от порога не трогается.
		// [Г] разность как мера смещения и темп Turn.
		var m float64
		if prm.AxisField {
			m = prm.Turn * S
		} else {
			m = prm.Turn * (same - x[PR]/x[G])
		}
		u.U[G] -= m
		u.U[PR] += m

		// Неоднородность (A01).
		u.U[P] += rng.NormFloat64() * prm.Noise
		u.U[Z] += rng.NormFloat64() * prm.Noise
	}

	if sense != nil {
		sense.pulse(st, xs, ws, w)
	}

	// Порог один: Пр ≥ Г (A17).
	for i := 0; i < n; i++ {
		if st.Units[i].Dead {
			continue
		}
		x := softmax(st.Units[i].U)
		if x[PR] < x[G] {
			continue
		}
		if mirror(x) && !prm.MirrorInverts {
			// Зеркало за пределом теряет структуру (ЭКС03) — уходит в Наву (`11`).
			// ОТКРЫТО: A17 — «инверсия не является распадом»; ЭКС03 — гипотеза ЯВЬ.
			// Опыт -mirror-inverts: Зеркало инвертирует, как все.
			collapse(st, i, x, w)
			continue
		}
		invert(st, i, rng, w)
	}
	pairs(st, n, ws, rng, w)
	// Нава замкнута на себя (`11`); всё вернулось — Нава даёт первый сабит (`10`).
	if st.Alive == 0 {
		firstSabit(st, rng)
		w.Restarts++
	}
	st.Step++
}

// invert — инверсия Пространства или Материи: не распад, а смена режима (A17).
// Одна инверсия — множество потомков сразу (`10` шаг 5), каждый наследует конфигурацию
// носителя (A16) и отличен от неё и от братьев (A01). В момент порога Г=Пр (КГ35),
// в новом режиме асимметрия восстановлена: Г>Пр (A15 шаг 4).
// [Г] разброс 0.1; у носителя после инверсии снова Г>Пр.
func invert(st *State, i int, rng *rand.Rand, w *Window) {
	prm := &st.Params
	if st.Alive >= prm.MaxUnits {
		w.Blocked++
		st.Units[i].U[PR] = st.Units[i].U[G] - prm.Delta
		return
	}
	kids := 1 + rng.Intn(prm.MaxKids)
	if room := prm.MaxUnits - st.Alive; kids > room {
		kids = room
	}
	parent := st.Units[i]
	for c := 0; c < kids; c++ {
		ch := Unit{Depth: parent.Depth + 1, Parent: i, Born: st.Step}
		for k := 0; k < 4; k++ {
			ch.U[k] = parent.U[k] + rng.NormFloat64()*0.1
		}
		ch.U[PR] = ch.U[G] - prm.Delta
		idx := place(st, ch)
		st.Units[i].Children = append(st.Units[i].Children, idx)
	}
	st.Units[i].U[PR] = st.Units[i].U[G] - prm.Delta
	st.Inv++
	w.Births += kids
	w.Inversions++
}

// collapse — сабит потерял структуру. Его различие возвращается в Наву (`11`).
// Пред-распад схлопнувшихся вложенных передаётся вверх носителю (A29).
// Вложенные переходят к носителю; у корня — становятся корнями.
// [Г] вверх уходит доля UpWeight его Пр.
func collapse(st *State, i int, x [4]float64, w *Window) {
	u := &st.Units[i]
	age := st.Step - u.Born
	to := u.Parent
	if to >= 0 {
		t := &st.Units[to]
		t.U[PR] += st.Params.UpWeight * x[PR]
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
	w.Deaths++
	w.MirAge += float64(age)
}

// pairs — составной сабит (КГ32, ЗАДАЧА В; `50_МЫСЛЬ__10`).
// Пара — сабит и его носитель, два уровня. Несовпадение ритмов копится в паре;
// при пороге: если связь замкнулась в 1:n — рождается третий, Зеркало (П<З);
// иначе нового нет. [Г] порог PairTheta; «замкнулась» — в пределах Sigma от целого n.
func pairs(st *State, n int, ws []float64, rng *rand.Rand, w *Window) {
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
		b.PairM += 1 - coherence(ws[i], ws[b.Parent], false, prm)
		if b.PairM < prm.PairTheta {
			continue
		}
		b.PairM = 0
		r := ws[i] / ws[b.Parent]
		if r < 1 {
			r = 1 / r
		}
		if math.Abs(r-math.Round(r)) > prm.Sigma {
			w.Open++
			continue
		}
		if st.Alive >= prm.MaxUnits {
			w.Blocked++
			continue
		}
		var c Unit
		for k := 0; k < 4; k++ {
			c.U[k] = (a.U[k]+b.U[k])/2 + rng.NormFloat64()*0.1
		}
		lo, hi := math.Min(c.U[P], c.U[Z]), math.Max(c.U[P], c.U[Z])
		c.U[P], c.U[Z] = lo, hi+prm.Delta
		c.U[PR] = c.U[G] - prm.Delta
		pa := b.Parent
		c.Parent, c.Depth, c.Born = pa, b.Depth, st.Step
		idx := place(st, c)
		st.Units[pa].Children = append(st.Units[pa].Children, idx)
		w.Closed++
	}
}

// Window — показатели за окно наблюдения.
type Window struct {
	Births, Inversions, Blocked, Deaths int
	Closed, Open, Restarts              int
	MirAge                              float64 // сумма возрастов распавшихся
	Coh                                 float64
	CohN                                int
	Rec, RecA                           float64
	Pulses                              int
	Same                                float64 // сумма совпадений с резонирующими
	SameN                               int
}

// Sense — чувство «текст» (`50_МЫСЛЬ__09`). Знак — внешний режим; ритм знака —
// из самого текста: период его повторения. Один знак на шаг (A23).
type Sense struct{ Text []rune }

// pulse — знак падает на ядро.
//   - След держит только Зеркало (`03` шаг 2; ПАМЯТЬ, третий аспект).
//   - Канал — Г (A28: «взаимодействие возможно через Г»): сила a = TextGain·Г.
//   - Узнаёт Зеркало по-своему: только 1:n (A37, КГ21).
//   - Согласованное (узнавание, `02`) укрепляет пару Г+З, остаток копится в Пр
//     («не выпускает воздействие наружу», ПАМЯТЬ).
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
	wIn := prm.TextScale / float64(pos-prev)
	w.Pulses++
	for i := range xs {
		u := &st.Units[i]
		if u.Dead || !mirror(xs[i]) {
			continue
		}
		a := prm.TextGain * xs[i][G]
		c := coherence(ws[i], wIn, true, prm)
		u.U[G] += a * c / 2
		u.U[Z] += a * c / 2
		u.U[PR] += a * (1 - c)
		w.Rec += a * c
		w.RecA += a
	}
}

// loadText — файлы по шаблону; буквы, остальное — пробел.
// shuffle — проверка: те же знаки с той же частотой, без порядка.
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

// report — что ядро показывает. «У предела» здесь — только мерка наблюдателя
// (доля < 0.01 или > 0.95), в жизни ядра она не участвует.
func report(st *State, w *Window, start time.Time) {
	var space, matter, mir, near, maxD int
	var sumG, oldest float64
	var thS, thM, thZ float64 // Θ по типам — мерка наблюдателя
	for i := range st.Units {
		u := &st.Units[i]
		if u.Dead {
			continue
		}
		x := softmax(u.U)
		if u.Depth > maxD {
			maxD = u.Depth
		}
		switch d := x[P] - x[Z]; {
		case math.Abs(d) < 0.02:
			space++
			thS += theta(x)
		case d > 0:
			matter++
			thM += theta(x)
		default:
			mir++
			thZ += theta(x)
			if a := float64(st.Step - u.Born); a > oldest {
				oldest = a
			}
		}
		for k := 0; k < 4; k++ {
			if x[k] < 0.01 || x[k] > 0.95 {
				near++
				break
			}
		}
		sumG += x[G]
	}
	n := float64(st.Alive)
	coh, rec, life := 0.0, 0.0, 0.0
	if w.CohN > 0 {
		coh = w.Coh / float64(w.CohN)
	}
	if w.RecA > 0 {
		rec = w.Rec / w.RecA
	}
	if w.Deaths > 0 {
		life = w.MirAge / float64(w.Deaths)
	}
	gm := 0.0
	if n > 0 {
		gm = sumG / n
	}
	same := 0.0
	if w.SameN > 0 {
		same = w.Same / float64(w.SameN)
	}
	avg := func(s float64, k int) float64 {
		if k == 0 {
			return 0
		}
		return s / float64(k)
	}
	fmt.Printf("шаг %d | живых %d (П %d / М %d / З %d) глубина %d | инверсий %d, родилось %d, без места %d | "+
		"распалось Зеркал %d, прожили в ср. %.0f, старшее живое %.0f | пары: замкнулось %d, разошлось %d | "+
		"из Навы %d (всего %d) | резонанс %.3f | узнавание %.3f (знаков %d) | совпадение %.3f | "+
		"Θ П/М/З %.2f/%.2f/%.2f | Г ср %.3f | у предела %d | %s\n",
		st.Step, st.Alive, space, matter, mir, maxD, w.Inversions, w.Births, w.Blocked,
		w.Deaths, life, oldest, w.Closed, w.Open, w.Restarts, st.Restarts, coh, rec, w.Pulses,
		same, avg(thS, space), avg(thM, matter), avg(thZ, mir),
		gm, near, time.Since(start).Round(time.Second))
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
	every := flag.Int64("log", 1000, "отчёт каждые N шагов")
	saveEvery := flag.Int64("save", 10000, "сохранять каждые N шагов")
	path := flag.String("state", "мысль.state", "файл состояния")
	seed := flag.Int64("seed", 1, "зерно случайности нового ядра")
	fresh := flag.Bool("new", false, "начать заново")
	maxUnits := flag.Int("max", 0, "предохранитель: наибольшее число сабитов")
	textPat := flag.String("text", "*.md", "чувство «текст»: шаблон файлов (пусто — без входа)")
	shuffle := flag.Bool("shuffle", false, "проверка: перемешать знаки текста")
	turn := flag.Float64("turn", -1, "опыт: темп A19 (0 — выключить)")
	mirInv := flag.Bool("mirror-inverts", false, "опыт: Зеркало при инверсии рождает, а не распадается (A17)")
	axis := flag.Bool("axis-field", false, "опыт: прежнее A19 — у всех к Г=Пр (ядро 13)")
	lc := flag.Bool("rhythm-lc", false, "опыт: прежний ритм 1/√(Г·Пр) вместо Θ")
	flag.Parse()
	if *every <= 0 || *saveEvery <= 0 {
		fmt.Println("-log и -save должны быть больше нуля")
		os.Exit(1)
	}

	var st *State
	if !*fresh {
		if s, err := load(*path); err == nil {
			st = s
			fmt.Printf("проснулось: шаг %d, живых %d\n", st.Step, st.Alive)
		}
	}
	if st == nil {
		st = newState(*seed, defaultParams())
		fmt.Println("из Навы — первый сабит")
	}
	if *maxUnits > 0 {
		st.Params.MaxUnits = *maxUnits
	}
	if *turn >= 0 {
		st.Params.Turn = *turn
	}
	st.Params.MirrorInverts = *mirInv
	st.Params.AxisField = *axis
	st.Params.RhythmLC = *lc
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
			fmt.Printf("уснуло: шаг %d, живых %d\n", st.Step, st.Alive)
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
	fmt.Printf("уснуло: шаг %d, живых %d\n", st.Step, st.Alive)
}
