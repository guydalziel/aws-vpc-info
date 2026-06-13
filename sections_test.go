package main

import "testing"

func TestParseSectionSelectionDefault(t *testing.T) {
	for _, value := range []string{"", "  ", "default"} {
		selected, err := parseSectionSelection(value)
		if err != nil {
			t.Fatalf("parseSectionSelection(%q): %v", value, err)
		}
		for _, id := range defaultSectionIDs {
			if !selected.has(id) {
				t.Errorf("parseSectionSelection(%q) missing default section %q", value, id)
			}
		}
		if selected.has("tags") {
			t.Errorf("parseSectionSelection(%q) unexpectedly includes non-default section %q", value, "tags")
		}
	}
}

func TestParseSectionSelectionAll(t *testing.T) {
	selected, err := parseSectionSelection("all")
	if err != nil {
		t.Fatalf("parseSectionSelection(all): %v", err)
	}
	for _, id := range allSectionIDs {
		if !selected.has(id) {
			t.Errorf("parseSectionSelection(all) missing section %q", id)
		}
	}
}

func TestParseSectionSelectionAliasesAndNormalization(t *testing.T) {
	selected, err := parseSectionSelection("Layers, SGs , vpc_endpoints")
	if err != nil {
		t.Fatalf("parseSectionSelection: %v", err)
	}
	for _, id := range []string{"subnet-layers", "security-groups", "endpoints"} {
		if !selected.has(id) {
			t.Errorf("expected section %q to be selected, got %v", id, selected)
		}
	}
	if len(selected) != 3 {
		t.Errorf("len(selected) = %d, want 3", len(selected))
	}
}

func TestParseSectionSelectionUnknown(t *testing.T) {
	if _, err := parseSectionSelection("bogus"); err == nil {
		t.Fatal("expected error for unknown section")
	}
}
