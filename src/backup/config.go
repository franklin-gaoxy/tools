package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/pflag"
)

func loadConfig(systemPath, selectedPath string, flags *pflag.FlagSet) (map[string]bool, error) {
	path := systemPath
	if selectedPath != "" {
		var err error
		path, err = absolutePath(selectedPath)
		if err != nil {
			return nil, err
		}
	}
	data, err := os.ReadFile(path)
	if selectedPath == "" && errors.Is(err, os.ErrNotExist) {
		var homeErr error
		path, homeErr = userConfigPath()
		if homeErr != nil {
			return nil, nil
		}
		data, err = os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
	}
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}
	configured := make(map[string]bool)
	for index, line := range strings.Split(strings.TrimPrefix(string(data), "\uFEFF"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, err := applyConfigLine(flags, line)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, index+1, err)
		}
		configured[key] = true
	}
	return configured, nil
}

func applyConfigLine(flags *pflag.FlagSet, line string) (string, error) {
	key, value, found := strings.Cut(line, "=")
	if !found {
		return "", errors.New("config entries must use key=value")
	}
	key = strings.TrimSpace(key)
	flag := flags.Lookup(key)
	if flag == nil {
		return "", fmt.Errorf("unknown config key %q", key)
	}
	if flag.Changed {
		return key, nil
	}
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, `"`) {
		var err error
		value, err = strconv.Unquote(value)
		if err != nil {
			return "", fmt.Errorf("invalid quoted value for config key %q: %w", key, err)
		}
	}
	if err := flag.Value.Set(value); err != nil {
		return "", fmt.Errorf("invalid value for config key %q: %w", key, err)
	}
	return key, nil
}

func userConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".backup.conf"), nil
}

func configEntry(flag *pflag.Flag, value string) string {
	if flag.Value.Type() == "string" {
		value = strconv.Quote(value)
	}
	return flag.Name + "=" + value
}

func printConfig(out io.Writer, settings *pflag.FlagSet) error {
	var config strings.Builder
	settings.VisitAll(func(flag *pflag.Flag) {
		fmt.Fprintln(&config, configEntry(flag, flag.Value.String()))
	})
	_, err := io.WriteString(out, config.String())
	return err
}

func initializeConfig(selectedPath string, settings *pflag.FlagSet) (string, error) {
	var path string
	var err error
	if selectedPath == "" {
		path, err = userConfigPath()
	} else {
		path, err = absolutePath(selectedPath)
	}
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	var template strings.Builder
	template.WriteString("# backup configuration. Uncomment an option to override its default.\n")
	settings.VisitAll(func(flag *pflag.Flag) {
		fmt.Fprintf(&template, "\n# %s\n# %s\n", flag.Usage, configEntry(flag, flag.DefValue))
	})
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", fmt.Errorf("create config %q: %w", path, err)
	}
	_, writeErr := file.WriteString(template.String())
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return "", fmt.Errorf("write config %q: %w", path, errors.Join(err, os.Remove(path)))
	}
	return path, nil
}

func absolutePath(path string) (string, error) {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(home, strings.TrimPrefix(path, "~"))
	}
	return filepath.Abs(path)
}
