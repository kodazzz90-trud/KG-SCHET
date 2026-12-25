// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__39_КОПИЯ_ДЕНЬ.go — к `50_МЫСЛЬ__37_ЗАДАНИЕ_ДЕНЬ.md`, части 2–4; числа и выводы — `50_МЫСЛЬ__38_ОТЧЁТ_ДЕНЬ.md`.
//
// Ночная копия (`36`), доведённая до правил 8.137–8.145: место сабита — из его частей, конец вложенного, Поле внутри матери, обход, круг слышен.
// Отдельным файлом, чтобы числа ночного отчёта остались воспроизводимы. Правила — те же, что в `50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go`, запись — float64.
//
// Только на копии: поправка хранителя к 8.143 — каждая часть шагает от своего места (-walk; -check — сверка), темп круга (-tempo), круг не слышен (-mute), зеркала с этажа -cut не вносить [Г, только для счёта], замеры.
//
// Запуск (go run 50_МЫСЛЬ__39_КОПИЯ_ДЕНЬ.go …):
//
//	-mode роды   -raz 0.01 -floors 6                    все роды строками ядра (сверка)
//	-mode далеко -raz 0.01 -cut 4 -max 20000 -tempo а   один прогон далеко: круги, вклад, доли круга за СЕЙЧАС
//	-mode согл   -raz 0.01 -cut 4 -max 20000 -tempo а   часть 4: слышен и не слышен рядом
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"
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
	id, born, floor   int // этаж — по рождению
	kind              int
	up                *sab
	size              float64 // величина в мере матери; у носителя — что осталось от его звена
	face, p, moved    float64
	base, ground      float64 // место рождения; место Г сейчас (8.137)
	trace             float64
	holdP, holdZ      float64 // `65`: след к П и к З, каждый своей суммой; место двигает их разница — trace
	holdG, holdPr     float64 // `65`: удержано пришедшее через Г: к Г и к Пр; только запись
	stand             float64 // `57`: где стояла Г в начале нынешнего своего СЕЙЧАС — при рождении или последних родах
	out, low          bool
	fit               float64   // `102`: какую долю пришедшей волны П/З он может принять, не выйдя за край
	fits              []float64 // `102`: у пространства — на сколько сдвинется каждое различие, если не все на одно и то же
	same              float64   // `102`: слышны ли прошедшие столько же оборотов — если разошлись за оборот меньше этого; 0 — нет
	deep, extra       float64   // `107`, блок 20: его число согласия — самое глубокое или сумма; сколько нового оно прибавило в этот акт
	stray             bool      // `102`: проверка — то, что прибавили такие круги, отдаётся соседу по списку
	whole, square     bool      // `59`: заменённые допущения — порог, взятое
	licks, parts      []lick
	stone             float64
	births, from      int    // родов; акт, с которого идёт нынешняя жизнь
	batch             int    // какими по счёту родами матери рождён
	path              string // чей, от каких родов и с какой стороны: одинаков в прогонах «слышен» и «не слышен»
	gone              bool
	nkids             int
	step, stepP       float64
	got, gave, in     float64
	far, upw, outw    float64
	mes               float64 // величина в мере Навы, для сверки кругов
	S, place, T, part float64
	all               float64 // своё и всех внутри, по весу

	// Обход: phase — доля нынешнего круга, turn — пройдено с рождения, on — часть с избытком в порядке обхода (0 — обхода нет), dy — её место минус место Г.
	phase, turn, dy     float64
	fade                float64   // во сколько уменьшился отход каждой части от места Г (поправка к 8.143): ход «едет» — 1, ход «шаг» — множитель (1 − Раз) за акт
	now                 []float64 // -check: места частей, посчитанные каждое само — своим шагом и волной
	weight, span, tempo float64   // сумма величин частей; размах; доля круга за последний акт
	on                  int
	nowTurn             float64 // turn у последних родов матери
	nowOK               bool    // прожил при этой матери её СЕЙЧАС с начала
	lifeTurn            float64 // turn у последних своих родов

	aGot, aField, aIn float64 // с начала нынешней жизни: пришло, ответ Поля Навы, ответ внутри матери

	// Третья связь (`41`).
	pot, due float64   // накоплено за СЕЙЧАС матери; ждёт следующего акта
	aRes     float64   // величина ответа третьей связи за жизнь
	last     int       // актов в последней своей жизни, от родов до родов
	where    float64   // место при последних родах, до взятия
	song     []float64 // качание по актам нынешнего СЕЙЧАС матери (для отчёта)
	loud     float64   // `50`: насколько громче обычного качание сейчас; 0 — обычное
	echo     float64   // `77`: на сколько сильнее зеркало отдаёт свой шаг: удержано с той стороны, откуда пришла последняя волна
	agree    float64   // `50`: доля участия в согласии, сейчас
	accord   float64   // `50`: мера кругов внутри этого сабита, сейчас
	self     []float64 // `50`: как круг, сдвинутый на долю обхода, ложится сам на себя; форма дана рождением
	self0    float64   // `50`: средний квадрат отхода по кругу при рождении

	open, pass, inner float64 // `80`: какую долю пришедшего принимает; какая доходит до него снаружи через всех над ним; принято всеми внутри
	known, elder      float64 // `117`: какая доля его следа легла на предков; самая глубокая из долей, что легла на него самого
	onto              []onto117
	fresh             int     // `92`: сколько последних различий принесли кончившиеся в этом акте
	take, acc, over1  float64 // -soft: принятая доля волны; принято им и всеми внутри; отдано вверх на единицу камня
}

type cfg struct {
	raz      float64
	tempo    string // темп круга: а — Раз·(П − З); б — то же / П; в — то же / размах; г — то же / (2·размах) [Г, моё]
	mute     bool   // круг не слышен
	walk     bool   // поправка хранителя к 8.143: каждая часть делает шаг матери-целого от своего места (8.125); иначе едет вместе с Г
	share    bool   // блок 3, п. 2 (`44`): каждая часть всегда прошла ту же долю своего пути, что вся материя — своего; ход -walk не нужен
	catch    bool   // 8.152 (`47`): сторону различия закрепляют роды — по месту, где они его застали; иначе — начальная
	catchBy  string // -catch, зеркало: от чего мерить — "" от основания (как в ядре), "след" — вместе со следом, "сейчас" — от места сейчас
	mild     bool   // вклад материи не выше равенства не останавливает, а записывается (только для счёта)
	rest     bool   // круг от ребёнка мерить остатком матери, как до 8.149; иначе — всем её местом
	sib      bool   // братьям волна идёт полной, Раз·Раз, как до 8.149: делится на всё место только дошедшее до матери — другое чтение того же правила
	stay     bool   // конец ребёнка у материи: его Г — новой частью, прежние не едут (`42`, п. 4); иначе части едут вместе с Г (8.147)
	check    bool   // места частей — ещё и каждое само, сверка со средним и с короткой записью
	floors   int
	acts     int
	log      func(string)
	maxAlive int
	cut      int // [Г, только для счёта] зеркала этого этажа и глубже в список не вносить; 0 — вносить всех
	each     func(w *world)
	lid      int                     // [Г, только для счёта] глубже этого этажа детей в список не вносить; 0 — вносить
	till     float64                 // долгий счёт: до скольких (акты · Раз) от начала Навы; 0 — по счёту
	still    bool                    // ответа Поля внутри матери (8.139) нет — только для сравнения (`41`, жизнь)
	answer   func(w *world)          // третья связь (`41`): после ответов Поля, до нового различия
	onBirth  func(w *world, m *sab)  // роды матери m: прежние дети уже в новой мере, новых ещё нет
	before   func(w *world)          // `50`: начало акта — мера кругов по тому, что есть
	extra    func(w *world, pz bool) // `50`: круг между согласными сильнее; после обычных кругов, до сверки «отдано = дошло»
	back     bool                    // `50`, блок 5, п. 3: кончившийся возвращается матери прежними её различиями весь — и Пр, и Г; Г матери и части не трогаются
	soft     bool                    // `53`, блок 6, п. 4: у предела своего рода чужая волна сдвигает меньше, непринятое остаётся у отдавшего [Г]

	mirG bool   // `57`, блок 7, п. 3: шаг зеркала мерит сама его Г
	swap string // `59`, блок 8, п. 3: какое допущение заменено другим; пусто — ни одно

	keeps      string                                // `65`, блок 9, п. 2: сколько держит зеркало — "" Раз от волны, "всё", "З−П" [Г, хранитель]
	rooted     bool                                  // `110`, блок 25: новое зеркала и сторона при родах — от основания вместе со следом
	meet       func(w *world)                        // `112`, блок 29: после ухода различий, до родов — кто с кем совпал
	tied       func(w *world, s *sab) (*sab, []bool) // `112`: внутри кого родится третий и какие различия роженицы ему отходят; nil — связь не замкнулась
	afterBirth func(w *world)                        // `112`: роды кончены, дети в списке
	keepsLife  bool                                  // `65`: держит до своих родов; иначе — пока есть
	onDeliver  func(w *world, s *sab)                // `82`: s сейчас родит, различия ещё при ней
	spill      string                                // `92`, блок 13, п. 3: что за порогом — "" всё детям, "ровно" лишнее остаётся матери, "после" лишнее от кончившегося придёт после родов
	fieldPZ    bool                                  // `92`, блок 13, п. 5: Поле внутри матери отвечает детям и по П/З
	bare       bool                                  // `78`: материй в список не вносить
	firm       firm12                                // `80`, блок 12, п. 1: держащий держит настолько, насколько он больше открывающего; к чему применено
	returns    bool                                  // `77`: зеркало возвращает
	nat        string                                // `107`, блок 20: "глубже" — новое по самому глубокому ладу, "сумма" — по сумме чисел; пусто — как в ядре
	pinned     bool                                  // `65`, блок 9, п. 3: место зеркала закреплено, волна его не сдвигает
	onLife     func(w *world, m *sab, alien float64) // `74`: роды m; доля чужого за кончившуюся жизнь
	lead       *lead11                               // `73`, блок 11, п. 1: ход одного сабита записать или взять из записи [Г, только для замера]
	room       string                                // `102`, блок 16, п. 3: принимает, пока есть куда — «а», «б»; с «п» — и до равенства; пусто — принимает всё
	touch      map[int]float64                       // `65`: акт → волна П/З снаружи, пришедшая к пространству [Г, только для замера]

	onEnd func(w *world, m *sab, before, after bool) // `53`: мать приняла кончившегося; была ли у порога до этого и после
}

// modes — счёты из других файлов копии (`41`).
var modes = map[string]func(out *bufio.Writer, c cfg){}

type world struct {
	cfg
	fitting, quiet, tight bool // `102`: ищется, кто сколько примет; сверка без касания; кому-то есть куда не всё
	tightN                int  // `102`: сколько приёмов оказалось неполными
	links                 []link
	car                   *sab
	kids                  []*sab
	act                   int
	ids                   int
	ends                  int

	floorAct map[int]int
	bornKids int
	alien1   float64 // доля чужого у первой материи, первая жизнь

	low      float64 // наименьший вклад материи
	lowTxt   string
	lowPart  float64   // наименьшее место части с избытком
	nowTurns []turnLog // сколько круга прошёл ребёнок за одно СЕЙЧАС матери; этаж ребёнка
	ownTurns []turnLog // то же за своё СЕЙЧАС; номер жизни
	second   int       // материй, прошедших первый круг
	fast     float64   // наибольшая доля круга за акт

	born, astray     map[int]int // различий к родам, по роду матери; из них не на своей начальной стороне (8.152)
	astrayFar        float64     // дальше всего от места матери, в Разах
	homes, homesOut  int         // -stay -share: новых частей; из них дом за краем или за равенством
	homesFar         float64     // дом дальше всего за краем
	baseMove         []float64   // -stay -share: насколько сдвинулось место рождения матери
	looked, below    int         // проверок мест частей; из них не выше равенства
	lowAny           float64     // самое низкое место части
	lone             bool
	joined, woke     int // -stay: сколько Г вошло новой частью; у скольких матерей с этого начался обход
	joinSpan         []float64
	mildN            int    // -mild: сколько вкладов не выше равенства
	mildTxt          string // -mild: первый из них
	lowBorn          int    // материй, у которых есть часть, рождённая не выше равенства
	lowBornY         float64
	gapPay           float64 // -check: отдано минус дошло, доля отданного, в мере Навы; круги вложенных — ещё и отдельно
	softN            int     // -soft: сколько волн пришло к материям и зеркалам; самая малая принятая доля; сумма непринятых долей
	softLow, softSum float64
	gapMean, gapPart float64 // -check: среднее частей по весу против места Г; места каждое само против короткой записи
}

// turnLog — сколько круга прошло за одно СЕЙЧАС: n — этаж ребёнка или номер жизни, since — акты · Раз от первых родов, first — первое СЕЙЧАС после рождения.
type turnLog struct {
	turn  float64
	n     int
	since float64
	first bool
}

// since — сколько прошло от первых родов, акты · Раз.
func (w *world) since() float64 { return float64(w.act-w.floorAct[1]) * w.raz }

type stop struct{ msg string }

func (s stop) Error() string { return s.msg }

// lead11 — `73`: запись хода материи по актам и повтор её. turn — направление (уход или возврат) берётся из записи; step — сами сдвиги
// частей берутся из записи, а не от нынешнего места: сдвиг касания тогда не убывает.
type lead11 struct {
	who             string
	rec, turn, step bool
	went            map[int]went11
	left            map[int][]float64
	missed          int // актов, где записи не хватило: частей другое число
}
type went11 struct {
	up, out, low bool
	ground       float64
	licks        []float64
}

func (l *lead11) of(s *sab) bool { return l != nil && s.path == l.who }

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

func (s *sab) past() bool {
	if s.whole { // `59`, «порог»: Пр вместе со взятым сравнялся с Г
		return s.face >= .5
	}
	return s.face >= s.center()
}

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

// sum — место Г весом Г и места различий весом их величин (8.137).
func (s *sab) sum() float64 { return (1-s.had())*s.ground + s.lean(0) }

// round39 — копия Б блока 41, круговорот: стен-равенств нет. То же в копии ядра — `126`, KG_WAY=Б; там и слова о каждой правке.
var round39 = flag.Bool("round", false, "`126`: стен-равенств нет, зеркало может родить материю, материя — зеркало")

// stands39 — материя за равенством не вращается (A06).
func stands39(s *sab) bool { return *round39 && s.kind == matter && s.over() <= 0 }

func toward(y float64, side, kind int, keep float64) float64 {
	edge := float64(side)
	if *round39 {
		return edge + (y-edge)*keep
	}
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
	return fmt.Sprintf("потомок %d (этаж %d, %s, родился на акте %d)", s.id, s.floor, kindName(s.kind), s.born)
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
	share := abs(s.over())
	if s.square { // `59`, «взятое»: у равенства ноль, на краю всё, но растёт квадратом
		share *= share
	}
	x := share*own - had
	s.p -= x / 2
	if s.kind == mirror {
		s.moved -= x
	} else {
		s.moved += x
		s.face += x
	}
}

// start — Г встаёт на место x, место рождения — born (8.137).
func (w *world) start(s *sab, x, born float64) {
	s.face = w.raz
	s.whole, s.square = w.swap == "порог", w.swap == "взятое"
	side := kindSide(s.kind)
	if w.swap == "первое" { // `59`: первое различие — к той стороне, которой своему роду не хватает
		side = -side
	}
	if s.kind == space {
		if side = -sign(x); side == 0 {
			halt("пространство родилось точно на равенстве")
		}
	}
	at := x
	if s.kind == mirror {
		at = w.root(s, born)
	}
	s.licks = []lick{{s.face, toward(at, side, s.kind, 1-w.raz), side}}
	s.base, s.ground, s.stand = born, x, x
	s.p = toShare(s.sum())
	if s.kind == space {
		s.stone += s.p - toShare(x)
	}
	s.moved = 0
	s.exchange()
}

func (s *sab) home() float64 { return toShare(s.base) + s.trace }

// root — откуда у зеркала новое, перевес: основание, а у `110` — вместе со следом.
func (w *world) root(s *sab, base float64) float64 {
	if w.rooted {
		return base + 2*s.trace*(1-s.known) // `117`: новое — от остатка
	}
	return base
}

// carry — сдвиг целого зеркала несёт одна его Г (8.137).
func (s *sab) carry(dx float64) { s.ground += dx / (1 - s.had()) }

func (w *world) swingP(s *sab) float64 {
	raz := w.raz
	if s.kind == space {
		return s.stone
	}
	q := toShare(s.over())
	if s.kind == mirror {
		if q >= .5 && !*round39 {
			halt("%s: зеркало не ниже равенства", s.name())
		}
		if w.mirG { // `57`: шаг мерит сама Г, от своего места, а не целое; целое сдвигается на шаг весом Г
			g := toShare(s.ground)
			if g >= .5 {
				halt("%s: Г зеркала не ниже равенства", s.name())
			}
			ng := g - raz*(.5-g)
			if g < s.home() {
				ng = g + raz*g
			}
			s.ground += 2 * (ng - g)
			step := (ng - g) * (1 - s.had())
			s.p += step
			return step
		}
		nq := q - raz*(.5-q)
		if *round39 && q > .5 {
			nq = q - raz*(1-q)
		}
		if q < s.home() {
			nq = q + raz*q
		}
		s.p += nq - q
		s.carry(2 * (nq - q))
		return nq - q
	}
	if q <= .5 && !*round39 {
		halt("%s: материя не выше равенства", s.name())
	}
	base := toShare(s.base)
	fwd, back := q+raz*(1-q), q-raz*(q-.5)
	slow := w.swap == "уход материи" // `59`: уход — Раз от перевеса, как до 8.112, а не от остатка до края
	if slow {
		fwd = q + raz*(q-.5)
	}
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
	if l := w.lead; l.of(s) && !l.rec {
		g, ok := l.went[w.act]
		if ok && l.turn {
			up, s.out, s.low, nq = g.up, g.out, g.low, back
			if up {
				nq = fwd
			}
		}
		if ok && l.step {
			if len(g.licks) == len(s.licks) {
				was := s.sum()
				s.ground += g.ground
				for i := range s.licks {
					s.licks[i].y += g.licks[i]
				}
				w.keep(s)
				d := (s.sum() - was) / 2
				s.p += d
				return d
			}
			l.missed++
		}
	}
	rec := went11{up: up, out: s.out, low: s.low, ground: -s.ground}
	if l := w.lead; l.of(s) && l.rec {
		for _, x := range s.licks {
			rec.licks = append(rec.licks, -x.y)
		}
		defer func() {
			rec.ground += s.ground
			for i := range rec.licks {
				rec.licks[i] += s.licks[i].y
			}
			l.went[w.act] = rec
		}()
	}
	part := func(y float64) float64 {
		if up && slow {
			return y + raz*y
		}
		if up {
			return y + raz*(1-y)
		}
		return y - raz*y
	}
	was := s.ground
	s.ground = part(s.ground)
	if w.walk { // y → y + Раз · (край − y): отход y − Г у всех частей меняется одинаково
		s.fade *= 1 - raz
	}
	for i := range s.now {
		if w.walk {
			s.now[i] = part(s.now[i])
		} else {
			s.now[i] += s.ground - was
		}
	}
	for i := range s.licks {
		s.licks[i].y = part(s.licks[i].y)
	}
	w.keep(s)
	s.p += nq - q
	return nq - q
}

// keep — блок 3, п. 2: место каждой части из её места рождения и доли пути целого. f — пройденная доля: выше b — от (1 − b), ниже — от b;
// отход части от места Г тогда — отход при рождении · (1 − f), поэтому запись одна на всех.
func (w *world) keep(s *sab) {
	if !w.share || s.kind != matter || len(s.parts) == 0 {
		return
	}
	x, b := s.ground, s.base
	low := 0.0 // край внизу: равенство, а без стены — полная З
	if *round39 {
		low = -1
	}
	if x <= low || x >= 1 {
		halt("%s: место Г вне пути от равенства до края (%.5f)", s.name(), x)
	}
	f := (b - x) / (b - low)
	if x >= b {
		f = (x - b) / (1 - b)
	}
	s.fade = 1 - f
	for i := range s.now { // -check: каждая сама, от своего места рождения
		y := s.parts[i].y
		if x >= b {
			s.now[i] = y + f*(1-y)
		} else {
			s.now[i] = y + f*(low-y)
		}
	}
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
	if w.room != "" && !w.fitting && !w.lone && !w.quiet {
		w.refit(st, pz)
	}
	if w.check && !w.lone && !w.fitting && len(w.kids) > 0 { // сперва одни камни вложенных: за камнями звеньев и пространства их в сумме не видно
		w.lone = true
		w.spread(make([]float64, len(st)), pz)
		w.lone = false
	}
	m, raz := len(st), w.raz
	if w.swap == "граница" { // `59`: за границу проходит половина Раза
		raz /= 2
	}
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
	if pz && !w.lone && !w.quiet && w.car != nil { // `65`: толчок снаружи; кто его отдал — вне счёта, поэтому сверка «отдано = дошло» в этот акт его не видит
		above[c] += w.touch[w.act]
	}
	pick := func(k *sab) float64 {
		if pz {
			return k.stepP * (1 + k.echo) // `77`: «возвращает»; без правила echo — ноль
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
	}
	whole := func(b *sab) float64 { // чем мерится круг снизу: всем местом матери (8.149) или её остатком, как до 8.149
		if w.rest {
			return 1
		}
		return 1 + b.S
	}
	for i := len(w.kids) - 1; i >= 0; i-- { // вторым проходом: места всех братьев уже известны
		k := w.kids[i]
		k.outw = (pick(k) + k.upw) * raz * k.size / whole(k.up)
		k.up.upw += k.outw
		if w.sib {
			k.outw *= whole(k.up)
		}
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
	if w.fitting && top != nil {
		w.fitTo(top, got[c], gave[c])
	}
	if len(w.kids) > 0 {
		for _, k := range w.kids {
			k.part = 0
			if k.up.nkids > 1 && w.swap != "братья" { // `74`: порча из `68`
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
			k.in = stone*raz/b.S + b.in*w.gate(b)
			k.far = 1 + b.far
			if b.nkids > 1 && w.swap != "братья" {
				k.in += raz * (b.T - k.part)
				k.far += raz
			}
			k.far *= raz / whole(b)
			if w.sib && b.nkids > 1 {
				k.far += raz * raz * (1 - 1/whole(b))
			}
			k.got = k.in + k.upw
			per := k.far
			if k.nkids > 0 {
				per += raz
			}
			k.gave = per * pick(k)
			if w.fitting {
				w.fitTo(k, k.got, k.gave)
			}
		}
	}
	if w.fitting {
		return got, gave
	}
	if w.extra != nil && len(w.kids) > 0 {
		w.extra(w, pz)
	}
	if (w.firm != (firm12{}) || w.tight) && top != nil {
		w.yield(got, gave, st, pz, geo)
	}
	if w.soft && pz && len(w.kids) > 0 {
		w.soften(got, gave, st, geo)
	}
	if w.check && !(pz && !w.lone && !w.quiet && w.touch[w.act] != 0 && w.room != "") { // отдано = дошло, в мере Навы (A19, 8.149); акт касания сверяет refit
		f, out, in := 1.0, 0.0, 0.0
		if w.lone { // `66`, 9.2: одни вложенные — в мере носителя: в мере Навы при 0,0034 она меньше 1e-308, и float64 её уже не держит
			in = got[c]
			for j, g := c-1, 1/top.size; j >= 0 && g < 1e200; j-- {
				g /= w.links[j].face
				in += got[j] * g
			}
		} else {
			for j := range m {
				f *= scale(j)
				out, in = out+gave[j]*f, in+got[j]*f
				if j < len(w.links) {
					f *= w.links[j].face
				}
			}
		}
		if top != nil {
			top.mes = f
		}
		sum := abs(out)
		for _, k := range w.kids {
			k.mes = k.up.mes * k.size
			out, in, sum = out+k.gave*k.mes, in+k.got*k.mes, sum+abs(k.gave*k.mes)
		}
		if sum > 0 {
			w.gapPay = max(w.gapPay, abs(out-in)/sum)
		}
	}
	return got, gave
}

// soften — блок 6, п. 4, чтение хранителя [Г]: чем ближе материя или зеркало к пределу своего рода (равенство с одной стороны, полная П или З с другой),
// тем меньше сдвигает чужая волна; предела она не достигает (A10, A01). Форма [Г, моё]: принято x · d / (d + |x|), d — расстояние до того предела, куда
// толкает волна: всегда меньше d, а вдали от предела — почти вся волна, порога нет. Только по оси П/З. Непринятое осталось у отдавшего: его доля «отдано» меньше
// ровно на столько. Дальше по кругам волна идёт прежней: проход через сабит — не приём.
func (w *world) soften(got, gave, st []float64, geo func(int) float64) {
	c, top, raz := len(st)-1, w.car, w.raz
	top.take, top.acc, top.over1 = 1, 1, geo(c)
	for _, k := range w.kids {
		k.take = 1
		if k.kind != space && k.got != 0 {
			q := toShare(k.over())
			lo, hi := .5, 1.
			if k.kind == mirror {
				lo, hi = 0, .5
			}
			d := hi - max(q, q-k.stepP) // не дальше, чем до своего шага и после него: отданное возвращает сабит между ними
			if k.got < 0 {
				d = min(q, q-k.stepP) - lo
			}
			if d <= 0 {
				halt("%s: ещё до волны стоит на пределе своего рода (доля П %.5f)", k.name(), q)
			}
			k.take = d / (d + abs(k.got))
		}
		k.acc = k.take
	}
	for i := len(w.kids) - 1; i >= 0; i-- { // сколько принято сабитом и всеми внутри, в его мере
		k := w.kids[i]
		k.up.acc += k.size * k.acc
	}
	for _, k := range w.kids {
		b := k.up
		// Из одной единицы камня k (или прошедшего через него): до матери, до братьев со всеми внутри, дальше вверх от матери.
		k.over1 = b.take + b.over1
		if b.nkids > 1 {
			k.over1 += raz * (b.acc - b.take - k.size*k.acc) / (b.S - k.place)
		}
		k.over1 *= raz / (1 + b.S)
		per := k.over1
		if k.nkids > 0 {
			per += raz * (k.acc - k.take) / k.S
		}
		k.gave = per * k.stepP
		if w.lone || k.got == 0 {
			k.got *= k.take
			continue
		}
		w.softN++
		w.softLow = min(w.softLow, k.take)
		w.softSum += 1 - k.take
		k.got *= k.take
	}
	left := 1 - top.size*top.acc // доля того, что дошло от звеньев до носителя и не принято внутри
	for j := range c {
		gave[j] -= math.Pow(raz, float64(c-j)) * left * st[j]
	}
	gave[c] += raz * ((top.acc-1)/top.S - 1) * st[c]
}

func (w *world) trade(s *sab, got, gave float64) {
	net := got - gave
	s.p += net
	dx := 2 * net
	switch s.kind {
	case space:
		dx /= s.had()
		if s.fits != nil { // `102`
			for i, x := range s.fits {
				s.licks[i].y += x - 2*gave/s.had()
			}
			s.fits = nil
			break
		}
		for i := range s.licks {
			s.licks[i].y += dx
		}
	case matter:
		if w.firm.rhythm { // `80`, (д): ритм меняет только принятая волна, не свой ход
			if s.stand += 2 * got; s.stand <= 0 {
				halt("%s: волна увела ритм за равенство (8.157)", s.name())
			}
		}
		s.ground += dx
		for i := range s.licks {
			s.licks[i].y += dx
		}
		for i := range s.now {
			s.now[i] += dx
		}
		w.keep(s)
	case mirror:
		s.carry(dx)
		w.mark(s, got, 2*net)
	}
	s.exchange()
}

// keepsOf — какую долю пришедшего зеркало держит (`65`). dx — насколько оно уже сдвинулось этой волной: доля берётся до неё.
func (w *world) keepsOf(s *sab, dx float64) float64 {
	if w.firm.hold { // `80`
		return dx - s.over()
	}
	switch w.keeps {
	case "всё":
		return 1
	case "З−П":
		return dx - s.over()
	case "з": // `110`: у места вместе со следом, а не там, где оно сейчас
		return max(0, -s.base-2*s.trace)
	}
	return w.raz
}

// mark — волна П/З оставляет в зеркале след; стороны отдельно, место двигает их разница.
func (w *world) mark(s *sab, got, dx float64) {
	d := w.keepsOf(s, dx) * got
	if w.returns { // `77`, блок 11, п. 6: держало с этой же стороны — отдаст сильнее
		if s.echo = s.holdZ; d > 0 {
			s.echo = s.holdP
		}
	}
	if w.swap == "след вдвое" { // `74`: порча из `68`
		d *= 2
	}
	if d > 0 {
		s.holdP += d
	} else {
		s.holdZ -= d
	}
	if !w.pinned {
		s.trace += d
	}
}

// markG — то же для пришедшего через Г: только запись. x > 0 — к Пр, x < 0 — к Г.
func (w *world) markG(s *sab, x float64) {
	if s.kind != mirror {
		return
	}
	if d := w.keepsOf(s, 0) * x; d > 0 {
		s.holdPr += d
	} else {
		s.holdG -= d
	}
}

func (w *world) held(s *sab) {
	if *round39 {
		return
	}
	if s.kind == mirror && s.over() >= 0 || s.kind == matter && s.over() <= 0 {
		halt("%s: после кругов вышел из своей половины", s.name())
	}
}

// settle — итог акта внутри сабита: одно новое различие, прежние уходят к краям; место целого — из частей (8.117, 8.137).
func (w *world) settle(s *sab) {
	s.fresh = 0
	had := s.had()
	x, g := s.differed()-had, 1-had
	if x < 0 {
		halt("%s: новое различие меньше нуля (%.3g; своё %.3g, ответ внутри матери за жизнь %.3g) (8.117)", s.name(), x, s.step, s.aIn)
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
		if abs(s.ground) >= 1 {
			halt("%s: место Г вышло за полную П или З %s (%.5f) (A10, 8.137)", s.name(), when, s.ground)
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
		at = w.root(s, s.base)
		side = -sign(s.lean(at))
	}
	if side == 0 {
		side = kindSide(s.kind)
	}
	was := s.sum()
	keep := (g - x) / g
	if w.swap == "уход различий" { // `59`: уходят вдвое сильнее (остаток до края умножен на долю Г дважды)
		keep *= keep
	}
	for i := range s.licks {
		l := &s.licks[i]
		y := l.y
		l.y = toward(l.y, l.side, s.kind, keep)
		if q := w.lead; q.of(s) { // `73`
			if q.rec {
				q.left[w.act] = append(q.left[w.act], l.y-y)
			} else if d := q.left[w.act]; q.step && len(d) == len(s.licks) {
				l.y = y + d[i]
			}
		}
	}
	if x > 0 {
		s.licks = append(s.licks, lick{x, toward(at, side, s.kind, 1-w.raz), side})
	}
	now := s.sum()
	s.p += (now - was) / 2
	if s.kind == space {
		s.stone = (now - was) / 2
	}
	s.exchange()
	if gap := s.over() - now; abs(gap) > 1e-9 {
		halt("%s: П − З и места частей разошлись на %.3g — ошибка копии (8.137)", s.name(), gap)
	}
	beyond("после своего ухода")
}

// voice — вклад сабита в суммы Поля (8.145): у материи с обходом — с местом части, где избыток, вместо места Г, весом Г.
func (w *world) voice(s *sab) float64 {
	x := 2*s.p - 1
	if w.mute || s.kind != matter || s.on == 0 {
		return x
	}
	return x + s.off()*(1-s.had())
}

// off — место части с избытком минус место Г, сейчас.
func (s *sab) off() float64 { return s.dy * s.fade * (1 + s.loud) }

func (w *world) heard(s *sab, v float64) {
	if s.kind != matter || s.on == 0 {
		return
	}
	if v < w.low {
		w.low, w.lowTxt = v, fmt.Sprintf("%s, часть %d из %d, место Г %.4f, пройдено кругов %.2f, на акте %d", s.name(), s.on, len(s.parts), s.ground, s.turn, w.act)
	}
	w.lowPart = min(w.lowPart, s.ground+s.off())
	for _, l := range s.parts { // части ниже равенства — все, не только та, где избыток
		y := s.ground + (l.y-s.base)*s.fade
		w.looked++
		if y <= 0 {
			w.below++
			w.lowAny = min(w.lowAny, y)
		}
	}
	if s.now != nil {
		sum := 0.0
		for i, l := range s.parts {
			sum += l.size * s.now[i]
			w.gapPart = max(w.gapPart, abs(s.now[i]-s.ground-(l.y-s.base)*s.fade))
		}
		w.gapMean = max(w.gapMean, abs(sum/s.weight-s.ground))
	}
	if *round39 {
		return
	}
	if v <= 0 && w.mild {
		if w.mildN++; w.mildN == 1 {
			w.mildTxt = fmt.Sprintf("%s, акт %d, вклад %.5f", s.name(), w.act, v)
		}
		return
	}
	if v <= 0 && !w.mute {
		halt("%s: вклад материи не выше равенства (%.5f; часть %d из %d, место Г %.4f, пройдено кругов %.2f) (A07 ш. 2, 8.145)", s.name(), v, s.on, len(s.parts), s.ground, s.turn)
	}
}

// fieldInside — ответ Поля внутри каждой матери от отхода целого от её места (8.139, 8.145).
func (w *world) fieldInside() {
	if w.swap == "Поле внутри" || w.car == nil || len(w.kids) == 0 { // `59`: ответа внутри матери нет
		return
	}
	w.car.S, w.car.all = 0, w.voice(w.car)
	for _, k := range w.kids {
		k.S, k.all = 0, w.voice(k)
	}
	for i := len(w.kids) - 1; i >= 0; i-- { // дети в списке позже матери
		k := w.kids[i]
		k.up.S += k.size * (1 + k.S)
		k.up.all += k.size * k.all
	}
	for _, k := range w.kids {
		a := w.raz * (k.up.all/(1+k.up.S) - w.voice(k.up)) * w.hears(k)
		k.face -= a
		k.aIn -= a
		w.markG(k, -a)
		if w.fieldPZ {
			w.pushPZ(k, -a)
		}
	}
}

// excess — где избыток: часть с начала круга по весу (8.143).
func (s *sab) excess() {
	left := s.phase * s.weight
	n := len(s.parts)
	for i := range n {
		j := i
		if s.parts[0].side < 0 {
			j = n - 1 - i
		}
		if left -= s.parts[j].size; left < 0 || i == n-1 {
			s.on, s.dy = i+1, s.parts[j].y-s.base
			return
		}
	}
}

// rate — доля круга за акт: темп.
func (w *world) rate(s *sab) float64 {
	x := w.raz * (2*s.p - 1)
	switch w.tempo {
	case "рождение": // блок 7: ритм от места рождения, на всю жизнь (A16, A33)
		return w.raz * s.base
	case "жизнь": // блок 7: от места Г в начале своего СЕЙЧАС и до следующих своих родов (A35, A23)
		return w.raz * s.stand
	case "б": // П после взятия: взятое сошло с П на Пр (8.87)
		return x / (s.p - s.moved/2)
	case "б2": // П как доля оси П/З: взятое поровну вычтено из записи p
		return x / s.p
	case "б3": // П до взятия
		return x / (s.p + s.moved/2)
	case "в": // размах частей сейчас
		return x / (s.span * s.fade)
	case "в0": // размах при рождении
		return x / s.span
	case "г":
		return x / (2 * s.span * s.fade)
	}
	return x
}

func (w *world) orbit() {
	for _, s := range w.kids {
		if s.on == 0 || s.born == w.act {
			continue
		}
		if stands39(s) {
			s.excess()
			continue
		}
		x := w.rate(s)
		if x <= 0 {
			halt("%s: доля круга за акт %.3g — не больше нуля", s.name(), x)
		}
		w.fast = max(w.fast, x)
		if s.turn < 1 && s.turn+x >= 1 {
			w.second++
		}
		s.tempo = x
		s.turn += x
		s.phase += x
		s.phase -= math.Floor(s.phase)
		if w.swap == "обход стоит" { // `74`: снять 8.141
			s.phase = 0
		}
		s.excess()
		if w.swap == "обход в другую сторону" { // `74`: снять 8.143
			s.dy = s.back11()
		}
	}
}

// join — блок 2 почты, п. 4: Г кончившегося k входит в Г матери m новой частью, со своим местом и своей величиной (ratio — его Г против Г матери);
// прежние части стоят (8.137). Место части хранится как (y − base) · fade от места Г, поэтому запись прежних пересчитывается, а сами они не движутся.
// [Г, моё]: новая часть встаёт в порядке места; сторона обхода у матери прежняя; доля пройденного круга прежняя; стало частей три — обход начинается.
func (w *world) join(m, k *sab, ratio, was float64) {
	type spot struct {
		l   lick
		pos float64
	}
	side := m.parts[0].side
	if w.share { // `47`, п. 4: дом новой части — откуда она, пройдя ту же долю пути, пришла бы на своё место; дом матери — среднее домов по весу
		f, up := (m.base-was)/m.base, was >= m.base
		if up {
			f = (was - m.base) / (1 - m.base)
		}
		home := k.ground / (1 - f)
		if up {
			home = (k.ground - f) / (1 - f)
		}
		w.homes++
		if out := max(home-1, -home); out >= 0 {
			w.homesOut++
			w.homesFar = max(w.homesFar, out)
		}
		x, old := m.weight*ratio, m.base
		m.parts = append(append([]lick{}, m.parts...), lick{size: x, y: home, side: side})
		sort.SliceStable(m.parts, func(a, b int) bool { return m.parts[a].y < m.parts[b].y })
		m.base = (m.base*m.weight + home*x) / (m.weight + x)
		m.weight += x
		m.span = m.parts[len(m.parts)-1].y - m.parts[0].y
		w.baseMove = append(w.baseMove, m.base-old)
		if w.check {
			m.now = make([]float64, len(m.parts))
		}
		if m.base <= 0 || m.base >= 1 {
			halt("%s: приняв %s, дом матери за краем или за равенством (%.5f)", m.name(), k.name(), m.base)
		}
		w.keep(m)
		w.joined++
		if len(m.parts) >= 3 {
			if m.on == 0 {
				m.turn, m.phase = 0, 0
				w.woke++
			}
			m.excess()
		}
		return
	}
	var all []spot
	for _, l := range m.parts {
		all = append(all, spot{l, was + (l.y-m.base)*m.fade})
	}
	x := m.weight * ratio
	all = append(all, spot{lick{size: x, side: side}, k.ground})
	sort.SliceStable(all, func(a, b int) bool { return all[a].pos < all[b].pos })
	m.weight += x
	m.parts, m.now = nil, nil
	m.fade = 1 // отход мерится заново: наибольший отход — нынешний
	for _, s := range all {
		s.l.y = m.base + (s.pos - m.ground)
		m.parts = append(m.parts, s.l)
		if w.check {
			m.now = append(m.now, s.pos)
		}
	}
	m.span = m.parts[len(m.parts)-1].y - m.parts[0].y
	w.joined++
	w.joinSpan = append(w.joinSpan, m.span)
	if len(m.parts) >= 3 {
		if m.on == 0 {
			m.turn, m.phase = 0, 0
			w.woke++
		}
		m.excess()
	}
}

// asWas — Г кончившегося прежними различиями матери (блок 5, п. 3): каждая часть со своей долей его Г (в его мере), своей стороной и с того места, где стоит
// сейчас. Место части: отход от места Г при рождении · (1 − f); у материи — 8.152, у зеркала так же, пути — до полной З и до равенства [Г].
func (w *world) asWas(k *sab) (out []lick) {
	x, b, all := k.ground, k.base, 0.0
	edge := 1.0
	if k.kind == mirror {
		edge = -1
	}
	f := (b - x) / b // к равенству
	if *round39 {
		f = (b - x) / (b + edge)
	}
	if (x-b)*edge >= 0 {
		f = (x - b) / (edge - b)
	}
	if f < 0 || f >= 1 {
		halt("%s кончился, и место его Г вне пути (%.5f при месте рождения %.5f)", k.name(), x, b)
	}
	for _, l := range k.parts {
		all += l.size
	}
	for _, l := range k.parts {
		out = append(out, lick{(1 - k.had()) * l.size / all, x + (l.y-b)*(1-f), l.side})
	}
	return out
}

// absorb — конец вложенного: входит в мать целиком (8.137).
func (w *world) absorb(k *sab) {
	m := k.up
	if m == w.car {
		halt("кончился %s, мать — пространство", k.name())
	}
	totals := func() float64 {
		for _, j := range w.kids {
			j.S = 0
		}
		for i := len(w.kids) - 1; i >= 0; i-- {
			j := w.kids[i]
			j.up.S += j.size * (1 + j.S)
		}
		return m.size * (1 + m.S)
	}
	sg := k.size
	W := 1 + sg
	p0, pr0, l0 := totals(), m.had()+sg*k.had(), m.over()+sg*k.over()
	gm, gk := 1-m.had(), sg*(1-k.had())
	was, ready := m.ground, m.past()
	var home []lick
	if w.back {
		home = w.asWas(k)
		pr0 += gk
	} else {
		m.ground = (gm*m.ground + gk*k.ground) / (gm + gk)
	}
	if w.back {
	} else if w.stay && m.kind == matter {
		w.join(m, k, gk/gm, was)
	} else {
		for i := range m.now { // [Г] приняв кончившегося, части едут с Г целиком — как прежде
			m.now[i] += m.ground - was
		}
		w.keep(m)
	}
	for i := range m.licks {
		m.licks[i].size /= W
	}
	m.fresh += len(home) + len(k.licks) // `92`
	for _, l := range append(home, k.licks...) {
		m.licks = append(m.licks, lick{l.size * sg / W, l.y, l.side})
	}
	for _, j := range w.kids {
		switch j.up {
		case m:
			j.size /= W
		case k:
			j.up, j.size, j.nowOK = m, j.size*sg/W, false
		}
	}
	m.size *= W
	m.aGot, m.aField, m.aIn = m.aGot/W, m.aField/W, m.aIn/W
	m.moved /= W
	m.face = m.had()
	if m.kind == matter {
		m.face += m.moved
	}
	m.p = toShare(m.sum()) - abs(m.moved)/2
	m.exchange()
	for i, j := range w.kids {
		if j == k {
			w.kids = append(w.kids[:i:i], w.kids[i+1:]...)
			break
		}
	}
	if sign(m.over()) != kindSide(m.kind) && !*round39 {
		halt("%s: приняв %s, вышла из своей половины", m.name(), k.name())
	}
	if abs(totals()/p0-1) > 1e-9 || abs(m.had()*W/pr0-1) > 1e-9 || abs(m.over()*W-l0) > 1e-9 {
		halt("%s вошёл в мать, и место, Пр или П − З не сошлись (8.137)", k.name())
	}
	w.ends++
	if w.onEnd != nil {
		w.onEnd(w, m, ready, m.past())
	}
}

func (w *world) deliver(s *sab) {
	if w.onDeliver != nil { // `82`
		w.onDeliver(w, s)
	}
	raz := w.raz
	all, at := s.differed(), s.over()
	rest := 1 - all
	place := at
	if s.kind == mirror {
		place = 2*s.home() - 1
	}
	who := fmt.Sprintf("звено %d", len(w.links))
	text := ""
	if w.log != nil {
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
		text = fmt.Sprintf("акт %d, %s, роды %d-е — мать (%s): место рождения %.5f, сейчас %.5f (до взятия), Пр из различий %.5f, взятое %.5f, различий %d; дети:",
			w.act, who, s.births+1, kindName(s.kind), s.base, at, all, abs(s.moved), len(s.licks))
	}
	from := map[int]float64{space: 0, matter: at, mirror: w.root(s, s.base)}[s.kind]
	if s.kind == mirror && w.catchBy != "" {
		from = map[string]float64{"след": place, "сейчас": at}[w.catchBy]
	}
	for i := range s.licks {
		l := &s.licks[i]
		w.born[s.kind]++
		caught := sign(l.y - from)
		if caught == l.side {
			continue
		}
		w.astray[s.kind]++
		w.astrayFar = max(w.astrayFar, abs(l.y-from)/raz)
		if caught == 0 {
			halt("%s: различие точно на месте, от которого мерится сторона (A01)", s.name())
		}
		if w.catch {
			l.side = caught
		}
	}
	var stays []lick
	if w.spill != "" { // `92`: лишнее за порогом остаётся матери
		if stays = w.remain(s); len(stays) > 0 {
			for _, l := range stays {
				rest += l.size
			}
			all = 1 - rest
		}
	}
	var kids []*sab
	lean := 0.0
	var home *sab // `112`: сторона 0 — третий, внутри предка; его величина — в мере предка
	var his []bool
	if w.tied != nil && s != w.car {
		home, his = w.tied(w, s)
	}
	for _, side := range []int{1, -1, 0} {
		var parts []lick
		size, sum := 0.0, 0.0
		up, unit := s, 1/rest
		if side == 0 {
			if up = home; up == nil {
				continue
			}
			unit = s.size
			for a := s.up; a != home; a = a.up {
				unit *= a.size
			}
		}
		for i, l := range s.licks {
			if third := home != nil && his[i]; third && side == 0 || !third && l.side == side {
				parts = append(parts, l)
				size += l.size
				sum += l.size * l.y
			}
		}
		if len(parts) == 0 {
			continue
		}
		sort.Slice(parts, func(a, b int) bool { return parts[a].y < parts[b].y })
		lean += sum
		y := sum / size
		kind := matter
		if y < 0 {
			kind = mirror
		}
		if w.log != nil {
			text += fmt.Sprintf(" [%s: перевес %.5f, Пр %.5f от матери, частей %d]", kindName(kind), y, size/all, len(parts))
		}
		if s.kind != space && (kind != s.kind && !*round39 || y == 0) {
			halt("%s: ребёнок рода «%s» (место %.5f) — род сменился (8.120)", s.name(), kindName(kind), y)
		}
		if s.kind == space && abs(y) < raz {
			halt("ребёнок пространства ближе Раза к равенству")
		}
		k := &sab{born: w.act, from: w.act, floor: up.floor + 1, kind: kind, up: up, size: size * unit, out: true, parts: parts, batch: up.births + 1, nowOK: up == s,
			path: fmt.Sprintf("%s/%d%+d", s.path, s.births+1, side)}
		w.start(k, y, y)
		if kind == matter { // места частей ведутся у всех; обход — с трёх частей
			k.weight, k.span, k.fade = size, parts[len(parts)-1].y-parts[0].y, 1
			if parts[0].y <= 0 {
				w.lowBorn++
				w.lowBornY = min(w.lowBornY, parts[0].y)
			}
			if w.check {
				for _, l := range parts {
					k.now = append(k.now, l.y)
				}
			}
			if len(parts) >= 3 {
				k.excess()
			}
		}
		if k.past() {
			halt("%s: рождается уже за порогом, место %.5f (8.94)", k.name(), y)
		}
		kids = append(kids, k)
	}
	if w.log != nil {
		w.log(text + fmt.Sprintf("; дети вместе минус мать: %.4f Раза", (lean/all-place)/raz))
	}
	if len(kids) == 2 && kids[0].size == kids[1].size {
		halt("величины детей точно равны")
	}
	// Г матери на своём месте и дети на своих — мать до родов (8.137).
	own := rest * s.ground
	for _, l := range stays {
		own += l.size * (l.y - s.ground)
	}
	if gap := own + lean - at; abs(gap) > 1e-9 {
		halt("%s: мать вместе с детьми — не мать до родов: %.3g (8.137)", s.name(), gap)
	}
	if s.kind == matter && s.floor == 1 && s.births == 0 && w.alien1 == 0 {
		w.alien1 = (s.aGot + abs(s.aField) + abs(s.aIn)) / all
	}
	if w.onLife != nil { // `74`
		w.onLife(w, s, (s.aGot+abs(s.aField)+abs(s.aIn))/all)
	}
	s.aGot, s.aField, s.aIn = 0, 0, 0
	if s.on > 0 {
		w.ownTurns = append(w.ownTurns, turnLog{s.turn - s.lifeTurn, s.births + 1, w.since(), s.births == 0})
		s.lifeTurn = s.turn
	}
	s.last, s.from, s.where = w.act-s.from, w.act, at
	s.births++

	stand := s.stand
	w.start(s, s.ground, s.base)
	if *round39 && s.kind == matter && s.stand <= 0 {
		s.stand = stand
	}
	if len(stays) > 0 {
		w.carryOn(s, stays, rest)
	}
	if s.kind == mirror && w.keepsLife {
		s.trace, s.holdP, s.holdZ, s.holdG, s.holdPr = 0, 0, 0, 0, 0
	}
	for _, k := range w.kids {
		if k.up == s {
			k.size /= rest
			if k.on > 0 {
				if k.nowOK {
					w.nowTurns = append(w.nowTurns, turnLog{k.turn - k.nowTurn, k.floor, w.since(), k.batch == s.births-1})
				}
				k.nowTurn, k.nowOK = k.turn, true
			}
		}
	}
	s.size *= rest
	if w.onBirth != nil {
		w.onBirth(w, s)
	}
	for _, k := range kids {
		k.id = w.ids
		w.ids++
		if w.lid > 0 && k.floor > w.lid {
			continue
		}
		if w.cut > 0 && k.kind == mirror && k.floor >= w.cut || w.bare && k.kind == matter { // `78`: одни зеркала
			continue
		}
		w.kids = append(w.kids, k)
	}
	w.bornKids += len(kids)
	if w.afterBirth != nil {
		w.afterBirth(w)
	}
	if w.floorAct[s.floor+1] == 0 {
		w.floorAct[s.floor+1] = w.act
	}
}

func (w *world) hold() {
	raz := w.raz
	if w.before != nil && w.car != nil {
		w.before(w)
	}
	w.doors()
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
		if w.swap == "новое" { // `59`: своё новое — Раз от уже различённого, как до 8.111, а не от Г
			s.step = raz * s.differed()
		}
		if w.nat != "" && w.nat != "запись" { // `107`, блок 20: в ладу рождается и новое — Раз от той доли своей Г, что в лад; `110`: «запись» — число есть, действия нет
			s.extra = s.step * s.deep
			s.step += s.extra
		}
		s.stepP = w.swingP(s)
	}
	if w.car != nil {
		own(w.car)
		st, sp = append(st, w.car.step), append(sp, w.car.stepP)
	}
	for _, k := range w.kids {
		own(k)
	}
	got, gave := w.spread(sp, true)
	c := len(st) - 1
	if w.car != nil {
		w.car.got, w.car.gave = got[c], gave[c]
	}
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
	cast := func(s *sab) {
		s.face += s.got - s.gave
		s.aGot += s.got
		w.markG(s, s.got)
	}
	gone := 0
	for _, k := range w.kids {
		cast(k)
		end := raz
		if w.swap == "конец" { // `59`: кончился, только дойдя до самого края
			end = 0
		}
		if k.ended(end) {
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
			v := w.voice(k)
			w.heard(k, v)
			if w.swap != "вложенные не слышны" { // `74`: порча из `68`
				S += v * k.T
			}
		}
	}
	a := raz * S
	for i := range w.links {
		w.links[i].face -= a
	}
	if w.swap == "Поле Навы" { // `59`: общий ответ до сабитов не доходит, остаётся только ответ внутри матери
		a = 0
	}
	answer := func(s *sab) {
		a := a * s.pass // `80`; без правила pass — единица
		s.face -= a
		s.aField -= a
		w.markG(s, -a)
	}
	if w.car != nil {
		answer(w.car)
	}
	for _, k := range w.kids {
		answer(k)
	}
	if !w.still {
		w.fieldInside()
	}
	if w.answer != nil && w.car != nil {
		w.answer(w)
	}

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
	if w.meet != nil {
		w.meet(w)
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
	w.orbit()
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
	w.start(w.car, 2*l.p-1, 2*l.p-1)
}

func newWorld(c cfg) *world {
	return &world{cfg: c, links: []link{{face: c.raz, p: .5}}, floorAct: map[int]int{}, low: 9, lowPart: 9, softLow: 1, born: map[int]int{}, astray: map[int]int{}}
}

// run — прогон до остановки, до этажа, до предела вложенных или до числа актов. Возвращает, почему кончил.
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
		if w.each != nil {
			w.each(w)
		}
		if w.floors > 0 && w.floorAct[w.floors] > 0 {
			return fmt.Sprintf("дошло до этажа %d на акте %d", w.floors, w.act)
		}
		if w.maxAlive > 0 && len(w.kids) > w.maxAlive {
			return fmt.Sprintf("акт %d: вложенных больше %d — предел прогона", w.act, w.maxAlive)
		}
	}
	return fmt.Sprintf("прошло %d актов — предел прогона", w.act)
}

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

func newCfg() cfg { return cfg{raz: .01, tempo: "а", acts: 20000, maxAlive: 60000} }

func main() {
	c := newCfg()
	mode := flag.String("mode", "далеко", "")
	flag.Float64Var(&c.raz, "raz", c.raz, "")
	flag.StringVar(&c.tempo, "tempo", c.tempo, "")
	flag.StringVar(&c.room, "room", "", "")
	flag.BoolVar(&c.mute, "mute", false, "")
	flag.BoolVar(&c.walk, "walk", false, "")
	flag.BoolVar(&c.check, "check", false, "")
	flag.IntVar(&c.floors, "floors", 0, "")
	flag.IntVar(&c.acts, "acts", c.acts, "")
	flag.IntVar(&c.maxAlive, "max", c.maxAlive, "")
	flag.IntVar(&c.cut, "cut", 0, "")
	flag.IntVar(&c.lid, "lid", 0, "")
	flag.Float64Var(&c.till, "till", 0, "")
	flag.BoolVar(&c.share, "share", false, "")
	flag.BoolVar(&c.catch, "catch", false, "")
	flag.StringVar(&c.catchBy, "catchby", "", "")
	flag.BoolVar(&c.mild, "mild", false, "")
	flag.BoolVar(&c.rest, "rest", false, "")
	flag.BoolVar(&c.stay, "stay", false, "")
	flag.BoolVar(&c.sib, "sib", false, "")
	flag.BoolVar(&c.back, "back", false, "")
	flag.BoolVar(&c.soft, "soft", false, "")
	flag.BoolVar(&c.mirG, "mirg", false, "")
	flag.Parse()
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	switch *mode {
	case "роды":
		c.log = func(s string) { fmt.Fprintln(out, s) }
		w := newWorld(c)
		why := w.run()
		fmt.Fprintf(out, "Раз %v: %s; первые роды по поколениям:", c.raz, why)
		for f := 1; w.floorAct[f] > 0; f++ {
			fmt.Fprintf(out, " %d", w.floorAct[f])
		}
		fmt.Fprintf(out, "; доля чужого у первой материи %.4f; наименьший вклад %.5f\n", w.alien1, w.low)
	case "далеко":
		w := newWorld(c)
		fmt.Fprint(out, w.report(w.run()))
	case "согл":
		accord(out, c)
	default:
		if f := modes[*mode]; f != nil {
			f(out, c)
		}
	}
}

// quant — доля q по порядку: среднее одно прячет хвост.
func quant(x []float64, q float64) float64 {
	if len(x) == 0 {
		return math.NaN()
	}
	y := append([]float64{}, x...)
	sort.Float64s(y)
	return y[int(q*float64(len(y)-1))]
}

func (w *world) report(why string) string {
	b := fmt.Sprintf("Раз %v, темп %s: %s\n", w.raz, w.tempo, why)
	mat, orb := 0, 0
	var spans []float64
	for _, k := range w.kids {
		if k.kind == matter {
			mat++
			if k.on > 0 {
				orb++
				spans = append(spans, k.span)
			}
		}
	}
	b += fmt.Sprintf("  вложенных %d, материй %d, с обходом %d, концов %d; начали второй круг %d материй; наибольшая доля круга за акт %.4f\n", len(w.kids), mat, orb, w.ends, w.second, w.fast)
	b += fmt.Sprintf("  наименьший вклад %.4f: %s; наименьшее место части с избытком %.4f; размах частей: наименьший %.4f, середина %.4f\n", w.low, w.lowTxt, w.lowPart, quant(spans, 0), quant(spans, .5))
	if w.joined > 0 {
		b += fmt.Sprintf("  Г кончившегося — новой частью: вошло %d, обход с этого начался у %d; размах частей после — середина %.4f, наибольший %.4f\n", w.joined, w.woke, quant(w.joinSpan, .5), quant(w.joinSpan, 1))
	}
	var fades []float64
	for _, k := range w.kids {
		if k.on > 0 {
			fades = append(fades, k.fade)
		}
	}
	b += fmt.Sprintf("  ход частей «%s»: проверок мест %d, не выше равенства %d (самое низкое %.4f); от отхода при рождении осталось — середина %.3f, наименьшее %.3f",
		w.how(), w.looked, w.below, w.lowAny, quant(fades, .5), quant(fades, 0))
	if w.check {
		b += fmt.Sprintf("; отдано минус дошло — не больше %.2g", w.gapPay)
		b += fmt.Sprintf("; среднее по весу минус место Г — не больше %.2g, места каждое само против записи — не больше %.2g", w.gapMean, w.gapPart)
	}
	b += "\n"
	// Окно одно для всех Разов — до 3,9 (акты · Раз) от первых родов: иначе у мелкого Раза в счёт входят более поздние жизни.
	line := func(name string, x []turnLog, what string) {
		for _, only := range []bool{false, true} {
			var all []float64
			by := map[int][]float64{}
			full := 0
			for _, v := range x {
				if v.since > window || only && !v.first {
					continue
				}
				all = append(all, v.turn)
				by[v.n] = append(by[v.n], v.turn)
				if v.turn >= 1 {
					full++
				}
			}
			m, _ := mean(all)
			which := "все"
			if only {
				which = "только первое после рождения"
			}
			b += fmt.Sprintf("  кругов за одно СЕЙЧАС %s, %s: замеров %d, среднее %.3f, середина %.3f, от %.3f до %.3f; целый круг и больше — у %d;",
				name, which, len(all), m, quant(all, .5), quant(all, 0), quant(all, 1), full)
			for f := 1; f <= 5; f++ {
				if len(by[f]) > 0 {
					m, _ := mean(by[f])
					b += fmt.Sprintf(" [%s %d: %.3f, замеров %d]", what, f, m, len(by[f]))
				}
			}
			b += "\n"
		}
	}
	line("матери", w.nowTurns, "этаж ребёнка")
	line("своё", w.ownTurns, "жизнь")
	return b
}

func (c cfg) how() string {
	switch {
	case c.share:
		return "доля своего пути"
	case c.walk:
		return "шаг"
	}
	return "едет с Г"
}

const window = 3.9

// ─────────── Часть 4. Согласованность: запись, ничего не двигает (A07 ш. 3) ───────────

// voiceNow — одна звучащая материя в снимке.
type voiceNow struct {
	swing, phase, tempo float64 // качание: вес в матери · своя Г · (место части с избытком − место Г); доля круга; темп
	floor, side, batch  int
	life                int
}

// family — дети-материи одной матери в одном акте.
type family struct {
	path  string
	kind  int // род матери
	floor int
	kids  []voiceNow
}

// snapshot — все матери, у которых звучат две материи и больше. Один акт, без усреднения по времени.
func (w *world) snapshot() []family {
	by := map[*sab]*family{}
	var order []*sab
	for _, k := range w.kids {
		if k.on == 0 {
			continue
		}
		f := by[k.up]
		if f == nil {
			f = &family{path: k.up.path, kind: k.up.kind, floor: k.up.floor}
			by[k.up] = f
			order = append(order, k.up)
		}
		side := k.parts[0].side
		f.kids = append(f.kids, voiceNow{k.size * (1 - k.had()) * k.off(), k.phase, k.tempo, k.floor, side, k.batch, k.births})
	}
	var out []family
	for _, m := range order {
		if f := by[m]; len(f.kids) >= 2 {
			out = append(out, *f)
		}
	}
	return out
}

// chord — согласованность: |сумма качаний| / сумма |качаний|.
func chord(k []voiceNow) float64 {
	s, a := 0.0, 0.0
	for _, v := range k {
		s += v.swing
		a += abs(v.swing)
	}
	if a == 0 {
		return math.NaN()
	}
	return abs(s) / a
}

// together — держатся ли доли круга вместе: 1 — все в одном месте круга, 0 — равномерно разошлись.
func together(k []voiceNow) float64 {
	x, y := 0.0, 0.0
	for _, v := range k {
		x += math.Cos(2 * math.Pi * v.phase)
		y += math.Sin(2 * math.Pi * v.phase)
	}
	return math.Hypot(x, y) / float64(len(k))
}

var ratios = []float64{1, 1. / 2, 2. / 3, 3. / 4}

const near = .01 // [Г] «у простого отношения» — не дальше одной сотой от него

// simple — сколько пар темпов стоит у 1:1, 1:2, 2:3, 3:4. Только для отчёта (8.118): в правило не входит.
func simple(k []voiceNow) (hit [4]float64, n float64) {
	for i := range k {
		for j := range i {
			r := k[i].tempo / k[j].tempo
			if r > 1 {
				r = 1 / r
			}
			n++
			for q, x := range ratios {
				if abs(r-x) <= near {
					hit[q]++
				}
			}
		}
	}
	return
}

type marks struct {
	chord, together float64
	hit             [4]float64
}

func measure(fs []family) (m marks) {
	pairs := 0.0
	for _, f := range fs {
		m.chord += chord(f.kids)
		m.together += together(f.kids)
		h, n := simple(f.kids)
		pairs += n
		for q := range h {
			m.hit[q] += h[q]
		}
	}
	n := float64(len(fs))
	m.chord /= n
	m.together /= n
	for q := range m.hit {
		m.hit[q] /= pairs
	}
	return
}

// chance — ночная проверка на случай (`35`, 3г): 400 таких же наборов от разных матерей. «Такой же» — тот же этаж, та же сторона, те же по счёту
// роды матери и столько же своих родов: иначе сравнивались бы ровесники с неровесниками.
func chance(fs []family) string {
	type stratum struct{ floor, side, batch, life int }
	type owned struct {
		v voiceNow
		m int
	}
	pool := map[stratum][]owned{}
	of := func(v voiceNow) stratum { return stratum{v.floor, v.side, v.batch, v.life} }
	for i, f := range fs {
		for _, v := range f.kids {
			pool[of(v)] = append(pool[of(v)], owned{v, i})
		}
	}
	mothers := map[stratum]int{}
	for s, p := range pool {
		seen := map[int]bool{}
		for _, o := range p {
			seen[o.m] = true
		}
		mothers[s] = len(seen)
	}
	var use []family
	for _, f := range fs {
		g := f
		g.kids = nil
		for _, v := range f.kids {
			if mothers[of(v)] >= 5 { // [Г] меньше пяти матерей — сравнивать не с кем
				g.kids = append(g.kids, v)
			}
		}
		if len(g.kids) >= 2 {
			use = append(use, g)
		}
	}
	if len(use) < 10 {
		return fmt.Sprintf("семей для сравнения %d — мало", len(use))
	}
	own := measure(use)
	rnd := rand.New(rand.NewSource(1))
	names := []string{"согласованность", "доли круга вместе", "темпы 1:1", "1:2", "2:3", "3:4"}
	list := func(m marks) []float64 { return append([]float64{m.chord, m.together}, m.hit[:]...) }
	all := make([][]float64, len(names))
	more := make([]int, len(names))
	for range 400 {
		fake := make([]family, len(use))
		for i, f := range use {
			fake[i] = f
			fake[i].kids = make([]voiceNow, len(f.kids))
			for j, v := range f.kids {
				p := pool[of(v)]
				fake[i].kids[j] = p[rnd.Intn(len(p))].v
			}
		}
		for q, x := range list(measure(fake)) {
			all[q] = append(all[q], x)
			if x >= list(own)[q] {
				more[q]++
			}
		}
	}
	b := fmt.Sprintf("семей %d;", len(use))
	for q, x := range list(own) {
		m, sd := mean(all[q])
		b += fmt.Sprintf(" %s %.4f, у случайных %.4f ± %.4f, случайных не меньше %d;", names[q], x, m, sd, more[q])
	}
	return b
}

// sides — две стороны у матери-материи: гасят ли друг друга суммы качаний детей от разных сторон.
func sides(fs []family) string {
	n, against := 0, 0
	whole, each, lone := 0.0, 0.0, 0.0
	var sum [2]float64
	for _, f := range fs {
		if f.kind != matter {
			continue
		}
		var s, a [2]float64
		for _, v := range f.kids {
			i := 0
			if v.side < 0 {
				i = 1
			}
			s[i] += v.swing
			a[i] += abs(v.swing)
		}
		if a[0] == 0 || a[1] == 0 {
			continue
		}
		n++
		if s[0]*s[1] < 0 {
			against++
		}
		whole += abs(s[0]+s[1]) / (a[0] + a[1])
		each += (abs(s[0]) + abs(s[1])) / (a[0] + a[1])
		lone += abs(abs(s[0])-abs(s[1])) / (a[0] + a[1])
		sum[0] += s[0] / (a[0] + a[1])
		sum[1] += s[1] / (a[0] + a[1])
	}
	x := float64(n)
	return fmt.Sprintf("матерей-материй с обеими сторонами %d; стороны против друг друга у %.3f; согласованность %.3f, внутри сторон порознь %.3f, осталось бы при полном гашении %.3f; среднее качание стороны к П %+.3f, от П %+.3f",
		n, float64(against)/x, whole/x, each/x, lone/x, sum[0]/x, sum[1]/x)
}

func accord(out *bufio.Writer, c cfg) {
	type job struct {
		tempo string
		raz   float64
		mute  bool
	}
	var js []job
	for _, t := range []string{"а", "в"} {
		for _, r := range []float64{.034, .01, .0034} {
			for _, m := range []bool{false, true} {
				js = append(js, job{t, r, m})
			}
		}
	}
	times := []float64{2.6, 3.2, 3.8} // снимки: акты · Раз от первых родов; каждый сам по себе
	shots := make([][][]family, len(js))
	parallel(len(js), func(i int) {
		k := c
		k.tempo, k.raz, k.mute, k.maxAlive = js[i].tempo, js[i].raz, js[i].mute, 60000
		at := 0
		k.each = func(w *world) {
			if w.floorAct[1] > 0 && at < len(times) && w.since() >= times[at] {
				shots[i] = append(shots[i], w.snapshot())
				at++
				if at == len(times) {
					w.acts = w.act
				}
			}
		}
		newWorld(k).run()
	})
	text := make([]string, len(js))
	parallel(len(js), func(i int) {
		j := js[i]
		b := fmt.Sprintf("темп %s, Раз %v, круг %s:\n", j.tempo, j.raz, map[bool]string{false: "СЛЫШЕН", true: "не слышен"}[j.mute])
		for s, fs := range shots[i] {
			b += fmt.Sprintf("  снимок %.1f: %s\n", times[s], chance(fs))
			b += "    " + sides(fs) + "\n"
		}
		text[i] = b
	})
	for i := range js {
		fmt.Fprint(out, text[i])
		if !js[i].mute {
			continue
		}
		// Одни и те же матери в обоих прогонах: разность «слышен» минус «не слышен» и её погрешность.
		for s := range min(len(shots[i]), len(shots[i-1])) {
			mute := map[string]family{}
			for _, f := range shots[i][s] {
				mute[f.path] = f
			}
			var dc, dt, dp []float64
			for _, f := range shots[i-1][s] {
				g, ok := mute[f.path]
				if !ok || len(g.kids) != len(f.kids) {
					continue
				}
				dc = append(dc, chord(f.kids)-chord(g.kids))
				dt = append(dt, together(f.kids)-together(g.kids))
				for q := range f.kids {
					d := abs(f.kids[q].phase - g.kids[q].phase)
					dp = append(dp, min(d, 1-d))
				}
			}
			mc, sc := mean(dc)
			mt, st := mean(dt)
			mp, _ := mean(dp)
			n := math.Sqrt(float64(len(dc)))
			fmt.Fprintf(out, "  ТЕ ЖЕ МАТЕРИ, снимок %.1f: %d; слышен минус не слышен — согласованность %+.4f ± %.4f, доли круга вместе %+.4f ± %.4f; доля круга одного и того же ребёнка разнится на %.4f\n",
				times[s], len(dc), mc, sc/n, mt, st/n, mp)
		}
	}
}
