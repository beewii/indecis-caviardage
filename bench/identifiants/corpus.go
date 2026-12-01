package main

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/bornholm/go-anon/pkg/checksum"
	"github.com/bornholm/go-anon/pkg/ner"
)

// The three groups of the corpus.
const (
	groupCovered   = "covered"   // go-anon recognizes the type by its form
	groupLabeled   = "labeled"   // go-anon recognizes the type by the label before it
	groupLookalike = "lookalike" // not an identifier, but shaped like one
)

// A form is one way of writing a kind of value. With contexts, the form
// is only written in these (a secret in a configuration file); otherwise
// in the common ones.
type form struct {
	name     string
	gen      func(r *rand.Rand) string
	contexts []line
	// label and phrase replace the kind's, for a form with a name of its
	// own: nobody writes an RPPS number without saying it is one.
	label, phrase string
}

// A kind is a type of value: its group, the types go-anon's expressions
// should give it, the label and the noun phrase it is written with.
type kind struct {
	name   string
	group  string
	types  []ner.EntityType
	label  string
	phrase string
	forms  []form
}

// A line is the text around a value: {v} is the value, {L} the label,
// {p} the noun phrase.
type line struct{ name, text string }

var contexts = []line{
	{"champ de formulaire", "{L} : {v}"},
	{"dans une phrase", "Nous avons bien noté {p} {v} et mis le dossier à jour."},
	{"en fin de phrase", "Le dossier mentionne {p} {v}."},
	{"entre parenthèses", "Le service a été prévenu ({L} {v}) ce matin."},
	{"collé au libellé", "{L}:{v}"},
	{"seul sur la ligne", "{v}"},
	{"ligne de CSV", "12;{v};en cours"},
	{"tableau, tabulations", "Dossier 12\t{v}\tà traiter"},
	{"colonnes séparées par une espace", "12 {v} 2024 validé"},
}

const (
	digits = "0123456789"
	upper  = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	lower  = "abcdefghijklmnopqrstuvwxyz"
	alnum  = digits + upper + lower
)

func str(r *rand.Rand, alphabet string, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = alphabet[r.Intn(len(alphabet))]
	}
	return string(b)
}

func pick(r *rand.Rand, list ...string) string { return list[r.Intn(len(list))] }

// group cuts s into groups of the given sizes, joined by sep; a size of 0
// takes the rest.
func group(s, sep string, sizes ...int) string {
	var parts []string
	for _, n := range sizes {
		if n == 0 || n > len(s) {
			n = len(s)
		}
		parts = append(parts, s[:n])
		s = s[n:]
	}
	if s != "" {
		parts = append(parts, s)
	}
	return strings.Join(parts, sep)
}

func by4(s, sep string) string {
	var parts []string
	for len(s) > 4 {
		parts, s = append(parts, s[:4]), s[4:]
	}
	return strings.Join(append(parts, s), sep)
}

func luhnDigit(body string) string {
	sum, double := 0, true
	for i := len(body) - 1; i >= 0; i-- {
		d := int(body[i] - '0')
		if double {
			if d *= 2; d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return fmt.Sprint((10 - sum%10) % 10)
}

func mod97(s string) int {
	rem := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			rem = (rem*100 + int(c-'A') + 10) % 97
		} else {
			rem = (rem*10 + int(c-'0')) % 97
		}
	}
	return rem
}

func siren(r *rand.Rand) string {
	body := str(r, "123456789", 1) + str(r, digits, 7)
	s := body + luhnDigit(body)
	if !checksum.SIREN(s) {
		panic("invalid SIREN " + s)
	}
	return s
}

func siret(r *rand.Rand) string {
	for {
		body := siren(r) + "000" + str(r, digits, 1)
		if s := body + luhnDigit(body); checksum.SIRET(s) {
			return s
		}
	}
}

// ibanFormats gives the BBAN of a country: n digits, a letters.
var ibanFormats = map[string]string{
	"FR": "n23", "MC": "n23", "DE": "n18", "BE": "n12", "ES": "n20", "IT": "a1n22",
	"LU": "n16", "CH": "n17", "GB": "a4n14", "NL": "a4n10",
}

func iban(r *rand.Rand, country string) string {
	var bban strings.Builder
	f := ibanFormats[country]
	for i := 0; i < len(f); {
		j := i + 1
		for j < len(f) && f[j] >= '0' && f[j] <= '9' {
			j++
		}
		var n int
		fmt.Sscan(f[i+1:j], &n)
		if f[i] == 'a' {
			bban.WriteString(str(r, upper, n))
		} else {
			bban.WriteString(str(r, digits, n))
		}
		i = j
	}
	s := fmt.Sprintf("%s%02d%s", country, 98-mod97(bban.String()+country+"00"), bban.String())
	if !checksum.IBAN(s) {
		panic("invalid IBAN " + s)
	}
	return s
}

func foreignIBAN(r *rand.Rand) string {
	return iban(r, pick(r, "DE", "BE", "ES", "IT", "LU", "CH", "GB", "NL", "MC"))
}

func nir(r *rand.Rand) string {
	body := fmt.Sprintf("%s%02d%02d%02d%03d%03d", pick(r, "1", "2"), r.Intn(100), 1+r.Intn(12), 1+r.Intn(95), 1+r.Intn(900), 1+r.Intn(900))
	var n int64
	fmt.Sscan(body, &n)
	s := fmt.Sprintf("%s%02d", body, 97-n%97)
	if !checksum.NIR(s) {
		panic("invalid NIR " + s)
	}
	return s
}

var (
	firstNames = []string{"claire", "julien", "nadia", "thomas", "sophie", "karim", "helene", "antoine", "ines", "mathieu"}
	lastNames  = []string{"lemoine", "bertrand", "ferrand", "marchand", "roussel", "benali", "garnier", "perrin", "dumas", "colin"}
	domains    = []string{"gmail.com", "orange.fr", "laposte.net", "cabinet-lemoine.fr", "ch-valdesaone.fr", "avocats-dijon.fr", "wanadoo.fr", "outlook.com"}
)

func mailbox(r *rand.Rand) (first, last, domain string) {
	return pick(r, firstNames...), pick(r, lastNames...), pick(r, domains...)
}

func mobile(r *rand.Rand) string { return pick(r, "06", "07") + str(r, digits, 8) }
func landline(r *rand.Rand) string {
	return pick(r, "01", "02", "03", "04", "05", "09") + str(r, digits, 8)
}

func ipv4(r *rand.Rand) string {
	return fmt.Sprintf("%d.%d.%d.%d", 1+r.Intn(223), r.Intn(256), r.Intn(256), 1+r.Intn(254))
}

func hex4(r *rand.Rand) string { return fmt.Sprintf("%x", 1+r.Intn(0xffff)) }

func ipv6Full(r *rand.Rand) string {
	parts := []string{"2001", "0db8"}
	for len(parts) < 8 {
		parts = append(parts, fmt.Sprintf("%04x", r.Intn(0x10000)))
	}
	return strings.Join(parts, ":")
}

func ipv6Short(r *rand.Rand) string { return "2001:db8:" + hex4(r) + "::" + hex4(r) }

const b64url = alnum + "-_"

func jwt(r *rand.Rand) string {
	return "eyJ" + str(r, b64url, 33) + ".eyJ" + str(r, b64url, 60) + "." + str(r, b64url, 43)
}

func password(r *rand.Rand) string { return str(r, alnum+"!#%*+-_", 12+r.Intn(8)) }

// Secrets written where a configuration holds them.
var (
	ctxEnv = []line{
		{"fichier .env", "DB_PASSWORD={v}"},
		{"fichier .env, export", "export API_TOKEN={v}"},
	}
	ctxNested = []line{
		{"YAML indenté", "  password: {v}"},
		{"JSON", `"password": "{v}",`},
		{"URL de connexion", "postgres://app:{v}@db.interne:5432/dossiers"},
	}
	ctxBearer = []line{
		{"en-tête HTTP", "Authorization: Bearer {v}"},
		{"commande curl", `curl -H "Authorization: Bearer {v}" https://api.interne/v1/dossiers`},
	}
)

func corpus() []kind {
	nbsp, nnbsp := " ", " "
	return []kind{
		// Types go-anon recognizes by their form.
		{name: "Courriel", group: groupCovered, types: []ner.EntityType{ner.TypeEMAIL}, label: "Courriel", phrase: "l'adresse", forms: []form{
			{name: "prenom.nom@domaine", gen: func(r *rand.Rand) string { f, l, d := mailbox(r); return f + "." + l + "@" + d }},
			{name: "avec chiffres, tiret, souligné", gen: func(r *rand.Rand) string {
				f, l, d := mailbox(r)
				return f[:1] + "_" + l + "-" + str(r, digits, 2) + "@" + d
			}},
			{name: "avec +étiquette", gen: func(r *rand.Rand) string {
				f, l, d := mailbox(r)
				return f + "." + l + "+dossier" + str(r, digits, 3) + "@" + d
			}},
			{name: "sous-domaine (@sante.gouv.fr)", gen: func(r *rand.Rand) string {
				f, l, _ := mailbox(r)
				return f + "." + l + "@" + pick(r, "sante.gouv.fr", "justice.gouv.fr", "cardiologie.chudijon.fr", "mail.barreau.fr")
			}},
			{name: "tiret après le premier point (@mail.chu-dijon.fr)", gen: func(r *rand.Rand) string {
				f, l, _ := mailbox(r)
				return f + "." + l + "@" + pick(r, "cardiologie.chu-dijon.fr", "mail.ch-valdesaone.fr", "paris.avocats-conseil.fr")
			}},
			{name: "en capitales", gen: func(r *rand.Rand) string { f, l, d := mailbox(r); return strings.ToUpper(f + "." + l + "@" + d) }},
			{name: "extension longue (.avocat, .sante.fr)", gen: func(r *rand.Rand) string {
				f, l, _ := mailbox(r)
				return f + "." + l + "@" + pick(r, "cabinet-"+l+".avocat", "mssante."+l+".sante.fr", l+".notaires.fr")
			}},
			{name: "partie locale accentuée", gen: func(r *rand.Rand) string {
				_, l, d := mailbox(r)
				return pick(r, "rené", "hélène", "françois", "noël") + "." + l + "@" + d
			}},
			{name: "entre chevrons", gen: func(r *rand.Rand) string { f, l, d := mailbox(r); return f + "." + l + "@" + d },
				contexts: []line{{"en-tête de message", "De : Service des admissions <{v}>"}, {"lien mailto", "Écrire à mailto:{v} pour toute question."}}},
			{name: "coupé par un saut de ligne", gen: func(r *rand.Rand) string {
				f, l, _ := mailbox(r)
				return f + "." + l + "@cabinet-\n" + l + "-associes.fr"
			},
				contexts: []line{{"pied de page", "Tél accueil : standard - mél : {v}"}}},
		}},
		{name: "Téléphone", group: groupCovered, types: []ner.EntityType{ner.TypePHONE}, label: "Tél.", phrase: "le numéro", forms: []form{
			{name: "06 12 34 56 78", gen: func(r *rand.Rand) string { return group(mobile(r), " ", 2, 2, 2, 2) }},
			{name: "06.12.34.56.78", gen: func(r *rand.Rand) string { return group(mobile(r), ".", 2, 2, 2, 2) }},
			{name: "06-12-34-56-78", gen: func(r *rand.Rand) string { return group(mobile(r), "-", 2, 2, 2, 2) }},
			{name: "0612345678", gen: mobile},
			{name: "fixe, 01 23 45 67 89", gen: func(r *rand.Rand) string { return group(landline(r), " ", 2, 2, 2, 2) }},
			{name: "espaces insécables", gen: func(r *rand.Rand) string { return group(mobile(r), pick(r, nbsp, nnbsp), 2, 2, 2, 2) }},
			{name: "+33 6 12 34 56 78", gen: func(r *rand.Rand) string { return "+33 " + group(mobile(r)[1:], " ", 1, 2, 2, 2) }},
			{name: "+33612345678", gen: func(r *rand.Rand) string { return "+33" + mobile(r)[1:] }},
			{name: "+33 (0)6 12 34 56 78", gen: func(r *rand.Rand) string { return "+33 (0)" + group(mobile(r)[1:], " ", 1, 2, 2, 2) }},
			{name: "0033 6 12 34 56 78", gen: func(r *rand.Rand) string { return "0033 " + group(mobile(r)[1:], " ", 1, 2, 2, 2) }},
			{name: "numéro vert, 0 800 123 456", gen: func(r *rand.Rand) string {
				return "0 80" + str(r, digits, 1) + " " + str(r, digits, 3) + " " + str(r, digits, 3)
			}},
			{name: "outre-mer, 0262 12 34 56", gen: func(r *rand.Rand) string {
				return pick(r, "0262", "0590", "0596", "0594") + " " + group(str(r, digits, 6), " ", 2, 2)
			}},
			{name: "étranger (+44, +32, +1, +41, +49)", gen: func(r *rand.Rand) string {
				return pick(r,
					"+44 20 "+str(r, digits, 4)+" "+str(r, digits, 4),
					"+32 2 "+str(r, digits, 3)+" "+str(r, digits, 2)+" "+str(r, digits, 2),
					"+1 (212) 555-"+str(r, digits, 4),
					"+41 22 "+str(r, digits, 3)+" "+str(r, digits, 2)+" "+str(r, digits, 2),
					"+49 30 "+str(r, digits, 8))
			}},
		}},
		{name: "IBAN", group: groupCovered, types: []ner.EntityType{ner.TypeIBAN}, label: "IBAN", phrase: "l'IBAN", forms: []form{
			{name: "français, groupes de 4", gen: func(r *rand.Rand) string { return by4(iban(r, "FR"), " ") }},
			{name: "français, sans espace", gen: func(r *rand.Rand) string { return iban(r, "FR") }},
			{name: "français, espaces insécables", gen: func(r *rand.Rand) string { return by4(iban(r, "FR"), nbsp) }},
			{name: "français, en minuscules", gen: func(r *rand.Rand) string { return strings.ToLower(by4(iban(r, "FR"), " ")) }},
			{name: "étranger, groupes de 4", gen: func(r *rand.Rand) string { return by4(foreignIBAN(r), " ") }},
			{name: "étranger, sans espace", gen: foreignIBAN},
		}},
		{name: "SIRET", group: groupCovered, types: []ner.EntityType{ner.TypeSIRET}, label: "SIRET", phrase: "le SIRET", forms: []form{
			{name: "12345678900012", gen: siret},
			{name: "123 456 789 00012", gen: func(r *rand.Rand) string { return group(siret(r), " ", 3, 3, 3) }},
			{name: "123456789 00012", gen: func(r *rand.Rand) string { return group(siret(r), " ", 9) }},
			{name: "espaces insécables", gen: func(r *rand.Rand) string { return group(siret(r), nbsp, 3, 3, 3) }},
		}},
		{name: "SIREN", group: groupCovered, types: []ner.EntityType{ner.TypeSIREN}, label: "SIREN", phrase: "le SIREN", forms: []form{
			{name: "123456789", gen: siren},
			{name: "123 456 789", gen: func(r *rand.Rand) string { return group(siren(r), " ", 3, 3) }},
			{name: "espaces insécables", gen: func(r *rand.Rand) string { return group(siren(r), nbsp, 3, 3) }},
			{name: "après RCS et la ville", gen: func(r *rand.Rand) string { return group(siren(r), " ", 3, 3) },
				contexts: []line{{"mention légale", "SARL au capital de 8 000 € - RCS " + "Dijon B {v}"}}},
		}},
		{name: "Adresse IPv4", group: groupCovered, types: []ner.EntityType{ner.TypeIPV4}, label: "Adresse IP", phrase: "l'adresse IP", forms: []form{
			{name: "192.168.1.10", gen: ipv4},
			{name: "avec port, dans une URL", gen: ipv4, contexts: []line{
				{"hôte et port", "Connexion depuis {v}:8443 refusée."},
				{"URL", "Le poste a ouvert http://{v}/admin à 14 h 02."},
				{"journal", `{v} - - [12/Mar/2026:14:02:11 +0100] "GET /dossiers HTTP/1.1" 200 512`},
			}},
		}},
		{name: "Adresse IPv6", group: groupCovered, types: []ner.EntityType{ner.TypeIPV6}, label: "Adresse IP", phrase: "l'adresse IP", forms: []form{
			{name: "complète", gen: ipv6Full},
			{name: "abrégée (::)", gen: ipv6Short},
			{name: "en capitales", gen: func(r *rand.Rand) string { return strings.ToUpper(ipv6Short(r)) }},
			{name: "entre crochets, avec port", gen: ipv6Short, contexts: []line{{"hôte et port", "Connexion depuis [{v}]:8443 refusée."}}},
		}},
		{name: "Secret", group: groupCovered, types: []ner.EntityType{ner.TypeJWT, ner.TypeAPIKey, ner.TypeSecret}, label: "Clé", phrase: "la clé", forms: []form{
			{name: "JWT", gen: jwt},
			{name: "clé OpenAI (sk-proj-)", gen: func(r *rand.Rand) string { return "sk-proj-" + str(r, alnum, 48) }},
			{name: "clé Anthropic (sk-ant-)", gen: func(r *rand.Rand) string { return "sk-ant-api03-" + str(r, b64url, 86) + "AA" }},
			{name: "clé AWS (AKIA)", gen: func(r *rand.Rand) string { return "AKIA" + str(r, digits+upper, 16) }},
			{name: "jeton GitHub (ghp_)", gen: func(r *rand.Rand) string { return "ghp_" + str(r, alnum, 36) }},
			{name: "jeton GitHub (github_pat_)", gen: func(r *rand.Rand) string { return "github_pat_" + str(r, alnum, 22) + "_" + str(r, alnum, 59) }},
			{name: "jeton Slack (xoxb-)", gen: func(r *rand.Rand) string {
				return "xoxb-" + str(r, digits, 12) + "-" + str(r, digits, 13) + "-" + str(r, alnum, 24)
			}},
			{name: "clé Stripe (sk_live_)", gen: func(r *rand.Rand) string { return "sk_live_" + str(r, alnum, 24) }},
			{name: "clé Google (AIza)", gen: func(r *rand.Rand) string { return "AIza" + str(r, b64url, 35) }},
			{name: "jeton GitLab (glpat-)", gen: func(r *rand.Rand) string { return "glpat-" + str(r, b64url, 20) }},
			{name: "jeton Bearer", gen: func(r *rand.Rand) string { return str(r, alnum, 40) }, contexts: ctxBearer},
			{name: "mot de passe, NOM=valeur en début de ligne", gen: password, contexts: ctxEnv},
			{name: "mot de passe, YAML, JSON, URL", gen: password, contexts: ctxNested},
		}},

		{name: "Numéro de sécurité sociale (NIR)", group: groupCovered, types: []ner.EntityType{ner.TypeNIR}, label: "N° de sécurité sociale", phrase: "le numéro de sécurité sociale", forms: []form{
			{name: "1 85 05 21 231 123 45", gen: func(r *rand.Rand) string { return group(nir(r), " ", 1, 2, 2, 2, 3, 3) }},
			{name: "185052123112345", gen: nir},
			{name: "1850521231123 45", gen: func(r *rand.Rand) string { return group(nir(r), " ", 13) }},
		}},
		{name: "Plaque d'immatriculation", group: groupCovered, types: []ner.EntityType{ner.TypeLicensePlate}, label: "Immatriculation", phrase: "le véhicule immatriculé", forms: []form{
			{name: "AB-123-CD", gen: func(r *rand.Rand) string {
				const letters = "ABCDEFGHJKLMNPQRSTVWXYZ" // a plate has no I, O or U
				return str(r, letters, 2) + "-" + str(r, digits, 3) + "-" + str(r, letters, 2)
			}},
		}},

		// Identifiers go-anon recognizes by their label only: the value
		// alone looks like any date or number.
		{name: "Date de naissance", group: groupLabeled, types: []ner.EntityType{ner.TypeBirthDate}, label: "Né(e) le", phrase: "la date de naissance", forms: []form{
			{name: "12/03/1980", gen: func(r *rand.Rand) string {
				return fmt.Sprintf("%02d/%02d/%d", 1+r.Intn(28), 1+r.Intn(12), 1940+r.Intn(70))
			}},
			{name: "12 mars 1980", gen: func(r *rand.Rand) string {
				return fmt.Sprintf("%d %s %d", 1+r.Intn(28), pick(r, "janvier", "mars", "juin", "septembre", "novembre"), 1940+r.Intn(70))
			}},
			{name: "1980-03-12", gen: func(r *rand.Rand) string {
				return fmt.Sprintf("%d-%02d-%02d", 1940+r.Intn(70), 1+r.Intn(12), 1+r.Intn(28))
			}},
		}},
		{name: "Carte bancaire", group: groupCovered, types: []ner.EntityType{ner.TypeCARD}, label: "Carte n°", phrase: "le numéro de carte", forms: []form{
			{name: "4970 1234 5678 9012", gen: func(r *rand.Rand) string {
				b := pick(r, "4970", "5132", "4533") + str(r, digits, 11)
				return by4(b+luhnDigit(b), " ")
			}},
			{name: "4970123456789012", gen: func(r *rand.Rand) string {
				b := pick(r, "4970", "5132", "4533") + str(r, digits, 11)
				return b + luhnDigit(b)
			}},
		}},
		{name: "Identifiant de santé", group: groupLabeled, types: []ner.EntityType{ner.TypeHealthID}, label: "Identifiant", phrase: "l'identifiant", forms: []form{
			{name: "RPPS, 11 chiffres", label: "RPPS", phrase: "le numéro RPPS", gen: func(r *rand.Rand) string { return "10" + str(r, digits, 9) }},
			{name: "FINESS, 9 chiffres", label: "FINESS", phrase: "le numéro FINESS", gen: func(r *rand.Rand) string { return fmt.Sprintf("%02d0%s", 1+r.Intn(95), str(r, digits, 6)) }},
			{name: "numéro de patient (IPP), 10 chiffres", label: "IPP", phrase: "l'IPP", gen: func(r *rand.Rand) string { return str(r, "123456789", 1) + str(r, digits, 9) }},
		}},
		{name: "Numéro de TVA", group: groupCovered, types: []ner.EntityType{ner.TypeVAT}, label: "TVA", phrase: "le numéro de TVA", forms: []form{
			{name: "FR12123456789", gen: func(r *rand.Rand) string { s := siren(r); return fmt.Sprintf("FR%02d%s", (12+3*mod97(s))%97, s) }},
			{name: "FR 12 123456789", gen: func(r *rand.Rand) string { s := siren(r); return fmt.Sprintf("FR %02d %s", (12+3*mod97(s))%97, s) }},
		}},
		{name: "Pièce et dossier", group: groupLabeled, types: []ner.EntityType{ner.TypeIDDocument, ner.TypeCaseNumber}, label: "N°", phrase: "le numéro", forms: []form{
			{name: "passeport, 12AB34567", label: "Passeport n°", phrase: "le passeport n°", gen: func(r *rand.Rand) string { return str(r, digits, 2) + str(r, upper, 2) + str(r, digits, 5) }},
			{name: "rôle du tribunal, RG 23/01234", gen: func(r *rand.Rand) string { return fmt.Sprintf("%02d/%05d", 18+r.Intn(9), r.Intn(100000)) },
				contexts: []line{
					{"champ de formulaire", "N° RG : {v}"},
					{"dans une phrase", "L'affaire inscrite sous le n° RG {v} est renvoyée à l'audience de mars."},
					{"entre parenthèses", "Le jugement du tribunal judiciaire (RG {v}) a été signifié."},
				}},
		}},

		// Not identifiers: a mask here is a mask too many.
		{name: "Référence chiffrée", group: groupLookalike, label: "Réf.", phrase: "la référence", forms: []form{
			{name: "9 chiffres (gabarit SIREN)", gen: func(r *rand.Rand) string { return str(r, "123456789", 1) + str(r, digits, 8) }},
			{name: "14 chiffres (gabarit SIRET)", gen: func(r *rand.Rand) string { return str(r, "123456789", 1) + str(r, digits, 13) }},
			{name: "10 chiffres commençant par 0 (gabarit téléphone)", gen: func(r *rand.Rand) string { return "0" + str(r, "123456789", 1) + str(r, digits, 8) }},
			{name: "code-barres EAN-13", gen: func(r *rand.Rand) string { return "3" + str(r, digits, 12) }},
			{name: "gabarit IBAN, clé fausse", gen: func(r *rand.Rand) string {
				for {
					if s := "FR" + str(r, digits, 25); !checksum.IBAN(s) {
						return by4(s, " ")
					}
				}
			}},
		}},
		{name: "Date et heure", group: groupLookalike, label: "Le", phrase: "la date", forms: []form{
			{name: "date à points, 03.02.2024", gen: func(r *rand.Rand) string {
				return fmt.Sprintf("%02d.%02d.%d", 1+r.Intn(28), 1+r.Intn(12), 2020+r.Intn(7))
			}},
			{name: "heure, 08:30:15", gen: func(r *rand.Rand) string { return fmt.Sprintf("%02d:%02d:%02d", r.Intn(24), r.Intn(60), r.Intn(60)) }},
		}},
		{name: "Notation technique", group: groupLookalike, label: "Valeur", phrase: "la valeur", forms: []form{
			{name: "version logicielle, 4.12.0.3", gen: func(r *rand.Rand) string {
				return fmt.Sprintf("%d.%d.%d.%d", 1+r.Intn(20), r.Intn(30), r.Intn(10), r.Intn(50))
			}},
			{name: "OID (HL7, DICOM)", gen: func(r *rand.Rand) string {
				return fmt.Sprintf("1.2.250.1.%d.%d.%d", 1+r.Intn(300), 1+r.Intn(9), 1+r.Intn(99))
			}},
			{name: "adresse MAC", gen: func(r *rand.Rand) string {
				return strings.ToUpper(group(fmt.Sprintf("%012x", r.Int63n(1<<48)), ":", 2, 2, 2, 2, 2))
			}},
			{name: "UUID", gen: func(r *rand.Rand) string {
				return group(fmt.Sprintf("%016x%016x", r.Uint64(), r.Uint64()), "-", 8, 4, 4, 4)
			}},
			{name: "code, opérateur ::", gen: func(r *rand.Rand) string {
				return pick(r, "std::cout", "a::before", "Dossier::find", "ActiveRecord::Base", "crate::db::Client")
			}},
		}},
	}
}
