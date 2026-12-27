package main

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Config: ~/.config/sc-phonebox/config.json (Linux) or %APPDATA%\sc-phonebox\config.json (Windows).
type Config struct {
	Game       string `json:"game"`       // game address
	Passphrase string `json:"passphrase"` // empty = read from the game profile
	GameDir    string `json:"gameDir"`    // LIVE folder, if the install location is not standard
	PhoneBox   string `json:"phonebox"`   // local PhoneBox agent
}

func configPath() (string, error) {
	d, err := os.UserConfigDir()
	return filepath.Join(d, "sc-phonebox", "config.json"), err
}

func loadConfig() (Config, error) {
	c := Config{Game: "127.0.0.1:2942", PhoneBox: "http://127.0.0.1:8765"}
	p, err := configPath()
	if err != nil {
		return c, err
	}
	b, err := os.ReadFile(p) // #nosec G304 -- fixed path under the user's config folder
	if errors.Is(err, os.ErrNotExist) {
		b, _ = json.MarshalIndent(c, "", "  ")
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			return c, err
		}
		return c, os.WriteFile(p, append(b, '\n'), 0o600)
	}
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(b, &c)
}

// passphrase returns the configured one, else the one the game saved in its profile.
func (c Config) passphrase() string {
	if p := strings.TrimSpace(c.Passphrase); p != "" {
		return p
	}
	roots := []string{c.GameDir}
	for _, ch := range []string{"LIVE", "PTU", "EPTU"} {
		roots = append(roots, `C:\Program Files\Roberts Space Industries\StarCitizen\`+ch)
	}
	for _, r := range roots {
		if r == "" {
			continue
		}
		var files []string
		for _, pat := range []string{"USER/Client/*/Profiles/default/attributes.xml", "user/client/*/Profiles/default/attributes.xml", "user/client/*/profiles/default/attributes.xml"} {
			m, _ := filepath.Glob(filepath.Join(r, filepath.FromSlash(pat)))
			files = append(files, m...)
		}
		mod := func(f string) int64 {
			if st, err := os.Stat(f); err == nil {
				return st.ModTime().UnixNano()
			}
			return 0
		}
		sort.SliceStable(files, func(i, j int) bool { return mod(files[i]) > mod(files[j]) })
		for _, f := range files {
			if p := passphraseIn(f); p != "" {
				return p
			}
		}
	}
	return ""
}

func passphraseIn(file string) string {
	f, err := os.Open(file) // #nosec G304 -- game profile, found under the user's own install folder
	if err != nil {
		return ""
	}
	defer f.Close()
	d := xml.NewDecoder(io.LimitReader(f, 8<<20))
	for {
		t, err := d.Token()
		if err != nil {
			return ""
		}
		e, ok := t.(xml.StartElement)
		if !ok {
			continue
		}
		var name, value string
		for _, a := range e.Attr {
			switch strings.ToLower(a.Name.Local) {
			case "name":
				name = a.Value
			case "value":
				value = a.Value
			}
		}
		if name == "GameTelemetryPassphrase" {
			return strings.TrimSpace(value)
		}
	}
}

// findGame looks for the LIVE folder outside the standard location, at most two folders below a drive's root.
func findGame(drives []string) string {
	for _, d := range drives {
		for _, pat := range []string{"Roberts Space Industries/StarCitizen/LIVE", "*/Roberts Space Industries/StarCitizen/LIVE",
			"*/*/Roberts Space Industries/StarCitizen/LIVE", "StarCitizen/LIVE", "*/StarCitizen/LIVE"} {
			if m, _ := filepath.Glob(filepath.Join(d, filepath.FromSlash(pat))); len(m) > 0 {
				return m[0]
			}
		}
	}
	return ""
}

// saveGameDir remembers the game folder when the passphrase is not found otherwise.
func saveGameDir() {
	c, err := loadConfig()
	if err != nil || c.GameDir != "" || c.passphrase() != "" {
		return
	}
	if c.GameDir = findGame(drives()); c.GameDir == "" {
		return
	}
	if p, err := configPath(); err == nil {
		b, _ := json.MarshalIndent(c, "", "  ")
		_ = os.WriteFile(p, append(b, '\n'), 0o600)
	}
}
