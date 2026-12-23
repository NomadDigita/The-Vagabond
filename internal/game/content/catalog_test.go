package content

import "testing"

func TestLoadCatalogAndRollProceduralItem(t *testing.T) {
	cat, err := LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog failed: %v", err)
	}
	if cat.CombinationCount() < 500 {
		t.Fatalf("expected at least 500 procedural combinations, got %d", cat.CombinationCount())
	}
	if len(cat.Anomalies) == 0 {
		t.Fatal("expected anomalies to be populated")
	}
	if len(cat.SeasonThemes) == 0 {
		t.Fatal("expected season themes to be populated")
	}

	itemA, err := RollProceduralItem(42)
	if err != nil {
		t.Fatalf("RollProceduralItem failed: %v", err)
	}
	itemB, err := RollProceduralItem(42)
	if err != nil {
		t.Fatalf("RollProceduralItem failed: %v", err)
	}
	if itemA.Name != itemB.Name || itemA.Rarity != itemB.Rarity {
		t.Fatalf("expected deterministic roll for same seed, got %+v vs %+v", itemA, itemB)
	}
	if len(itemA.Modifiers) == 0 {
		t.Fatal("expected procedural item to have modifiers")
	}
}
