package seasons

import (
	"context"
	"testing"
)

func TestDefaultSeasonAndNilDBSafety(t *testing.T) {
	s := DefaultSeason()
	if s.SeasonNumber != 1 || !s.IsActive || s.Title == "" {
		t.Fatalf("unexpected default season: %+v", s)
	}

	got, err := EnsureActiveSeason(context.Background(), nil)
	if err != nil {
		t.Fatalf("EnsureActiveSeason(nil) failed: %v", err)
	}
	if got.ThemeKey == "" {
		t.Fatal("expected non-empty ThemeKey")
	}

	if err := AwardPoints(context.Background(), nil, 123, 50, 1, 0); err != nil {
		t.Fatalf("AwardPoints(nil) failed: %v", err)
	}
}
