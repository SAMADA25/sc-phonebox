package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed ui/page.html
var pageHTML string

//go:embed ui/page.js
var pageJS string

//go:embed ui/icons.json
var iconsJSON string

func page() string {
	n := map[string]int{}
	for i, a := range actions {
		n[a] = i
	}
	b, _ := json.Marshal(n)
	js := strings.NewReplacer("/*ACTIONS*/{}", string(b), "/*ICONS*/{}", strings.TrimSpace(iconsJSON)).Replace(pageJS)
	return strings.Replace(pageHTML, "/*SCRIPT*/", js, 1)
}

// put replaces the item with the same id in a list, or inserts it at position at.
func put(list any, item map[string]any, at int) []any {
	l, _ := list.([]any)
	for i, x := range l {
		if m, ok := x.(map[string]any); ok && m["id"] == item["id"] {
			l[i] = item
			return l
		}
	}
	at = min(at, len(l))
	return append(l[:at:at], append([]any{item}, l[at:]...)...)
}

// plainJSON blanks what PhoneBox accepts in its config and encoding/json does not: a BOM, comments and trailing commas.
// A config that was never saved from the PhoneBox settings page is its commented default file.
func plainJSON(b []byte) []byte {
	b = bytes.Clone(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")))
	comma := -1 // the last comma, while only spaces and comments follow it
	for i := 0; i < len(b); i++ {
		switch c := b[i]; {
		case c == '"':
			comma = -1
			for i++; i < len(b) && b[i] != '"'; i++ {
				if b[i] == '\\' {
					i++
				}
			}
		case bytes.HasPrefix(b[i:], []byte("//")):
			for ; i < len(b) && b[i] != '\n'; i++ {
				b[i] = ' '
			}
		case bytes.HasPrefix(b[i:], []byte("/*")):
			n := bytes.Index(b[i+2:], []byte("*/"))
			if n < 0 {
				return b // unclosed: the decoder reports it
			}
			for end := i + n + 4; i < end; i++ {
				b[i] = ' '
			}
			i--
		case c == ',':
			comma = i
		case c == '}' || c == ']':
			if comma >= 0 {
				b[comma] = ' '
			}
			comma = -1
		case c != ' ' && c != '\t' && c != '\r' && c != '\n':
			comma = -1
		}
	}
	return b
}

// install adds (or updates) the page and the key in this computer's PhoneBox config.
func install() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return installFor(exe)
}

func installFor(exe string) error {
	d, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	p := filepath.Join(d, "PhoneBox", "config.json")
	old, err := os.ReadFile(p) // #nosec G304 -- fixed path under the user's config folder
	if err != nil {
		return fmt.Errorf("PhoneBox is not installed here: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(plainJSON(old)))
	dec.UseNumber()
	var c map[string]any
	if err := dec.Decode(&c); err != nil {
		return fmt.Errorf("unreadable PhoneBox config, nothing was changed: %w", err)
	}
	c["shortcuts"] = put(c["shortcuts"], map[string]any{"id": "sc", "label": "Star Citizen (page)", "icon": "🚀", "color": "#ffb224",
		"cmd": exe, "args": "act {value}", "value": map[string]any{"min": 0, "max": len(actions) - 1, "step": 1}}, 1<<30)
	c["pages"] = put(c["pages"], map[string]any{"id": "starcitizen", "title": "Star Citizen", "icon": "🚀", "enabled": true,
		"widgets": []any{map[string]any{"id": "html", "type": "html", "x": 0, "y": 0, "w": 12, "h": 6,
			"options": map[string]any{"html": page(), "transparent": true, "swipe": true}}}}, 2)
	var out bytes.Buffer
	e := json.NewEncoder(&out)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	if err := e.Encode(c); err != nil {
		return err
	}
	if err := os.WriteFile(p+".before-starcitizen-"+time.Now().Format("20060102-150405"), old, 0o600); err != nil { // #nosec G703 -- same folder as the config, fixed name
		return err
	}
	if err := os.WriteFile(p+".new", out.Bytes(), 0o600); err != nil {
		return err
	}
	if err := os.Rename(p+".new", p); err != nil {
		return err
	}
	if _, err := loadConfig(); err != nil {
		return err
	}
	fmt.Println("Star Citizen page installed in PhoneBox.")
	return nil
}
