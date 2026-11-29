// Package words turns short lines of text into the words of a cloud. It is
// pure: it must never import the database or Fiber.
package words

import (
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// MaxWords is the most words a cloud holds.
	MaxWords = 100
	// rareWords is how many of those, when there are more than MaxWords, are
	// drawn at random from the less frequent ones, so they get seen too.
	rareWords = 30
	// Sizes is the number of text sizes, 1 (smallest) to Sizes.
	Sizes = 5
	// curve shapes how counts become sizes (1 would be a straight line).
	curve = 0.7
)

// Word is one word of a cloud. Key identifies it (see Matching), Label is how
// it's shown. How often it came up is only exposed as a size, never a number.
type Word struct {
	Key   string
	Label string
	Size  int
}

// filler is the words that say nothing on their own. Entries are lowercase with
// straight apostrophes; "'s" endings are already stripped before the lookup.
var filler = toSet(`a about above after again against all almost also am an and any are aren't around as at
be because been before being below between both but by can can't cannot could couldn't
did didn't do does doesn't doing don't down during each even ever every few for from further
get gets getting go goes going gone got had hadn't has hasn't have haven't having he he'd he'll her here
hers herself him himself his how i i'd i'll i'm i've if in into is isn't it it'll its itself
just let me might more most much mustn't my myself no nor not now of off on once only or other ought our
ours ourselves out over own really same shan't she she'd she'll should shouldn't so some still such
than that the their theirs them themselves then there these they they'd they'll they're they've this
those through to too under until up us very was wasn't we we'd we'll we're we've were weren't what when
where which while who whom why will with won't would wouldn't you you'd you'll you're you've your yours
yourself yourselves able am being lot lots thing things today tonight day
something someone anything everything make made
along well come comes coming
thank thanks thankful grateful gratitude glad appreciate appreciated`)

func toSet(s string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.Fields(s) {
		set[w] = true
	}
	return set
}

type token struct {
	text string
	// first marks the text's opening word, whose capital says nothing about it.
	first bool
}

// tokens splits text into words as written, minus filler and possessive endings.
func tokens(text string) []token {
	text = strings.ReplaceAll(text, "’", "'")
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r) || r == '\'')
	})
	var out []token
	for i, f := range fields {
		f = strings.Trim(f, "'")
		if lower := strings.ToLower(f); strings.HasSuffix(lower, "'s") {
			f = f[:len(f)-2]
		}
		if utf8.RuneCountInString(f) < 2 || strings.IndexFunc(f, unicode.IsLetter) < 0 || filler[strings.ToLower(f)] {
			continue
		}
		out = append(out, token{text: f, first: i == 0})
	}
	return out
}

type tally struct {
	count int
	// capitalized is how the word was written with capitals mid-text (a name,
	// say), and is how it's shown unless it was also written all lowercase.
	capitalized string
	lower       bool
}

func (t *tally) label(key string) string {
	if t.lower || t.capitalized == "" {
		return key
	}
	return t.capitalized
}

// Cloud returns up to MaxWords words from texts, in alphabetical order. A word
// counts once per text, however often that text repeats it.
func Cloud(texts []string, rnd *rand.Rand) []Word {
	tallies := map[string]*tally{}
	for _, text := range texts {
		seen := map[string]bool{}
		for _, word := range tokens(text) {
			key := strings.ToLower(word.text)
			t := tallies[key]
			if t == nil {
				t = &tally{}
				tallies[key] = t
			}
			if word.text == key {
				t.lower = true
			} else if !word.first {
				t.capitalized = word.text
			}
			if !seen[key] {
				seen[key] = true
				t.count++
			}
		}
	}

	keys := make([]string, 0, len(tallies))
	most := 0
	for key, t := range tallies {
		keys = append(keys, key)
		most = max(most, t.count)
	}

	if len(keys) > MaxWords {
		// Sorted first so the result depends only on rnd, not on map order;
		// shuffled so equally frequent words take turns at the cut.
		slices.Sort(keys)
		rnd.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
		slices.SortStableFunc(keys, func(a, b string) int { return tallies[b].count - tallies[a].count })
		frequent, rest := keys[:MaxWords-rareWords], keys[MaxWords-rareWords:]
		rnd.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
		keys = append(frequent, rest[:rareWords]...)
	}
	slices.Sort(keys)

	out := make([]Word, 0, len(keys))
	for _, key := range keys {
		t := tallies[key]
		out = append(out, Word{Key: key, Label: t.label(key), Size: size(t.count, most)})
	}
	return out
}

// size maps a count onto 1..Sizes, with once as the smallest. The curve sits a
// little above a straight line, so one very common word doesn't flatten all the
// others, while the biggest sizes still take real repetition.
func size(count, most int) int {
	if most <= 1 {
		return 1
	}
	return 1 + int(math.Round((Sizes-1)*math.Pow(float64(count-1)/float64(most-1), curve)))
}

// Matching returns the indexes of the texts that contain the word key.
func Matching(texts []string, key string) []int {
	var out []int
	for i, text := range texts {
		if slices.ContainsFunc(tokens(text), func(t token) bool { return strings.ToLower(t.text) == key }) {
			out = append(out, i)
		}
	}
	return out
}
