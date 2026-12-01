package main

import (
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
)

// tally counts the samples of a row of the report.
type tally struct {
	n            int
	regex        [3]int // by cover
	regexTyped   int
	model        map[float64]*[3]int
	regexTypes   map[string]int
	missed       []string // lines the expressions left readable, in part or whole
	missedByBias map[float64][]string
}

func newTally() *tally {
	return &tally{model: map[float64]*[3]int{}, regexTypes: map[string]int{}, missedByBias: map[float64][]string{}}
}

func (t *tally) add(s *sample) {
	t.n++
	t.regex[s.regex.cover]++
	if s.regex.typed {
		t.regexTyped++
	}
	for _, ty := range s.regex.types {
		t.regexTypes[ty]++
	}
	if s.regex.cover != full {
		t.missed = append(t.missed, s.text+"\x00"+s.regex.shown)
	}
	for bias, r := range s.model {
		if t.model[bias] == nil {
			t.model[bias] = &[3]int{}
		}
		t.model[bias][r.cover]++
		if r.cover != full {
			t.missedByBias[bias] = append(t.missedByBias[bias], s.text+"\x00"+r.shown)
		}
	}
}

func pct(n, total int) string {
	if total == 0 {
		return "-"
	}
	p := 100 * float64(n) / float64(total)
	if n != total && p > 99.9 {
		p = 99.9
	}
	if n != 0 && p < 0.1 {
		p = 0.1
	}
	return strings.Replace(fmt.Sprintf("%.1f %%", p), ".", ",", 1)
}

func code(s string) string {
	return "`" + strings.NewReplacer("\n", "⏎", "\t", "⇥", "`", "'", "|", "¦").Replace(s) + "`"
}

// example shows a line and what came out of it.
func example(pair string) string {
	text, shown, _ := strings.Cut(pair, "\x00")
	return code(text) + " donne " + code(shown)
}

func cell(s string) string { return strings.ReplaceAll(s, "|", "¦") }

func report(w io.Writer, kinds []kind, samples []*sample, biases []float64, seed int64, per, lines int, modelDir string) {
	byKind, byForm, byCtx := map[string]*tally{}, map[string]*tally{}, map[string]*tally{}
	groups := map[string]*tally{}
	get := func(m map[string]*tally, key string) *tally {
		if m[key] == nil {
			m[key] = newTally()
		}
		return m[key]
	}
	for _, s := range samples {
		get(byKind, s.kind.name).add(s)
		get(byForm, s.kind.name+"\x00"+s.form).add(s)
		get(groups, s.kind.group).add(s)
		get(byCtx, s.kind.group+"\x00"+s.ctx).add(s)
	}

	p := func(format string, args ...any) { fmt.Fprintf(w, format+"\n", args...) }
	modelHead, modelRule := "", ""
	for _, b := range biases {
		modelHead += fmt.Sprintf(" Avec le modèle, prudence %g |", b)
		modelRule += " ---: |"
	}
	modelCells := func(t *tally) string {
		var sb strings.Builder
		for _, b := range biases {
			fmt.Fprintf(&sb, " %s |", pct(t.model[b][full], t.n))
		}
		return sb.String()
	}

	p("# Mesure du masquage des identifiants structurés")
	p("")
	p("Ce rapport est produit par `make bench-identifiants`. Il ne se modifie pas à la main.")
	p("")
	p("Un identifiant structuré se reconnaît à sa forme : une adresse électronique, un numéro de téléphone, un IBAN. La mesure écrit %d valeurs fictives, chacune dans une ligne de texte, et compte celles qui sortent masquées en entier. Une valeur dont une seule lettre ou un seul chiffre reste lisible compte comme non masquée. Les espaces et la ponctuation ne comptent pas.", len(samples))
	p("")
	p("Chaque valeur est lue deux fois.")
	p("")
	p("- **Expressions seules** : les expressions régulières et les clés de contrôle de go-anon, sans modèle. C'est ce qui protège ces identifiants quand le moteur de détection est le CRF, le réglage par défaut du plugin de Xolo, pour autant qu'il emploie cette version de go-anon.")
	if len(biases) > 0 {
		p("- **Avec le modèle** : le modèle de masquage puis les mêmes expressions, comme les applique indecis-caviardage et le moteur `indecis` de Xolo. Les lignes sont mêlées en documents de %d lignes, que le modèle lit d'un bloc.", lines)
	}
	p("")
	p("| | |")
	p("| --- | --- |")
	p("| go-anon | %s |", version("github.com/bornholm/go-anon"))
	if len(biases) > 0 {
		p("| indecis-ner | %s |", version("github.com/bornholm/indecis-ner"))
		p("| Modèle | `%s`, int8 |", filepath.Base(modelDir))
	}
	p("| Tirage | graine %d, %d valeurs par forme et par ligne |", seed, per)
	p("")

	p("## Types que go-anon reconnaît par leur forme")
	p("")
	p("| Type | Valeurs | Expressions seules |%s", modelHead)
	p("| --- | ---: | ---: |%s", modelRule)
	for _, k := range kinds {
		if k.group != groupCovered {
			continue
		}
		t := byKind[k.name]
		p("| %s | %d | %s |%s", k.name, t.n, pct(t.regex[full], t.n), modelCells(t))
	}
	t := groups[groupCovered]
	p("| **Ensemble** | %d | %s |%s", t.n, pct(t.regex[full], t.n), modelCells(t))
	p("")
	p("Sur les %d valeurs masquées en entier par les expressions, %d portent le type attendu.", t.regex[full], t.regexTyped)
	p("")

	p("### Par forme d'écriture")
	p("")
	p("| Type | Forme | Valeurs | Expressions seules | En partie |%s", modelHead)
	p("| --- | --- | ---: | ---: | ---: |%s", modelRule)
	forms := func(group string) {
		for _, k := range kinds {
			if k.group != group {
				continue
			}
			for _, f := range k.forms {
				t := byForm[k.name+"\x00"+f.name]
				p("| %s | %s | %d | %s | %s |%s", k.name, cell(f.name), t.n, pct(t.regex[full], t.n), pct(t.regex[partial], t.n), modelCells(t))
			}
		}
	}
	forms(groupCovered)
	p("")
	p("« En partie » compte les valeurs dont les expressions masquent un morceau et laissent le reste lisible.")
	p("")

	// Only the lines every form is written in: one of a single form's
	// would compare that form, not the line.
	perLine := func(group string) {
		p("| Ligne | Valeurs | Expressions seules |%s", modelHead)
		p("| --- | ---: | ---: |%s", modelRule)
		for _, c := range contexts {
			if t := byCtx[group+"\x00"+c.name]; t != nil {
				p("| %s | %d | %s |%s", c.name, t.n, pct(t.regex[full], t.n), modelCells(t))
			}
		}
		p("")
	}
	missed := func(group string) {
		for _, k := range kinds {
			if k.group != group {
				continue
			}
			for _, f := range k.forms {
				t := byForm[k.name+"\x00"+f.name]
				if len(t.missed) > 0 {
					p("- %s, %s (%d sur %d) : %s", k.name, f.name, len(t.missed), t.n, example(t.missed[0]))
				}
			}
		}
		p("")
	}

	p("### Par ligne d'écriture")
	p("")
	perLine(groupCovered)
	p("### Ce que les expressions laissent lisible")
	p("")
	p("Un exemple par forme que les expressions ne masquent pas toujours en entier.")
	p("")
	missed(groupCovered)

	if len(biases) > 0 {
		last := biases[len(biases)-1]
		p("### Ce qui reste lisible avec le modèle")
		p("")
		p("Un exemple par forme que le modèle et les expressions ne masquent pas toujours en entier, à prudence %g.", last)
		p("")
		for _, k := range kinds {
			if k.group != groupCovered {
				continue
			}
			for _, f := range k.forms {
				t := byForm[k.name+"\x00"+f.name]
				if m := t.missedByBias[last]; len(m) > 0 {
					p("- %s, %s (%d sur %d) : %s", k.name, f.name, len(m), t.n, example(m[0]))
				}
			}
		}
		p("")
	}

	p("## Identifiants reconnus à leur libellé")
	p("")
	p("Une date de naissance, un numéro RPPS ou un numéro de passeport ont la forme de n'importe quelle date ou de n'importe quel numéro. go-anon ne les reconnaît qu'annoncés par leur libellé (« né le », « RPPS », « Passeport n° »). Sans libellé sur la ligne, ils restent au modèle.")
	p("")
	p("| Type | Forme | Valeurs | Expressions seules | En partie |%s", modelHead)
	p("| --- | --- | ---: | ---: | ---: |%s", modelRule)
	forms(groupLabeled)
	t = groups[groupLabeled]
	p("| **Ensemble** | | %d | %s | %s |%s", t.n, pct(t.regex[full], t.n), pct(t.regex[partial], t.n), modelCells(t))
	p("")
	p("### Par ligne d'écriture")
	p("")
	perLine(groupLabeled)
	p("### Ce que les expressions laissent lisible")
	p("")
	missed(groupLabeled)
	if len(biases) > 0 {
		last := biases[len(biases)-1]
		p("Un exemple par forme que le modèle laisse lisible, en entier ou en partie, à prudence %g.", last)
		p("")
		for _, k := range kinds {
			if k.group != groupLabeled {
				continue
			}
			for _, f := range k.forms {
				t := byForm[k.name+"\x00"+f.name]
				if m := t.missedByBias[last]; len(m) > 0 {
					p("- %s, %s (%d sur %d) : %s", k.name, f.name, len(m), t.n, example(m[0]))
				}
			}
		}
		p("")
	}

	p("## Faux positifs : ce qui ressemble à un identifiant")
	p("")
	p("Ces valeurs ne désignent personne. La colonne donne la part de celles que les expressions masquent, en entier ou en partie, et le type qu'elles leur donnent.")
	p("")
	head, rule := "", ""
	for _, b := range biases {
		head += fmt.Sprintf(" Masquées avec le modèle, prudence %g |", b)
		rule += " ---: |"
	}
	p("| Valeur | Forme | Valeurs | Masquées par les expressions | Prises pour |%s", head)
	p("| --- | --- | ---: | ---: | --- |%s", rule)
	for _, k := range kinds {
		if k.group != groupLookalike {
			continue
		}
		for _, f := range k.forms {
			t := byForm[k.name+"\x00"+f.name]
			var types []string
			for ty := range t.regexTypes {
				types = append(types, ty)
			}
			sort.Strings(types)
			var sb strings.Builder
			for _, b := range biases {
				fmt.Fprintf(&sb, " %s |", pct(t.n-t.model[b][none], t.n))
			}
			p("| %s | %s | %d | %s | %s |%s", k.name, cell(f.name), t.n, pct(t.n-t.regex[none], t.n), strings.Join(types, ", "), sb.String())
		}
	}
	t = groups[groupLookalike]
	var sb strings.Builder
	for _, b := range biases {
		fmt.Fprintf(&sb, " %s |", pct(t.n-t.model[b][none], t.n))
	}
	p("| **Ensemble** | | %d | %s | |%s", t.n, pct(t.n-t.regex[none], t.n), sb.String())
	p("")

	p("## Limites de la mesure")
	p("")
	p("- Les valeurs sont fictives et tirées au hasard, avec des clés de contrôle valides. Les formes d'écriture ont été choisies par l'auteur de la mesure, qui connaissait les expressions : elles ne reflètent pas la fréquence de chaque forme dans de vrais documents.")
	p("- Une ligne ne porte qu'une valeur. La mesure ne dit rien d'un document où un identifiant est coupé par la mise en page, ou d'un PDF dont l'extraction du texte sépare les chiffres.")
	p("- Le modèle lit des lignes sans rapport entre elles. Dans un vrai document, le contexte l'aide ou le gêne autrement.")
	p("- Avec le modèle, la colonne compte ce qui est masqué, pas ce qui l'est à raison : le dernier tableau montre qu'il masque aussi presque tout ce qui ressemble à un numéro.")
}
