package matching

import (
	"testing"
	"time"

	"campuslost/internal/domain"
)

func TestCalculateScore_ExactMatch(t *testing.T) {
	now := time.Now()
	lost := &domain.Item{
		Category:    "electronics",
		Description: "белые наушники airpods в чёрном кейсе",
		Location:    "корпус б",
		EventTime:   now,
	}
	found := &domain.Item{
		Category:    "electronics",
		Description: "нашёл airpods белые чёрный чехол",
		Location:    "корпус б",
		EventTime:   now.Add(30 * time.Minute),
	}

	score := CalculateScore(lost, found)
	if score < MinScore {
		t.Errorf("expected score >= %d for similar items, got %d", MinScore, score)
	}
}

func TestCalculateScore_DifferentCategory(t *testing.T) {
	now := time.Now()
	lost := &domain.Item{
		Category:    "electronics",
		Description: "ноутбук серый",
		Location:    "библиотека",
		EventTime:   now,
	}
	found := &domain.Item{
		Category:    "clothes",
		Description: "куртка синяя",
		Location:    "столовая",
		EventTime:   now,
	}

	score := CalculateScore(lost, found)
	if score >= MinScore {
		t.Errorf("expected score < %d for unrelated items, got %d", MinScore, score)
	}
}

func TestCalculateScore_SynonymMatch(t *testing.T) {
	now := time.Now()
	lost := &domain.Item{
		Category:    "electronics",
		Description: "потерял airpods",
		Location:    "аудитория 305",
		EventTime:   now,
	}
	found := &domain.Item{
		Category:    "electronics",
		Description: "нашёл наушники",
		Location:    "аудитория 305",
		EventTime:   now.Add(time.Hour),
	}

	score := CalculateScore(lost, found)
	// airpods → наушники через словарь синонимов
	if score < 30 {
		t.Errorf("expected synonym match to contribute score, got %d", score)
	}
}

func TestTimeScore(t *testing.T) {
	now := time.Now()

	cases := []struct {
		diff     time.Duration
		expected int
	}{
		{30 * time.Minute, 20},
		{3 * time.Hour, 15},
		{12 * time.Hour, 10},
		{48 * time.Hour, 5},
		{100 * time.Hour, 0},
	}

	for _, tc := range cases {
		got := timeScore(now, now.Add(tc.diff))
		if got != tc.expected {
			t.Errorf("timeScore with diff %v: expected %d, got %d", tc.diff, tc.expected, got)
		}
	}
}
