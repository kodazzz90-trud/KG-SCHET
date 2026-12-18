// 50_МЫСЛЬ__ЯДРО.go — живое ядро, этап 3 плана (`50_МЫСЛЬ__00_ПЛАН.md`).
//
// Слой ЯВЬ. Всё, что здесь не следует прямо из вывода, — гипотеза [Г],
// подбирается опытом и в НАВЬ не переносится. Описание и результаты прогонов —
// `50_МЫСЛЬ__08_ЯДРО.md`.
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
	"syscall"
	"time"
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
}

// State — всё, что сохраняется между запусками.
type State struct {
	Units  []Unit
	Step   int64
	Inv    int64 // всего инверсий = внутреннее время модели (A23)
	H0     float64
	Seed   int64
	Params Params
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
}

func defaultParams() Params {
	return Params{
		KappaCoh: 0.02, KappaMis: 0.002, ABase: 0.0005, Beta: 0.002, Lim: 0.25, Noise: 0.01,
		Sigma: 0.02, QMax: 8, Delta: 0.2, ChildH: 0.3, MaxKids: 3,
		UpWeight: 0.3, Siblings: 4, MaxUnits: 200000, InitUnits: 8,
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
	}
	st.H0 = float64(prm.InitUnits)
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
	} else if u.Parent < 0 {
		for k := 0; k < st.Params.Siblings; k++ {
			j := rng.Intn(st.Params.InitUnits)
			if j != i && st.Units[j].Parent < 0 {
				buf = append(buf, j)
				wbuf = append(wbuf, 0.5)
			}
		}
	}
	return buf, wbuf
}

// step — один шаг жизни. Не ждёт входа (`50_МЫСЛЬ__01`, шаг 5).
func step(st *State, rng *rand.Rand, stats *Window) {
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
	// Инверсии: Пр ≥ Г (A17). Локальная: рождается вложенное, носитель остаётся (`50_МЫСЛЬ__04`).
	for i := 0; i < n; i++ {
		x := softmax(st.Units[i].U)
		if x[PR] < x[G] {
			continue
		}
		if len(st.Units) >= prm.MaxUnits {
			stats.Blocked++
			// Предохранитель: рождения нет, но несовпадение не может копиться вечно
			// (иначе Пр уйдёт к пределу). [Г] Носитель снимает несовпадение без рождения.
			st.Units[i].U[PR] = st.Units[i].U[G] - prm.Delta
			continue
		}
		kids := 1 + rng.Intn(prm.MaxKids)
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
			st.Units = append(st.Units, ch)
			st.Units[i].Children = append(st.Units[i].Children, len(st.Units)-1)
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
	st.Step++
}

// Window — показатели за окно наблюдения.
type Window struct {
	Births, Inversions, Blocked int
	Coh                         float64
	CohN                        int
}

// report — признаки жизни (`50_МЫСЛЬ__06`, разд. 8).
func report(st *State, w *Window, start time.Time) {
	n := len(st.Units)
	maxD := 0
	var space, matter, mirror int
	minFrac := 1.0
	nearLim := 0
	var sumG, sumG2, hSum float64
	for i := range st.Units {
		u := &st.Units[i]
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
	fmt.Printf("шаг %d | инверсий всего %d | единиц %d (+%d за окно, инверсий %d, без рождения %d) | глубина %d | П %d / М %d / З %d | резонанс %.3f | Г ср %.3f разброс %.3f | мин доля %.4f | у предела %d | удержание %.6f (нач %.0f) | %s\n",
		st.Step, st.Inv, n, w.Births, w.Inversions, w.Blocked, maxD, space, matter, mirror,
		coh, mg, sg, minFrac, nearLim, hSum, st.H0, time.Since(start).Round(time.Second))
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
	noise := flag.Float64("noise", -1, "опыт: Noise (шум на П и З)")
	flag.Parse()

	var st *State
	if !*fresh {
		if s, err := load(*path); err == nil {
			st = s
			fmt.Printf("проснулось: шаг %d, единиц %d\n", st.Step, len(st.Units))
		}
	}
	if st == nil {
		st = newState(*seed, defaultParams())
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
			fmt.Printf("уснуло: шаг %d, единиц %d\n", st.Step, len(st.Units))
			return
		default:
		}
		step(st, rng, &w)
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
	fmt.Printf("уснуло: шаг %d, единиц %d\n", st.Step, len(st.Units))
}
