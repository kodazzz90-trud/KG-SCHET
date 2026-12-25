// ЗАМЕР ДОЛГОЙ ЖИЗНИ (блок 38, п. 4): читает журнал и замер, которые пишет `121`. Правил здесь нет.
//
//	go run 50_МЫСЛЬ__123_ЗАМЕР_ЖИЗНИ.go <папка> <Раз>
//
// Удвоение — за сколько (акты · Раз) вложенных становится вдвое больше: по первой и по последней трети актов, считая от первых родов внутри.
package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func table(path string) (rows [][]float64) {
	f, err := os.Open(path)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer f.Close()
	for s := bufio.NewScanner(f); s.Scan(); {
		var row []float64
		for _, w := range strings.Fields(s.Text()) {
			x, err := strconv.ParseFloat(w, 64)
			if err != nil {
				break // отпечаток — не число
			}
			row = append(row, x)
		}
		rows = append(rows, row)
	}
	return
}

func main() {
	dir := os.Args[1]
	raz, err := strconv.ParseFloat(os.Args[2], 64)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	log, meter := table(filepath.Join(dir, "журнал")), table(filepath.Join(dir, "замер"))
	first := 0
	for first < len(log) && log[first][1] == 0 {
		first++
	}
	born := log[first:]
	double := func(a, b []float64) float64 { return (b[0] - a[0]) * raz * math.Ln2 / math.Log(b[1]/a[1]) }
	n := len(born)
	fmt.Printf("Раз %g: первые внутри — акт %.0f; последний акт %.0f (%.2f в актах · Раз)\n", raz, born[0][0], born[n-1][0], born[n-1][0]*raz)
	fmt.Printf("  удвоение, акты · Раз: первая треть %.3f, последняя %.3f\n", double(born[0], born[n/3]), double(born[2*n/3], born[n-1]))
	hours, at := 0.0, 0
	for _, i := range []int{n / 4, n / 2, 3 * n / 4, n - 1} {
		r, m := born[i], meter[first+i]
		for ; at <= first+i; at++ {
			hours += meter[at][2] / 3600
		}
		fmt.Printf("  акт %.0f: вложенных %.0f — материй %.0f, зеркал %.0f, пространств %.0f; кончилось %.0f; акт %.1f с, всего %.2f ч; память %.0f МБ, состояние %.1f МБ\n",
			r[0], r[1], r[2], r[3], r[4], r[5], m[2], hours, m[3], m[4])
	}
}
