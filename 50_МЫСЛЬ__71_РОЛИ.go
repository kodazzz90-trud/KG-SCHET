// НЕ ЯДРО — счёт на копии («Запас», `50_МЫСЛЬ__64_ЗАПАС.md`)
//
// 50_МЫСЛЬ__71_РОЛИ.go — порядок внутри акта; Раз вдвое меньше в одной роли; начало не ровно на равенстве. Числа — отчёт `66`, «Запас. Счёт».
//
//	go run 50_МЫСЛЬ__71_РОЛИ.go 50_МЫСЛЬ__69_ЯДРО_БЫСТРОЕ.go 50_МЫСЛЬ__69_СОСТОЯНИЕ.go [часть имени [Раз:акты:этажи …]]
//
// Берёт быструю копию ядра, меняет одно место, собирает во временной папке, гоняет при трёх Разах до 5-го этажа. Самопроверка снята: она
// знает прежние правила.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type swap struct{ fn, old, new string } // old пустое — все «raz» в функции вдвое меньше; new — чем заменить

type variant struct {
	name  string
	swaps []swap
}

const (
	field = "	if err := n.couple(); err != nil {\n		return err\n	}\n	if err := n.answerAccord(gone); err != nil {\n		return err\n	}\n"
	ends  = "		for j := len(gone) - 1; j >= 0; j-- {\n			if err := n.absorb(gone[j], act); err != nil {\n				return err\n			}\n		}\n		nk = len(n.kids)\n"
	hold  = "func (n *Nava) hold("
	half2 = "zero().Quo(raz, num(2))"
)

var variants = []variant{
	{"как есть", nil},

	{"порядок: роды до концов", []swap{{hold, ends, ""}, {hold, "		return n.orbit(act)\n", ends + "		return n.orbit(act)\n"}}},
	{"порядок: обход до нового и родов", []swap{{hold, "		return n.orbit(act)\n", "		return nil\n"}, {hold, "	n.accord()", "	if err := n.orbit(act); err != nil {\n		return err\n	}\n	n.accord()"}}},
	// «Ответ Поля после нового» так не проверить: новое различие складывается однажды за акт, вместе с ответом (settle). Ответ, пришедший
	// позже, не попал бы ни в одно различие, и роды не сошлись бы по записи, а не по правилу.
	{"порядок: ответ Поля до кругов Г/Пр", []swap{{hold, field, ""}, {hold, "	gotF, gaveF, kgotF, kgaveF := n.spread(step, kstep)",
		"	if err := n.couple(); err != nil {\n		return err\n	}\n	if err := n.answerAccord(nil); err != nil {\n		return err\n	}\n	gotF, gaveF, kgotF, kgaveF := n.spread(step, kstep)"}}},
	{"порядок: третья связь по нынешним кругам, а не по прошлым", []swap{{hold, "	n.accord()  ", "	"}, {hold, "	if err := n.answerAccord(gone); err != nil {",
		"	n.accord()\n	if err := n.answerAccord(gone); err != nil {"}}},

	{"Раз вдвое меньше: шаг", []swap{{"func swing(d", "", half2}, {"func swingPZ(", "", half2}, {"func swingMirror(", "", half2},
		{"func swingMatter(", "zero().Mul(raz, zero().Sub(whole, p))", "zero().Mul(" + half2 + ", zero().Sub(whole, p))"},
		{"func swingMatter(", "zero().Mul(raz, zero().Sub(p, half))", "zero().Mul(" + half2 + ", zero().Sub(p, half))"},
		{"func swingP(", "", half2}}},
	{"Раз вдвое меньше: новое", []swap{{"func ownNew(", "", half2}}},
	{"Раз вдвое меньше: первое новое в жизни", []swap{{"func (d *Difference) start(", "", half2}, {"func (n *Nava) event(", "", half2}, {"func (s *Sabit) ledger(", "", half2}, {"func (n *Nava) absorb(", "", half2}}},
	{"Раз вдвое меньше: первый шаг различия", []swap{{"func newLick(", "", half2}}},
	{"Раз вдвое меньше: граница", []swap{{"func (n *Nava) spread(", "", half2}, {"func (n *Nava) alone(", "", half2}, {"func (n *Nava) grow(", "", half2}}},
	{"Раз вдвое меньше: ответ Поля Навы", []swap{{"func (n *Nava) couple(", "", half2}}},
	{"Раз вдвое меньше: ответ внутри матери", []swap{{"func (n *Nava) fieldInside(", "", half2}, {"func (n *Nava) answerAccord(", "", half2}}},
	{"Раз вдвое меньше: темп круга", []swap{{"func (s *Sabit) rate(", "", half2}}},
	{"Раз вдвое меньше: след зеркала", []swap{{"func (s *Sabit) imprint(", "", half2}, {hold, "zero().Mul(raz, got)", "zero().Mul(" + half2 + ", got)"}}}, // второе — сама проверка
	{"Раз вдвое меньше: край", []swap{{"func ended(", "", half2}, {"func swingMatter(", "z.Cmp(raz)", "z.Cmp(" + half2 + ")"}, {"func swingMatter(", "whole).Cmp(raz)", "whole).Cmp(" + half2 + ")"}}},

	{"начало: П больше З на Раз", []swap{{"func first(", "zero().Set(half)", "zero().Add(half, " + half2 + ")"}}},
	{"начало: З больше П на Раз", []swap{{"func first(", "zero().Set(half)", "zero().Sub(half, " + half2 + ")"}}},
	{"начало: П больше З на десятую Раза", []swap{{"func first(", "zero().Set(half)", "zero().Add(half, zero().Quo(raz, num(20)))"}}},
}

var token = regexp.MustCompile(`\braz\b`)

func change(text string, s swap) (string, error) {
	at := strings.Index(text, "\n"+s.fn)
	if at < 0 {
		return text, fmt.Errorf("нет функции %s", s.fn)
	}
	at++
	end := at + strings.Index(text[at:], "\n}\n") + 2
	if line := text[at : at+strings.Index(text[at:], "\n")]; strings.HasSuffix(line, "}") {
		end = at + len(line)
	}
	body := text[at:end]
	if s.old == "" {
		body = token.ReplaceAllString(body, s.new)
	} else if strings.Contains(body, s.old) {
		body = strings.Replace(body, s.old, s.new, 1)
	} else {
		return text, fmt.Errorf("в %s нет места «%.60s»", s.fn, s.old)
	}
	return text[:at] + body + text[end:], nil
}

var (
	births = regexp.MustCompile(`(?m)^Этаж \d.*первые — на акте (\d+), живёт (\d+)`)
	alien  = regexp.MustCompile(`Доля чужого в Пр, (.*?)(?: \(\d+\))?: (?:в среднем )?([\d.]+)`)
	ends1  = regexp.MustCompile(`(?m)^Концы[^\n]{0,90}`)
	stops  = regexp.MustCompile(`(?i)остановка(?: на акте|:)[^\n]*`)
)

func main() {
	src, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	dir, _ := os.MkdirTemp("", "kg")
	defer os.RemoveAll(dir)
	state, _ := os.ReadFile(os.Args[2])
	for i, v := range variants {
		if len(os.Args) > 3 && i > 0 && !strings.Contains(v.name, os.Args[3]) {
			continue
		}
		text := strings.Replace(string(src), "err := selfCheck(); err != nil", "err := error(nil); err != nil", 1)
		aside := string(state)
		for _, s := range v.swaps {
			next, err := change(text, s)
			if err != nil { // не в ядре — во втором файле
				if aside, err = change(aside, s); err != nil {
					panic(fmt.Sprint(v.name, " — ", err))
				}
				continue
			}
			text = next
		}
		os.WriteFile(filepath.Join(dir, "state.go"), []byte(aside), 0o644)
		file, bin := filepath.Join(dir, "k.go"), filepath.Join(dir, "k")
		os.WriteFile(file, []byte(text), 0o644)
		if out, err := exec.Command("go", "build", "-o", bin, file, filepath.Join(dir, "state.go")).CombinedOutput(); err != nil {
			fmt.Printf("%s — не собралось: %.300s\n", v.name, out)
			continue
		}
		fmt.Println(v.name)
		runs := []string{"0.034:6000:5", "0.01:6000:5", "0.0034:6000:5"}
		if len(os.Args) > 4 {
			runs = os.Args[4:]
		}
		for _, r := range runs {
			set := strings.Split(r, ":")
			cmd := exec.Command("timeout", "400", bin)
			cmd.Env = append(os.Environ(), "KG_RAZ="+set[0], "KG_TICKS="+set[1], "KG_FLOORS="+set[2], "KG_CHECK=1")
			out, err := cmd.CombinedOutput()
			t, kids := "", 0
			for _, m := range births.FindAllStringSubmatch(string(out), -1) {
				t += " " + m[1]
				k := 0
				fmt.Sscan(m[2], &k)
				kids += k
			}
			t += " | " + ends1.FindString(string(out))
			t += fmt.Sprintf(" | вложенных %d | чужое", kids)
			for _, m := range alien.FindAllStringSubmatch(string(out), -1) {
				t += " " + m[2]
			}
			if err != nil || len(births.FindAllString(string(out), -1)) < 5 {
				t += " | " + strings.TrimSpace(string(out[max(0, len(out)-260):]))
			}
			if m := stops.FindString(string(out)); m != "" {
				t += " | " + m
			}
			fmt.Printf("  %-6s:%s\n", r, t)
		}
	}
}
