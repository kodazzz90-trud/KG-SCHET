// ПРОВЕРКА ОБЁРТКИ `121` (блок 38, п. 4): остановки и перезапуски ничего не меняют. Правил здесь нет.
//
//	go run 50_МЫСЛЬ__122_ПРОВЕРКА_ОБЁРТКИ.go <ядро> <нава> <папка> <Раз> <актов>
//
// <ядро> — главное, без обёртки; <нава> — с обёрткой. Условия — `99`, 38.4.
package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

var core, nava, dir, size, acts string

func command(bin string, env ...string) (*exec.Cmd, *bytes.Buffer) {
	c := exec.Command(bin)
	c.Env = append(append(os.Environ(), "KG_RAZ="+size, "KG_CHECK=1"), env...)
	var out bytes.Buffer
	c.Stdout, c.Stderr = &out, &out
	return c, &out
}

func must(err error, what string) {
	if err != nil {
		fmt.Println("НЕ СОШЛОСЬ —", what, "—", err)
		os.Exit(1)
	}
}

func read(path ...string) []byte {
	b, err := os.ReadFile(filepath.Join(path...))
	must(err, "чтение")
	return b
}

func same(a, b []byte, what string) {
	if !bytes.Equal(a, b) {
		must(fmt.Errorf("разное: %d и %d байт", len(a), len(b)), what)
	}
	fmt.Printf("сошлось: %s (%d байт)\n", what, len(a))
}

func life(home string, env ...string) (*exec.Cmd, *bytes.Buffer) {
	return command(nava, append(env, "KG_LIFE="+home, "KG_UNTIL="+acts)...)
}

// torn — прожить с обрывами: how(i) — чем оборвать; возвращает, сколько обрывов было на деле.
func torn(home string, whole time.Duration, how func(i int) syscall.Signal, env ...string) int {
	r, cuts := rand.New(rand.NewSource(1)), 0
	for i := 0; ; i++ {
		c, out := life(home, env...)
		must(c.Start(), "запуск")
		done := make(chan error, 1)
		go func() { done <- c.Wait() }()
		if cuts < 8 {
			select {
			case <-time.After(whole/12 + time.Duration(r.Int63n(int64(whole/10)))):
				sig := how(i)
				c.Process.Signal(sig)
				err := <-done
				if sig == syscall.SIGTERM {
					must(err, "остановка по просьбе: "+out.String())
				}
				cuts++
				continue
			case err := <-done:
				must(err, out.String())
				return cuts
			}
		}
		must(<-done, out.String())
		return cuts
	}
}

func main() {
	core, nava, dir, size, acts = os.Args[1], os.Args[2], os.Args[3], os.Args[4], os.Args[5]
	must(os.MkdirAll(dir, 0o755), "папка")
	in := func(s string) string { return filepath.Join(dir, s) }

	a, outA := command(core, "KG_TICKS="+acts, "KG_SAVE="+in("ядро"))
	must(a.Run(), "главное ядро")
	b, outB := command(nava, "KG_TICKS="+acts, "KG_SAVE="+in("ядро2"))
	must(b.Run(), "без KG_LIFE")
	same(outA.Bytes(), outB.Bytes(), "1. без KG_LIFE — вывод главного ядра")

	from := time.Now()
	c, out := life(in("ровно"))
	must(c.Run(), out.String())
	whole := time.Since(from)
	same(read(in("ядро")), read(in("ровно"), "состояние"), "3. состояние — то же, что пишет ядро")

	for _, w := range []struct {
		home, name string
		how        func(int) syscall.Signal
	}{
		{"просьба", "по просьбе", func(int) syscall.Signal { return syscall.SIGTERM }},
		{"обрыв", "обрыв посреди акта", func(int) syscall.Signal { return syscall.SIGKILL }},
	} {
		n := torn(in(w.home), whole, w.how)
		if n < 5 {
			must(fmt.Errorf("обрывов только %d", n), "2. "+w.name)
		}
		same(read(in("ровно"), "журнал"), read(in(w.home), "журнал"), fmt.Sprintf("2. %s, перезапусков %d — журнал", w.name, n))
		same(read(in("ровно"), "состояние"), read(in(w.home), "состояние"), "2. "+w.name+" — состояние")
	}

	// 4. Испорчен новый файл — берётся прежний; испорчены оба — не начинает заново.
	fresh := read(in("ровно"), "состояние")
	must(os.WriteFile(filepath.Join(in("ровно"), "состояние"), fresh[:len(fresh)/2], 0o644), "порча")
	log := read(in("ровно"), "журнал")
	c, out = life(in("ровно"))
	must(c.Run(), out.String())
	if !strings.Contains(out.String(), "не читается") {
		must(fmt.Errorf("%s", out.String()), "4. порча не замечена")
	}
	same(fresh, read(in("ровно"), "состояние"), "4. испорчен новый — с прежнего, состояние")
	same(log, read(in("ровно"), "журнал"), "4. испорчен новый — с прежнего, журнал")
	for _, name := range []string{"состояние", "состояние.прежнее"} {
		must(os.WriteFile(filepath.Join(in("ровно"), name), fresh[:len(fresh)/3], 0o644), "порча")
	}
	c, out = life(in("ровно"))
	if err := c.Run(); err == nil {
		must(fmt.Errorf("начал заново: %s", out.String()), "4. испорчены оба")
	}
	same(log, read(in("ровно"), "журнал"), "4. испорчены оба — не идёт, журнал не тронут")
}
