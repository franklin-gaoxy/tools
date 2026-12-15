package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

type historyEntry struct {
	Time         time.Time `json:"time"`
	User         string    `json:"user"`
	UID          int       `json:"uid"`
	Operation    string    `json:"operation"`
	Source       string    `json:"source"`
	Destinations []string  `json:"destinations,omitempty"`
	Description  string    `json:"description"`
	Status       string    `json:"status"`
	Error        string    `json:"error,omitempty"`
}

func historyPath(path string) (string, error) {
	if path != "" {
		return absolutePath(path)
	}
	dir, err := backupStateDir()
	if err != nil {
		return "", fmt.Errorf("locate history file (set the path with --history-file): %w", err)
	}
	return filepath.Join(dir, "history.jsonl"), nil
}

func currentUser() (string, int) {
	uid := os.Geteuid()
	id := strconv.Itoa(uid)
	account, err := user.LookupId(id)
	if err != nil {
		return id, uid
	}
	return account.Username, uid
}

func openHistoryForBackup(path, source string, move bool) (*os.File, error) {
	resolvedHistory, err := resolvePath(path)
	if err != nil {
		return nil, err
	}
	resolvedParent, err := resolvePath(filepath.Dir(source))
	if err != nil {
		return nil, err
	}
	resolvedSource := filepath.Join(resolvedParent, filepath.Base(source))
	if path == source || resolvedHistory == resolvedSource {
		return nil, errors.New("the history file and the source must be different files")
	}
	sourceInfo, _ := os.Lstat(source)
	if move && sourceInfo != nil && sourceInfo.IsDir() && withinDirectory(resolvedSource, resolvedHistory) {
		return nil, errors.New("the history file must be outside a directory being moved")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	file, info, err := openHistory(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND)
	if err != nil {
		return nil, err
	}
	if sourceInfo != nil && os.SameFile(sourceInfo, info) {
		file.Close()
		return nil, errors.New("the history file and the source must be different files")
	}
	return file, nil
}

func openHistory(path string, flags int) (*os.File, os.FileInfo, error) {
	file, err := os.OpenFile(path, flags|unix.O_NONBLOCK, 0o600)
	if err != nil {
		return nil, nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, nil, err
	}
	if !info.Mode().IsRegular() {
		file.Close()
		return nil, nil, fmt.Errorf("history path %q must be a regular file", path)
	}
	return file, info, nil
}

func lockHistory(file *os.File, operation int) error {
	for {
		err := unix.Flock(int(file.Fd()), operation)
		if !errors.Is(err, unix.EINTR) {
			return err
		}
	}
}

func appendHistory(file *os.File, entry historyEntry) error {
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	if err := lockHistory(file, unix.LOCK_EX); err != nil {
		return err
	}
	defer unix.Flock(int(file.Fd()), unix.LOCK_UN)
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if _, err := file.Write(append(data, '\n')); err != nil {
		return errors.Join(err, file.Truncate(info.Size()))
	}
	return file.Sync()
}

func searchHistory(out io.Writer, path string, query []string) error {
	file, _, err := openHistory(path, os.O_RDONLY)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()
	if err := lockHistory(file, unix.LOCK_SH); err != nil {
		return err
	}
	terms := strings.Fields(strings.ToLower(strings.Join(query, " ")))
	reader := bufio.NewReader(file)
	for line := 1; ; line++ {
		data, readErr := reader.ReadBytes('\n')
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return readErr
		}
		if len(data) > 0 {
			var entry historyEntry
			if err := json.Unmarshal(data, &entry); err != nil {
				return fmt.Errorf("%s:%d: parse history entry: %w", path, line, err)
			}
			if entry.matches(terms) {
				if err := entry.print(out); err != nil {
					return err
				}
			}
		}
		if errors.Is(readErr, io.EOF) {
			return nil
		}
	}
}

func (entry historyEntry) print(out io.Writer) error {
	_, err := fmt.Fprintf(out, "%s  %s (UID %d)  %s  %s  %q  ->  %q  %q",
		entry.Time.Format(time.RFC3339Nano), entry.User, entry.UID, entry.Operation,
		entry.Status, entry.Source, entry.Destinations, entry.Description)
	if err != nil {
		return err
	}
	if entry.Error != "" {
		_, err = fmt.Fprintf(out, "  %q", entry.Error)
		if err != nil {
			return err
		}
	}
	_, err = fmt.Fprintln(out)
	return err
}

func (entry historyEntry) matches(terms []string) bool {
	fields := []string{entry.Time.Format(time.RFC3339Nano), entry.User, strconv.Itoa(entry.UID),
		entry.Operation, entry.Source, entry.Description, entry.Status, entry.Error}
	fields = append(fields, entry.Destinations...)
	for index, field := range fields {
		fields[index] = strings.ToLower(field)
	}
	for _, term := range terms {
		found := false
		for _, field := range fields {
			if fuzzyMatch(field, term) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func fuzzyMatch(field, term string) bool {
	wanted := []rune(term)
	next := 0
	for _, char := range field {
		if next < len(wanted) && char == wanted[next] {
			next++
		}
	}
	return next == len(wanted)
}
