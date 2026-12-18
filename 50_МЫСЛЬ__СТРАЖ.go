// 50_МЫСЛЬ__СТРАЖ.go — страж температуры для ядра на ноутбуке (решение автора:
// «пусть следит за температурой»). Не часть модели: предохранитель железа.
//
// Каждые -every секунд читает самую горячую температуру из /sys/class/hwmon
// (coretemp) и /sys/class/thermal. При ≥ -hot градусов усыпляет ядро
// (systemctl --user stop yadro — ядро сохраняет состояние). Когда остыло
// до ≤ -cool, будит его снова. Будит только то, что усыпил сам.
//
//	go build -o ~/yadro/strazh 50_МЫСЛЬ__СТРАЖ.go
//	~/yadro/strazh -hot 85 -cool 70 -every 30
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// hottest — наибольшая температура в °C среди всех датчиков; -1, если датчиков нет.
func hottest() float64 {
	var files []string
	a, _ := filepath.Glob("/sys/class/hwmon/hwmon*/temp*_input")
	b, _ := filepath.Glob("/sys/class/thermal/thermal_zone*/temp")
	files = append(a, b...)
	best := -1.0
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(string(data)), 64)
		if err != nil {
			continue
		}
		c := v / 1000
		if c > 0 && c < 150 && c > best {
			best = c
		}
	}
	return best
}

func systemctl(args ...string) error {
	return exec.Command("systemctl", append([]string{"--user"}, args...)...).Run()
}

func main() {
	hot := flag.Float64("hot", 85, "усыпить ядро при этой температуре, °C")
	cool := flag.Float64("cool", 70, "разбудить ядро, когда остыло до этой температуры, °C")
	every := flag.Int("every", 30, "проверять каждые N секунд")
	unit := flag.String("unit", "yadro", "имя службы ядра")
	report := flag.Int("report", 120, "писать температуру в журнал каждые N проверок")
	flag.Parse()

	log := func(format string, a ...any) {
		fmt.Printf("%s %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, a...))
	}
	if hottest() < 0 {
		log("датчиков температуры не найдено — страж не может работать")
		os.Exit(1)
	}
	log("страж начал: усыпить при %.0f°C, разбудить при %.0f°C", *hot, *cool)

	slept := false // ядро усыплено стражем
	maxT := 0.0
	for n := 1; ; n++ {
		t := hottest()
		if t > maxT {
			maxT = t
		}
		switch {
		case !slept && t >= *hot:
			if err := systemctl("stop", *unit); err != nil {
				log("%.0f°C — не смог усыпить ядро: %v", t, err)
			} else {
				slept = true
				log("%.0f°C — ядро усыплено (состояние сохранено)", t)
			}
		case slept && t <= *cool:
			if err := systemctl("start", *unit); err != nil {
				log("%.0f°C — не смог разбудить ядро: %v", t, err)
			} else {
				slept = false
				log("%.0f°C — остыло, ядро разбужено", t)
			}
		}
		if n%*report == 0 {
			log("сейчас %.0f°C, наибольшая за период %.0f°C, ядро спит: %v", t, maxT, slept)
			maxT = 0
		}
		time.Sleep(time.Duration(*every) * time.Second)
	}
}
