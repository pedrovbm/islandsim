package sim

import "math/rand"

var maleNames = []string{
	"Alden", "Bram", "Caleb", "Dorian", "Elias", "Finn", "Gideon", "Hugo",
	"Isaac", "Jonas", "Kael", "Leo", "Milo", "Nolan", "Owen", "Rafael",
	"Silas", "Theo", "Victor", "Wren",
}

var femaleNames = []string{
	"Ada", "Bryn", "Clara", "Dalia", "Elena", "Freya", "Greta", "Hana",
	"Iris", "June", "Kira", "Lina", "Maya", "Nora", "Olive", "Petra",
	"Rosa", "Sera", "Tessa", "Vera",
}

var familyNames = []string{
	"Ashford", "Brook", "Cedar", "Dale", "Ember", "Flint", "Grove", "Hale",
	"Ivory", "Kestrel", "Lark", "Marsh", "North", "Oakhart", "Pine", "Reed",
	"Shore", "Stone", "Vale", "Wilder",
}

func randomFirstName(rng *rand.Rand, sex string) string {
	if sex == "F" {
		return femaleNames[rng.Intn(len(femaleNames))]
	}
	return maleNames[rng.Intn(len(maleNames))]
}

func randomFamilyName(rng *rand.Rand) string {
	return familyNames[rng.Intn(len(familyNames))]
}
