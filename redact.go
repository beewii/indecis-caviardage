package main

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/bornholm/go-anon/pkg/anonymizer"
	pkgcsv "github.com/bornholm/go-anon/pkg/csv"
	"github.com/bornholm/go-anon/pkg/docprocessor"
	pkgdocx "github.com/bornholm/go-anon/pkg/docx"
	pkgodt "github.com/bornholm/go-anon/pkg/odt"
	pkgpdf "github.com/bornholm/go-anon/pkg/pdf"
	pkgxlsx "github.com/bornholm/go-anon/pkg/xlsx"
	"github.com/bornholm/indecis"
	"github.com/bornholm/indecis-ner/recognizer"
)

var walkers = map[string]func(string) (docprocessor.Walker, error){
	".docx": pkgdocx.NewWalkerFromFile,
	".odt":  pkgodt.NewWalkerFromFile,
	".pdf":  pkgpdf.NewWalkerFromFile,
	".xlsx": pkgxlsx.NewWalkerFromFile,
}

// errFormat is the error for a file of another format.
const errFormat = "format non pris en charge : Word (.docx), OpenDocument (.odt), PDF (.pdf), Excel (.xlsx) ou CSV (.csv, .tsv)"

// element is a passage redacted, as the page lists it.
type element struct {
	Type      string `json:"type"`
	Text      string `json:"text"`
	Sensitive string `json:"sensitive,omitempty"`
	// Confidence is the model's, for the page's suggestions; the
	// identifiers of regular expressions have 1.
	Confidence float64 `json:"confidence"`
	Count      int     `json:"count"`
	Before     string  `json:"before"`
	After      string  `json:"after"`
}

type response struct {
	Name     string    `json:"name"`
	Download string    `json:"download"`
	Elements []element `json:"elements"`
	Replaced int       `json:"replaced"`
	Seconds  float64   `json:"seconds"`
	// Distinct and Rows are set for CSV files, whose list is cut to the
	// most frequent elements.
	Distinct int      `json:"distinct,omitempty"`
	Rows     int      `json:"rows,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
	// Redetected lists what go-anon's verification found again in the
	// output, outside the replaced passages: to check by eye.
	Redetected []element `json:"redetected,omitempty"`
}

// process redacts in into out with go-anon's document pipeline, the
// model finding the passages. The pipeline always pseudonymizes first:
// go-anon's mapping (placeholder -> original) is then exactly the list of
// what was replaced, with its type. In redaction mode, a second pass over
// the document turns the placeholders into blocks.
func process(ctx context.Context, m *indecis.Model, open func(string) (docprocessor.Walker, error), in, out string, set settings) (*response, error) {
	rec := newRecognizer(m, set.bias)
	origins := map[string]origin{} // original text -> what the model said of it
	releasing := newReleasing(rec, set)
	releasing.onFound = func(_ string, found []recognizer.Found) {
		for _, f := range found {
			if strings.ContainsAny(f.Text, "█⟦") {
				continue
			}
			o := origins[f.Text]
			if f.Sensitive != "" {
				o.sensitive = f.Sensitive
			}
			o.confidence = max(o.confidence, f.Confidence)
			origins[f.Text] = o
		}
	}
	anon := anonymizer.New(releasing, anonymizer.Config{Strategy: anonymizer.TagReplace, ConsistentMap: true})
	proc := docprocessor.New(anon, docprocessor.WithDocumentVerification())
	walker, err := open(in)
	if err != nil {
		return nil, err
	}
	if rows, ok := walker.(rowWalker); ok {
		// A spreadsheet: the model reads each cell in its row, under its
		// column's header, as in a CSV file.
		if releasing.preset, err = readRows(ctx, rec, rows); err != nil {
			return nil, err
		}
	} else if err := readParagraphs(ctx, rec, walker); err != nil {
		return nil, err
	}
	session, report, err := proc.ProcessWithReport(ctx, walker, anonymizer.WithVerification())
	if err != nil {
		return nil, err
	}
	defer session.Close()
	// The paragraphs as go-anon left them: each placeholder marks a
	// passage it replaced.
	var outputs []string
	if err := walker.Walk(func(seg docprocessor.Segment) error {
		outputs = append(outputs, seg.Text)
		return nil
	}); err != nil {
		return nil, err
	}
	res := &response{Replaced: report.TotalEntities(), Elements: elements(session.Mapping, outputs, origins)}
	res.Redetected = redetected(walker, report)
	if n := len(res.Redetected); n > 0 {
		res.Warnings = append(res.Warnings, fmt.Sprintf("La vérification a relevé %d passage(s) restés en clair, listés ci-dessous : intitulés sans risque, ou oublis à masquer à la main.", n))
	}
	if n := len(report.RegionLeaks); n > 0 {
		where := ""
		if r := regions(report.RegionLeaks); r != "" {
			where = " (" + r + ")"
		}
		res.Warnings = append(res.Warnings, fmt.Sprintf("%d passage(s) à vérifier dans du contenu que l'outil ne réécrit pas%s : intitulés sans risque, ou données à masquer à la main", n, where))
	}
	if set.strategy == anonymizer.Redact {
		err := walker.Walk(func(seg docprocessor.Segment) error {
			if redacted := placeholderRe.ReplaceAllString(seg.Text, "██████"); redacted != seg.Text {
				seg.Replace(redacted)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sr, err := docprocessor.Sanitize(walker, docprocessor.DefaultSanitizePolicy())
	if err != nil {
		return nil, err
	}
	if !sr.OK() {
		res.Warnings = append(res.Warnings, fmt.Sprintf("surfaces non traitées : %v", sr.Unprocessed))
	}
	saver, ok := walker.(docprocessor.Saver)
	if !ok {
		return nil, fmt.Errorf("format non enregistrable")
	}
	if err := saver.SaveTo(ctx, out); err != nil {
		return nil, err
	}
	if visual, err := proc.VerifyOutput(ctx, walker, out, session); err == nil && len(visual) > 0 {
		res.Warnings = append(res.Warnings, fmt.Sprintf("%d élément(s) encore lisible(s) dans le document produit", len(visual)))
	}
	return res, nil
}

// readParagraphs has rec read the original text of each paragraph, in
// document order, as one document.
func readParagraphs(ctx context.Context, rec *recognizer.Recognizer, walker docprocessor.Walker) error {
	var paragraphs []string
	seen := map[string]bool{}
	if err := walker.Walk(func(seg docprocessor.Segment) error {
		if !seen[seg.Text] && strings.TrimSpace(seg.Text) != "" {
			seen[seg.Text] = true
			paragraphs = append(paragraphs, seg.Text)
		}
		return nil
	}); err != nil {
		return err
	}
	return read(ctx, rec, paragraphs)
}

// rowWalker is a walker whose text sits in tables: go-anon's XLSX walker,
// which gives each sheet's rows, each text at its column's index.
type rowWalker interface {
	Rows(func(sheet int, cells []string) error) error
}

// readRows has rec read a spreadsheet as processCSV reads a CSV file: each
// cell as a line « column : value », the first row of a sheet naming the
// columns when it looks like a header, a batch of rows at a time. It
// returns, for each cell's text, the passages found in it: go-anon gives
// the anonymizer each text alone, once, a shared string standing for
// every cell that holds it. A text found in several cells gets the
// passages of all, a header cell none.
func readRows(ctx context.Context, rec *recognizer.Recognizer, rows rowWalker) (map[string][]recognizer.Found, error) {
	type line struct {
		text, value string
		at          int
	}
	preset := map[string][]recognizer.Found{}
	// The lines already read, in an earlier batch: their passages are in
	// preset under their value. known holds up to maxCached lines, as
	// processCSV's cache; preset holds one entry per distinct value, which
	// the walker already holds in memory, and is not bounded. A value read
	// under several headers gets the passages of all, as a shared string
	// stands for all its cells.
	known := map[string]bool{}
	var batch []line
	var paragraphs []string
	size := 0
	var found []recognizer.Found
	saved := rec.OnFound
	rec.OnFound = func(_ string, f []recognizer.Found) { found = f }
	defer func() { rec.OnFound = saved }()
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		if err := read(ctx, rec, paragraphs); err != nil {
			return err
		}
		for _, l := range batch {
			found = nil
			if _, err := rec.Recognize(ctx, l.text); err != nil {
				return err
			}
			// The passages of the line, cut to the value: the column
			// name is only there for context.
			for _, f := range found {
				s, e := max(f.Start, l.at)-l.at, f.End-l.at
				if s >= e || strings.TrimSpace(l.value[s:e]) == "" {
					continue
				}
				f.Start, f.End, f.Text = s, e, l.value[s:e]
				preset[l.value] = addFound(preset[l.value], f)
			}
			if _, ok := preset[l.value]; !ok {
				preset[l.value] = nil
			}
		}
		batch, paragraphs, size = batch[:0], paragraphs[:0], 0
		return nil
	}

	var labels []string
	var pending []string // a sheet's first row, until the second tells whether it is a header
	current, rowsSeen := -1, 0
	add := func(cells []string) error {
		for j, v := range cells {
			if strings.TrimSpace(v) == "" {
				continue
			}
			// An e-mail address or a phone number in full: the model,
			// which would mask it as well, does not read it.
			if f, ok := identifier(v, 0); ok {
				preset[v] = addFound(preset[v], f[0])
				continue
			}
			prefix := ""
			if j < len(labels) && strings.TrimSpace(labels[j]) != "" {
				prefix = strings.TrimSpace(labels[j]) + " : "
			}
			if known[prefix+v] {
				continue
			}
			if len(known) < maxCached {
				known[prefix+v] = true
			}
			batch = append(batch, line{text: prefix + v, value: v, at: len(prefix)})
			paragraphs = append(paragraphs, prefix+v)
			size += len(prefix) + len(v)
		}
		paragraphs = append(paragraphs, "") // a blank line between rows
		if size >= csvParts*csvPartBytes {
			return flush()
		}
		return nil
	}
	err := rows.Rows(func(sheet int, cells []string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if sheet != current {
			// The single row of the sheet left is data: labels, reset when
			// that sheet began, are still nil, but say it here.
			last := pending
			current, rowsSeen, labels, pending = sheet, 0, nil, nil
			if last != nil {
				if err := add(last); err != nil {
					return err
				}
			}
		}
		if strings.TrimSpace(strings.Join(cells, "")) == "" {
			return nil
		}
		rowsSeen++
		switch rowsSeen {
		case 1:
			pending = append([]string(nil), cells...)
			return nil
		case 2:
			if pkgcsv.LooksLikeHeader(pending, cells) {
				// The header stays readable, as in a CSV file, unless
				// its text is masked in another cell.
				labels = pending
				for _, v := range labels {
					if _, ok := preset[v]; !ok && strings.TrimSpace(v) != "" {
						preset[v] = nil
					}
				}
			} else if err := add(pending); err != nil {
				return err
			}
			pending = nil
		}
		return add(cells)
	})
	if err != nil {
		return nil, err
	}
	if pending != nil {
		if err := add(pending); err != nil {
			return nil, err
		}
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return preset, nil
}

// addFound adds f to the passages of a text unless it overlaps one of
// them: the anonymizer replaces passages that do not overlap.
func addFound(list []recognizer.Found, f recognizer.Found) []recognizer.Found {
	for _, g := range list {
		if f.Start < g.End && g.Start < f.End {
			return list
		}
	}
	return append(list, f)
}

// redetected reads, in the pseudonymized document, the passages go-anon's
// verification found outside the replacements: per paragraph, and in the
// document recomposed with spaces, as the verification builds it. The
// placeholders in their context show as blocks.
func redetected(walker docprocessor.Walker, report *docprocessor.Report) []element {
	var outputs []string
	walker.Walk(func(seg docprocessor.Segment) error {
		outputs = append(outputs, seg.Text)
		return nil
	})
	joined := strings.Join(outputs, " ")
	var out []element
	seen := map[string]bool{}
	add := func(text string, start, end int) {
		if start < 0 || end > len(text) || start >= end {
			return
		}
		passage := strings.TrimSpace(text[start:end])
		if passage == "" || seen[passage] {
			return
		}
		seen[passage] = true
		blocks := func(s string) string { return placeholderRe.ReplaceAllString(s, "██") }
		out = append(out, element{Type: "", Text: passage,
			Before: around(blocks(text[:start]), true), After: around(blocks(text[end:]), false)})
	}
	for _, l := range report.Leaks {
		if l.Segment < len(outputs) {
			add(outputs[l.Segment], l.Start, l.End)
		}
	}
	for _, l := range report.DocumentLeaks {
		add(joined, l.Start, l.End)
	}
	return out
}

// regions names, once each, the parts of the document where entities
// were found that go-anon cannot rewrite: a spreadsheet's sheet names or
// formulas, for instance. The labels never carry content.
func regions(leaks []docprocessor.RegionLeak) string {
	const shown = 5
	var names []string
	seen := map[string]bool{}
	for _, l := range leaks {
		if l.Region != "" && !seen[l.Region] {
			seen[l.Region] = true
			names = append(names, l.Region)
		}
	}
	if len(names) > shown {
		return strings.Join(names[:shown], ", ") + fmt.Sprintf(" et %d autre(s)", len(names)-shown)
	}
	return strings.Join(names, ", ")
}

// origin is what the model said of a passage it masked.
type origin struct {
	sensitive  string
	confidence float64
}

// placeholderRe matches go-anon's placeholders, ⟦TYPE_N_nonce⟧.
var placeholderRe = regexp.MustCompile(`⟦([A-Z][A-Z0-9_]*?)_\d+_[0-9a-f]+⟧`)

// elements lists the replaced passages from go-anon's mapping, in the
// order they first appear, with their count and context. It reads the
// placeholders in the paragraphs go-anon produced: a passage is counted
// where it was replaced, not wherever its text occurs, inside a word for
// instance. The context shows the original text around it.
func elements(mapping map[string]string, outputs []string, origins map[string]origin) []element {
	type found struct {
		el       element
		para, at int
	}
	restore := func(s string) string {
		return placeholderRe.ReplaceAllStringFunc(s, func(p string) string {
			if o, ok := mapping[p]; ok {
				return o
			}
			return p
		})
	}
	var list []found
	for placeholder, original := range mapping {
		m := placeholderRe.FindStringSubmatch(placeholder)
		if m == nil || original == "" {
			continue
		}
		o := origins[original]
		f := found{el: element{Type: m[1], Text: strings.TrimSpace(original), Sensitive: o.sensitive, Confidence: o.confidence}, para: len(outputs)}
		for i, p := range outputs {
			n := strings.Count(p, placeholder)
			if n == 0 {
				continue
			}
			if f.el.Count == 0 {
				at := strings.Index(p, placeholder)
				f.para, f.at = i, at
				f.el.Before, f.el.After = around(restore(p[:at]), true), around(restore(p[at+len(placeholder):]), false)
			}
			f.el.Count += n
		}
		list = append(list, f)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].para != list[j].para {
			return list[i].para < list[j].para
		}
		return list[i].at < list[j].at
	})
	out := make([]element, len(list))
	for i, f := range list {
		out[i] = f.el
	}
	return out
}

// around returns up to 60 characters of context next to a passage, on
// its line.
func around(s string, before bool) string {
	const n = 60
	if before {
		if i := strings.LastIndexByte(s, '\n'); i >= 0 {
			s = s[i+1:]
		}
		// The last n characters, read from the end: the text before a
		// passage can be the whole document.
		i := len(s)
		for k := 0; k < n && i > 0; k++ {
			_, size := utf8.DecodeLastRuneInString(s[:i])
			i -= size
		}
		return s[i:]
	}
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	i := 0
	for k := 0; k < n && i < len(s); k++ {
		_, size := utf8.DecodeRuneInString(s[i:])
		i += size
	}
	return s[:i]
}
