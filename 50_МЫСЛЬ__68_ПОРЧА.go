// НЕ ЯДРО — проверка ядра (блок 10, п. 4)
//
// 50_МЫСЛЬ__68_ПОРЧА.go — портит на копии каждое правило ядра по одному и смотрит, кто поймал. Числа — `50_МЫСЛЬ__66_ОТЧЁТ_ДЕНЬ_2.md`, 10.4.
//
//	go build -o порча 50_МЫСЛЬ__68_ПОРЧА.go
//	порча 50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go 50_МЫСЛЬ__69_СОСТОЯНИЕ.go [часть имени]
//	порча 50_МЫСЛЬ__101_ЯДРО_ПРЕЖНЕЕ.go [часть имени]
//
// Ядро не трогает: порченый текст пишет во временную папку, собирает и гоняет там.
package main

import (
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// wound — порча: в функции fn первое old заменено на new.
type wound struct{ rule, how, fn, old, new string }

var wounds = []wound{
	// Звенья Навы.
	{"новое звено", "вдвое", "func next(", "zero().Mul(raz, prev.face)", "zero().Mul(num(2), zero().Mul(raz, prev.face))"},
	{"качание звена Г/Пр", "знак", "func swing(d", "d.face = zero().Add(d.face, step)", "d.face = zero().Sub(d.face, step)"},
	{"качание звена Г/Пр", "вдвое", "func swing(d", "step := zero().Mul(raz, coin)", "step := zero().Mul(num(2), zero().Mul(raz, coin))"},
	{"качание звена П/З", "чужая сторона", "func swingPZ(", "if p.Cmp(z) < 0 {", "if p.Cmp(z) > 0 {"},
	{"качание звена П/З", "чужая мера", "func swingPZ(", "zero().Mul(raz, z)", "zero().Mul(raz, p)"},
	// Ход материи.
	{"материя уходит", "вдвое", "func swingMatter(", "zero().Mul(raz, zero().Sub(whole, p))", "zero().Mul(num(2), zero().Mul(raz, zero().Sub(whole, p)))"},
	{"материя уходит", "чужая мера: перевес вместо остатка", "func swingMatter(", "zero().Sub(whole, p)))", "zero().Sub(p, half)))"},
	{"материя возвращается", "чужая мера: вся П", "func swingMatter(", "zero().Mul(raz, zero().Sub(p, half))", "zero().Mul(raz, p)"},
	{"материя: поворот наружный", "пропуск", "func swingMatter(", "z.Cmp(raz) < 0 || z.Cmp(zero().Sub(fwd, base)) < 0", "z.Cmp(raz) < 0"},
	{"материя: поворот внутренний", "пропуск", "func swingMatter(", " ||\n\t\tzero().Sub(back, half).Cmp(zero().Sub(base, back)) < 0", ""},
	{"материя: части целого в ход", "чужая мера: вниз от половины", "func swingP(", "return zero().Sub(y, zero().Mul(raz, y))", "return zero().Sub(y, zero().Mul(raz, zero().Sub(y, half)))"},
	{"материя: различия идут с целым", "пропуск", "func swingP(", "l.y = part(l.y)", "l.y = zero().Set(l.y)"},
	{"материя: части круга идут с Г", "пропуск", "func swingP(", "\n\ts.along()", ""},
	// Ход зеркала.
	{"зеркало дрожит", "знак", "func swingMirror(", "p.Cmp(home) < 0", "p.Cmp(home) > 0"},
	{"зеркало дрожит", "вдвое вверх", "func swingMirror(", "zero().Mul(raz, p)", "zero().Mul(num(2), zero().Mul(raz, p))"},
	{"зеркало дрожит", "чужая мера вниз: вся П", "func swingMirror(", "zero().Mul(raz, zero().Sub(half, p))", "zero().Mul(raz, p)"},
	{"место зеркала", "след пропущен", "func home(", "h.Add(h, s.trace)", "_ = h"},
	{"след зеркала", "вдвое", "func (s *Sabit) kept(", "closed.Mul(closed, wave)", "closed.Mul(num(2), closed.Mul(closed, wave))"},
	{"след зеркала", "чужая мера: вся волна (держит всё)", "func (s *Sabit) kept(", "closed.Mul(closed, wave)", "closed.Set(wave)"},
	{"след зеркала", "держит Раз", "func (s *Sabit) kept(", "closed.Mul(closed, wave)", "closed.Mul(raz, wave)"},
	{"след зеркала", "З − П без следа", "func (s *Sabit) kept(", "zero().Add(s.base, zero().Mul(num(2), trace))", "zero().Set(s.base)"},
	{"след зеркала", "держит и за равенством", "func (s *Sabit) kept(", "closed.Neg(closed).Sign() <= 0", "closed.Neg(closed).Sign() == 0"},
	{"след зеркала", "мера — после волны", "func (s *Sabit) imprint(", "s.kept(was, wave)", "s.kept(zero().Add(was, wave), wave)"},
	{"след зеркала", "чужая волна: пришедшее без отданного", "func (n *Nava) hold(", "d.sabit.imprint(got)", "d.sabit.imprint(net)"},
	{"обход", "стоит", "func (n *Nava) orbit(", "s.phase = zero().Add(s.phase, x)", "_ = x"},
	{"обход", "целый круг не снят", "func (n *Nava) orbit(", "s.phase.Sub(s.phase, whole)", "_ = whole"},
	{"третья связь", "ответ и кончившемуся", "func (n *Nava) answerAccord(", "x == 0 || ended[i]", "x == 0"},
	{"шаг зеркала несёт Г", "пропуск меры Г", "func (s *Sabit) carry(", "zero().Quo(dx, s.depth())", "zero().Set(dx)"},
	// Своё новое, Пр, целое.
	{"своё новое", "чужая мера: от различённого", "func ownNew(", "zero().Sub(whole, d.differed())", "d.differed()"},
	{"своё новое", "вдвое", "func ownNew(", "return zero().Mul(raz, zero().Sub", "return zero().Mul(zero().Mul(num(2), raz), zero().Sub"},
	{"своё новое", "взятое считается различённым", "func ownNew(", "d.differed()", "d.face"},
	{"Пр без взятого", "пропуск", "func (d Difference) differed(", "return zero().Sub(d.face, d.moved())", "return zero().Set(d.face)"},
	{"П − З до взятия", "пропуск взятого", "func (d Difference) over(", "return x.Add(x, zero().Abs(d.moved()))", "return x"},
	{"место целого", "пропуск Г", "func (s *Sabit) sum(", "g.Mul(g, s.ground)", "zero()"},
	// Различия.
	{"шаг нового различия", "пропуск", "func newLick(", "zero().Sub(whole, raz)", "zero().Set(whole)"},
	{"шаг нового различия", "вдвое", "func newLick(", "zero().Sub(whole, raz)", "zero().Sub(whole, zero().Mul(num(2), raz))"},
	{"сторона рода", "чужая сторона", "func kindSide(", `kind == "зеркало"`, `kind != "зеркало"`},
	{"прежние различия уходят", "вдвое", "func (d *Difference) settle(", "zero().Quo(zero().Sub(g, x), g)", "zero().Quo(zero().Sub(g, zero().Mul(num(2), x)), g)"},
	{"прежние различия уходят", "чужая мера: от целого", "func (d *Difference) settle(", "zero().Quo(zero().Sub(g, x), g)", "zero().Sub(whole, x)"},
	{"сторона нового у пространства", "знак", "func (d *Difference) settle(", "side = -at.Sign()", "side = at.Sign()"},
	{"сторона нового у материи", "знак", "func (d *Difference) settle(", "side = -s.lean(at).Sign()", "side = s.lean(at).Sign()"},
	{"сторона нового у зеркала", "чужая мера: от места сейчас", "func (d *Difference) settle(", "at = rooted(s, s.base) //", "//"},
	{"сторона нового у зеркала", "знак", "func (d *Difference) settle(", "at = rooted(s, s.base) // со следом, без дрожи (8.167)\n\t\tside = -s", "at = rooted(s, s.base)\n\t\tside = s"},
	{"камень пространства — от нового", "пропуск", "func (d *Difference) settle(", "s.stone = shift", "_ = shift"},
	// Начало жизни.
	{"первое различие зеркала — у места рождения", "чужая мера", "func (d *Difference) start(", "at = rooted(s, born)", "_ = born"},
	{"место рождения", "чужая мера: где стоит Г", "func (d *Difference) start(", "zero().Set(born), zero().Set(x), zero().Set(x)", "zero().Set(x), zero().Set(x), zero().Set(x)"},
	{"первая сторона пространства", "знак", "func (d *Difference) start(", "side = -x.Sign()", "side = x.Sign()"},
	{"камень пространства копится", "пропуск", "func (d *Difference) start(", "zero().Add(s.stone, zero().Sub", "zero().Add(zero(), zero().Sub"},
	// Волна и доля пути.
	{"волна П/З у пространства", "чужая мера", "func (s *Sabit) wavePZ(", "dx.Quo(dx, all)", "_ = dx"},
	{"волна П/З у материи", "части круга стоят", "func (s *Sabit) wavePZ(", "\n\t\ts.along()", ""},
	{"доля пути", "вверх — пропуск", "func (s *Sabit) left(", "return zero().Quo(zero().Sub(whole, s.ground), zero().Sub(whole, s.base))", "return zero().Set(whole)"},
	// Взятое в паре.
	{"взятое", "вдвое", "func carried(", "zero().Mul(off, own)", "zero().Mul(num(2), zero().Mul(off, own))"},
	{"взятое", "квадрат перевеса", "func carried(", "zero().Mul(off, own)", "zero().Mul(off, zero().Mul(off, own))"},
	{"взятое у зеркала", "чужая модальность: Пр вместо Г", "func exchange(", "own = zero().Sub(whole, d.face)", "own = zero().Set(d.face)"},
	{"взятое у материи", "Пр вместе со взятым", "func exchange(", "own := zero().Sub(d.face, had)", "own := zero().Set(d.face)"},
	// Круги.
	{"круг: мера — всё место", "чужая мера: остаток", "func (n *Nava) spread(", "return zero().Add(whole, S[b])", "return zero().Set(whole)"},
	{"круг вверх", "вдвое", "func (n *Nava) spread(", "out[i].Mul(out[i], raz)", "out[i].Mul(out[i], zero().Mul(num(2), raz))"},
	{"круг вниз", "вдвое", "func (n *Nava) spread(", "in[i] = zero().Mul(stone, raz)", "in[i] = zero().Mul(stone, zero().Mul(num(2), raz))"},
	{"круг между братьями", "пропуск", "func (n *Nava) spread(", "if count[b] > 1 {\n\t\t\t\tin[i]", "if count[b] > 1<<30 {\n\t\t\t\tin[i]"},
	{"круг между братьями", "пропуск с обеих сторон", "func (n *Nava) spread(", "b := brood(i); count[b] > 1", "b := brood(i); count[b] > 1<<30"},
	{"круг вниз: место матери", "чужой камень", "func (n *Nava) spread(", "stone = kstep[b]", "stone = kstep[i]"},
	{"круг между звеньями", "вдвое", "func (n *Nava) spread(", "t.Mul(t, raz)", "t.Mul(t, zero().Mul(num(2), raz))"},
	{"место вложенных", "без вложенных в них", "func (n *Nava) places(", "place[i] = zero().Add(whole, S[i])", "place[i] = zero().Set(whole)"},
	{"отданное", "знак", "func pay(", "d.face = zero().Sub(d.face, gave)", "d.face = zero().Add(d.face, gave)"},
	{"обе оси по кругу", "П/З: отданное не снято", "func (n *Nava) hold(", "net := zero().Sub(got, gave)", "net := zero().Set(got)"},
	{"обе оси по кругу", "П/З: чужой камень", "func (n *Nava) hold(", "n.spread(stepP, kstepP)", "n.spread(step, kstep)"},
	// Поле.
	{"Поле Навы", "вдвое", "func (n *Nava) couple(", "a := zero().Mul(raz, absS)", "a := zero().Mul(num(2), zero().Mul(raz, absS))"},
	{"Поле Навы", "знак", "func (n *Nava) couple(", "sign := S.Sign()", "sign := -S.Sign()"},
	{"Поле Навы", "вложенные не слышны", "func (n *Nava) couple(", "S.Add(S, v)", "_ = v"},
	{"Поле Навы", "вложенные без своей величины", "func (n *Nava) couple(", "v.Mul(v, FK[i])", "_ = FK\n\t\tv.Mul(v, F[c])"},
	{"Поле Навы", "до вложенных не доходит", "func (n *Nava) couple(", "apply(&n.kids[i])", "reached++; sabits++; offHalf++; _ = i"},
	{"Поле внутри матери", "вдвое", "func (n *Nava) fieldInside(", "a := zero().Mul(raz, off[b])", "a := zero().Mul(num(2), zero().Mul(raz, off[b]))"},
	{"Поле внутри матери", "знак", "func (n *Nava) fieldInside(", "a := zero().Mul(raz, off[b])", "a := zero().Neg(zero().Mul(raz, off[b]))"},
	{"Поле внутри матери", "целое без её всего места", "func (n *Nava) away(", "zero().Quo(all[i], zero().Add(whole, S[i]))", "zero().Set(all[i])"},
	{"Поле внутри матери", "место матери не вычтено", "func (n *Nava) away(", "off[i].Sub(off[i], voice(own))", "_ = own"},
	{"Поле внутри матери", "вложенные без своей величины", "func (n *Nava) away(", "zero().Mul(all[i], n.kidSize[i])", "all[i]"},
	{"голос круга", "пропуск", "func voice(", "s.on == 0", "s.on >= 0"},
	{"голос круга", "знак", "func voice(", "y := zero().Sub(s.partNow(s.hotPart()), s.ground)", "y := zero().Sub(s.ground, s.partNow(s.hotPart()))"},
	{"голос круга", "без веса Г", "func voice(", "y.Mul(y, s.depth())", "y"},
	{"часть с избытком", "чужая сторона обхода", "func (s *Sabit) hotPart(", "s.parts[0].side < 0", "s.parts[0].side > 0"},
	// Третья связь.
	{"третья связь", "знак", "func (n *Nava) answerAccord(", "d.face = zero().Sub(d.face, a)\n\t\td.sabit.initLink()\n\t\td.sabit.tied.Sub(d.sabit.tied, a)", "d.face = zero().Add(d.face, a)\n\t\td.sabit.initLink()\n\t\td.sabit.tied.Add(d.sabit.tied, a)"},
	{"третья связь", "вдвое", "func (n *Nava) answerAccord(", "a := zero().Mul(raz, off)", "a := zero().Mul(num(2), zero().Mul(raz, off))"},
	{"третья связь", "чужой ответ: своих детей вместо матери", "func (n *Nava) answerAccord(", "give(i, n.off[b], s.agree, false)", "o := n.off[i]; if o == nil { o = n.off[b] }; give(i, o, s.agree, false)"},
	{"третья связь: матери", "чужой ответ", "func (n *Nava) answerAccord(", "give(i, n.off[i], s.lead, true)", "give(i, n.off[b], s.lead, true)"},
	{"третья связь: матери", "пропуск", "func (n *Nava) accord(", "n.kids[b].sabit.lead = best[0]", "_ = b"},
	{"третья связь: вес круга", "без величины", "func (n *Nava) accord(", "zero().Mul(size, s.depth())", "zero().Set(s.depth())"},
	{"третья связь: вес круга", "без доли пути", "func (n *Nava) accord(", "s.left()", "whole"},
	{"третья связь: вес круга", "без веса Г", "func (n *Nava) accord(", "zero().Mul(size, s.depth())", "zero().Set(size)"},
	{"третья связь: рисунок", "места не от места рождения", "func (s *Sabit) rings(", "zero().Sub(l.y, s.base)", "zero().Set(l.y)"},
	{"третья связь: рисунок", "чужая сторона обхода", "func (s *Sabit) rings(", "s.parts[0].side < 0", "s.parts[0].side > 0"},
	{"третья связь: рисунок", "части без величин", "func (s *Sabit) rings(", "r.square += float64(w * y * y)", "_ = w\n\t\tr.square += y * y"},
	{"третья связь: число", "без знака у двоих", "func tune(", "if sum <= 0 {", "if sum == 0 {"},
	{"третья связь: число", "даль не ослабляет", "func tune(", "v := sum / (all - e[i]) * top", "v := sum / (all - e[i])"},
	// Обход.
	{"ритм", "чужая мера: Г сейчас", "func (s *Sabit) rate(", "s.stand", "s.ground"},
	{"ритм", "чужая мера: место рождения", "func (s *Sabit) rate(", "s.stand", "s.base"},
	{"ритм", "вдвое", "func (s *Sabit) rate(", "zero().Mul(raz, s.stand)", "zero().Mul(num(2), zero().Mul(raz, s.stand))"},
	{"обход", "чужая сторона", "func (s *Sabit) excess(", "s.parts[0].side < 0", "s.parts[0].side > 0"},
	{"обход", "части поровну, без величин", "func (s *Sabit) excess(", "left.Sub(left, s.parts[j].size)", "left.Sub(left, zero().Quo(all, num(float64(k))))"},
	// Порог, конец, роды.
	{"порог", "пропуск равенства", "func past(", ">= 0", "> 0"},
	{"порог", "чужая мера: Пр вместе со взятым против половины", "func past(", "d.face.Cmp(d.tension().center) >= 0", "d.face.Cmp(half) >= 0"},
	{"конец", "вдвое", "func ended(", "return zz.Cmp(raz) < 0", "return zz.Cmp(zero().Mul(num(2), raz)) < 0"},
	{"роды: сторона по месту в миг родов", "пропуск", "func (n *Nava) bear(", "caught[i] = d.caught(l)", "caught[i] = l.side"},
	{"роды: сторона у материи", "чужая мера: от места рождения", "func (d Difference) caught(", "l.y.Cmp(d.over())", "l.y.Cmp(d.sabit.base)"},
	{"роды: сторона у зеркала", "чужая мера: от места сейчас", "func (d Difference) caught(", "l.y.Cmp(rooted(s, s.base))", "l.y.Cmp(d.over())"},
	{"роды: место ребёнка", "без величин частей", "func (n *Nava) bear(", "y := zero().Quo(sum, size)", "y := zero().Set(parts[len(parts)/2].y)"},
	{"роды: части ребёнка", "порядок обратный", "func (n *Nava) bear(", "parts[a].y.Cmp(parts[b].y) < 0", "parts[a].y.Cmp(parts[b].y) > 0"},
	{"роды: величина ребёнка", "чужая мера", "func (n *Nava) deliver(", "zero().Quo(b.piece[j], b.rest)", "zero().Set(b.piece[j])"},
	{"роды: прежние дети в новой мере", "пропуск", "func (n *Nava) deliver(", "n.kidSize[j] = zero().Quo(n.kidSize[j], b.rest)", "_ = j"},
	{"роды: остаток матери", "пропуск", "func (n *Nava) deliver(", "n.kidSize[i] = zero().Mul(n.kidSize[i], b.rest)", "_ = i"},
	{"роды: остаток носителя", "пропуск", "func (n *Nava) deliver(", "d.scale = scale", "_ = scale"},
	{"роды: чей ребёнок", "чужая мать: пространство", "func (n *Nava) deliver(", "n.kidUp = append(n.kidUp, i)", "n.kidUp = append(n.kidUp, -1)"},
	// Кончившийся.
	{"кончившийся: прежние различия", "места не едут с Г", "func (s *Sabit) asWas(", "y.Add(y.Mul(y, left), s.ground)", "zero().Add(l.y, zero().Sub(y, y))"},
	{"кончившийся: прежние различия", "без Г", "func (s *Sabit) asWas(", "size := zero().Mul(s.depth(), l.size)", "size := zero().Set(l.size)"},
	{"кончившийся: прежние различия", "чужая сторона", "func (s *Sabit) asWas(", "side: l.side", "side: -l.side"},
	{"кончившийся: его новые различия", "пропуск", "func (n *Nava) absorb(", "append(home, z.licks...)", "append(home[:0:0], home...)"},
	{"кончившийся: величина", "чужая мера", "func (n *Nava) absorb(", "zero().Mul(l.size, part)", "zero().Mul(l.size, size)"},
	{"кончившийся: мать в новой мере", "пропуск", "func (n *Nava) absorb(", "n.kidSize[u] = zero().Mul(n.kidSize[u], w)", "_ = w"},
	{"кончившийся: другие дети в новой мере", "пропуск", "func (n *Nava) absorb(", "n.kidSize[j] = shrink(n.kidSize[j])", "_ = j"},
	{"кончившийся: его дети в мере матери", "пропуск", "func (n *Nava) absorb(", "u, zero().Mul(n.kidSize[j], part)", "u, zero().Set(n.kidSize[j])"},
}

// firmWounds — порчи правила «держащий держит» (блок 13, п. 1): только для `90` и `91`, где оно есть. Ключ — снаружи: KG_DERZHIT=абвпгд; с «абв» — ещё HURT_ACTS=23: на акте 24 при 0,1 встаёт и нетронутое.
var firmWounds = []wound{
	// Прежние порчи там, где строка из-за правила другая.
	{"держит: Поле внутри матери, прежняя", "вдвое", "func (n *Nava) fieldInside(", "zero().Mul(raz, off[b])", "zero().Mul(num(2), zero().Mul(raz, off[b]))"},
	{"держит: Поле внутри матери, прежняя", "знак", "func (n *Nava) fieldInside(", "zero().Mul(raz, off[b])", "zero().Neg(zero().Mul(raz, off[b]))"},
	{"держит: третья связь, прежняя", "вдвое", "func (n *Nava) answerAccord(", "zero().Mul(raz, off)", "zero().Mul(num(2), zero().Mul(raz, off))"},
	{"держит: насколько открыт", "чужая сторона: Г вместо разрыва", "func (d Difference) opened(", "zero().Sub(d.tension().center, d.face)", "zero().Set(d.tension().center)"},
	{"держит: насколько открыт", "знак", "func (d Difference) opened(", "zero().Sub(d.tension().center, d.face)", "zero().Sub(d.face, d.tension().center)"},
	{"держит: насколько открыт", "вдвое", "func (d Difference) opened(", "x.Sub(whole, x)", "x.Sub(whole, x.Quo(x, num(2)))"},
	{"держит: насколько открыт", "чужая мера: без взятого", "func (d Difference) opened(", "zero().Sub(d.tension().center, d.face)", "zero().Sub(whole, zero().Mul(num(2), d.differed()))"},
	{"держит: меры на начало акта", "до вложенных снаружи — без матери", "func (n *Nava) doors(", "zero().Mul(up.pass, up.open)", "zero().Set(up.pass)"},
	{"держит: меры на начало акта", "чужая мера: доля самого вместо матери", "func (n *Nava) doors(", "zero().Mul(up.pass, up.open)", "zero().Mul(up.pass, d.opened())"},
	{"держит: внутрь", "пропуск", "func (s *Sabit) inward(", "zero().Mul(x, s.open)", "x"},
	{"держит: внутрь", "чужая сторона: непринятое", "func (s *Sabit) inward(", "zero().Mul(x, s.open)", "zero().Mul(x, zero().Sub(whole, s.open))"},
	{"держит: ответ внутри матери", "пропуск", "func (s *Sabit) hears(", "zero().Mul(x, s.open)", "x"},
	{"держит: ответ внутри матери", "чужая сторона: непринятое", "func (s *Sabit) hears(", "zero().Mul(x, s.open)", "zero().Mul(x, zero().Sub(whole, s.open))"},
	{"держит: ответ внутри матери", "обычный — мимо правила", "func (n *Nava) fieldInside(", "n.kids[i].sabit.hears(zero().Mul(raz, off[b]))", "zero().Mul(raz, off[b])"},
	{"держит: ответ внутри матери", "прибавка — мимо правила", "func (n *Nava) answerAccord(", "n.kids[i].sabit.hears(zero().Mul(raz, off))", "zero().Mul(raz, off)"},
	{"держит: общий ответ Поля", "пропуск", "func (n *Nava) couple(", "a = zero().Mul(a, d.sabit.pass)", "_ = a"},
	{"держит: общий ответ Поля", "чужая мера: своя доля", "func (n *Nava) couple(", "a = zero().Mul(a, d.sabit.pass)", "a = zero().Mul(a, d.sabit.open)"},
	{"держит: ритм", "пропуск", "func (s *Sabit) turned(", "s.stand = zero().Add(s.stand, zero().Mul(num(2), got))", "_ = got"},
	{"держит: ритм", "знак", "func (s *Sabit) turned(", "s.stand = zero().Add(", "s.stand = zero().Sub("},
	{"держит: ритм", "чужая мера: в доле П", "func (s *Sabit) turned(", "zero().Mul(num(2), got)", "zero().Set(got)"},
	{"держит: ритм", "и у зеркала", "func (s *Sabit) turned(", ` && s.kind == "материя"`, ""},
	{"держит: ритм", "не вызван", "func (n *Nava) hold(", "d.sabit.turned(got)", "_ = got"},
	{"держит: ритм", "чужая волна: за вычетом отданного", "func (n *Nava) hold(", "d.sabit.turned(got)", "d.sabit.turned(zero().Sub(got, gave))"},
	{"держит: круги", "не вызвано", "func (n *Nava) spread(", "n.yield(got, gave, kgot, kgave, step, kstep, place, S)", "_ = place"},
	{"держит: круги", "внутрь снаружи — всё", "func (n *Nava) spread(", "n.mother(i).inward(from)", "zero().Set(from)"},
	{"держит: круги", "чужая ось", "func (n *Nava) yield(", "n.onPZ && firmly.pz || !n.onPZ && firmly.gpr", "!n.onPZ && firmly.pz || n.onPZ && firmly.gpr"},
	{"держит: круги", "принятое не уменьшено", "func (n *Nava) yield(", "kgot[i] = zero().Mul(kgot[i], take(i))", "_ = kgot"},
	{"держит: круги", "принято дважды", "func (n *Nava) yield(", "kgot[i] = zero().Mul(kgot[i], take(i))", "kgot[i] = zero().Mul(zero().Mul(kgot[i], take(i)), take(i))"},
	{"держит: круги", "носитель принимает всё", "func (n *Nava) yield(", "got[c] = zero().Mul(got[c], take(nk))", "_ = got"},
	{"держит: круги", "отдано братьям — как прежде", "func (n *Nava) yield(", "x.Quo(x.Mul(x, raz), zero().Sub(S[b], place[i]))", "x.Set(raz)"},
	{"держит: круги", "отдано матери — как прежде", "func (n *Nava) yield(", "zero().Add(take(b), far[b])", "zero().Add(whole, far[b])"},
	{"держит: круги", "отдано детям — как прежде", "func (n *Nava) yield(", "zero().Quo(zero().Mul(raz, inner[i]), S[i])", "raz"},
	{"держит: круги", "звенья отдают как прежде", "func (n *Nava) yield(", "gave[j] = zero().Sub(gave[j], x.Mul(x, step[j]))", "_ = x"},
	{"держит: круги", "носитель отдаёт как прежде", "func (n *Nava) yield(", "gave[c] = zero().Add(gave[c], x.Mul(x, step[c]))", "_ = x"},
	{"держит: только материя", "пропуск", "func (d Difference) opened(", "firmly.matter && (", "false && ("},
	{"держит: только материя", "наоборот: материя открыта", "func (d Difference) opened(", "d.sabit.kind != \"материя\"", "d.sabit.kind == \"материя\""},
	{"держит: только материя", "зеркало держит", "func (d Difference) opened(", "d.sabit.kind != \"материя\"", "d.sabit.kind == \"пространство\""},
}

// wallWounds — порчи края-равенства: у ядра до 8.172 и его двойников.
var wallWounds = []wound{
	{"край различия", "чужая сторона: край материи — полная З", "func toward(", `kind == "материя" && side < 0 || `, ""},
	{"доля пути", "чужая мера вниз", "func (s *Sabit) left(", "return zero().Quo(s.ground, s.base)", "return zero().Quo(zero().Sub(whole, s.ground), zero().Sub(whole, s.base))"},
}

// roundWounds — порчи круговорота (8.172).
var roundWounds = []wound{
	{"доля пути", "чужая мера вниз", "func (s *Sabit) left(", "zero().Quo(zero().Add(whole, s.ground), zero().Add(whole, s.base))", "zero().Quo(zero().Sub(whole, s.ground), zero().Sub(whole, s.base))"},
	{"край различия", "прежняя стена: равенство", "func toward(", "edge := num(float64(side))", "edge := zero()"},
	{"доля пути материи вниз", "прежняя: до равенства", "func (s *Sabit) left(", "zero().Quo(zero().Add(whole, s.ground), zero().Add(whole, s.base))", "zero().Quo(s.ground, s.base)"},
	{"зеркало за равенством", "прежняя мера: от равенства", "func swingMirror(", "p.Cmp(half) > 0", "false"},
	{"круг за равенством стоит", "идёт", "func (n *Nava) orbit(", "if stands(*d) {", "if false {"},
	{"круг за равенством стоит", "ребёнок слышен", "func (n *Nava) accord(", "d.sabit.tempo == nil || stands(d)", "d.sabit.tempo == nil"},
	{"круг за равенством стоит", "мать слышна", "func (n *Nava) accord(", " && !stands(n.kids[b])", ""},
	{"родила за равенством: ритм прежний", "пропуск", "func (n *Nava) bear(", "own.stand = s.stand", "_ = s.stand"},
	{"кончившийся: путь в чужую сторону", "до своего края", "func (s *Sabit) asWas(", "edge.Neg(edge)", "_ = edge"},
	{"род ребёнка", "как у матери", "func (n *Nava) bear(", "if y.Sign() < 0 {\n			kind = \"зеркало\"", "if s.kind == \"зеркало\" || space(d) && y.Sign() < 0 {\n			kind = \"зеркало\""},
}

// passWounds — порчи перехода рода и жизни в МЕЖА (A39, 8.175).
var passWounds = []wound{
	{"переход: МЕЖА", "вдвое шире", "func atEdge(", "x.Cmp(raz) < 0", "x.Cmp(zero().Mul(num(2), raz)) < 0"},
	{"переход: МЕЖА", "только за равенством", "func atEdge(", "x.Cmp(raz) < 0", "x.Sign() < 0"},
	{"переход: МЕЖА", "зеркало — чужая сторона", "func atEdge(", "x.Neg(x).Cmp(raz) < 0", "x.Cmp(raz) < 0"},
	{"переход: род", "всегда прежний", "func (n *Nava) transit(", "s.kind = \"материя\"\n\tif x.Sign() < 0 {", "if false {"},
	{"переход: род", "наоборот", "func (n *Nava) transit(", "s.kind = \"материя\"\n\tif x.Sign() < 0 {", "s.kind = \"материя\"\n\tif x.Sign() > 0 {"},
	{"переход: равенство", "не встаёт", "func (n *Nava) transit(", "if x.Sign() == 0 {", "if false {"},
	{"переход: части", "стоят, где были", "func (n *Nava) transit(", "y: off.Add(off.Mul(off, left), x)", "y: off.Add(off.Mul(off, zero().Quo(left, left)), x)"},
	{"переход: место рождения", "прежнее", "func (n *Nava) transit(", "d.start(x, x)", "d.start(x, s.base)"},
	{"переход: место", "где стояла Г", "func (n *Nava) transit(", "d.start(x, x)", "d.start(s.ground, x)"},
	{"переход: круг", "идёт с прежнего места", "func (n *Nava) transit(", "s.phase = zero()", "s.phase = num(.7)"},
	{"переход: круг", "идёт уже в акт перехода", "func (n *Nava) orbit(", "s.passed == act", "false"},
	{"переход: материя", "начинает с возврата", "func (n *Nava) transit(", "s.out, s.low = true, false", "s.out, s.low = false, true"},
	{"переход: записи Пр", "прежние", "func (n *Nava) transit(", "s.seed, s.back = nil, nil", "_ = act"},
	{"межа: след", "не отпущен", "func (n *Nava) edges(", "if s.trace != nil && atEdge(*d) {", "if false {"},
	{"межа: след", "вдвое меньше", "func (n *Nava) letGo(", "zero().Set(d.sabit.trace)", "zero().Quo(d.sabit.trace, num(2))"},
	{"межа: след", "мать не приняла", "func (n *Nava) letGo(", "m.p = zero().Add(m.p, net)\n\tm.sabit.wavePZ(net)", "_ = net"},
	{"межа: след", "принято в чужой мере", "func (n *Nava) letGo(", "net := zero().Mul(gone, n.kidSize[i])", "net := zero().Set(gone)"},
	{"межа: след", "мать-зеркало не держит", "func (n *Nava) letGo(", "m.sabit.imprint(net)", "_ = net"},
	{"межа: след", "Г зеркала не сдвинулась", "func (n *Nava) letGo(", "d.sabit.carry(zero().Mul(num(-2), gone))", "_ = gone"},
	{"межа: след", "держит новую волну", "func (n *Nava) hold(", "!adrift(*d) && d.sabit.imprint(got)", "d.sabit.imprint(got)"},
	{"межа: свой шаг", "качается", "func swingP(", " || adrift(*d)", ""},
	{"межа: масса", "сопротивляется", "func (d Difference) opened(", " || adrift(d)", ""},
	{"межа: пара", "берёт", "func exchange(", "due = zero()", "_ = due"},
	{"межа: круг", "слышен", "func voice(", "s.drift || ", ""},
	{"межа: круг", "в ладу", "func stands(", "d.sabit.drift || ", ""},
	{"межа: круг", "идёт", "func (n *Nava) orbit(", "if s.drift {", "if false {"},
	{"межа: волна", "своим родом", "func (s *Sabit) wavePZ(", "s.mode()", "s.kind"},
	{"межа: новое", "своим родом", "func (d *Difference) settle(", "switch s.mode() {", "switch s.kind {"},
	{"межа: камень", "нет", "func (d *Difference) settle(", "if s.mode() == \"пространство\"", "if s.kind == \"пространство\""},
	{"межа: камень", "остался у вышедшего", "func (n *Nava) edges(", "s.drift, s.stone = now, nil", "s.drift = now"},
	{"межа: взятое", "не вернулось при входе", "func (n *Nava) edges(", "\n\t\texchange(d)", ""},
	{"межа: родился там", "живёт своим родом", "func (d *Difference) start(", "s.drift = atEdge(*d)", "s.drift = false"},
	{"межа: кто в ней", "не смотрится в начале акта", "func (n *Nava) hold(", "if err := n.edges(act); err != nil { // кто в МЕЖА к началу акта", "if err := error(nil); err != nil {"},
	{"межа: кто в ней", "не смотрится перед инверсиями", "func (n *Nava) hold(", "if err := n.edges(act); err != nil { // кто в МЕЖА к инверсиям этого акта", "if err := error(nil); err != nil {"},
	{"переход: вместо родов", "не вызван", "func (n *Nava) hold(", "if atEdge(n.kids[i]) {", "if false {"},
	{"переход: вместо родов", "всегда", "func (n *Nava) hold(", "if atEdge(n.kids[i]) {", "if true {"},
}

// heardWounds — порчи правил «откликаются все» (8.163) и «почти одинаковые ритмы» (8.164): для ядра, `90` и `91`.
var heardWounds = []wound{
	{"слышат: кто", "только дети", "func (n *Nava) accord(", "size := n.kidSize[i]; b < nk; {", "size := n.kidSize[i]; b < nk && false; {"},
	{"слышат: кто", "дальше внука не доходит", "func (n *Nava) accord(", "size := n.kidSize[i]; b < nk; {", "size, k := n.kidSize[i], 0; b < nk && k < 1; k++ {"},
	{"слышат: прибавка", "ослаблена на величину матери", "func (n *Nava) answerAccord(", "give(i, n.off[h.b], h.x, false)", "give(i, zero().Mul(n.off[h.b], n.kidSize[b%len(n.kids)]), h.x, false)"},
	{"слышат: прибавка", "дважды", "func (n *Nava) answerAccord(", "give(i, n.off[h.b], h.x, false)", "give(i, n.off[h.b], h.x, false)\n\t\t\tgive(i, n.off[h.b], h.x, false)"},
	{"слышат: прибавка", "от чужого предка", "func (n *Nava) answerAccord(", "give(i, n.off[h.b], h.x, false)", "give(i, n.off[len(n.kids)], h.x, false)"},
	{"почти в ногу", "равные опять исключены", "func tune(", "j != i && c != 0", "j != i && c != k && c != 0"},
	{"почти в ногу", "слышны только равные", "func tune(", "j != i && c != 0", "j != i && c == k"},
	{"слышат: величина внука", "пропуск", "func (n *Nava) accord(", "size = zero().Mul(size, n.kidSize[b])", "_ = size"},
	{"слышат: величина внука", "чужая мера: вдвое", "func (n *Nava) accord(", "size = zero().Mul(size, n.kidSize[b])", "size = zero().Mul(num(2), zero().Mul(size, n.kidSize[b]))"},
	{"слышат: число", "чужое: число от матери", "func (n *Nava) accord(", "heard{b, best[j]}", "heard{b, best[0]}"},
	{"слышат: число", "не записано", "func (n *Nava) accord(", "s.far = append(s.far, heard{b, best[j]})", "_ = best[j]"},
	{"слышат: прибавка внуку", "пропуск", "func (n *Nava) answerAccord(", "give(i, n.off[h.b], h.x, false)", "_ = h"},
	{"слышат: прибавка внуку", "чужой отход: своей матери", "func (n *Nava) answerAccord(", "give(i, n.off[h.b], h.x, false)", "give(i, n.off[b], h.x, false)"},
	{"слышат: прибавка внуку", "знак", "func (n *Nava) answerAccord(", "give(i, n.off[h.b], h.x, false)", "give(i, n.off[h.b], -h.x, false)"},
	{"слышат: прибавка внуку", "вдвое", "func (n *Nava) answerAccord(", "give(i, n.off[h.b], h.x, false)", "give(i, n.off[h.b], 2*h.x, false)"},
}

// massWounds — порчи вписанного правила «материя сопротивляется» (8.160): для ядра и `69`.
var massWounds = []wound{
	{"масса: насколько открыта", "чужая сторона: Г вместо разрыва", "func (d Difference) opened(", "zero().Sub(d.tension().center, d.face)", "zero().Set(d.tension().center)"},
	{"масса: насколько открыта", "знак", "func (d Difference) opened(", "zero().Sub(d.tension().center, d.face)", "zero().Sub(d.face, d.tension().center)"},
	{"масса: насколько открыта", "вдвое", "func (d Difference) opened(", "x.Sub(whole, x)", "x.Sub(whole, x.Quo(x, num(2)))"},
	{"масса: насколько открыта", "чужая мера: без взятого", "func (d Difference) opened(", "zero().Sub(d.tension().center, d.face)", "zero().Sub(whole, zero().Mul(num(2), d.differed()))"},
	{"масса: насколько открыта", "сопротивляются все", "func (d Difference) opened(", "!matter(d)", "false"},
	{"масса: насколько открыта", "наоборот: материя открыта", "func (d Difference) opened(", "!matter(d)", "matter(d)"},
	{"масса: насколько открыта", "зеркало держит", "func (d Difference) opened(", "!matter(d)", "!matter(d) && !mirror(d)"},
	{"масса: круги", "не вызвано", "func (n *Nava) spread(", "n.yield(got, gave, kgot, kgave, step, kstep, place, S)", "_ = place"},
	{"масса: круги", "внутрь снаружи — всё", "func (n *Nava) spread(", "zero().Mul(in[b], n.host(i).open)", "zero().Set(in[b])"},
	{"масса: круги", "внутрь снаружи — своей долей", "func (n *Nava) spread(", "n.host(i).open", "n.kids[i].sabit.open"},
	{"масса: круги", "принятое не уменьшено", "func (n *Nava) yield(", "kgot[i] = zero().Mul(kgot[i], open(i))", "_ = kgot"},
	{"масса: круги", "принято дважды", "func (n *Nava) yield(", "kgot[i] = zero().Mul(kgot[i], open(i))", "kgot[i] = zero().Mul(zero().Mul(kgot[i], open(i)), open(i))"},
	{"масса: круги", "отдано братьям — как прежде", "func (n *Nava) yield(", "x.Quo(x.Mul(x, raz), zero().Sub(S[b], place[i]))", "x.Set(raz)"},
	{"масса: круги", "отдано матери — как прежде", "func (n *Nava) yield(", "zero().Add(open(b), far[b])", "zero().Add(whole, far[b])"},
	{"масса: круги", "отдано детям — как прежде", "func (n *Nava) yield(", "zero().Quo(zero().Mul(raz, inner[i]), S[i])", "raz"},
	{"масса: круги", "звенья отдают как прежде", "func (n *Nava) yield(", "gave[j] = zero().Sub(gave[j], x.Mul(x, step[j]))", "_ = x"},
	{"масса: круги", "носитель отдаёт как прежде", "func (n *Nava) yield(", "gave[c] = zero().Add(gave[c], x.Mul(x, step[c]))", "_ = x"},
}

var birthAct = regexp.MustCompile(`первые — на акте (\d+)`)

// beside — остальные файлы того же ядра (у быстрой замены их два); порча — только в первом.
var beside []string

type result struct {
	w     wound
	who   string
	first string
	same  bool
}

func run(bin string, env ...string) (string, int) {
	cmd := exec.Command("timeout", append([]string{"60"}, bin)...)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		code = 1
		if e, ok := err.(*exec.ExitError); ok {
			code = e.ExitCode()
		}
	}
	return string(out), code
}

// rootWounds — зеркало рождает от того, что держит (8.167); ловит самопроверка, ключей не нужно.
var rootWounds = []wound{
	{"зеркало от следа", "след один, не вдвое", "func rooted(", "zero().Mul(num(2), s.trace)", "s.trace"},
	{"зеркало от следа", "всегда основание", "func rooted(", "zero().Add(base, zero().Mul(num(2), s.trace))", "base"},
	{"зеркало от следа", "новое — от основания", "func (d *Difference) settle(", "rooted(s, s.base)", "s.base"},
	{"зеркало от следа", "первое — от основания", "func (d *Difference) start(", "rooted(s, born)", "born"},
	{"зеркало от следа", "сторона при родах — от основания", "func (d Difference) caught(", "rooted(s, s.base)", "s.base"},
}

// natWounds —новое от лада (8.165).
var natWounds = []wound{
	{"новое от лада", "вдвое", "func newborn(", "zero().Mul(x, num(deep))", "zero().Mul(x, num(2*deep))"},
	{"новое от лада", "самое мелкое", "func newborn(", "deep = max(deep, h.x)", "deep = min(deep, h.x)"},
	{"новое от лада", "сумма", "func newborn(", "deep = max(deep, h.x)", "deep += h.x"},
	{"новое от лада", "без матери", "func newborn(", "max(d.sabit.agree, d.sabit.lead)", "d.sabit.lead"},
	{"новое от лада", "без своих детей", "func newborn(", "max(d.sabit.agree, d.sabit.lead)", "d.sabit.agree"},
	{"новое от лада", "без дальних", "func newborn(", "deep = max(deep, h.x)", "_ = h"},
	{"новое от лада", "не доходит до хода", "func (n *Nava) hold(", "newborn(n.kids[i])", "ownNew(n.kids[i])"},
}

// ladWounds — мера лада (8.168); ловит самопроверка, ключей не нужно.
var ladWounds = []wound{
	{"обороты вернувшихся", "и не вернувшиеся в счёт", "func tune(", "if on[j] > 0 {", "if true {"},
	{"обороты вернувшихся", "легший против выпадает", "func tune(", "sum += float64(e[j] * on[j])", "sum += float64(e[j] * max(0, on[j]))"},
	{"обороты вернувшихся", "без замкнувшегося", "func tune(", "sum, total, back := 0.0, k, 1.0", "sum, total, back := 0.0, 0.0, 0.0"},
	{"обороты вернувшихся", "не делится", "func tune(", "top = back / total", "top = 1"},
	{"вес — сам отход", "квадрат", "func weight(", "return math.Abs(a) * math.Sqrt(square)", "return a * a * square"},
	{"вес — сам отход", "без рисунка", "func weight(", "math.Abs(a) * math.Sqrt(square)", "math.Abs(a)"},
	{"вес — сам отход", "средний квадрат вместо отхода", "func weight(", "math.Sqrt(square)", "square"},
	{"обороты вернувшихся", "рано бросает", "func tune(", "max(1, float64(k/t*slow)-.5)", "k"},
}

// quickWounds — скорость (блок 40): то, что не должно менять числа, испорчено так, что меняет.
var quickWounds = []wound{
	{"края круга", "без изломов", "func (r *ring) brim(", "off := float64(bent[i]/(4*brims)) + 1e-9", "off := 1e-9"},
	{"края круга", "чужой кусок", "func cell(", "math.Floor(x))*brims)", "math.Floor(x))*brims/2)"},
	{"края круга", "бросает зря", "func hopeful(", "got += float64(e[j] * on[j])", "got += float64(e[j] * on[j] / 2)"},
	{"края круга", "число возврата занижено", "func hopeful(", "min(top, near) * (1 + spare)", "min(top, near) * .9"},
	{"место одной матери", "чужая", "func (n *Nava) absorb(", "n.place1(u), zero()", "n.place1(i), zero()"},
}

// short — сколько актов идёт прогон при 0,1.
var short = cmp.Or(os.Getenv("HURT_ACTS"), "40")

const late = "не уложилось во время"

// lives — три прогона с KG_CHECK=1: 0,1 до своей остановки (с концами), 0,034 до 6-го этажа, 0,01 до 3-го.
func lives(bin string) (text [3]string, bad string) {
	for i, e := range [][]string{{"KG_RAZ=0.1", "KG_TICKS=" + short}, {"KG_RAZ=0.034", "KG_FLOORS=6", "KG_TICKS=200"}, {"KG_RAZ=0.01", "KG_FLOORS=3", "KG_TICKS=600"}} {
		t, code := run(bin, append(e, "KG_CHECK=1")...)
		text[i] = t
		if code != 0 && bad == "" {
			bad = t[strings.LastIndex(strings.TrimSpace(t), "\n")+1:]
			if code == 124 { // прогон не уложился во время: это не поимка
				bad = late
			}
		}
	}
	return
}

func acts(text [3]string) string {
	t := ""
	for _, x := range text {
		for _, m := range birthAct.FindAllStringSubmatch(x, -1) {
			t += m[1] + " "
		}
		t += "| "
	}
	return t
}

func main() {
	for i := 2; i < len(os.Args) && strings.HasSuffix(os.Args[i], ".go"); i++ {
		beside = append(beside, os.Args[i])
	}
	os.Args = append(os.Args[:2], os.Args[2+len(beside):]...)
	src, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	dir, _ := os.MkdirTemp("", "kg")
	defer os.RemoveAll(dir)
	for i, p := range beside { // go build берёт файлы только из одной папки
		text, err := os.ReadFile(p)
		if err != nil {
			panic(err)
		}
		beside[i] = filepath.Join(dir, fmt.Sprintf("beside%d.go", i))
		os.WriteFile(beside[i], text, 0o644)
	}
	build := func(name, text string) (string, error) {
		f, bin := filepath.Join(dir, name+".go"), filepath.Join(dir, name)
		os.WriteFile(f, []byte(text), 0o644)
		out, err := exec.Command("go", append([]string{"build", "-gcflags=-e", "-o", bin, f}, beside...)...).CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("%s", out)
		}
		return bin, nil
	}
	bin, err := build("core", string(src))
	if err != nil {
		panic(err)
	}
	clean, bad := lives(bin)
	if bad != "" {
		panic(bad)
	}
	if strings.Contains(string(src), "\nvar firmly = ") {
		wounds = append(wounds, firmWounds...)
	}
	if strings.Contains(string(src), "\nfunc (n *Nava) massive(") {
		wounds = append(wounds, massWounds...)
	}
	if strings.Contains(string(src), "\ntype heard struct") {
		wounds = append(wounds, heardWounds...)
	}
	if strings.Contains(string(src), "\nfunc stands(") {
		wounds = append(wounds, roundWounds...)
	} else {
		wounds = append(wounds, wallWounds...)
	}
	if strings.Contains(string(src), "\nfunc (n *Nava) transit(") {
		wounds = append(wounds, passWounds...)
	}
	if strings.Contains(string(src), "\nfunc newborn(") {
		wounds = append(wounds, natWounds...)
	}
	if strings.Contains(string(src), "\nfunc weight(") {
		wounds = append(wounds, ladWounds...)
	}
	if strings.Contains(string(src), "\nfunc hopeful(") {
		wounds = append(wounds, quickWounds...)
	}
	if strings.Contains(string(src), "\nfunc rooted(") {
		wounds = append(wounds, rootWounds...)
	}
	want := acts(clean)
	fmt.Println("нетронутое ядро, первые роды:", want)
	var todo []wound
	for _, w := range wounds {
		if len(os.Args) < 3 || strings.Contains(w.rule+": "+w.how, os.Args[2]) {
			todo = append(todo, w)
		}
	}
	res := make([]result, len(todo))
	var wg sync.WaitGroup
	lim := make(chan bool, 4)
	for i, w := range todo {
		wg.Add(1)
		go func() {
			defer wg.Done()
			lim <- true
			defer func() { <-lim }()
			r := result{w: w}
			defer func() { res[i] = r }()
			text := string(src)
			at := strings.Index(text, "\n"+w.fn)
			if at < 0 {
				r.who = "НЕТ ФУНКЦИИ"
				return
			}
			end := at + strings.Index(text[at+1:], "\n}\n") + 3
			if strings.Index(text[at+1:], "\n") < strings.Index(text[at+1:], "{\n") || strings.HasSuffix(text[at+1:at+1+strings.Index(text[at+1:], "\n")], "}") {
				end = at + 2 + strings.Index(text[at+1:], "\n")
			}
			if !strings.Contains(text[at:end], w.old) {
				r.who = "НЕТ МЕСТА"
				return
			}
			b, err := build(fmt.Sprintf("m%d", i), text[:at]+strings.Replace(text[at:end], w.old, w.new, 1)+text[end:])
			if err != nil {
				r.who = "НЕ СОБРАЛОСЬ: " + strings.TrimSpace(err.Error())
				return
			}
			if t, code := run(b, "KG_RAZ=0.1", "KG_TICKS=1"); code != 0 && strings.Contains(t, "самопроверка") {
				r.who = "самопроверка"
				r.first = strings.TrimSpace(t)
				return
			}
			got, bad := lives(b)
			r.first, r.same = acts(got), got == clean
			switch {
			case bad == late:
				r.who = "НЕ УСПЕЛО"
			case strings.Contains(bad, dir):
				r.who, r.first = "падение", bad
			case bad != "":
				r.who, r.first = "KG_CHECK", bad
			case r.first != want:
				r.who = "только первые роды"
			case r.same:
				r.who = "НИКТО, вывод тот же"
			default:
				r.who = "НИКТО"
			}
		}()
	}
	wg.Wait()
	sum := map[string]int{}
	for _, r := range res {
		sum[strings.SplitN(r.who, ":", 2)[0]]++
		fmt.Printf("%s — %s: %s; %.170s\n", r.w.rule, r.w.how, r.who, r.first)
	}
	fmt.Println(len(res), sum)
}
