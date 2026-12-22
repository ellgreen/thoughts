// Package themes decides whether two groups of notes are about the same
// thing. It would rather miss a match than make a wrong one.
package themes

import (
	"strings"
	"unicode"
)

const (
	commonWeight = 0.35
	sameScore    = 0.7
	// A word that fills more groups than this in the retros that use it, on
	// average, says little about any one of them. Counting across retros
	// instead would punish a theme for coming back.
	oftenPerRetro = 2
)

// Common words describe how something was, or name what every retro talks
// about, so sharing them is weak evidence.
var common = set(`slow fast late early quick quickly long short bad good great better worse new old more less many few
	big small hard easy broken fix fixed fail failed improve improvement issue problem code team work working process
	time release note test build deploy meeting review plan feature bug ticket customer product support doc change`)

var stop = set(`a an the and or but nor so if then than as at by for from in into of off on onto out over to up down with without
	is are was were be been being am do does did done has have had having will would can could should may might must shall
	i me my we us our ours you your he him his she her it its they them their this that these those there here who what
	when where which why how not no dont doesnt didnt isnt arent wasnt werent cant couldnt wont wouldnt shouldnt hasnt havent
	im ive were weve its thats theres lets all any some each every both one two again still always never ever really very
	too just only also even much lot lots bit keep keeps kept get gets got getting go goes going went come came make makes
	made making let need needs needed want wants more most about after before because during until while last next this
	week weeks sprint sprints day days today yesterday month months thing things stuff way people everyone nobody someone`)

func set(words string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(words) {
		out[w] = true
		out[stem(w)] = true
	}
	return out
}

type words map[string]bool

// Text is a theme reduced to the words that say what it is about.
type Text struct {
	head  words
	notes []words
}

// New reads a group. Without a title, a lone note speaks for itself and
// several notes are about whatever words they share.
func New(title string, notes ...string) Text {
	t := Text{head: tokens(title)}
	for _, n := range notes {
		t.notes = append(t.notes, tokens(n))
	}
	if len(t.head) > 0 || len(t.notes) == 0 {
		return t
	}
	if len(t.notes) == 1 {
		t.head = t.notes[0]
		return t
	}
	seen := map[string]int{}
	for _, n := range t.notes {
		for w := range n {
			seen[w]++
		}
	}
	for w, n := range seen {
		if n > 1 {
			t.head[w] = true
		}
	}
	return t
}

func (t Text) all() words {
	out := words{}
	for w := range t.head {
		out[w] = true
	}
	for _, n := range t.notes {
		for w := range n {
			out[w] = true
		}
	}
	return out
}

// Matcher weighs words by how a team uses them.
type Matcher struct {
	often words
}

// NewMatcher takes the groups of each of a team's retros.
func NewMatcher(retros [][]Text) Matcher {
	groups, used := map[string]int{}, map[string]int{}
	for _, texts := range retros {
		here := words{}
		for _, t := range texts {
			for w := range t.all() {
				groups[w]++
				here[w] = true
			}
		}
		for w := range here {
			used[w]++
		}
	}
	m := Matcher{often: words{}}
	for w, n := range groups {
		if n > oftenPerRetro*used[w] {
			m.often[w] = true
		}
	}
	return m
}

func (m Matcher) weight(w string) float64 {
	if common[w] || m.often[w] {
		return commonWeight
	}
	return 1
}

func (m Matcher) compare(a, b words) (score float64, shared, telling int) {
	var both, total float64
	for w := range a {
		total += m.weight(w)
		if b[w] {
			both += m.weight(w)
			shared++
			if m.weight(w) == 1 {
				telling++
			}
		}
	}
	for w := range b {
		total += m.weight(w)
	}
	if total == 0 {
		return 0, 0, 0
	}
	return 2 * both / total, shared, telling
}

func (m Matcher) same(a, b words) bool {
	score, shared, telling := m.compare(a, b)
	switch shared {
	case 0:
		return false
	case len(a):
		if len(a) == len(b) {
			return shared > 1 || telling > 0
		}
	}
	if shared < 2 || telling == 0 {
		return false
	}
	return score >= sameScore || shared == min(len(a), len(b))
}

// Same is whether two groups are about the same thing. Titles that only
// half agree need their notes to agree as well.
func (m Matcher) Same(a, b Text) bool {
	if m.same(a.head, b.head) {
		return true
	}
	score, _, telling := m.compare(a.head, b.head)
	if telling == 0 || score < 0.5 {
		return false
	}
	_, _, inNotes := m.compare(a.all(), b.all())
	return inNotes >= telling+2
}

// About is whether an action was plainly about a group.
func (m Matcher) About(action string, t Text) bool {
	a := tokens(action)
	if m.same(a, t.head) {
		return true
	}
	for _, n := range t.notes {
		if m.same(a, n) {
			return true
		}
	}
	return false
}

func tokens(s string) words {
	s = strings.NewReplacer("'", "", "’", "").Replace(strings.ToLower(s))
	out := words{}
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r) }) {
		if stop[w] || len(w) < 2 {
			continue
		}
		out[stem(w)] = true
	}
	return out
}

// stem takes off the endings that differ between two people saying the same
// thing: alerts, alerting and alerted; pairing and paired.
func stem(w string) string {
	n := len(w)
	switch {
	case n > 4 && strings.HasSuffix(w, "ies"):
		return w[:n-3] + "y"
	case n > 4 && (strings.HasSuffix(w, "ches") || strings.HasSuffix(w, "shes") || strings.HasSuffix(w, "sses") || strings.HasSuffix(w, "xes")):
		w = w[:n-2]
	case n > 3 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") && !strings.HasSuffix(w, "us") && !strings.HasSuffix(w, "is"):
		w = w[:n-1]
	}
	for _, end := range []string{"ing", "ed"} {
		if base, ok := strings.CutSuffix(w, end); ok && len(base) >= 3 && strings.ContainsAny(base, "aeiouy") {
			w = base
			if k := len(w); k > 3 && w[k-1] == w[k-2] && !strings.ContainsRune("lsz", rune(w[k-1])) {
				w = w[:k-1]
			}
			break
		}
	}
	if len(w) > 4 {
		w = strings.TrimSuffix(w, "e")
	}
	return w
}
