// ЯДРО, второй файл: сохранение и скорость (блок 10, п. 5; блок 17, п. 3)
//
// 50_МЫСЛЬ__69_СОСТОЯНИЕ.go — сохранить всю Наву в файл и поднять её с того же места. Собирается вместе с `50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go`:
//
//	go build -o ядро 50_МЫСЛЬ__ЯДРО_С_НУЛЯ.go 50_МЫСЛЬ__69_СОСТОЯНИЕ.go
//
// В начале файла — какими правилами он сделан (rules); при других не поднимается.
// Правил ядра здесь нет. Пишется всё, что есть у Навы, поле за полем, числа — двоичной записью без округления; общее остаётся общим: на что
// в ядре указывали двое, то и в поднятой Наве одно.
package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"io"
	"math"
	"math/big"
	"os"
	"reflect"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
)

// saved — всё, что нужно, чтобы продолжить: сама Нава, мера, акт, начальный лик (для отчёта).
type saved struct {
	act   int
	raz   *big.Float
	start *big.Float
	nava  *Nava
}

// mark — начало каждого файла состояния; записанные до 24.12.2026, вечера, его не имеют и не поднимаются: какими правилами сделаны, в них не сказано.
const mark = "КГ39 состояние\n"

// rules — какими правилами считает эта программа: шаг журнала, ключи и отпечаток реестра механизмов. Отпечаток — на случай, если правило вписали, а step
// сменить забыли; правку мимо реестра и шага он не заметит.
func rules() string {
	h := fnv.New64a()
	fmt.Fprint(h, registry)
	return fmt.Sprintf("шаг %s, ключи «%s», реестр %x", step, keys(), h.Sum64())
}

type known struct {
	at unsafe.Pointer
	of reflect.Type
}

type writer struct {
	*bufio.Writer
	ids map[known]uint64
}

func (w *writer) num(x uint64) {
	var b [binary.MaxVarintLen64]byte
	w.Write(b[:binary.PutUvarint(b[:], x)])
}

func (w *writer) bytes(b []byte) {
	w.num(uint64(len(b)))
	w.Write(b)
}

var floatPtr = reflect.TypeOf((*big.Float)(nil))

// open — то же поле, доступное для чтения и записи.
func open(v reflect.Value) reflect.Value {
	return reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem()
}

func (w *writer) put(v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			w.num(0)
			return
		}
		key := known{v.UnsafePointer(), v.Type()}
		if id, ok := w.ids[key]; ok {
			w.num(id)
			return
		}
		id := uint64(len(w.ids) + 1)
		w.ids[key] = id
		w.num(id)
		if v.Type() == floatPtr {
			b, err := v.Interface().(*big.Float).GobEncode()
			if err != nil {
				panic(err)
			}
			w.bytes(b)
			return
		}
		w.put(v.Elem())
	case reflect.Struct:
		for i := range v.NumField() {
			w.put(open(v.Field(i)))
		}
	case reflect.Slice:
		if v.IsNil() {
			w.num(0)
			return
		}
		w.num(uint64(v.Len()) + 1)
		for i := range v.Len() {
			w.put(v.Index(i))
		}
	case reflect.Array:
		for i := range v.Len() {
			w.put(v.Index(i))
		}
	case reflect.Map:
		if v.IsNil() {
			w.num(0)
			return
		}
		w.num(uint64(v.Len()) + 1)
		keys := v.MapKeys()
		sort.Slice(keys, func(a, b int) bool { return fmt.Sprint(keys[a]) < fmt.Sprint(keys[b]) })
		for _, k := range keys {
			for _, x := range []reflect.Value{k, v.MapIndex(k)} {
				c := reflect.New(x.Type()).Elem()
				c.Set(x)
				w.put(c)
			}
		}
	case reflect.String:
		w.bytes([]byte(v.String()))
	case reflect.Int:
		w.num(uint64(v.Int()))
	case reflect.Bool:
		x := uint64(0)
		if v.Bool() {
			x = 1
		}
		w.num(x)
	case reflect.Float64:
		w.num(math.Float64bits(v.Float()))
	default:
		panic("не умею записать " + v.Type().String())
	}
}

type reader struct {
	*bufio.Reader
	was map[uint64]reflect.Value
}

func (r *reader) num() uint64 {
	x, err := binary.ReadUvarint(r)
	if err != nil {
		panic(err)
	}
	return x
}

func (r *reader) bytes() []byte {
	b := make([]byte, r.num())
	if _, err := io.ReadFull(r, b); err != nil {
		panic(err)
	}
	return b
}

func (r *reader) get(v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer:
		id := r.num()
		if id == 0 {
			return
		}
		if x, ok := r.was[id]; ok {
			v.Set(x)
			return
		}
		x := reflect.New(v.Type().Elem())
		r.was[id] = x
		v.Set(x)
		if v.Type() == floatPtr {
			if err := x.Interface().(*big.Float).GobDecode(r.bytes()); err != nil {
				panic(err)
			}
			return
		}
		r.get(x.Elem())
	case reflect.Struct:
		for i := range v.NumField() {
			r.get(open(v.Field(i)))
		}
	case reflect.Slice:
		n := r.num()
		if n == 0 {
			return
		}
		v.Set(reflect.MakeSlice(v.Type(), int(n-1), int(n-1)))
		for i := range v.Len() {
			r.get(v.Index(i))
		}
	case reflect.Array:
		for i := range v.Len() {
			r.get(v.Index(i))
		}
	case reflect.Map:
		n := r.num()
		if n == 0 {
			return
		}
		v.Set(reflect.MakeMap(v.Type()))
		for range n - 1 {
			k, x := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
			r.get(k)
			r.get(x)
			v.SetMapIndex(k, x)
		}
	case reflect.String:
		v.SetString(string(r.bytes()))
	case reflect.Int:
		v.SetInt(int64(r.num()))
	case reflect.Bool:
		v.SetBool(r.num() == 1)
	case reflect.Float64:
		v.SetFloat(math.Float64frombits(r.num()))
	default:
		panic("не умею прочесть " + v.Type().String())
	}
}

// keep — записать; сперва рядом, потом на место: прерванная запись прежнюю не портит.
func keep(path string, s *saved) error {
	f, err := os.Create(path + ".новое")
	if err != nil {
		return err
	}
	w := &writer{bufio.NewWriterSize(f, 1<<20), map[known]uint64{}}
	w.WriteString(mark)
	w.bytes([]byte(rules()))
	w.put(reflect.ValueOf(s).Elem())
	if err := w.Flush(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(path+".новое", path)
}

// raise — поднять записанное.
func raise(path string) (s *saved, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	defer func() {
		if e := recover(); e != nil {
			s, err = nil, fmt.Errorf("состояние не читается: %v", e)
		}
	}()
	s = &saved{}
	r := &reader{bufio.NewReaderSize(f, 1<<20), map[uint64]reflect.Value{}}
	head := make([]byte, len(mark))
	if _, err := io.ReadFull(r, head); err != nil || string(head) != mark {
		return nil, fmt.Errorf("в файле не сказано, какими правилами он сделан, — не продолжаю")
	}
	if was := string(r.bytes()); was != rules() {
		return nil, fmt.Errorf("состояние сделано другими правилами (%s), а здесь — %s; не продолжаю", was, rules())
	}
	r.get(reflect.ValueOf(s).Elem())
	return s, nil
}

// ───────────────────────────── Ради скорости ─────────────────────────────

// late — число для слов об ошибке: в слова переводится, только если ошибка есть.
type late struct {
	x *big.Float
	n int
}

func (l late) String() string { return l.x.Text('g', l.n) }

// together — сделать f для каждого из n; порядок не важен, каждый трогает только своё.
func together(n int, f func(i int)) {
	const few, bite = 32, 8
	if n < few {
		for i := range n {
			f(i)
		}
		return
	}
	var next atomic.Int64
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				from := int(next.Add(bite)) - bite
				if from >= n {
					return
				}
				for i := from; i < min(from+bite, n); i++ {
					f(i)
				}
			}
		}()
	}
	wg.Wait()
}

// twin — сабит со своими различиями отдельно от прежнего: на нём проводится конец акта, и на место прежнего он встаёт по порядку.
func twin(d Difference) Difference {
	s := *d.sabit
	s.own = zero().Set(s.own)
	s.licks = make([]*Lick, len(d.sabit.licks), len(d.sabit.licks)+1)
	for i, l := range d.sabit.licks {
		c := *l
		s.licks[i] = &c
	}
	d.sabit = &s
	return d
}

// brood — что нужно волне одного вложенного и что у всех волн акта общее.
type brood struct {
	place, S []*big.Float
	count    []int
}

func (n *Nava) brood() *brood {
	b := &brood{count: make([]int, len(n.kids)+1)}
	b.place, b.S = n.places()
	for i := range n.kids {
		b.count[n.mum(i)]++
	}
	return b
}

func (n *Nava) mum(i int) int {
	if n.kidUp[i] < 0 {
		return len(n.kids)
	}
	return n.kidUp[i]
}

// alone — то же, что reach: волна одного вложенного, сколько её пришло всем вместе в мере Навы. Действия те же и в том же порядке, что в
// spread, — пропущены только те, где слагаемое или множитель — точный ноль. heard — дошла ли волна до каждой матери над ним.
func (n *Nava) alone(i int, stone *big.Float, F, FK []*big.Float, w *brood) (sum *big.Float, heard bool) {
	nk, c := len(n.kids), len(F)-1
	up := map[int]*big.Float{} // пришедшее снизу: только у матерей над ним
	beside := map[int]*big.Float{}
	heard = true
	x := stone
	for j := i; j != nk; {
		b := n.mum(j)
		out := zero().Mul(x, raz)
		out.Mul(out, n.kidSize[j])
		out.Quo(out, zero().Add(whole, w.S[b]))
		if w.count[b] > 1 {
			t := zero().Quo(out, zero().Sub(w.S[b], w.place[j]))
			beside[j] = zero() // самому — ничего; братьям — t
			beside[-1-b] = t.Mul(raz, t)
		}
		up[b] = out
		heard = heard && out.Sign() != 0
		x, j = out, b
	}
	sum = zero()
	low := make([]*big.Float, c+1)
	low[c] = up[nk]
	for j := c - 1; j >= 0; j-- {
		t := zero().Mul(low[j+1], raz)
		t.Mul(t, n.levels[j].face)
		low[j] = t.Mul(t, scaleOf(n.levels[j+1]))
	}
	low[c] = zero().Mul(low[c], n.levels[c].sabit.open) // дальше: каждый принимает свою долю, внутрь идёт вошедшее (8.160)
	for k := range F {
		sum.Add(sum, zero().Mul(low[k], F[k]))
	}
	in := make([]*big.Float, nk+1) // nil — точный ноль
	for k := range n.kids {
		b := n.mum(k)
		y := in[b]
		if y != nil {
			y = zero().Mul(y, n.host(k).open)
		}
		if b == i {
			t := zero().Mul(stone, raz)
			t.Quo(t, w.S[b])
			if y != nil {
				t.Add(t, y)
			}
			y = t
		}
		if t := beside[-1-b]; t != nil && beside[k] == nil {
			if y != nil {
				t = zero().Add(y, t)
			}
			y = t
		}
		in[k] = y
		if u := up[k]; u != nil {
			if y != nil {
				u = zero().Add(y, u)
			}
			y = u
		}
		if y != nil {
			sum.Add(sum, zero().Mul(zero().Mul(y, n.kids[k].sabit.open), FK[k]))
		}
	}
	return sum, heard
}

// within1 — целое места одного вложенного i, со всем, что в нём: то же, что away даёт для i, но остальная Нава не считается. took — взятое в паре
// у них же. Порядок сложения тот же: от последнего к i.
func (n *Nava) within1(i int) (all, took, S *big.Float) {
	nk := len(n.kids)
	in := make([]bool, nk-i) // кто внутри i, сам i — первый
	in[0] = true
	alls, tooks, Ss := make([]*big.Float, nk-i), make([]*big.Float, nk-i), make([]*big.Float, nk-i)
	for j := i; j < nk; j++ {
		if u := n.kidUp[j]; j > i {
			in[j-i] = u >= i && in[u-i]
		}
		if in[j-i] {
			alls[j-i], tooks[j-i], Ss[j-i] = voice(n.kids[j]), zero(), zero()
		}
	}
	for j := nk - 1; j > i; j-- {
		if k := j - i; in[k] {
			u, size := n.kidUp[j]-i, n.kidSize[j]
			alls[u].Add(alls[u], zero().Mul(alls[k], size))
			tooks[k].Add(tooks[k], zero().Abs(n.kids[j].moved()))
			tooks[u].Add(tooks[u], zero().Mul(tooks[k], size))
			place := zero().Add(whole, Ss[k])
			Ss[u].Add(Ss[u], place.Mul(place, size))
		}
	}
	tooks[0].Add(tooks[0], zero().Abs(n.kids[i].moved()))
	return alls[0], tooks[0], Ss[0]
}

// place1 — место одного вложенного i вместе со всеми, кто в нём: то же, что places даёт для i, но остальная Нава не считается. Порядок сложения тот же:
// от последнего к i.
func (n *Nava) place1(i int) *big.Float {
	nk := len(n.kids)
	S := make([]*big.Float, nk-i) // места детей вместе; пусто — не внутри i
	S[0] = zero()
	for j := i + 1; j < nk; j++ {
		if u := n.kidUp[j] - i; u >= 0 && S[u] != nil {
			S[j-i] = zero()
		}
	}
	for j := nk - 1; ; j-- {
		if s := S[j-i]; s != nil {
			place := zero().Add(whole, s)
			place.Mul(place, n.kidSize[j])
			if j == i {
				return place
			}
			u := n.kidUp[j] - i
			S[u].Add(S[u], place)
		}
	}
}

// clock — для замера: акт, вложенных, секунд от начала (KG_TIME=1, в поток ошибок).
type clock struct {
	on   bool
	from time.Time
}

func (c clock) tick(act, kids int) {
	if c.on {
		fmt.Fprintf(os.Stderr, "%d %d %.3f\n", act, kids, time.Since(c.from).Seconds())
	}
}
