package core

import (
	"strings"
	"testing"
)

func TestPresetsTable(t *testing.T) {
	want := []struct {
		id      string
		name    string
		length  int
		classes int
	}{
		{"nist", "NIST", 16, 4},
		{"windows-ad", "Windows AD", 12, 4},
		{"pci-dss", "PCI-DSS", 12, 4},
		{"legacy-compat", "Legacy-Compat", 12, 3},
	}
	if len(Presets) != len(want) {
		t.Fatalf("Presets has %d entries, want %d", len(Presets), len(want))
	}

	seen := make(map[string]bool, len(Presets))
	for i, exp := range want {
		preset := Presets[i]
		if preset.ID != exp.id {
			t.Errorf("Presets[%d].ID = %q, want %q", i, preset.ID, exp.id)
		}
		if preset.Name != exp.name {
			t.Errorf("Presets[%d].Name = %q, want %q", i, preset.Name, exp.name)
		}
		if preset.Description == "" {
			t.Errorf("Presets[%d] has no description", i)
		}
		if seen[preset.ID] {
			t.Errorf("duplicate preset ID %q", preset.ID)
		}
		seen[preset.ID] = true

		if preset.Policy.Length != exp.length {
			t.Errorf("%s length = %d, want %d", preset.ID, preset.Policy.Length, exp.length)
		}
		if got := len(preset.Policy.EnabledClasses()); got != exp.classes {
			t.Errorf("%s enables %d classes, want %d", preset.ID, got, exp.classes)
		}
		if err := preset.Policy.Validate(); err != nil {
			t.Errorf("%s policy is invalid: %v", preset.ID, err)
		}
	}
}

func TestPresetClassSets(t *testing.T) {
	for _, preset := range Presets {
		switch preset.ID {
		case "legacy-compat":
			for _, class := range []Class{ClassUpper, ClassLower, ClassDigits} {
				if !preset.Policy.Enabled[class] {
					t.Errorf("legacy-compat does not enable %s", class.Name())
				}
			}
			if preset.Policy.Enabled[ClassSpecial] {
				t.Error("legacy-compat must not enable special characters")
			}
			if !preset.Policy.ExcludeLookalikes {
				t.Error("legacy-compat must exclude lookalikes")
			}
		default:
			for _, class := range AllClasses {
				if !preset.Policy.Enabled[class] {
					t.Errorf("%s does not enable %s", preset.ID, class.Name())
				}
			}
			if preset.Policy.ExcludeLookalikes {
				t.Errorf("%s unexpectedly excludes lookalikes", preset.ID)
			}
		}
	}
}

func TestApplyPresetReturnsIndependentCopy(t *testing.T) {
	for _, preset := range Presets {
		policy := ApplyPreset(preset)
		if err := policy.Validate(); err != nil {
			t.Fatalf("%s copy is invalid: %v", preset.ID, err)
		}
		if policy.Length != preset.Policy.Length {
			t.Fatalf("%s copy length = %d, want %d", preset.ID, policy.Length, preset.Policy.Length)
		}

		originalUpper := preset.Policy.Enabled[ClassUpper]
		policy.Enabled[ClassUpper] = !originalUpper
		policy.SpecialChars = "?"

		if preset.Policy.Enabled[ClassUpper] != originalUpper {
			t.Fatalf("ApplyPreset(%q) shares the Enabled map with the preset table", preset.ID)
		}
		if preset.Policy.SpecialChars == "?" {
			t.Fatalf("ApplyPreset(%q) shares SpecialChars with the preset table", preset.ID)
		}
	}
}

func TestPresetsGenerateValidPasswords(t *testing.T) {
	for _, preset := range Presets {
		policy := ApplyPreset(preset)
		for i := 0; i < 50; i++ {
			checkPassword(t, policy, mustGenerate(t, policy))
		}
	}
}

func TestLegacyPresetOmitsLookalikes(t *testing.T) {
	policy := ApplyPreset(findPreset(t, "legacy-compat"))
	for i := 0; i < 100; i++ {
		password := mustGenerate(t, policy)
		for _, r := range password {
			if strings.ContainsRune(LookalikeChars, r) {
				t.Fatalf("legacy-compat password %q contains lookalike %q", password, r)
			}
		}
	}
}
