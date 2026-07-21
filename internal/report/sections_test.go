package report

import "testing"

func TestParseSectionSelectionDefault(t *testing.T) {
	for _, value := range []string{"", "  ", "default"} {
		selected, err := ParseSectionSelection(value)
		if err != nil {
			t.Fatalf("ParseSectionSelection(%q): %v", value, err)
		}
		for _, id := range defaultSectionIDs {
			if !selected.Has(id) {
				t.Errorf("ParseSectionSelection(%q) missing default section %q", value, id)
			}
		}
		if selected.Has("tags") {
			t.Errorf("ParseSectionSelection(%q) unexpectedly includes non-default section %q", value, "tags")
		}
	}
}

func TestParseSectionSelectionAll(t *testing.T) {
	selected, err := ParseSectionSelection("all")
	if err != nil {
		t.Fatalf("ParseSectionSelection(all): %v", err)
	}
	for _, id := range allSectionIDs {
		if !selected.Has(id) {
			t.Errorf("ParseSectionSelection(all) missing section %q", id)
		}
	}
}

func TestParseSectionSelectionAliasesAndNormalization(t *testing.T) {
	selected, err := ParseSectionSelection("Layers, SGs , vpc_endpoints")
	if err != nil {
		t.Fatalf("ParseSectionSelection: %v", err)
	}
	for _, id := range []string{"subnet-layers", "security-groups", "endpoints"} {
		if !selected.Has(id) {
			t.Errorf("expected section %q to be selected, got %v", id, selected)
		}
	}
	if len(selected) != 3 {
		t.Errorf("len(selected) = %d, want 3", len(selected))
	}
}

func TestParseSectionSelectionUnknown(t *testing.T) {
	if _, err := ParseSectionSelection("bogus"); err == nil {
		t.Fatal("expected error for unknown section")
	}
}

func TestAllSectionNames(t *testing.T) {
	names := AllSectionNames()
	if len(names) != len(allSectionIDs) {
		t.Fatalf("AllSectionNames() len = %d, want %d", len(names), len(allSectionIDs))
	}
}
