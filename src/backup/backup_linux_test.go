package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestConfigOrderAndExplicitFalse(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	system := filepath.Join(home, "system.conf")
	writeFixture(t, filepath.Join(home, ".backup.conf"), "move=true\nprint=false\ntime-format=HOME\n")
	writeFixture(t, system, "move=true\ntime-format=SYSTEM\n")
	source := filepath.Join(home, "report")
	writeFixture(t, source, "original")

	output, err := executeTestCommand(system, "--move=false", source)
	if err != nil || strings.TrimSpace(output) != source+".SYSTEM" {
		t.Fatalf("system configuration and explicit false: output %q, err %v", output, err)
	}
	assertContent(t, source, "original")
	assertContent(t, source+".SYSTEM", "original")

	if err := os.Remove(system); err != nil {
		t.Fatal(err)
	}
	output, err = executeTestCommand(system, source)
	if err != nil || output != "" {
		t.Fatalf("home fallback: output %q, err %v", output, err)
	}
	assertContent(t, source+".HOME", "original")
	assertMissing(t, source)
}

func TestConfigCommandPrintsEffectiveOptions(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	system := filepath.Join(home, "missing.conf")
	output, err := executeTestCommand(system, "config")
	if err != nil || !strings.Contains(output, "move=false\n") || !strings.Contains(output, "time-format=\"%Y%m%d-%H%M%S\"\n") {
		t.Fatalf("default config output %q, err %v", output, err)
	}
	custom := filepath.Join(home, "custom.conf")
	writeFixture(t, custom, "move=true\ncopy-dir=/backups\nprint=false\ndescription=\"first\\nsecond\"\n")
	output, err = executeTestCommand(system, "config", "--config", custom, "--move=false", "-t", "%F_%N")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"move=false", "copy-dir=\"/backups\"", "extra-copy=true", "print=false", "description=\"first\\nsecond\"", "time-format=\"%F_%N\""} {
		if !strings.Contains(output, line+"\n") {
			t.Errorf("config output missing %q: %q", line, output)
		}
	}
	writeFixture(t, custom, output)
	reloaded, err := executeTestCommand(system, "config", "--config", custom)
	if err != nil || reloaded != output {
		t.Fatalf("round-tripped config output %q, err %v", reloaded, err)
	}
}

func TestTimeCommandUsesConfigAndFlags(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	system := filepath.Join(home, "missing.conf")
	custom := filepath.Join(home, "custom.conf")
	writeFixture(t, custom, "time-format=clock-%F_%H-%M-%S_%N\ntime-zone=Asia/Shanghai\nmove=true\n")
	if err := writeBatchTime(time.Date(2025, 2, 3, 14, 5, 6, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	shanghai, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		args   []string
		layout string
		zone   *time.Location
	}{
		{"default format", []string{"time", "--time-zone", "UTC"}, "20060102-150405", time.UTC},
		{"configured format and zone", []string{"time", "--config", custom}, "clock-2006-01-02_15-04-05_0", shanghai},
		{"flag overrides", []string{"time", "--config", custom, "-t", "%F/%H:%M:%S", "--time-zone", "UTC"}, "2006-01-02/15:04:05", time.UTC},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			before := time.Now().Truncate(time.Second)
			output, err := executeTestCommand(system, test.args...)
			if err != nil {
				t.Fatal(err)
			}
			got, err := time.ParseInLocation(test.layout, strings.TrimSpace(output), test.zone)
			if err != nil || got.Before(before) || got.After(time.Now()) {
				t.Fatalf("output %q is not a current timestamp in %s, err %v", output, test.zone, err)
			}
		})
	}
}

func TestMoveAndExtraCopyUseSameAvailableName(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "data")
	extra := filepath.Join(root, "extra")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(extra, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(source, "file"), "original")
	if err := os.Symlink("file", filepath.Join(source, "link")); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, source+".20260203-040506", "local collision")
	writeFixture(t, filepath.Join(extra, "data.20260203-040506.1"), "extra collision")
	opts := options{move: true, extraCopy: true, copyDir: extra, timeFormat: "20060102-150405", timeZone: "UTC", separator: "."}
	paths, err := createBackup(context.Background(), source, opts, time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC))
	if err != nil || len(paths) != 2 {
		t.Fatalf("paths %q, err %v", paths, err)
	}
	for _, path := range paths {
		if filepath.Base(path) != "data.20260203-040506.2" {
			t.Errorf("unexpected backup name %q", path)
		}
		assertContent(t, filepath.Join(path, "file"), "original")
		if target, err := os.Readlink(filepath.Join(path, "link")); err != nil || target != "file" {
			t.Errorf("backup link points to %q, err %v", target, err)
		}
	}
	assertMissing(t, source)
	assertMissing(t, filepath.Join(extra, "data.20260203-040506"))
	assertContent(t, source+".20260203-040506", "local collision")
	assertContent(t, filepath.Join(extra, "data.20260203-040506.1"), "extra collision")
}

func TestPercentTimeFormat(t *testing.T) {
	now := time.Date(2025, 4, 5, 6, 30, 25, 0, time.UTC)
	tests := []struct {
		format string
		first  string
		retry  string
	}{
		{"%Y-%y-%m-%d_%H-%I-%M-%S", "file.2025-25-04-05_14-02-30-25", "file.2025-25-04-05_14-02-30-25.2"},
		{"%F_%T_2006_%%N", "file.2025-04-05_14:30:25_2006_%N", "file.2025-04-05_14:30:25_2006_%N.2"},
		{"%N_%F_%N", "file.0_2025-04-05_0", "file.2_2025-04-05_2"},
		{"20060102-150405", "file.20250405-143025", "file.20250405-143025.2"},
	}
	for _, test := range tests {
		opts := options{timeFormat: test.format, timeZone: "Asia/Shanghai", separator: "."}
		pattern, err := backupName("file", opts, now)
		if err != nil {
			t.Fatalf("format %q: %v", test.format, err)
		}
		if first, retry := pattern.name(0), pattern.name(2); first != test.first || retry != test.retry {
			t.Errorf("format %q yielded %q and %q, want %q and %q", test.format, first, retry, test.first, test.retry)
		}
	}
	for _, format := range []string{"%Q", "%Y%", "%Y/%m"} {
		opts := options{timeFormat: format, timeZone: "UTC", separator: "."}
		if _, err := backupName("file", opts, now); err == nil {
			t.Errorf("invalid format %q was accepted", format)
		}
	}
}

func TestSequencePlaceholderAcrossDestinations(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "file")
	extra := filepath.Join(root, "extra")
	config := filepath.Join(root, "backup.conf")
	if err := os.Mkdir(extra, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, config, "time-format=%N-copy\n")
	writeFixture(t, source, "original")
	writeFixture(t, source+".1-copy", "local collision")
	writeFixture(t, filepath.Join(extra, "file.2-copy"), "extra collision")

	for _, name := range []string{"file.0-copy", "file.3-copy"} {
		local := filepath.Join(root, name)
		secondary := filepath.Join(extra, name)
		output, err := executeTestCommand(config, source, "-c", extra)
		if err != nil || output != local+"\n"+secondary+"\n" {
			t.Fatalf("want backups named %q, output %q, err %v", name, output, err)
		}
		assertContent(t, local, "original")
		assertContent(t, secondary, "original")
	}
	assertContent(t, source+".1-copy", "local collision")
	assertContent(t, filepath.Join(extra, "file.2-copy"), "extra collision")
	assertMissing(t, filepath.Join(extra, "file.1-copy"))
	assertMissing(t, source+".2-copy")
}

func TestCopyDirEnablesExtraCopy(t *testing.T) {
	tests := []struct {
		name       string
		config     string
		setDir     bool
		disable    bool
		wantSecond bool
	}{
		{name: "flag", config: "extra-copy=false\n", setDir: true, wantSecond: true},
		{name: "config", wantSecond: true},
		{name: "config disabled", config: "extra-copy=false\n"},
		{name: "flag disabled", config: "extra-copy=true\n", setDir: true, disable: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			source := filepath.Join(root, "file")
			extra := filepath.Join(root, "extra")
			config := filepath.Join(root, "backup.conf")
			configuredDir := extra
			if test.setDir {
				configuredDir = filepath.Join(root, "configured-extra")
			}
			writeFixture(t, source, "original")
			writeFixture(t, config, "time-format=STAMP\ncopy-dir="+configuredDir+"\n"+test.config)
			args := []string{source}
			if test.setDir {
				args = append(args, "-c", extra)
			}
			if test.disable {
				args = append(args, "-n=false")
			}
			if _, err := executeTestCommand(config, args...); err != nil {
				t.Fatal(err)
			}
			assertContent(t, source+".STAMP", "original")
			second := filepath.Join(extra, "file.STAMP")
			if test.wantSecond {
				assertContent(t, second, "original")
			} else {
				assertMissing(t, second)
			}
			if test.setDir {
				assertMissing(t, configuredDir)
			}
		})
	}
}

func TestInitAndExplicitConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	system := filepath.Join(home, "system.conf")
	writeFixture(t, system, "invalid system configuration\n")
	userConfig := filepath.Join(home, ".backup.conf")
	output, err := executeTestCommand(system, "init")
	if err != nil || strings.TrimSpace(output) != userConfig {
		t.Fatalf("init output %q, err %v", output, err)
	}
	data, err := os.ReadFile(userConfig)
	if err != nil || !strings.Contains(string(data), "# print=true") || strings.Contains(string(data), "# config=") || strings.ContainsFunc(string(data), func(r rune) bool { return r > 127 }) {
		t.Fatalf("unexpected config template: %q, err %v", data, err)
	}
	custom := filepath.Join(home, "custom", "backup.conf")
	if _, err := executeTestCommand(system, "--config", custom, "init"); err != nil {
		t.Fatal(err)
	}
	assertContent(t, custom, string(data))
	customValues := "move=true\ntime-format=CUSTOM\nrecord=true\nhistory-file=~/custom-history.jsonl\n"
	writeFixture(t, custom, customValues)
	if _, err := executeTestCommand(system, "init", "--config", custom); !errors.Is(err, os.ErrExist) {
		t.Fatalf("reinitializing config returned %v", err)
	}
	assertContent(t, custom, customValues)
	source := filepath.Join(home, "file")
	writeFixture(t, source, "original")
	if _, err := executeTestCommand(system, source, "--config", custom, "--move=false"); err != nil {
		t.Fatal(err)
	}
	assertContent(t, source, "original")
	assertContent(t, source+".CUSTOM", "original")
	output, err = executeTestCommand(system, "history", "--config", custom, "file")
	if err != nil || !strings.Contains(output, "file.CUSTOM") {
		t.Fatalf("history output %q, err %v", output, err)
	}
	if _, err := executeTestCommand(system, source, "--config", custom+".missing"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("explicit missing config returned %v", err)
	}
}

func TestBatchTimestampAcrossInvocations(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	config := filepath.Join(root, "backup.conf")
	writeFixture(t, config, "time-format=%F_%H-%M-%S\ntime-zone=UTC\nrecord=true\nhistory-file=~/history.jsonl\n")
	source := filepath.Join(root, "file")
	writeFixture(t, source, "original")
	if _, err := executeTestCommand(config, "batch", source); err == nil || !strings.Contains(err.Error(), "no active batch") {
		t.Fatalf("backup without an active batch returned %v", err)
	}
	if _, err := executeTestCommand(config, "batch", "init"); err != nil {
		t.Fatal(err)
	}
	started, err := readBatchTime()
	if err != nil || started.IsZero() {
		t.Fatalf("batch init saved %v, err %v", started, err)
	}
	// Use an earlier timestamp to distinguish the saved time from the operation time.
	fixed := time.Date(2025, 2, 3, 14, 5, 6, 0, time.UTC)
	if err := writeBatchTime(fixed); err != nil {
		t.Fatal(err)
	}
	extra := filepath.Join(root, "extra")
	if _, err := executeTestCommand(config, "batch", source, "-c", extra, "-d", "first batch backup"); err != nil {
		t.Fatal(err)
	}
	assertContent(t, source+".2025-02-03_14-05-06", "original")
	assertContent(t, filepath.Join(extra, "file.2025-02-03_14-05-06"), "original")
	second := filepath.Join(root, "second")
	writeFixture(t, second, "another file")
	if _, err := executeTestCommand(config, "batch", "-m", second); err != nil {
		t.Fatal(err)
	}
	assertMissing(t, second)
	assertContent(t, second+".2025-02-03_14-05-06", "another file")
	output, err := executeTestCommand(config, "batch", source, "--time-format", "%F_%I", "-p=false")
	if err != nil || output != "" {
		t.Fatalf("batch flag overrides: output %q, err %v", output, err)
	}
	assertContent(t, source+".2025-02-03_02", "original")
	defaults := filepath.Join(root, "defaults.conf")
	writeFixture(t, defaults, "")
	if _, err := executeTestCommand(config, "batch", source, "--config", defaults, "--time-zone", "UTC"); err != nil {
		t.Fatal(err)
	}
	assertContent(t, source+".20250203-140506", "original")
	data, err := os.ReadFile(filepath.Join(root, "history.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	var record historyEntry
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&record); err != nil {
		t.Fatal(err)
	}
	if record.Time.Equal(fixed) || record.Description != "first batch backup" {
		t.Fatalf("incorrect batch history entry: %+v", record)
	}
	if _, err := executeTestCommand(config, "batch", "init"); err != nil {
		t.Fatal(err)
	}
	refreshed, err := readBatchTime()
	if err != nil || refreshed.Equal(fixed) {
		t.Fatalf("batch init did not refresh the timestamp: %v, err %v", refreshed, err)
	}
	if _, err := executeTestCommand(config, "batch", "end"); err != nil {
		t.Fatal(err)
	}
	if _, err := executeTestCommand(config, "batch", source); err == nil || !strings.Contains(err.Error(), "no active batch") {
		t.Fatalf("backup after batch end returned %v", err)
	}
}

func TestDefaultHelpIsEnglish(t *testing.T) {
	for _, args := range [][]string{{"-h"}, {"batch", "-h"}} {
		output, err := executeTestCommand(filepath.Join(t.TempDir(), "no-config"), args...)
		if err != nil || !strings.Contains(output, "Usage:") || !strings.Contains(output, "--time-format") || strings.ContainsFunc(output, func(r rune) bool { return r > 127 }) {
			t.Fatalf("help for %q: output %q, err %v", args, output, err)
		}
	}
}

func TestHistorySearchFindsSuccessAndFailure(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	system := filepath.Join(home, "no-system-config")
	logPath := filepath.Join(home, "journal.jsonl")
	writeFixture(t, filepath.Join(home, ".backup.conf"), "record=true\nhistory-file=~/journal.jsonl\n")
	source := filepath.Join(home, "ProductionDatabase")
	writeFixture(t, source, "data")
	if _, err := executeTestCommand(system, "-d", "升级前全量备份", source); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(home, "MissingFile")
	if _, err := executeTestCommand(system, "-m", missing); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing source returned %v", err)
	}
	output, err := executeTestCommand(system, "history", "PRDDB", "升前")
	if err != nil || !strings.Contains(output, "升级前全量备份") || strings.Contains(output, "MissingFile") {
		t.Fatalf("fuzzy search: output %q, err %v", output, err)
	}
	output, err = executeTestCommand(system, "history", "--history-file", logPath, "failed", "missingfile")
	if err != nil || !strings.Contains(output, "MissingFile") || strings.Contains(output, "ProductionDatabase") {
		t.Fatalf("failed search: output %q, err %v", output, err)
	}
}

func TestMoveResolvesParentAfterSymlink(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	actualParent := filepath.Join(root, "actual")
	child := filepath.Join(actualParent, "child")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(child, link); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(root, "file"), "unrelated")
	writeFixture(t, filepath.Join(actualParent, "file"), "original")
	if _, err := executeTestCommand(filepath.Join(root, "no-config"), "-m", "-t", "STAMP", link+"/../file"); err != nil {
		t.Fatal(err)
	}
	assertContent(t, filepath.Join(root, "file"), "unrelated")
	assertContent(t, filepath.Join(actualParent, "file.STAMP"), "original")
	assertMissing(t, filepath.Join(actualParent, "file"))
}

func executeTestCommand(system string, args ...string) (string, error) {
	cmd := newCommand(system)
	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return output.String(), err
}

func writeFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func assertContent(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil || string(data) != want {
		t.Fatalf("%s contains %q, want %q, err %v", path, data, want, err)
	}
}

func assertMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected %s to be absent, err %v", path, err)
	}
}
