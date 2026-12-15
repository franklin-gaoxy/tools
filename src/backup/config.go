package main

import (
	"errors"
	"fmt"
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
		return nil, fmt.Errorf("读取配置 %q: %w", path, err)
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
		return "", errors.New("配置项应使用 键=值")
	}
	key = strings.TrimSpace(key)
	flag := flags.Lookup(key)
	if flag == nil {
		return "", fmt.Errorf("未知配置项 %q", key)
	}
	if flag.Changed {
		return key, nil
	}
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, `"`) {
		var err error
		value, err = strconv.Unquote(value)
		if err != nil {
			return "", fmt.Errorf("配置项 %q 的引号格式无效: %w", key, err)
		}
	}
	if err := flag.Value.Set(value); err != nil {
		return "", fmt.Errorf("配置项 %q 的值无效: %w", key, err)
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
	template.WriteString("# backup 配置。取消注释后可修改对应选项。\n")
	settings.VisitAll(func(flag *pflag.Flag) {
		value := flag.DefValue
		if flag.Value.Type() == "string" {
			value = strconv.Quote(value)
		}
		fmt.Fprintf(&template, "\n# %s\n# %s=%s\n", flag.Usage, flag.Name, value)
	})
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", fmt.Errorf("创建配置 %q: %w", path, err)
	}
	_, writeErr := file.WriteString(template.String())
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return "", fmt.Errorf("写入配置 %q: %w", path, errors.Join(err, os.Remove(path)))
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
