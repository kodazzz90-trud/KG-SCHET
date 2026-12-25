// Замер, не ядро: в каких числах лежат самые мелкие величины и что у них округляется (просьба хранителя, блок 42; `99`, 42.2). Правил нет, ход ядра не меняет.
//
//	go build -o точность 50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go 50_МЫСЛЬ__69_СОСТОЯНИЕ.go 50_МЫСЛЬ__128_ЗАМЕР_ТОЧНОСТИ.go
//	KG_GRAIN=файл_состояния ./точность
//
// Величины, модальности и суммы Поля — 512 двоичных знаков. Обычными числами машины (float64, 53 знака) считается одно — мера лада: темпы, веса голосов, числа
// согласия. Проверка: у каждого темпа и каждой величины последний знак float64 сдвинуть вверх или вниз и сосчитать лад заново. Насколько уехали числа согласия —
// столько в них и значит округление.
package main

import (
	"fmt"
	"math"
	"math/big"
	"os"
)

func init() {
	name := os.Getenv("KG_GRAIN")
	if name == "" {
		return
	}
	s, err := raise(name)
	if err != nil {
		fmt.Println("не поднялось:", err)
		os.Exit(1)
	}
	raz = s.raz
	n := s.nava
	fmt.Printf("Раз %s, акт %d, вложенных %d\n", raz.Text('g', 5), s.act, len(n.kids))

	// Самые мелкие в мере носителя, по родам.
	size := make([]*big.Float, len(n.kids))
	least, deep := map[string]*big.Float{}, map[string]int{}
	for i, u := range n.kidUp {
		size[i] = zero().Set(n.kidSize[i])
		if u >= 0 {
			size[i].Mul(size[i], size[u])
		}
		k := n.kids[i].sabit.kind
		if least[k] == nil || size[i].Cmp(least[k]) < 0 {
			least[k] = size[i]
		}
		deep[k] = max(deep[k], n.floor(i))
	}
	for k, x := range least {
		fmt.Printf("  %s: самая малая величина в мере носителя %s, самый глубокий этаж %d\n", k, x.Text('g', 3), deep[k])
	}

	// Голоса: вес круга против веса всего хора — у каждого предка.
	nk := len(n.kids)
	all := make([]float64, nk+1)
	type one struct {
		b int
		e float64
	}
	var voices []one
	for i, d := range n.kids {
		if d.sabit.tempo == nil {
			continue
		}
		r := d.sabit.rings()
		own := zero().Mul(d.sabit.depth(), d.sabit.left())
		say := func(b int, w *big.Float) {
			a, _ := zero().Mul(w, own).Float64()
			voices = append(voices, one{b, weight(a, r.square)})
			all[b] += voices[len(voices)-1].e
		}
		say(i, whole)
		w := zero().Set(n.kidSize[i])
		for b := n.kidUp[i]; ; b = n.kidUp[b] {
			if b < 0 {
				say(nk, w)
				break
			}
			say(b, w)
			w = zero().Mul(w, n.kidSize[b])
		}
	}
	small, lost := 1.0, 0
	for _, v := range voices {
		if x := v.e / all[v.b]; x > 0 {
			small = min(small, x)
			if all[v.b]+v.e == all[v.b] {
				lost++
			}
		}
	}
	fmt.Printf("  голосов в хорах %d; самый тихий — %.3g веса хора; пропадает при сложении целиком: %d\n", len(voices), small, lost)

	// Сдвиг последнего знака.
	take := func() (x []float64) {
		n.accord()
		for _, d := range n.kids {
			x = append(x, d.sabit.agree, d.sabit.lead)
			for _, h := range d.sabit.far {
				x = append(x, h.x)
			}
		}
		return x
	}
	was := take()
	turn := uint64(88172645463325252)
	nudge := func(x *big.Float) *big.Float {
		turn ^= turn << 13
		turn ^= turn >> 7
		turn ^= turn << 17
		y, _ := x.Float64()
		return num(math.Nextafter(y, []float64{0, 2 * y}[turn&1]))
	}
	for i := range n.kids {
		if t := n.kids[i].sabit.tempo; t != nil {
			n.kids[i].sabit.tempo = nudge(t)
		}
		n.kidSize[i] = nudge(n.kidSize[i])
	}
	now := take()
	top, share, moved, alive, jump := 0.0, 0.0, 0, 0, 0
	for i := range was {
		if was[i] != 0 || now[i] != 0 {
			alive++
		}
		d := math.Abs(now[i] - was[i])
		if d > 0 {
			moved++
		}
		if d > 1e-6 {
			jump++
		}
		top = max(top, d)
		if was[i] != 0 {
			share = max(share, d/was[i])
		}
	}
	fmt.Printf("  чисел согласия %d; от сдвига последнего знака уехало %d, больше всего на %.3g (доля от самого числа %.3g); больше миллионной — %d\n", alive, moved, top, share, jump)
	os.Exit(0)
}
