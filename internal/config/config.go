package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Keys  map[string]string `toml:"keys"`
	Theme Theme             `toml:"theme"`
}

type Theme struct {
	Text   string `toml:"text"`
	Muted  string `toml:"muted"`
	Accent string `toml:"accent"`
	Border string `toml:"border"`
}

// borderNames are the border shapes the [theme] section accepts.
var borderNames = []string{"rounded", "normal", "thick", "double", "hidden"}

func Default() Config {
	return Config{
		Keys: map[string]string{
			"h1":     "alt+1",
			"h2":     "alt+2",
			"h3":     "alt+3",
			"h4":     "alt+4",
			"h5":     "alt+5",
			"h6":     "alt+6",
			"bold":   "alt+b",
			"italic": "alt+i",
			"quote":  "alt+q",
			"list":   "alt+l",
			"quit":   "ctrl+q",
			"save":   "ctrl+s",
		},
	}
}

func Path() (string, error) {
	p, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(p, "ttypewrtr", "config.toml"), nil

}

func Load(path string) (Config, error) {
	cfg := Default()
	md, err := toml.DecodeFile(path, &cfg)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	} else if err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}

	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		return Config{}, fmt.Errorf("unkown setting %q in %s", undecoded[0].String(), path)
	}
	if err := cfg.Theme.validate(); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

// isHexColor reports whether s is "#" followed by exactly six hex digits,
// like "#5c564d". Upper and lower case are both fine. The short form
// "#fff" is not accepted.
func isHexColor(s string) bool {
	s, ok := strings.CutPrefix(s, "#")
	if ok && len(s) == 6 {
		s = strings.ToLower(s)
		for i := 0; i < len(s); i++ {
			c := s[i]
			isDigit := c >= '0' && c <= '9'
			isAF := c >= 'a' && c <= 'f'
			if !isDigit && !isAF {
				return false
			}
		}
		return true
	}
	return false
}

// validate returns an error for the first setting that is wrong: a color
// that is not a hex color, or a border that is not in borderNames. The
// message starts with the setting's name, like "theme.muted: ...".
func (t Theme) validate() error {
	if !slices.Contains(borderNames, t.Border) {
		return fmt.Errorf("Non-existing border - Valid: %s", strings.Join(borderNames, " | "))
	}
	if !isHexColor(t.Accent) && !isHexColor(t.Text) && !isHexColor(t.Muted) {
		return fmt.Errorf("Hex not valid in theme")
	}
	return nil
}
