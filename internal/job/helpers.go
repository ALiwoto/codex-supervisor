package job

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

func DefaultRoot() (string, error) {
	root, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(root, "codex-supervisor", "jobs"), nil
}

func randomID() string {
	return rand.Text()
}

func validID(id string) bool {
	if len(id) == 0 || len(id) > 80 {
		return false
	}
	for _, character := range id {
		if (character < 'a' || character > 'z') && (character < 'A' || character > 'Z') &&
			(character < '0' || character > '9') && character != '-' && character != '_' {
			return false
		}
	}
	return true
}

func writeJSON(path string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	temporary, err := os.CreateTemp(filepath.Dir(path), ".state-*")
	if err != nil {
		return err
	}

	name := temporary.Name()
	defer os.Remove(name)
	if _, err = temporary.Write(data); err != nil {
		temporary.Close()
		return err
	}

	if err = temporary.Close(); err != nil {
		return err
	}

	return os.Rename(name, path)
}

func readJSON(path string, value any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, value)
}

func terminal(state string) bool {
	return state != "starting" && state != "running"
}

func isDiagnostic(line string) bool {
	lower := strings.ToLower(line)
	return strings.Contains(lower, "error:") || strings.Contains(lower, " error ") ||
		strings.HasPrefix(lower, "error ") || strings.Contains(lower, "fatal ") ||
		strings.Contains(lower, "fatal:") || strings.Contains(lower, "failed") ||
		strings.Contains(lower, "undefined reference") ||
		strings.Contains(lower, "unresolved external")
}

func boundedLine(data []byte) string {
	data = bytes.TrimRight(data, "\r\n")
	const limit = 500
	if len(data) <= limit {
		return string(data)
	}

	end := 0
	for count := 0; count < limit && end < len(data); count++ {
		_, size := utf8.DecodeRune(data[end:])
		end += size
	}
	if end < len(data) {
		return string(data[:end]) + "…"
	}

	return string(data)
}
