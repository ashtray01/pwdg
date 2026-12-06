//go:build js && wasm

// Command pwawasm exposes the pure generator core to the browser.
//
// The PWA must not re-implement password generation in JavaScript: a second
// implementation would drift from internal/core and silently change what
// "same password policy" means. This bridge compiles the very same core to
// WebAssembly and gives app.js one JSON-in/JSON-out function:
//
//	pwdgCall(`{"method":"generate","params":{...}}`) // → {"ok":true,"data":{...}}
//
// Deliberately absent: certificates (x509/ecdsa would triple the module and the
// PWA does not need them), the CLI, and anything touching the network.
package main

import (
	"encoding/json"
	"math"
	"syscall/js"

	"github.com/ashtray01/pwdg/internal/core"
	"github.com/ashtray01/pwdg/internal/theme"
)

// request is the single JSON argument of pwdgCall.
type request struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

// response is the JSON reply. Error text is English (SPEC §0.6).
type response struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

// generateParams mirrors the character-class checkboxes of the desktop app.
type generateParams struct {
	Length            int    `json:"length"`
	Upper             bool   `json:"upper"`
	Lower             bool   `json:"lower"`
	Digits            bool   `json:"digits"`
	Special           bool   `json:"special"`
	SpecialChars      string `json:"specialChars"`
	ExcludeLookalikes bool   `json:"excludeLookalikes"`
}

type generateResult struct {
	Password     string  `json:"password"`
	EntropyBits  float64 `json:"entropyBits"`
	CrackSeconds float64 `json:"crackSeconds"`
}

type passphraseParams struct {
	Words      int    `json:"words"`
	Separator  string `json:"separator"`
	Capitalize bool   `json:"capitalize"`
	AddDigit   bool   `json:"addDigit"`
}

type passphraseResult struct {
	Passphrase   string  `json:"passphrase"`
	EntropyBits  float64 `json:"entropyBits"`
	CrackSeconds float64 `json:"crackSeconds"`
}

type pinParams struct {
	Length int `json:"length"`
}

type pinResult struct {
	PIN string `json:"pin"`
}

type presetInfo struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Description       string `json:"description"`
	Length            int    `json:"length"`
	Upper             bool   `json:"upper"`
	Lower             bool   `json:"lower"`
	Digits            bool   `json:"digits"`
	Special           bool   `json:"special"`
	ExcludeLookalikes bool   `json:"excludeLookalikes"`
}

func main() {
	js.Global().Set("pwdgCall", js.FuncOf(call))
	// The test harness and index.html both wait for this flag instead of
	// racing the runtime's first tick.
	js.Global().Set("pwdgReady", true)
	select {}
}

func call(_ js.Value, args []js.Value) any {
	if len(args) != 1 || args[0].Type() != js.TypeString {
		return encode(response{Error: "pwdgCall expects one JSON string"})
	}
	var req request
	if err := json.Unmarshal([]byte(args[0].String()), &req); err != nil {
		return encode(response{Error: "bad request: " + err.Error()})
	}
	return encode(dispatch(req))
}

func dispatch(req request) response {
	switch req.Method {
	case "generate":
		return generate(req.Params)
	case "passphrase":
		return passphrase(req.Params)
	case "pin":
		return pin(req.Params)
	case "presets":
		return presets()
	case "themes":
		return themes()
	default:
		return response{Error: "unknown method " + req.Method}
	}
}

func generate(raw json.RawMessage) response {
	var p generateParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return response{Error: "bad generate params: " + err.Error()}
	}
	policy := core.Policy{
		Length: p.Length,
		Enabled: map[core.Class]bool{
			core.ClassUpper:   p.Upper,
			core.ClassLower:   p.Lower,
			core.ClassDigits:  p.Digits,
			core.ClassSpecial: p.Special,
		},
		SpecialChars:      p.SpecialChars,
		ExcludeLookalikes: p.ExcludeLookalikes,
	}
	if err := policy.Validate(); err != nil {
		return response{Error: err.Error()}
	}
	password, err := core.Generate(policy)
	if err != nil {
		return response{Error: err.Error()}
	}
	bits := core.EntropyBits(policy)
	return response{OK: true, Data: generateResult{
		Password:     password,
		EntropyBits:  bits,
		CrackSeconds: core.CrackTimeSeconds(bits),
	}}
}

func passphrase(raw json.RawMessage) response {
	var p passphraseParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return response{Error: "bad passphrase params: " + err.Error()}
	}
	phrase, err := core.Passphrase(core.PassphrasePolicy{
		Words:      p.Words,
		Separator:  p.Separator,
		Capitalize: p.Capitalize,
		AddDigit:   p.AddDigit,
	})
	if err != nil {
		return response{Error: err.Error()}
	}
	bits := float64(p.Words) * math.Log2(7776)
	return response{OK: true, Data: passphraseResult{
		Passphrase:   phrase,
		EntropyBits:  bits,
		CrackSeconds: core.CrackTimeSeconds(bits),
	}}
}

func pin(raw json.RawMessage) response {
	var p pinParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return response{Error: "bad pin params: " + err.Error()}
	}
	code, err := core.PIN(p.Length)
	if err != nil {
		return response{Error: err.Error()}
	}
	return response{OK: true, Data: pinResult{PIN: code}}
}

func presets() response {
	out := make([]presetInfo, 0, len(core.Presets))
	for _, preset := range core.Presets {
		out = append(out, presetInfo{
			ID:                preset.ID,
			Name:              preset.Name,
			Description:       preset.Description,
			Length:            preset.Policy.Length,
			Upper:             preset.Policy.Enabled[core.ClassUpper],
			Lower:             preset.Policy.Enabled[core.ClassLower],
			Digits:            preset.Policy.Enabled[core.ClassDigits],
			Special:           preset.Policy.Enabled[core.ClassSpecial],
			ExcludeLookalikes: preset.Policy.ExcludeLookalikes,
		})
	}
	return response{OK: true, Data: out}
}

// themeInfo is one palette of internal/theme, flattened for CSS custom
// properties. Shipping the desktop palettes instead of a second web theme keeps
// the two clients visually identical.
type themeInfo struct {
	Name         string `json:"name"`
	Background   string `json:"background"`
	Foreground   string `json:"foreground"`
	ButtonBG     string `json:"buttonBg"`
	ButtonFG     string `json:"buttonFg"`
	EntryBG      string `json:"entryBg"`
	EntryFG      string `json:"entryFg"`
	SliderBG     string `json:"sliderBg"`
	SliderTrough string `json:"sliderTrough"`
	Success      string `json:"success"`
}

func themes() response {
	out := make([]themeInfo, 0, len(theme.Names))
	for _, name := range theme.Names {
		p := theme.Get(name)
		out = append(out, themeInfo{
			Name:         name,
			Background:   p.Background,
			Foreground:   p.Foreground,
			ButtonBG:     p.ButtonBG,
			ButtonFG:     p.ButtonFG,
			EntryBG:      p.EntryBG,
			EntryFG:      p.EntryFG,
			SliderBG:     p.SliderBG,
			SliderTrough: p.SliderTrough,
			Success:      p.Success,
		})
	}
	return response{OK: true, Data: out}
}

func encode(resp response) string {
	data, err := json.Marshal(resp)
	if err != nil {
		return `{"ok":false,"error":"internal error"}`
	}
	return string(data)
}
