// 50_МЫСЛЬ__29_8_144_КРУГ_ЗАМЕР.go — замер к `50_МЫСЛЬ__29_ШАГ_8.md`, 8.144: что будет за первым целым кругом. Не ядро.
//
// Запуск — на копии ядра, в стороне от него, поверх черновика 8.144:
//
//	cp 50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go КОПИЯ/core.go; cp 50_МЫСЛЬ__29_8_144_СЛЫШЕН_ЧЕРНОВИК.go КОПИЯ/hear.go; cp этот файл КОПИЯ/far.go
//	patch КОПИЯ/core.go < 50_МЫСЛЬ__29_8_144_СЛЫШЕН_ЧЕРНОВИК.patch
//	patch КОПИЯ/core.go < 50_МЫСЛЬ__29_8_144_КРУГ_ЗАМЕР.patch
//	KG_HEAR=0 KG_RAZ=0.01 KG_TICKS=20000 CUT=4 SECS=85 go run core.go hear.go far.go > /dev/null
//
// CUT=4 — зеркала с 4-го этажа не вносить [Г, только для счёта]: иначе их ветвь забивает счёт. SECS — сколько секунд считать.
// Отклонение — место части, где избыток, минус место Г. «По актам» — среднее по актам круга; «по долям круга» оно ноль по форме правила (8.143).
package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"time"
)

var (
	cutFrom, _  = strconv.Atoi(os.Getenv("CUT"))
	farSecs, _  = strconv.ParseFloat(os.Getenv("SECS"), 64)
	farStart    = time.Now()
	firstMatter *Sabit
	circles     = map[*Sabit]*circle{}
	passed      [2]struct {
		n, plus  int
		dev, amp float64
	}
	lowestVal = 9.0 // наименьшее возможное место материи в сумме: место части с избытком, в весе Г, плюс остальное
	lowestTxt string
)

type circle struct {
	acts, half, rounds int
	dev, amp, lo, hi   float64
}

func skipKid(floor int, kind string) bool {
	return cutFrom > 0 && floor >= cutFrom && kind == "зеркало"
}

// farLook — после акта act; true — время вышло.
func farLook(n *Nava, act int) bool {
	matters := 0
	for i := range n.kids {
		d := n.kids[i]
		s := d.sabit
		if s.kind != "материя" {
			continue
		}
		matters++
		if firstMatter == nil {
			firstMatter = s
		}
		if s.on == 0 {
			continue
		}
		side := 0
		if s.parts[0].side < 0 {
			side = 1
		}
		c := circles[s]
		if c == nil {
			c = &circle{lo: 9}
			circles[s] = c
		}
		if len(s.rounds) != c.rounds {
			mean, amp := c.dev/float64(c.acts), c.amp/float64(c.acts)
			if c.rounds == 0 {
				p := &passed[side]
				p.n++
				p.dev += mean
				p.amp += amp
				if mean > 0 {
					p.plus++
				}
			}
			if s == firstMatter {
				fmt.Fprintf(os.Stderr, "акт %d: первая материя прошла круг %d; актов %d, на первую половину круга %d; отклонение по актам %+.4f, размах %.4f; "+
					"место Г от %.4f до %.4f, сейчас %s; самая низкая часть %s\n",
					act, len(s.rounds), c.acts, c.half, mean, amp, c.lo, c.hi, s.ground.Text('f', 4), s.partNow(0).Text('f', 4))
			}
			*c = circle{rounds: len(s.rounds), lo: 9}
		}
		j := s.on - 1
		if side == 1 {
			j = len(s.parts) - s.on
		}
		diff := zero().Sub(s.parts[j].y, s.base)
		dev, _ := diff.Float64()
		place, _ := s.ground.Float64()
		phase, _ := s.phase.Float64()
		c.acts++
		c.dev += dev
		c.amp += math.Abs(dev)
		c.lo, c.hi = math.Min(c.lo, place), math.Max(c.hi, place)
		if phase < 0.5 {
			c.half++
		}
		pp, zz := d.pz()
		v := zero().Sub(pp, zz)
		v.Add(v, diff.Mul(diff, s.depth()))
		if f, _ := v.Float64(); f < lowestVal {
			lowestVal, lowestTxt = f, fmt.Sprintf("акт %d, часть %d из %d, кругов %d, родилась на акте %d", act, s.on, len(s.parts), len(s.rounds), s.born)
		}
	}
	if time.Since(farStart).Seconds() < farSecs {
		return false
	}
	fmt.Fprintf(os.Stderr, "конец счёта: акт %d, вложенных %d, из них материй %d; наименьший вклад материи местом части %.4f (%s)\n", act, len(n.kids), matters, lowestVal, lowestTxt)
	for k, name := range []string{"к П", "от П"} {
		if p := passed[k]; p.n > 0 {
			fmt.Fprintf(os.Stderr, "%s: прошли круг %d; отклонение по актам в среднем %+.4f, больше нуля у %d; размах %.4f\n", name, p.n, p.dev/float64(p.n), p.plus, p.amp/float64(p.n))
		}
	}
	return true
}
