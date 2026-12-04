package core

// Preset is a named, ready-made password policy shown by the UI and the CLI.
type Preset struct {
	ID          string
	Name        string
	Description string
	Policy      Policy
}

// defaultSpecialChars is the same special set as DefaultPolicy.
const defaultSpecialChars = "!@#$%^&*()_+-"

// presetPolicy builds the policy of a preset.
func presetPolicy(length int, excludeLookalikes bool, classes ...Class) Policy {
	enabled := make(map[Class]bool, len(classes))
	for _, class := range classes {
		enabled[class] = true
	}
	return Policy{
		Length:            length,
		Enabled:           enabled,
		SpecialChars:      defaultSpecialChars,
		ExcludeLookalikes: excludeLookalikes,
	}
}

// Presets lists the ready-made policies in UI order.
var Presets = []Preset{
	{
		ID:          "nist",
		Name:        "NIST",
		Description: "NIST SP 800-63B: 16 characters with upper, lower, digits and special.",
		Policy: presetPolicy(16, false,
			ClassUpper, ClassLower, ClassDigits, ClassSpecial),
	},
	{
		ID:          "windows-ad",
		Name:        "Windows AD",
		Description: "Windows Active Directory complexity: 12 characters with all four classes.",
		Policy: presetPolicy(12, false,
			ClassUpper, ClassLower, ClassDigits, ClassSpecial),
	},
	{
		ID:          "pci-dss",
		Name:        "PCI-DSS",
		Description: "PCI DSS: 12 characters with upper, lower, digits and special.",
		Policy: presetPolicy(12, false,
			ClassUpper, ClassLower, ClassDigits, ClassSpecial),
	},
	{
		ID:          "legacy-compat",
		Name:        "Legacy-Compat",
		Description: "Legacy compatibility: 12 characters, no special characters, lookalikes excluded.",
		Policy: presetPolicy(12, true,
			ClassUpper, ClassLower, ClassDigits),
	},
}

// ApplyPreset returns an independent copy of the preset's policy, so callers
// can adjust it without modifying the shared Presets table.
func ApplyPreset(p Preset) Policy {
	return p.Policy.Clone()
}
