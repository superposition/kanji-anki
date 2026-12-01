package kanji

import "testing"

func TestAll(t *testing.T) {
	all, err := All()
	if err != nil {
		t.Fatalf("All: %v", err)
	}
	if len(all) < 50 {
		t.Errorf("expected >= 50 seed kanji, got %d", len(all))
	}
	for _, k := range all {
		if k.Kanji == "" {
			t.Errorf("kanji %s has empty kanji", k.ID)
		}
		if len(k.Kun) == 0 && len(k.On) == 0 {
			t.Errorf("kanji %s has no readings", k.ID)
		}
		if k.Meaning == "" {
			t.Errorf("kanji %s has no meaning", k.ID)
		}
	}
}

func TestByID(t *testing.T) {
	k, ok := ByID("日")
	if !ok {
		t.Fatal("日 not found")
	}
	if k.Kanji != "日" {
		t.Errorf("kanji = %q, want 日", k.Kanji)
	}
}
