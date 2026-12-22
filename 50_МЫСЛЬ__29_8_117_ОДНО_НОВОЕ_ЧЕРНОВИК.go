// 50_МЫСЛЬ__29_8_117_ОДНО_НОВОЕ_ЧЕРНОВИК.go — черновик к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.117. НЕ ядро. Как запустить — в 8.117.
//
// Проверяется одно правило автора (8.116, пункт 5): за акт в сабите рождается одно различие, и в нём всё вместе:
//
//	новое = своё (Раз от Г) + пришедшее кругами ± ответ Поля − отданное кругами за своё.
//
// Камень — своя часть. Обмен в паре остаётся отдельным камнем, как в 8.98, и платит из перешедшего сам [Г].
// Своего шага качания Г/Пр у сабитов нет (8.116). Прочее — нынешнее ядро: качание П/З, уход материи, нарезка потомков, звенья Навы.
package main

import (
	"fmt"
	"math"
	"math/big"
	"os"
	"strconv"
)

type oneRec struct {
	name                                      string
	d                                         *Difference
	plan, other, came, gave, field            *big.Float // этот акт
	acts, neg, grew, turns, up, down, negLate int
	prev, prevDir                             float64
	least, worst, topField, topCame, jump     float64 // к своему этого акта
	sOwn, sCame, sGave, sUp, sDown, sOther    float64
	atField, atCame                           float64 // к Разу от Раза, для родившего
	mute                                      bool
	flips int
	lastF float64
}

var (
	oneAll  = map[*Sabit]*oneRec{}
	oneList []*oneRec
)

func of(x *big.Float) float64 { f, _ := x.Float64(); return f }

// oneGet — запись сабита.
func oneGet(s *Sabit) *oneRec {
	r := oneAll[s]
	if r == nil {
		r = &oneRec{least: math.Inf(1), plan: zero()}
		oneAll[s] = r
		oneList = append(oneList, r)
		r.name = fmt.Sprintf("%s, акт рождения %d", s.kind, s.born)
	}
	return r
}

// onePlan — в начале акта: своя часть нового, Раз от всей ещё не различившейся Г (у зеркала — до убыли, 8.113). У родившего своей нет.
func (n *Nava) onePlan() {
	set := func(d *Difference) {
		if d.sabit == nil {
			return
		}
		r := oneGet(d.sabit)
		r.d = d
		r.plan, r.other, r.came, r.gave, r.field = zero(), zero(), zero(), zero(), zero()
		if !ownFeeds(*d) {

			return
		}
		g := d.tension().center
		if mirror(*d) {
			g = zero().Sub(whole, d.face)
		}
		r.plan = zero().Mul(raz, g)
	}
	for k := range n.levels {
		set(&n.levels[k])
	}
	for i := range n.kids {
		set(&n.kids[i])
	}
}

func oneOwn(d Difference) *big.Float {
	if d.sabit == nil || oneAll[d.sabit] == nil {
		return zero()
	}
	return zero().Set(oneAll[d.sabit].plan)
}

// oneStone — камень материи и зеркала: своя часть нового и шаг обмена.
func oneStone(d Difference, x *big.Float) *big.Float {
	r := oneGet(d.sabit)
	if os.Getenv("KG_ONE") == "1" { // обмен кругов не даёт: камень один
		x = zero()
	}
	r.other = zero().Set(x)
	r.sOther += of(x)
	if os.Getenv("KG_ONE") == "2" { // для сравнения: своё кругов не даёт (как в нынешнем ядре)
		r.mute = true
		return zero().Set(x)
	}
	return zero().Add(r.plan, x)
}

// onePay — отданное делится по камням: за своё — из нового, за обмен — из перешедшего (pay, 8.98).
func onePay(d *Difference, gave, got *big.Float) {
	if d.sabit == nil || oneAll[d.sabit] == nil {
		pay(d, gave)
		return
	}
	r := oneAll[d.sabit]
	r.came = zero().Set(got)
	stone := zero().Set(r.plan)
	if r.mute {
		stone = zero()
	}
	all := zero().Add(stone, r.other)
	if all.Sign() == 0 {
		return
	}
	mine := zero().Quo(zero().Mul(gave, stone), all)
	r.gave = mine
	d.sabit.initLink()
	d.face = zero().Sub(d.face, mine)
	d.sabit.lost.Add(d.sabit.lost, mine)
	d.sabit.sent.Add(d.sabit.sent, mine)
	if paired(*d) {
		pay(d, zero().Sub(gave, mine))
	}
}

func oneField(d *Difference, a *big.Float, sign int) {
	if r := oneAll[d.sabit]; r != nil && r.field != nil {
		r.field = zero().Set(a)
		if sign < 0 {
			r.field.Neg(r.field)
		}
	}
}

// oneSettle — итог акта: каким вышло новое различие. Меньше нуля — охрана автора (KG_STOP=1 — встать, иначе посчитать и идти дальше).
func (n *Nava) oneSettle(act int) error {
	rz := of(raz)
	var err error
	do := func(d *Difference) {
		if d.sabit == nil {
			return
		}
		r := oneAll[d.sabit]
		if r == nil || r.came == nil {
			return
		}
		if d.sabit.reborn > 0 && ownFeeds(*d) != true && r.name[0] != '*' { // родил — жизнь другая, запись новая
			nr := &oneRec{name: "*родившее пространство", least: math.Inf(1), plan: r.plan, other: r.other, came: r.came, gave: r.gave, field: r.field}
			oneAll[d.sabit] = nr
			oneList = append(oneList, nr)
			r = nr
		}
		x := zero().Add(r.plan, r.came)
		x.Sub(x, r.gave)
		x.Add(x, r.field)
		v, own, fl, cm := of(x), of(r.plan), of(r.field), of(r.came)
		r.acts++
		if r.lastF*fl < 0 {
			r.flips++
		}
		r.lastF = fl
		if x.Sign() <= 0 {
			r.neg++
			if os.Getenv("KG_STOP") != "" && err == nil {
				err = errNext{fmt.Sprintf("акт %d, %s: минусы перевесили, новое различие вышло %.3g Раза от Раза — охрана автора, остановка.", act, r.name, v/rz/rz), true}
			}
		}
		if own > 0 {
			r.least = math.Min(r.least, v/own)
			r.topField = math.Max(r.topField, math.Abs(fl)/own)
			r.topCame = math.Max(r.topCame, cm/own)
		} else {
			r.least = math.Min(r.least, v/rz/rz)
		}
		r.atField += math.Abs(fl) / rz / rz
		r.atCame += cm / rz / rz
		if fl > 0 {
			r.up++
			r.sUp += fl
		} else {
			r.down++
			r.sDown -= fl
		}
		r.sOwn += own
		r.sCame += cm
		r.sGave += of(r.gave)
		if r.acts > 1 {
			dir := 1.0
			if v < r.prev {
				dir = -1
			}
			if dir > 0 {
				r.grew++
				if r.prev > 0 {
					r.jump = math.Max(r.jump, v/r.prev)
				}
			}
			if r.acts > 2 && dir != r.prevDir {
				r.turns++
			}
			r.prevDir = dir
		}
		r.prev = v
	}
	for k := range n.levels {
		do(&n.levels[k])
	}
	for i := range n.kids {
		do(&n.kids[i])
	}
	return err
}

func init() {
	r := 0.01
	if f, err := strconv.ParseFloat(os.Getenv("KG_RAZ"), 64); err == nil && f > 0 && f < 1 {
		r = f
	}
	raz = num(r)
	n := newNava()
	n.checking = true
	var end error
	act := 1
	for ; act < 6000; act++ {
		if end = n.live(act); end != nil {
			break
		}
	}
	fmt.Printf("── Раз %g: акт %d; %v\n", r, act, end)
	for _, o := range oneList {
		if o.acts == 0 {
			continue
		}
		k := float64(o.acts)
		fmt.Printf("  знак Поля сменился %d из %d актов\n", o.flips, o.acts)
		if o.name[0] == '*' {
			fmt.Printf("  %s: актов %d; новое не больше нуля — %d; наименьшее %.3g Раза от Раза; в среднем пришло %.3g, Поле %.3g Раза от Раза; Поле прибавило в %d, убавило в %d\n",
				o.name[1:], o.acts, o.neg, o.least, o.atCame/k, o.atField/k, o.up, o.down)
			continue
		}
		fmt.Printf("  %s: актов %d; новое не больше нуля — %d; наименьшее к своему %.3f; наибольшее Поле к своему %.3f, пришедшее %.3f; не меньше прежнего %d (в отношении до %.3f), поворотов размера %d; сумма: своё %.4f, пришло %.4f, отдано %.4f, Поле +%.4f −%.4f; камень обмена %.4f\n",
			o.name, o.acts, o.neg, o.least, o.topField, o.topCame, o.grew, o.jump, o.turns, o.sOwn, o.sCame, o.sGave, o.sUp, o.sDown, o.sOther)
	}
	os.Exit(0)
}
