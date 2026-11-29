package seeders

import (
	"journal/internal/models"
	"math/rand"
)

// The mock thankfuls are deliberately uneven, so the word cloud has something
// to show: a few people and things come up all the time, some now and then,
// and many only once.
var oftenThankfuls = []string{
	"Coffee with Sam",
	"A walk with Juniper",
	"Sam made dinner",
	"Juniper asleep on my feet",
	"Good coffee on the porch",
	"A walk after dinner",
}

var sometimesThankfuls = []string{
	"A text from Priya",
	"Called Mom and she sounded happy",
	"Sunshine through the kitchen window",
	"Slept well for once",
	"The garden is coming along",
	"A quiet hour with my book",
	"Finishing something I started at work",
	"Music while cooking",
	"Rain on the roof",
	"Priya made me laugh",
	"Clean sheets",
	"Warm soup on a cold day",
}

// Each of these is used once.
var onceThankfuls = []string{
	"The neighbor returned our ladder with banana bread",
	"Found my favorite scarf under the passenger seat",
	"A stranger complimented my boots",
	"Saw a heron by the creek",
	"The dentist said everything looks fine",
	"Grandpa told the lighthouse story again",
	"Fireflies near the fence",
	"My bike tire held all the way home",
	"Library had the cookbook waiting",
	"Fresh peaches from the market",
	"An old photograph of Dad fishing",
	"The furnace repair was cheap",
	"Watched thunderclouds roll over the valley",
	"Learned a chord on the ukulele",
	"Someone held the elevator",
	"Pancakes for supper",
	"A postcard from Lisbon",
	"The sourdough finally rose",
	"Heard owls behind the shed",
	"My nephew drew a purple giraffe",
	"Parking right outside the pharmacy",
	"Tomatoes ripened on the windowsill",
	"The meeting got cancelled",
	"Hot shower after shoveling snow",
	"A birthday voicemail from Aunt Rosa",
	"Lilacs along the alley",
	"The cat next door let me pet him",
	"Borrowed a puzzle from Marcus",
	"Sunset turned the water orange",
	"Remembered the umbrella",
	"Choir practice felt easy",
	"The mechanic was honest about the brakes",
	"A seat on the morning train",
	"Wool socks",
	"Strawberries at the roadside stand",
	"The headache lifted by noon",
	"An apology that was easy to accept",
	"Campfire smoke and marshmallows",
	"First frost on the pumpkins",
	"A podcast about octopuses",
}

// pickThankfuls returns 0-3 distinct recurring thankfuls, mostly frequent ones.
func pickThankfuls() []string {
	count := rand.Intn(4)
	used := map[string]bool{}
	out := []string{}

	for len(out) < count {
		pool := oftenThankfuls
		if rand.Intn(3) == 0 {
			pool = sometimesThankfuls
		}
		text := pool[rand.Intn(len(pool))]
		if used[text] {
			continue
		}
		used[text] = true
		out = append(out, text)
	}
	return out
}

// thankfulsByJournal picks the texts for each of n journals, placing every
// one-off on a random one.
func thankfulsByJournal(n int) [][]string {
	texts := make([][]string, n)
	if n == 0 {
		return texts
	}
	for i := range texts {
		texts[i] = pickThankfuls()
	}
	for _, text := range onceThankfuls {
		i := rand.Intn(n)
		texts[i] = append(texts[i], text)
	}
	return texts
}

func SeedThankfuls() error {
	var user *models.User
	err := db.First(&user, "email = ?", "test@example.com").Error
	if err != nil {
		return err
	}

	var journals []*models.Journal
	if err := db.Find(&journals, "creator_id = ?", user.ID).Error; err != nil {
		return err
	}

	thankfuls := []*models.Thankful{}

	texts := thankfulsByJournal(len(journals))
	for i, journal := range journals {
		for _, text := range texts[i] {
			base := &models.Base{
				CreatorID:     journal.CreatorID,
				LastUpdaterID: journal.CreatorID,
				CreatedAt:     *journal.Date,
				UpdatedAt:     *journal.Date,
			}

			thankful := &models.Thankful{
				Text:      text,
				JournalID: &journal.ID,
				Base:      base,
			}

			thankfuls = append(thankfuls, thankful)
		}
	}

	if len(thankfuls) == 0 {
		return nil
	}

	return db.
		Create(&thankfuls).
		Error
}
