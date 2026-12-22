// Черновик: одна материя, без кругов и Поля. Правила те же: swingMatter, exchange, своё Раз от Пр за акт.
package main

import (
	"fmt"
	"math"
)

func main() {
	for _, b := range []float64{0.1, 0.2, 0.3, 0.5, 0.7} { // перевес П − З при рождении
		for _, r := range []float64{0.1, 0.034, 0.01, 0.0034, 0.001, 1e-4, 1e-5, 1e-6} {
			for _, ex := range []bool{false, true} {
				base := (1 + b) / 2
				p, f, load := base, r, 0.0
				out, low := true, false
				rounds, acts, net := 0, 0, 0.0
				var per []float64
				for f < 0.5 {
					acts++
					s := r * (2*p - 1) / 2
					fwd, back := p+s, p-s
					if out {
						if 1-fwd < r || 1-fwd < fwd-base {
							p, out = back, false
						} else {
							p = fwd
							if low && fwd >= base {
								low = false
								rounds++
								per = append(per, net)
							}
						}
					} else if 2*back-1 < r || back-0.5 < base-back {
						p, out, low = fwd, true, true
					} else {
						p = back
					}
					if ex {
						over := 2*(2*p-1) - 1
						part := r * math.Abs(over)
						if over > 0 {
							f += part
							load += part
							net += part
						} else if load > part {
							f -= part
							load -= part
							net -= part
						}
					}
					f += r * f
				}
				last := "—"
				if len(per) > 0 {
					last = fmt.Sprintf("%.4f", per[0])
				}
				fmt.Printf("ΔП %.1f Раз %-7g обмен %-5v: обходов %d; актов·Раз %.2f; прогноз %.2f; от пары за первый обход %s, всего %.4f\n",
					b, r, ex, rounds, float64(acts)*r, math.Log(1/(2*r))/(2*math.Log((1+b)/b)), last, net)
			}
		}
	}
}
