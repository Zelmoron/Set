package game

import "github.com/Zelmoron/Set/internal/models"

// IsValidSet checks if three cards form a valid Set
func IsValidSet(c1, c2, c3 models.Card) bool {
	// For each attribute, all three cards must be either all the same or all different
	colorValid := (c1.Color == c2.Color && c2.Color == c3.Color) ||
		(c1.Color != c2.Color && c2.Color != c3.Color && c1.Color != c3.Color)

	shapeValid := (c1.Shape == c2.Shape && c2.Shape == c3.Shape) ||
		(c1.Shape != c2.Shape && c2.Shape != c3.Shape && c1.Shape != c3.Shape)

	fillValid := (c1.Fill == c2.Fill && c2.Fill == c3.Fill) ||
		(c1.Fill != c2.Fill && c2.Fill != c3.Fill && c1.Fill != c3.Fill)

	countValid := (c1.Count == c2.Count && c2.Count == c3.Count) ||
		(c1.Count != c2.Count && c2.Count != c3.Count && c1.Count != c3.Count)

	return colorValid && shapeValid && fillValid && countValid
}

// FindCardsByIDs finds cards in the field by their IDs
func FindCardsByIDs(field []models.Card, ids []int) ([]models.Card, []int) {
	cards := []models.Card{}
	indices := []int{}

	for _, id := range ids {
		for i, card := range field {
			if card.ID == id {
				cards = append(cards, card)
				indices = append(indices, i)
				break
			}
		}
	}

	return cards, indices
}

// RemoveCardsFromField removes cards at specified indices from the field
func RemoveCardsFromField(field []models.Card, indices []int) []models.Card {
	// Sort indices in descending order to avoid index shifting issues
	for i := 0; i < len(indices); i++ {
		for j := i + 1; j < len(indices); j++ {
			if indices[i] < indices[j] {
				indices[i], indices[j] = indices[j], indices[i]
			}
		}
	}

	newField := make([]models.Card, len(field))
	copy(newField, field)

	for _, idx := range indices {
		if idx < len(newField) {
			newField = append(newField[:idx], newField[idx+1:]...)
		}
	}

	return newField
}

// AddCardsToField adds cards from the deck to the field
func AddCardsToField(field []models.Card, deck []models.Card, count int) ([]models.Card, []models.Card) {
	added := 0
	for added < count && len(deck) > 0 {
		field = append(field, deck[0])
		deck = deck[1:]
		added++
	}
	return field, deck
}

// CheckGameEnd checks if the game should end (no more sets available and deck is empty)
func CheckGameEnd(field []models.Card, deck []models.Card) bool {
	// If deck is not empty, game continues
	if len(deck) > 0 {
		return false
	}

	// If deck is empty, check if there are any valid sets in the field
	return !HasValidSet(field)
}

// HasValidSet checks if there is at least one valid set in the field
func HasValidSet(field []models.Card) bool {
	n := len(field)
	if n < 3 {
		return false
	}

	for i := 0; i < n-2; i++ {
		for j := i + 1; j < n-1; j++ {
			for k := j + 1; k < n; k++ {
				if IsValidSet(field[i], field[j], field[k]) {
					return true
				}
			}
		}
	}

	return false
}