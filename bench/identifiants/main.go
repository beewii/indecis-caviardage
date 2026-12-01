// Command identifiants measures how well the pipeline masks structured
// identifiers: values recognized by their form (e-mail, phone, IBAN,
// SIRET, IP address, secrets), as opposed to what only the meaning of a
// sentence reveals.
//
// It writes each kind of value in several forms and lines, with values
// drawn from a seed, and reads them twice: with go-anon's regular
// expressions alone, then with the model and the expressions as the
// application runs them, the lines joined into documents.
//
//	go run ./bench/identifiants -model ../indecis-ner/runs/work-fam-p576 -out docs/bench-identifiants.md
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"runtime/debug"
	"sort"
	"strings"
	"unicode"

	"github.com/bornholm/go-anon/pkg/ner"
	"github.com/bornholm/indecis"
	"github.com/bornholm/indecis-ner/recognizer"
)

// A sample is one value written in one line.
type sample struct {
	kind       *kind
	form, ctx  string
	text       string
	start, end int // the value in text
	regex      result
	model      map[float64]result
}

// result says how much of a value was masked, and as which types.
type result struct {
	cover cover
	typed bool // fully masked, by a mask of an expected type
	types []string
	shown string // the line, its masked characters as blocks
}

type cover int

const (
	none cover = iota
	partial
	full
)

func main() {
	modelDir := flag.String("model", "../indecis-ner/runs/work-fam-p576", "indecis masking model; empty to measure the regular expressions only")
	out := flag.String("out", "", "report file (default: standard output)")
	seed := flag.Int64("seed", 1, "seed of the values")
	per := flag.Int("n", 5, "values per form and line")
	lines := flag.Int("lines", 30, "lines per document read by the model")
	biasList := flag.String("bias", "3,5", "decoding biases of the model, separated by commas")
	flag.Parse()
	if *per < 1 || *lines < 1 {
		fail(fmt.Errorf("-n and -lines must be at least 1, got %d and %d", *per, *lines))
	}

	var biases []float64
	for _, b := range strings.Split(*biasList, ",") {
		var f float64
		if _, err := fmt.Sscan(b, &f); err != nil {
			fail(fmt.Errorf("bias %q: %w", b, err))
		}
		biases = append(biases, f)
	}

	kinds := corpus()
	samples := build(kinds, *seed, *per)
	filters := []ner.EntityFilter{ner.RegexEntityFilter(ner.BuiltinRegexPatterns), ner.RegexEntityFilter(ner.SecretPatterns())}
	for _, s := range samples {
		var found []ner.Entity
		for _, f := range filters {
			found = f(s.text, found)
		}
		s.regex = score(s, found)
	}

	if *modelDir == "" {
		biases = nil
	} else {
		m, err := indecis.Load(*modelDir, indecis.WithInt8())
		if err != nil {
			fail(err)
		}
		// The lines are shuffled into documents: the model reads a line
		// with the others as context, as it reads a paragraph of a
		// document.
		order := rand.New(rand.NewSource(*seed)).Perm(len(samples))
		ctx := context.Background()
		for _, bias := range biases {
			m.SetSpanBias("mask", bias)
			m.SetSpanBias("sensitive", bias)
			rec := recognizer.New(m, []string{"mask", "sensitive"}, filters...)
			for at := 0; at < len(order); at += *lines {
				doc := order[at:min(at+*lines, len(order))]
				paragraphs := make([]string, len(doc))
				for i, j := range doc {
					paragraphs[i] = samples[j].text
				}
				if err := rec.Document(ctx, paragraphs); err != nil {
					fail(err)
				}
				for _, j := range doc {
					found, err := rec.Recognize(ctx, samples[j].text)
					if err != nil {
						fail(err)
					}
					samples[j].model[bias] = score(samples[j], found)
				}
			}
		}
	}

	// A report cut short by a failed write must not pass for a whole one:
	// it is committed.
	file := os.Stdout
	if *out != "" {
		f, err := os.Create(*out)
		if err != nil {
			fail(err)
		}
		file = f
	}
	w := bufio.NewWriter(file)
	report(w, kinds, samples, biases, *seed, *per, *lines, *modelDir)
	if err := w.Flush(); err != nil {
		fail(err)
	}
	if *out != "" {
		if err := file.Close(); err != nil {
			fail(err)
		}
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

// build writes every form of every kind in its lines, per times.
func build(kinds []kind, seed int64, per int) []*sample {
	r := rand.New(rand.NewSource(seed))
	var samples []*sample
	for i := range kinds {
		k := &kinds[i]
		for _, f := range k.forms {
			in := f.contexts
			if in == nil {
				in = contexts
			}
			for _, c := range in {
				for n := 0; n < per; n++ {
					value := f.gen(r)
					label, phrase := k.label, k.phrase
					if f.label != "" {
						label, phrase = f.label, f.phrase
					}
					text := strings.NewReplacer("{L}", label, "{p}", phrase).Replace(c.text)
					start := strings.Index(text, "{v}")
					text = strings.Replace(text, "{v}", value, 1)
					samples = append(samples, &sample{kind: k, form: f.name, ctx: c.name, text: text,
						start: start, end: start + len(value), model: map[float64]result{}})
				}
			}
		}
	}
	return samples
}

// score compares the masks found in a line with its value. Only letters
// and digits count: a mask that leaves the space of "FR76 3000" or the
// plus sign of "+33" readable hides the value all the same. A multi-byte
// letter counts as masked when its first byte is.
func score(s *sample, found []ner.Entity) result {
	masked := make([]bool, len(s.text))
	var res result
	seen := map[string]bool{}
	for _, e := range found {
		if e.End <= s.start || e.Start >= s.end {
			continue
		}
		for i := max(e.Start, s.start); i < min(e.End, s.end); i++ {
			masked[i] = true
		}
		if t := string(e.Type); !seen[t] {
			seen[t] = true
			res.types = append(res.types, t)
		}
	}
	total, hit := 0, 0
	for i, c := range s.text[s.start:s.end] {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) {
			continue
		}
		total++
		if masked[s.start+i] {
			hit++
		}
	}
	switch {
	case hit == total:
		res.cover = full
	case hit > 0:
		res.cover = partial
	}
	if res.cover == full {
		for _, want := range s.kind.types {
			res.typed = res.typed || seen[string(want)]
		}
	}
	sort.Strings(res.types)
	// The whole line as it comes out, masks outside the value included.
	out := make([]bool, len(s.text))
	for _, e := range found {
		for i := max(e.Start, 0); i < min(e.End, len(out)); i++ {
			out[i] = true
		}
	}
	var sb strings.Builder
	for i, c := range s.text {
		if out[i] {
			sb.WriteRune('█')
		} else {
			sb.WriteRune(c)
		}
	}
	res.shown = sb.String()
	return res
}

// version returns the version of a module of the build.
func version(path string) string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "?"
	}
	for _, d := range info.Deps {
		if d.Path == path {
			if d.Replace != nil {
				return d.Replace.Version + " (remplacé)"
			}
			return d.Version
		}
	}
	return "?"
}
