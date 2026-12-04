// Package theme carries the exact colour palettes of pwdg 5.x so the Go
// rewrite keeps the same look on every preset.
package theme

// Palette is one of the ten themes. Colours are "#rrggbb" strings.
type Palette struct {
	Background   string
	Foreground   string
	ButtonBG     string
	ButtonFG     string
	EntryBG      string
	EntryFG      string
	SliderBG     string
	SliderTrough string
	Success      string
}

// Names lists themes in the original order.
var Names = []string{
	"Dark", "Light", "Pink", "Green", "Red",
	"Blue", "Purple", "Orange", "Cyber", "Terminal",
}

var palettes = map[string]Palette{
	"Dark": {
		Background: "#2d2d2d", Foreground: "#ffffff",
		ButtonBG: "#3d3d3d", ButtonFG: "#ffffff",
		EntryBG: "#404040", EntryFG: "#ffffff",
		SliderBG: "#404040", SliderTrough: "#505050",
		Success: "#4CAF50",
	},
	"Light": {
		Background: "#ffffff", Foreground: "#000000",
		ButtonBG: "#e0e0e0", ButtonFG: "#000000",
		EntryBG: "#ffffff", EntryFG: "#000000",
		SliderBG: "#d0d0d0", SliderTrough: "#b0b0b0",
		Success: "#2e7d32",
	},
	"Pink": {
		Background: "#ffe6f0", Foreground: "#402030",
		ButtonBG: "#ffb6c1", ButtonFG: "#402030",
		EntryBG: "#fff0f5", EntryFG: "#402030",
		SliderBG: "#ffd6e6", SliderTrough: "#ff99cc",
		Success: "#ff69b4",
	},
	"Green": {
		Background: "#e6ffe6", Foreground: "#204020",
		ButtonBG: "#b6ffb6", ButtonFG: "#204020",
		EntryBG: "#f0fff0", EntryFG: "#204020",
		SliderBG: "#c8facc", SliderTrough: "#80e080",
		Success: "#32cd32",
	},
	"Red": {
		Background: "#ffe6e6", Foreground: "#401010",
		ButtonBG: "#ffb6b6", ButtonFG: "#401010",
		EntryBG: "#fff0f0", EntryFG: "#401010",
		SliderBG: "#ffc0c0", SliderTrough: "#ff8080",
		Success: "#ff3030",
	},
	"Blue": {
		Background: "#e6f2ff", Foreground: "#103050",
		ButtonBG: "#add8e6", ButtonFG: "#103050",
		EntryBG: "#f0f8ff", EntryFG: "#103050",
		SliderBG: "#b0e0e6", SliderTrough: "#87ceeb",
		Success: "#1e90ff",
	},
	"Purple": {
		Background: "#f5e6ff", Foreground: "#301040",
		ButtonBG: "#d8b6ff", ButtonFG: "#301040",
		EntryBG: "#f8f0ff", EntryFG: "#301040",
		SliderBG: "#e0ccff", SliderTrough: "#c080ff",
		Success: "#9370db",
	},
	"Orange": {
		Background: "#fff2e6", Foreground: "#502010",
		ButtonBG: "#ffd8b6", ButtonFG: "#502010",
		EntryBG: "#fff8f0", EntryFG: "#502010",
		SliderBG: "#ffe0cc", SliderTrough: "#ffb080",
		Success: "#ff8c00",
	},
	"Cyber": {
		Background: "#0f0f1b", Foreground: "#00ffcc",
		ButtonBG: "#1a1a2e", ButtonFG: "#00ffcc",
		EntryBG: "#16213e", EntryFG: "#00ffcc",
		SliderBG: "#0f3460", SliderTrough: "#1a5fb4",
		Success: "#00ff41",
	},
	"Terminal": {
		Background: "#000000", Foreground: "#00ff00",
		ButtonBG: "#111111", ButtonFG: "#00ff00",
		EntryBG: "#001100", EntryFG: "#00ff00",
		SliderBG: "#002200", SliderTrough: "#004400",
		Success: "#33ff33",
	},
}

// Get returns the palette for name, falling back to Dark.
func Get(name string) Palette {
	if p, ok := palettes[name]; ok {
		return p
	}
	return palettes["Dark"]
}

// RGB splits "#rrggbb" into components. Invalid input yields black.
func RGB(hex string) (uint8, uint8, uint8) {
	if len(hex) != 7 || hex[0] != '#' {
		return 0, 0, 0
	}
	parse := func(s string) uint8 {
		var v uint8
		for _, r := range s {
			v <<= 4
			switch {
			case r >= '0' && r <= '9':
				v |= uint8(r - '0')
			case r >= 'a' && r <= 'f':
				v |= uint8(r-'a') + 10
			case r >= 'A' && r <= 'F':
				v |= uint8(r-'A') + 10
			}
		}
		return v
	}
	return parse(hex[1:3]), parse(hex[3:5]), parse(hex[5:7])
}
