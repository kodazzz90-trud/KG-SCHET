// ОБЁРТКА: жизнь без конца (блок 38, п. 4). Правил ядра здесь нет, файлы ядра не тронуты.
//
//	go build -o нава 50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go 50_МЫСЛЬ__69_СОСТОЯНИЕ.go 50_МЫСЛЬ__121_БЕЗ_КОНЦА.go
//	KG_LIFE=папка KG_RAZ=0.0034 KG_CHECK=10 ./нава
//
// Без KG_LIFE программа — прежнее ядро, до знака. С ним: нет предела актов; каждые KG_EVERY актов (10) и не реже чем через десять минут, на
// границе акта, — сохранение; после перезапуска — с последнего сохранения. Файл пишется рядом и встаёт на место готовым; прежний хранится: не
// читается новый — берётся он. Не читаются оба — не начинает заново, а говорит об этом.
//
// В папке:
//
//	состояние, состояние.прежнее — Нава целиком (поднимает и само ядро, KG_LOAD);
//	журнал   — на каждый акт: акт, вложенных, материй, зеркал, пространств, концов, отпечаток всех мест и величин. Одинаков при любых перезапусках;
//	замер    — акт, секунд на акт, память (МБ), величина состояния (МБ): от машины, у перезапущенного свой;
//	остановка — если ядро встало: словами самого ядра. Пока файл есть, заново не идёт: пришло бы туда же;
//	память   — если остановил сторож памяти: сколько было занято. Состояние цело, продолжать можно; при запуске файл убирается;
//	замок    — пока Нава живёт, папка занята: вторая на ней не запустится.
//
// Посмотреть, жива ли: KG_LOOK=папка ./нава — говорит словами, жизни не трогает.
//
// Выход: 0 — попросили остановиться; 1 — не поднялось или не пишется; 3 — встало ядро; 4 — кончается память.
// KG_MEMORY=70 или 70/85 — сторож памяти (блок 43), проценты от памяти машины: занято столько на границе акта — сохраниться и выйти; дошло до второго
// числа посреди акта — выйти на том, что уже сохранено. Второе число само — на полпути от первого к ста.
// KG_CHECK=N — законы сверяются в каждом N-м акте; 1 — в каждом; нет ключа — не сверяются. Сверка только смотрит, но на неё уходит много времени.
// KG_UNTIL — предел актов, только для проверки и замера; KG_HOURS — предел часов, только для замера.
package main

import (
	"bufio"
	"fmt"
	"hash/fnv"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

func init() {
	if dir := os.Getenv("KG_LOOK"); dir != "" {
		os.Exit(look(dir))
	}
	if dir := os.Getenv("KG_LIFE"); dir != "" {
		os.Exit(endless(dir))
	}
}

// natural — положительное целое из ключа; нет ключа — other; не число — ошибка, а не молчание.
func natural(key string, other int) int {
	v := os.Getenv(key)
	if v == "" {
		return other
	}
	x, err := strconv.Atoi(v)
	if err != nil || x <= 0 {
		fmt.Fprintf(os.Stderr, "%s=%s — не положительное целое\n", key, v)
		os.Exit(1)
	}
	return x
}

func endless(dir string) int {
	say := func(a ...any) { fmt.Fprintln(os.Stderr, a...) }
	in := func(name string) string { return filepath.Join(dir, name) }
	if v := os.Getenv("KG_RAZ"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f <= 0 || f >= 1 {
			say("KG_RAZ — не число между нулём и единицей:", v)
			return 1
		}
		raz = num(f)
	}
	every, until, hours := natural("KG_EVERY", 10), natural("KG_UNTIL", 0), natural("KG_HOURS", 0)
	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(400)
	}
	guard, err := newGuard()
	if err != nil {
		say(err)
		return 1
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		say(err)
		return 1
	}
	lock, err := os.OpenFile(in("замок"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		say(err)
		return 1
	}
	defer lock.Close()
	if syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		say("в этой папке уже живёт Нава, вторую не запускаю:", dir)
		return 1
	}
	if b, err := os.ReadFile(in("остановка")); err == nil {
		say("ядро уже встало:", strings.TrimSpace(string(b)))
		return 3
	}
	if err := selfCheck(); err != nil {
		say("самопроверка не прошла:", err)
		return 1
	}

	// Поднять последнее; нет ни одного — начать.
	n := newNava()
	laws := natural("KG_CHECK", 0)
	start, act, found := zero().Set(n.levels[0].face), 0, false
	var bad error
	for _, name := range []string{"состояние", "состояние.прежнее"} {
		if _, err := os.Stat(in(name)); err != nil {
			continue
		}
		s, err := raise(in(name))
		if err == nil && s.raz.Cmp(raz) != 0 {
			err = fmt.Errorf("записано при другом Разе (%s)", s.raz.Text('g', 6))
		}
		if err != nil {
			say(name, "—", err)
			bad = err
			continue
		}
		n, start, act, found = s.nava, s.start, s.act, true
		break
	}
	if !found && bad != nil {
		return 1
	}
	if err := cut(in("журнал"), act); err != nil {
		say(err)
		return 1
	}
	log, err1 := os.OpenFile(in("журнал"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	meter, err2 := os.OpenFile(in("замер"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err1 != nil || err2 != nil {
		say(err1, err2)
		return 1
	}
	say("с акта", act, "вложенных", len(n.kids))
	os.Remove(in("память"))
	full := func(where string) int { // память кончается: сказать и выйти
		text := fmt.Sprintf("%s, вложенных %d: %s\n", where, len(n.kids), guard.words())
		say("память кончается:", text)
		if err := os.WriteFile(in("память"), []byte(text), 0o644); err != nil {
			say(err)
		}
		return 4
	}
	go guard.watch(func() { os.Exit(full("посреди акта, сохранённое цело")) })

	var leave atomic.Bool
	ask := make(chan os.Signal, 1)
	signal.Notify(ask, syscall.SIGTERM, syscall.SIGINT)
	go func() { <-ask; leave.Store(true) }()

	size, kept, begun := 0.0, time.Now(), time.Now()
	store := func() error {
		if err := log.Sync(); err != nil { // журнал — прежде состояния: иначе после обрыва в нём не хватило бы актов
			return err
		}
		if err := keep(in("состояние.готовится"), &saved{act, raz, start, n}); err != nil {
			return err
		}
		if err := settled(in("состояние.готовится")); err != nil {
			return err
		}
		if _, err := os.Stat(in("состояние")); err == nil {
			if err := os.Rename(in("состояние"), in("состояние.прежнее")); err != nil {
				return err
			}
		}
		if err := os.Rename(in("состояние.готовится"), in("состояние")); err != nil {
			return err
		}
		if f, err := os.Stat(in("состояние")); err == nil {
			size = float64(f.Size()) / (1 << 20)
		}
		kept = time.Now()
		return settled(dir)
	}
	for {
		if leave.Load() || until > 0 && act >= until || hours > 0 && time.Since(begun) > time.Duration(hours)*time.Hour {
			if err := store(); err != nil {
				say("не записалось:", err)
				return 1
			}
			say("конец по просьбе, акт", act)
			return 0
		}
		if guard.tight() {
			if err := store(); err != nil {
				say("не записалось:", err)
				return 1
			}
			return full(fmt.Sprintf("после акта %d, сохранено", act))
		}
		from := time.Now()
		n.checking = laws > 0 && (act+1)%laws == 0 // сверка ничего в жизни не меняет: журнал с ней и без неё один
		err := n.live(act + 1)
		took := time.Since(from).Seconds()
		if err != nil {
			text := err.Error() + "\n"
			if !strings.HasPrefix(text, "акт ") {
				text = fmt.Sprintf("акт %d: %s", act+1, text)
			}
			say("ядро встало:", text)
			if e := os.WriteFile(in("остановка"), []byte(text), 0o644); e != nil {
				say(e)
			}
			return 3
		}
		act++
		if _, err := log.WriteString(line(n, act)); err != nil {
			say(err)
			return 1
		}
		if act%every == 0 || time.Since(kept) > 10*time.Minute {
			if err := store(); err != nil {
				say("не записалось:", err)
				return 1
			}
		}
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		fmt.Fprintf(meter, "%d %d %.3f %.1f %.1f\n", act, len(n.kids), took, float64(m.Sys-m.HeapReleased)/(1<<20), size)
	}
}

// guard — сторож памяти (блок 43). Жизни не меняет: только решает, когда прибраться и когда остановиться. Доли — [моё].
type guard struct {
	all        float64 // память машины, байт; 0 — узнать нельзя, сторожа нет
	soft, hard float64 // доли: на границе акта и посреди него
	limit      float64 // с какой величины прибираться чаще
	own        bool    // предел уборки задан человеком (GOMEMLIMIT)
}

func newGuard() (*guard, error) {
	g := &guard{soft: .70, own: os.Getenv("GOMEMLIMIT") != ""}
	if v := os.Getenv("KG_MEMORY"); v != "" {
		a, b, two := strings.Cut(v, "/")
		x, err := strconv.ParseFloat(a, 64)
		y := (x + 100) / 2
		if err == nil && two {
			y, err = strconv.ParseFloat(b, 64)
		}
		if !(err == nil && x > 0 && x <= 100 && y > 0 && y <= 100) {
			return nil, fmt.Errorf("KG_MEMORY=%s — не проценты (70 или 70/85)", v)
		}
		g.soft, g.hard = x/100, y/100
	} else {
		g.hard = .85
	}
	g.all = proc("/proc/meminfo", "MemTotal:")
	if g.all == 0 {
		fmt.Fprintln(os.Stderr, "сколько памяти у машины — не узнать, сторожа памяти нет")
	}
	g.limit = 3 << 30
	if g.all > 0 {
		g.limit = min(g.limit, float64(g.soft*g.all*.8))
	}
	if !g.own {
		debug.SetMemoryLimit(int64(g.limit))
	}
	return g, nil
}

// proc — число килобайт из строки файла системы, в байтах; нет такой — 0.
func proc(path, name string) float64 {
	b, _ := os.ReadFile(path)
	for _, s := range strings.Split(string(b), "\n") {
		if w := strings.Fields(s); len(w) >= 2 && w[0] == name {
			x, _ := strconv.ParseFloat(w[1], 64)
			return x * 1024
		}
	}
	return 0
}

func (g *guard) taken() float64 { return proc("/proc/self/status", "VmRSS:") }

func (g *guard) words() string {
	return fmt.Sprintf("Нава занимает %.0f МБ, у машины %.0f МБ, свободно %.0f МБ", g.taken()/(1<<20), g.all/(1<<20), proc("/proc/meminfo", "MemAvailable:")/(1<<20))
}

// tight — на границе акта: занято больше доли даже после уборки. Живого стало много — предел уборки поднимается, иначе она съела бы всё время.
func (g *guard) tight() bool {
	if g.all == 0 {
		return false
	}
	if !g.own {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		if want := min(float64(m.HeapAlloc)*1.5, float64(g.soft*g.all*.8)); want > g.limit {
			g.limit = want
			debug.SetMemoryLimit(int64(want))
		}
	}
	if g.taken() < g.soft*g.all {
		return false
	}
	debug.FreeOSMemory()
	return g.taken() >= g.soft*g.all
}

// watch — посреди акта: дошло до второй доли или у машины почти ничего не осталось, и уборка не помогла.
func (g *guard) watch(out func()) {
	if g.all == 0 {
		return
	}
	over := func() bool {
		free := proc("/proc/meminfo", "MemAvailable:")
		return g.taken() >= g.hard*g.all || free > 0 && free < .05*g.all
	}
	for ; ; time.Sleep(time.Second / 2) {
		if over() {
			debug.FreeOSMemory()
			if over() {
				out()
			}
		}
	}
}

// look — жива ли Нава и на каком она акте, словами.
func look(dir string) int {
	in := func(name string) string { return filepath.Join(dir, name) }
	last := func(name string, n int) (w []string, at time.Time) {
		b, _ := os.ReadFile(in(name))
		rows := strings.Split(strings.TrimSpace(string(b)), "\n")
		if f, err := os.Stat(in(name)); err == nil {
			at = f.ModTime()
		}
		if w = strings.Fields(rows[len(rows)-1]); len(w) < n {
			return nil, at
		}
		return w, at
	}
	alive := false
	if f, err := os.OpenFile(in("замок"), os.O_RDWR, 0); err == nil {
		alive = syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB) != nil
		f.Close()
	}
	log, at := last("журнал", 6)
	if log == nil {
		if alive {
			fmt.Println("Нава жива, первый акт ещё не записан.")
			return 0
		}
		fmt.Println("В папке", dir, "жизни пока нет.")
		return 1
	}
	stopped, _ := os.ReadFile(in("остановка"))
	memory, _ := os.ReadFile(in("память"))
	switch {
	case alive:
		fmt.Println("Нава жива.")
	case len(stopped) > 0:
		fmt.Println("Ядро встало само:", strings.TrimSpace(string(stopped)))
	case len(memory) > 0:
		fmt.Println("Остановлена: кончалась память,", strings.TrimSpace(string(memory)))
	default:
		fmt.Println("Сейчас не идёт. Состояние сохранено, можно продолжить.")
	}
	fmt.Printf("Прожито актов: %s. Внутри %s: материй %s, зеркал %s. Кончилось %s.\n", log[0], log[1], log[2], log[3], log[5])
	if m, _ := last("замер", 5); m != nil {
		sec, _ := strconv.ParseFloat(m[2], 64)
		fmt.Printf("Последний акт шёл %s, закончен %s. Память %s МБ.\n", time.Duration(sec*float64(time.Second)).Round(time.Second/10), at.Format("02.01 в 15:04"), m[3])
	}
	return 0
}

// line — строка журнала об акте. Отпечаток — от каждого места и величины, числа записью без округления.
func line(n *Nava, act int) string {
	kinds, h := map[string]int{}, fnv.New64a()
	put := func(d Difference) {
		fmt.Fprint(h, d.face.Text('p', 0), " ", d.p.Text('p', 0), " ")
	}
	for _, d := range n.levels {
		put(d)
	}
	for i, d := range n.kids {
		put(d)
		fmt.Fprint(h, n.kidSize[i].Text('p', 0), " ", n.kidUp[i], " ")
		kinds[d.sabit.kind]++
	}
	return fmt.Sprintf("%d %d %d %d %d %d %016x\n", act, len(n.kids), kinds["материя"], kinds["зеркало"], kinds["пространство"], len(n.ends), h.Sum64())
}

// cut — убрать из журнала акты после сохранения: они пройдут заново.
func cut(path string, act int) error {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var keepers strings.Builder
	last := 0
	for s := bufio.NewScanner(strings.NewReader(string(b))); last < act && s.Scan(); { // дальше act не читать: там может быть оборванная строка
		head, _, _ := strings.Cut(s.Text(), " ")
		if a, err := strconv.Atoi(head); err != nil || a != last+1 {
			break
		}
		last++
		keepers.WriteString(s.Text() + "\n")
	}
	if last != act {
		return fmt.Errorf("журнал кончается на акте %d, а состояние — на %d; не продолжаю", last, act)
	}
	if err := os.WriteFile(path+".новый", []byte(keepers.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(path+".новый", path)
}

// settled — дождаться, пока записанное ляжет на диск: телефон могут выключить в любой миг.
func settled(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}
