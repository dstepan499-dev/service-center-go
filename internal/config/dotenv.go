package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LoadEnv loads the first available .env: working directory, then executable
// directory. Existing environment variables (including empty ones) take priority.
func LoadEnv() error {
	executable, err := os.Executable()
	if err != nil {
		return loadEnvPaths(".env")
	}
	return loadEnvPaths(".env", filepath.Join(filepath.Dir(executable), ".env"))
}

func loadEnvPaths(paths ...string) error {
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("чтение .env: %w", err)
		}
		values, err := parseEnv(string(data))
		if err != nil {
			return fmt.Errorf("файл %s: %w", path, err)
		}
		for key, value := range values {
			if _, exists := os.LookupEnv(key); !exists {
				if err := os.Setenv(key, value); err != nil {
					return fmt.Errorf("не удалось установить переменную %s", key)
				}
			}
		}
		return nil
	}
	return nil
}

// Supported syntax: KEY=value, optional export, single/double quotes, comments.
// Values are literal: no variable interpolation, escapes or multiline values.
func parseEnv(data string) (map[string]string, error) {
	values := make(map[string]string)
	scanner := bufio.NewScanner(strings.NewReader(strings.TrimPrefix(data, "\ufeff")))
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		if strings.HasPrefix(text, "export ") || strings.HasPrefix(text, "export\t") {
			text = strings.TrimSpace(text[len("export"):])
		}
		key, value, ok := strings.Cut(text, "=")
		key = strings.TrimSpace(key)
		if !ok || !validEnvKey(key) {
			return nil, fmt.Errorf(".env: строка %d: ожидается KEY=value", line)
		}
		value = strings.TrimSpace(value)
		if len(value) > 0 && (value[0] == '\'' || value[0] == '"') {
			end := strings.IndexByte(value[1:], value[0])
			if end < 0 {
				return nil, fmt.Errorf(".env: строка %d: незакрытая кавычка", line)
			}
			end++
			tail := strings.TrimSpace(value[end+1:])
			if tail != "" && !strings.HasPrefix(tail, "#") {
				return nil, fmt.Errorf(".env: строка %d: лишний текст после кавычек", line)
			}
			value = value[1:end]
		} else {
			for i := 0; i < len(value); i++ {
				if value[i] == '#' && (i == 0 || value[i-1] == ' ' || value[i-1] == '\t') {
					value = strings.TrimSpace(value[:i])
					break
				}
			}
		}
		values[key] = value
	}
	if scanner.Err() != nil {
		return nil, fmt.Errorf(".env: ошибка чтения строки %d (максимум 64 КиБ)", line+1)
	}
	return values, nil
}

func validEnvKey(key string) bool {
	if key == "" {
		return false
	}
	for i, c := range key {
		if c != '_' && !(c >= 'A' && c <= 'Z') && !(c >= 'a' && c <= 'z') && !(i > 0 && c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}
