package config

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

// ReadDotenv reads a .env file. A missing file is not an error.
func ReadDotenv(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]string{}, nil
	}

	if err != nil {
		return nil, err
	}

	defer f.Close()

	vars, err := ParseDotenv(f)
	if err != nil {
		return nil, fmt.Errorf("%s:%w", path, err)
	}

	return vars, nil
}

// ParseDotenv parses KEY=VALUE lines. Supported: blank lines, # comments,
// an optional `export ` prefix, 'single' quotes taken literally and
// "double" quotes with \n \t \" \\ escapes. Unquoted values end at " #".
func ParseDotenv(r io.Reader) (map[string]string, error) {
	vars := map[string]string{}
	sc := bufio.NewScanner(r)

	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || line[0] == '#' {
			continue
		}

		line = strings.TrimPrefix(line, "export ")

		key, raw, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !ok || !validKey(key) {
			return nil, fmt.Errorf("%d: expected KEY=VALUE", n)
		}

		value, err := parseValue(strings.TrimSpace(raw))
		if err != nil {
			return nil, fmt.Errorf("%d: %s: %w", n, key, err)
		}

		vars[key] = value
	}

	return vars, sc.Err()
}

func parseValue(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}

	switch raw[0] {
	case '\'':
		end := strings.IndexByte(raw[1:], '\'')
		if end < 0 {
			return "", errors.New("unterminated single quote")
		}
		return raw[1 : end+1], trailing(raw[end+2:])
	case '"':
		var b strings.Builder
		for i := 1; i < len(raw); i++ {
			c := raw[i]
			switch {
			case c == '"':
				return b.String(), trailing(raw[i+1:])
			case c == '\\' && i+1 < len(raw):
				i++
				switch raw[i] {
				case 'n':
					b.WriteByte('\n')
				case 't':
					b.WriteByte('\t')
				default:
					b.WriteByte(raw[i])
				}
			default:
				b.WriteByte(c)
			}
		}
		return "", errors.New("unterminated double quote")
	}

	if i := strings.Index(raw, " #"); i >= 0 {
		raw = raw[:i]
	}

	return strings.TrimSpace(raw), nil
}

func trailing(rest string) error {
	rest = strings.TrimSpace(rest)

	if rest != "" && rest[0] != '#' {
		return errors.New("unexpected text after closing quote")
	}

	return nil
}

func validKey(key string) bool {
	if key == "" {
		return false
	}

	for i, c := range key {
		letter := c == '_' || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
		if !letter && (i == 0 || c < '0' || c > '9') {
			return false
		}
	}

	return true
}
