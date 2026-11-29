package words

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"
)

func rng() *rand.Rand { return rand.New(rand.NewPCG(1, 2)) }

func labels(words []Word) []string {
	out := []string{}
	for _, w := range words {
		out = append(out, w.Label)
	}
	return out
}

func byLabel(t *testing.T, words []Word, label string) Word {
	t.Helper()
	for _, w := range words {
		if w.Label == label {
			return w
		}
	}
	t.Fatalf("no word %q in %v", label, labels(words))
	return Word{}
}

func TestCloudCleansWords(t *testing.T) {
	cases := map[string]struct {
		text string
		want []string
	}{
		"filler and gratitude words are dropped": {"I'm so thankful for the garden, and grateful something made it here", []string{"garden"}},
		"possessives count as the name":          {"Lunch with Sam's family, Sam laughed", []string{"family", "laughed", "lunch", "Sam"}},
		"curly apostrophes work too":             {"my Sam’s garden", []string{"garden", "Sam"}},
		"an opening capital is just a sentence":  {"Coffee on the porch", []string{"coffee", "porch"}},
		"punctuation, numbers, and emoji go":     {"coffee!!! 100% ... (rain) 🌧 'quiet'", []string{"coffee", "quiet", "rain"}},
		"other alphabets are kept":               {"café über 家族", []string{"café", "über", "家族"}},
		"nothing but filler":                     {"I am so thankful for this", []string{}},
		"empty":                                  {"", []string{}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := labels(Cloud([]string{c.text}, rng())); !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestCloudSizesByHowManyThankfulsUseAWord(t *testing.T) {
	got := Cloud([]string{"walk walk walk walk soup", "Walk", "walk", "tea", "tea"}, rng())
	walk, tea, soup := byLabel(t, got, "walk"), byLabel(t, got, "tea"), byLabel(t, got, "soup")
	if walk.Size != Sizes || soup.Size != 1 {
		t.Errorf("walk size %d, soup size %d; want %d and 1", walk.Size, soup.Size, Sizes)
	}
	if !(tea.Size > soup.Size && tea.Size < walk.Size) {
		t.Errorf("tea size %d should sit between %d and %d", tea.Size, soup.Size, walk.Size)
	}
}

// A repeat inside one thankful counts once, so it can't outweigh another word.
func TestCloudCountsAWordOncePerThankful(t *testing.T) {
	got := Cloud([]string{"soup soup soup soup", "tea"}, rng())
	if soup, tea := byLabel(t, got, "soup"), byLabel(t, got, "tea"); soup.Size != tea.Size {
		t.Errorf("soup size %d, tea size %d; want equal", soup.Size, tea.Size)
	}
}

func TestCloudKeepsFrequentWordsAndSomeRareOnes(t *testing.T) {
	var texts []string
	for i := range 150 {
		// Three-letter words that are all different and none of them filler.
		rare := fmt.Sprintf("z%c%c", 'a'+i/26, 'a'+i%26)
		texts = append(texts, rare+" often", "often")
	}
	first := Cloud(texts, rand.New(rand.NewPCG(1, 1)))
	second := Cloud(texts, rand.New(rand.NewPCG(2, 2)))

	if len(first) != MaxWords {
		t.Fatalf("got %d words, want %d", len(first), MaxWords)
	}
	byLabel(t, first, "often")
	byLabel(t, second, "often")
	if reflect.DeepEqual(labels(first), labels(second)) {
		t.Error("the rare words should differ from one visit to another")
	}
}

func TestMatching(t *testing.T) {
	texts := []string{"Sam's soup", "a long walk", "called SAM", "samples"}
	if got, want := Matching(texts, "sam"), []int{0, 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := Matching(texts, "the"); len(got) != 0 {
		t.Errorf("filler word matched %v", got)
	}
	if got := Matching(texts, ""); len(got) != 0 {
		t.Errorf("empty word matched %v", got)
	}
}

// With plenty of frequent words, the rare ones must still get a turn.
func TestCloudReservesRoomForRareWords(t *testing.T) {
	var texts []string
	for i := range 100 {
		common := fmt.Sprintf("q%c%c", 'a'+i/26, 'a'+i%26)
		texts = append(texts, common, common, common, fmt.Sprintf("z%c%c", 'a'+i/26, 'a'+i%26))
	}
	for _, w := range Cloud(texts, rng()) {
		if w.Label[0] == 'z' {
			return
		}
	}
	t.Error("no rare word made it into the cloud")
}

// A word used a fifth as often as the most common one stays small.
func TestCloudBigSizesTakeRealRepetition(t *testing.T) {
	var texts []string
	for range 50 {
		texts = append(texts, "walk")
	}
	for range 10 {
		texts = append(texts, "tea")
	}
	texts = append(texts, "soup")
	if tea := byLabel(t, Cloud(texts, rng()), "tea"); tea.Size != 2 {
		t.Errorf("tea size = %d, want 2", tea.Size)
	}
}
