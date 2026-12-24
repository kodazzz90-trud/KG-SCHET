// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__80_КОПИЯ_ДЕРЖИТ.go — блок 12 почты, п. 1: держащий держит настолько, насколько он больше открывающего (A35, `ПАМЯТЬ`).
// Условия и числа — `50_МЫСЛЬ__66_ОТЧЁТ_ДЕНЬ_2.md`, 12.1. Собирается вместе с `39`–`78`.
//
//	-mode держит
package main

import (
	"bufio"
	"flag"
	"fmt"
)

// firm12 — к чему правило применено (буквы — из заданий `79` и `94`).
type firm12 struct {
	pz     bool // (а) волны П/З
	gpr    bool // (б) волны Г/Пр
	inside bool // (в) волны, идущие внутрь
	common bool // (п) общий ответ Поля; до блока 14 — часть (в)
	field  bool // (г) ответ Поля внутри матери — детям
	rhythm bool // (д) ритм меняет принятая волна
	hold   bool // (з) зеркало из принятого удерживает З − П (блок 9, п. 2)
	matter bool // (м) сопротивляется только материя (A35; блок 15)
}

// opened — принимаемая доля: 1 − (Г − Пр), разрыв до порога, как в past(): вместе со взятым в паре. Форма — [Г, хранитель].
func (s *sab) opened() float64 { return min(1, max(0, 1-(s.center()-s.face))) }

// doors — меры на начало акта: в акте обе оси и ответы Поля встречают одного и того же [Г, моё: внутри СЕЙЧАС порядка нет, A23].
func (w *world) doors() {
	if w.car == nil {
		return
	}
	on := w.firm != (firm12{})
	set := func(s *sab, pass float64) {
		if s.open, s.pass = 1, pass; on && !(w.firm.matter && s.kind != matter) {
			s.open = s.opened()
		}
	}
	set(w.car, 1)
	for _, k := range w.kids { // мать в списке раньше
		if pass := k.up.pass; w.firm.common {
			set(k, pass*k.up.open)
		} else {
			set(k, pass)
		}
	}
}

// gate — какая доля пришедшего к матери снаружи идёт дальше, её вложенным.
func (w *world) gate(s *sab) float64 {
	if w.firm.inside {
		if w.tight { // `102`
			return s.open * s.fit
		}
		return s.open
	}
	return 1
}

func (w *world) hears(s *sab) float64 {
	if w.firm.field {
		return s.open
	}
	return 1
}

// yield — принятое волной одной оси и то, что за него отдано: непринятое осталось у отдавшего (A19). Устройство — как у soften (`53`), но принимает и
// пространство, и дальше внутрь матери снаружи идёт только принятое ею. Волна брата и собственный шаг матери — уже внутри неё, их она не задерживает [Г, моё].
func (w *world) yield(got, gave, st []float64, pz bool, geo func(int) float64) {
	c, top, raz := len(st)-1, w.car, w.raz
	take := func(s *sab) {
		if s.take, s.inner = 1, 0; pz && w.firm.pz || !pz && w.firm.gpr {
			s.take = s.open
		}
		if w.tight {
			s.take *= s.fit
		}
	}
	take(top)
	for _, k := range w.kids {
		take(k)
	}
	for i := len(w.kids) - 1; i >= 0; i-- {
		k := w.kids[i]
		k.acc = k.take + w.gate(k)*k.inner
		k.up.inner += k.size * k.acc
	}
	top.acc, top.over1 = top.take+w.gate(top)*top.inner, geo(c)
	for _, k := range w.kids {
		b := k.up
		k.over1 = b.take + b.over1
		if b.nkids > 1 {
			k.over1 += raz * (b.inner - k.size*k.acc) / (b.S - k.place)
		}
		k.over1 *= raz / (1 + b.S)
		per := k.over1
		if k.nkids > 0 {
			per += raz * k.inner / k.S
		}
		stone := k.step
		if pz {
			stone = k.stepP * (1 + k.echo)
		}
		k.gave = per * stone
		k.got *= k.take
	}
	got[c] *= top.take
	left := 1 - top.size*top.acc
	for j := range c {
		gave[j] -= pow12(raz, c-j) * left * st[j]
	}
	if top.nkids > 0 {
		gave[c] += raz * (top.inner/top.S - 1) * st[c]
	}
}

func pow12(x float64, n int) float64 {
	y := 1.0
	for range n {
		y *= x
	}
	return y
}

// firmFlag — ключ -firm: буквы задания; з — зеркало держит З − П. now9 (`65`) берёт его, если в самом счёте правило не задано.
var firmFlag firm12

func firmOf(t string) (f firm12) {
	for _, r := range t {
		switch r {
		case 'а':
			f.pz = true
		case 'б':
			f.gpr = true
		case 'в':
			f.inside = true
		case 'п':
			f.common = true
		case 'м':
			f.matter = true
		case 'г':
			f.field = true
		case 'д':
			f.rhythm = true
		case 'з':
			f.hold = true
		default:
			halt("буквы %q в задании нет", r)
		}
	}
	return f
}

func init() {
	flag.Func("firm", "", func(t string) error { firmFlag = firmOf(t); return nil })
	modes["держит"] = firmTry
	modes["открыты"] = howOpen
}

// firmTry — по одной букве и вместе: законы, остановки, первые роды, концы на рождённых, доля чужого, число согласия.
func firmTry(out *bufio.Writer, c cfg) {
	ways := []string{"", "з", "а", "б", "в", "г", "д", "абвпдз", "абвпгдз"}
	razs, acts := []float64{.034, .01, .0034}, []int{126, 555, 1880}
	text := make([]string, len(ways)*len(razs))
	parallel(len(text), func(i int) {
		k := c
		k.raz, k.acts, k.lid, k.floors, k.maxAlive, k.check = razs[i/len(ways)], acts[i/len(ways)], 0, 0, 0, true
		k.firm = firmOf(ways[i%len(ways)])
		k = now9(k, keeping{})
		seen, ends := map[*sab]bool{}, 0
		alien, lives, tune, tunes := 0.0, 0.0, 0.0, 0.0
		k.onLife = func(w *world, m *sab, a float64) {
			if m.floor > 0 && m.floor <= 2 {
				alien, lives = alien+a, lives+1
			}
		}
		k.each = func(w *world) {
			now := map[*sab]bool{}
			for _, s := range w.kids {
				now[s] = true
				if w.act > w.acts*3/4 && s.agree > 0 {
					tune, tunes = tune+s.up.accord*s.agree, tunes+1
				}
			}
			for s := range seen {
				if !now[s] {
					ends++
				}
			}
			seen = now
		}
		w := newWorld(k)
		why := w.run()
		first := []int{}
		for f := 1; f <= 6; f++ {
			first = append(first, w.floorAct[f])
		}
		text[i] = fmt.Sprintf("Раз %v, %-7q %.90s; первые роды %v; рождено %d, концов %d (на сотню %.2f); чужого у первой материи %.4f, у этажей 1–2 %.4f; согласие %.5f; отдано − дошло %.1g",
			k.raz, ways[i%len(ways)], why, first, w.bornKids, ends, 100*float64(ends)/float64(w.bornKids), w.alien1, alien/lives, tune/tunes, w.gapPay)
	})
	for _, t := range text {
		fmt.Fprintln(out, t)
	}
}

// howOpen — насколько открыт новорождённый и насколько — перед родами, по родам; и что доходит снаружи по этажам (произведение долей всех над ним).
func howOpen(out *bufio.Writer, c cfg) {
	for i, raz := range []float64{.034, .01, .0034} {
		k := c
		k.raz, k.lid, k.floors, k.maxAlive, k.acts = raz, 0, 0, 0, []int{110, 520, 1700}[i]
		k = now9(k, keeping{})
		var young, all, n, m [3]float64
		var pass, cnt [12]float64
		k.each = func(w *world) {
			for _, s := range w.kids {
				o := s.opened()
				if s.born == w.act {
					young[s.kind+1], n[s.kind+1] = young[s.kind+1]+o, n[s.kind+1]+1
				}
				all[s.kind+1], m[s.kind+1] = all[s.kind+1]+o, m[s.kind+1]+1
			}
			if w.act == w.acts-1 && w.car != nil {
				at := map[*sab]float64{w.car: w.car.opened()}
				for _, s := range w.kids {
					if s.floor < len(pass) {
						pass[s.floor], cnt[s.floor] = pass[s.floor]+at[s.up], cnt[s.floor]+1
					}
					at[s] = at[s.up] * s.opened()
				}
			}
		}
		newWorld(k).run()
		fmt.Fprintf(out, "Раз %v: новорождённые — материя %.3f, зеркало %.3f; за всю жизнь в среднем — %.3f и %.3f; доходит снаружи по этажам:", raz,
			young[2]/n[2], young[0]/n[0], all[2]/m[2], all[0]/m[0])
		for f, x := range pass {
			if cnt[f] > 0 {
				fmt.Fprintf(out, " %.3g", x/cnt[f])
			}
		}
		fmt.Fprintln(out)
	}
}
