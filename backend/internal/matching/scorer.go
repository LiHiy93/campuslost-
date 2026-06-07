package matching

import (
	"math"
	"strings"
	"time"
	"unicode"

	"campuslost/internal/domain"
)

const MinScore = 70

var synonyms = map[string]string{
	"airpods":    "наушники",
	"headphones": "наушники",
	"earbuds":    "наушники",
	"кейс":       "чехол",
	"зарядка":    "кабель",
	"charger":    "кабель",
	"laptop":     "ноутбук",
	"ноут":       "ноутбук",
	"телефон":    "телефон",
	"phone":      "телефон",
	"смартфон":   "телефон",
	"рюкзак":     "рюкзак",
	"backpack":   "рюкзак",
	"сумка":      "сумка",
	"bag":        "сумка",
	"ключи":      "ключ",
	"key":        "ключ",
	"keys":       "ключ",
}

func CalculateScore(lost, found *domain.Item) int {
	score := 0

	// Категория: +30
	if strings.EqualFold(lost.Category, found.Category) {
		score += 30
	}

	// Описание: до +30
	score += descriptionScore(lost.Description, found.Description)

	// Локация: до +20
	score += locationScore(lost.Location, found.Location)

	// Время: до +20
	score += timeScore(lost.EventTime, found.EventTime)

	if score > 100 {
		score = 100
	}
	return score
}

func descriptionScore(a, b string) int {
	wordsA := extractWords(a)
	wordsB := extractWords(b)
	if len(wordsA) == 0 || len(wordsB) == 0 {
		return 0
	}

	setB := make(map[string]bool, len(wordsB))
	for _, w := range wordsB {
		setB[normalize(w)] = true
	}

	intersection := 0
	for _, w := range wordsA {
		if setB[normalize(w)] {
			intersection++
		}
	}

	maxLen := len(wordsA)
	if len(wordsB) > maxLen {
		maxLen = len(wordsB)
	}

	return int(float64(intersection) / float64(maxLen) * 30)
}

func locationScore(a, b string) int {
	a = strings.ToLower(strings.TrimSpace(a))
	b = strings.ToLower(strings.TrimSpace(b))
	if a == b {
		return 20
	}
	// Частичное совпадение: одна строка содержит другую
	if strings.Contains(a, b) || strings.Contains(b, a) {
		return 10
	}
	// Хотя бы одно общее слово в локации
	wordsA := strings.Fields(a)
	wordsB := strings.Fields(b)
	for _, wa := range wordsA {
		for _, wb := range wordsB {
			if wa == wb && len(wa) > 2 {
				return 5
			}
		}
	}
	return 0
}

func timeScore(a, b time.Time) int {
	diff := math.Abs(a.Sub(b).Hours())
	switch {
	case diff <= 1:
		return 20
	case diff <= 6:
		return 15
	case diff <= 24:
		return 10
	case diff <= 72:
		return 5
	default:
		return 0
	}
}

func extractWords(text string) []string {
	text = strings.ToLower(text)
	var words []string
	for _, word := range strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if len([]rune(word)) > 2 {
			words = append(words, word)
		}
	}
	return words
}

func normalize(word string) string {
	if synonym, ok := synonyms[word]; ok {
		return synonym
	}
	return word
}
