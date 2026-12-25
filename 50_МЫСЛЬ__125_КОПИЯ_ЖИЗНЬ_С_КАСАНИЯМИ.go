// КОПИЯ, НЕ ЯДРО
//
// 50_МЫСЛЬ__125_КОПИЯ_ЖИЗНЬ_С_КАСАНИЯМИ.go — блок 40 почты, п. 3: одна жизнь, которой касаются словами, одно слово за другим; встаёт ли. Слова и касания —
// `117`. Условия — `50_МЫСЛЬ__99_ОТЧЁТ_НОЧЬ_3.md`, 40.3.
//
// Режим «жизнь с касаниями». Порог — -least117 (0 — касаться всех зеркал).
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"os"
	"time"
)

var turn125 = flag.Int("turn", 0, "`125`: с какого слова начинать; −1 — без касаний")

func init() { modes["жизнь с касаниями"] = life125 }

func life125(out *bufio.Writer, c cfg) {
	raz := c.raz
	deep := max(1, c.floors)
	base := base18(c, raz)
	base.lid = max(base.lid, deep+1)
	gap, far := max(1, int(math.Round(.05/raz))), int(.6/raz)
	k, _ := cfg18(base, "в + все")
	k = hows25[0].on(k)
	at, words, hits, begun := 0, 0, 0, time.Now()
	strong := map[string]bool{} // кого касаться этим словом: решается перед первым касанием слова, как в `117`
	k.each = func(w *world) {
		if a := w.floorAct[1]; a > 0 && at == 0 {
			at = a + int(.3/raz) // первое слово — тогда же, когда в `117`
		}
		if at > 0 && w.act == at+far {
			at = w.act
		}
		if at > 0 && w.act == at && *turn125 >= 0 {
			strong = map[string]bool{}
			for _, s := range w.kids {
				strong[s.path] = s.kind == mirror && min(shut117(s, true), -s.over()) >= *far117
			}
			words++
		}
		if words > 0 {
			hit := map[string]int{}
			say(words117[(*turn125+words-1)%len(words117)], at, gap, func(s *sab) bool { return s.floor <= deep && (*far117 == 0 || strong[s.path]) }, hit)(w)
			hits += len(hit)
		}
		if w.act%far == 0 {
			fmt.Fprintf(os.Stderr, "Раз %g, слово %d, порог %g: акт %d (%.2f акты · Раз), вложенных %d, слов %d, касаний %d, %.0f с\n",
				raz, *turn125, *far117, w.act, float64(w.act)*raz, len(w.kids), words, hits, time.Since(begun).Seconds())
		}
	}
	w := newWorld(k)
	why := w.run()
	if why == "" {
		why = "не встало"
	}
	fmt.Fprintf(out, "Раз %g, с какого слова %d, порог %g: акт %d (%.2f акты · Раз), вложенных %d, слов %d, касаний %d — %s\n",
		raz, *turn125, *far117, w.act, float64(w.act)*raz, len(w.kids), words, hits, why)
}
