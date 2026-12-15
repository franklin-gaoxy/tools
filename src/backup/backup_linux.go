package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

func sourcePath(path string) (string, error) {
	if path == "" {
		return "", errors.New("the source path must be nonempty")
	}
	if !filepath.IsAbs(path) {
		cwd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		path = cwd + "/" + path
	}
	path = strings.TrimRight(path, "/")
	if path == "" {
		return "/", nil
	}
	// Resolve the parent before cleaning .. and preserve a symlink at the leaf.
	parent, name := filepath.Split(path)
	resolvedParent, err := filepath.EvalSymlinks(parent)
	if err != nil {
		// Keep the original spelling so a failed lookup can be recorded accurately.
		return path, nil
	}
	return filepath.Join(resolvedParent, name), nil
}

func createBackup(ctx context.Context, source string, opts options, now time.Time) (paths []string, err error) {
	if source == string(filepath.Separator) {
		return nil, errors.New("the root directory has no sibling backup path")
	}
	info, err := os.Lstat(source)
	if err != nil {
		return nil, err
	}
	pattern, err := backupName(filepath.Base(source), opts, now)
	if err != nil {
		return nil, err
	}
	parent := filepath.Dir(source)
	var extraDir string
	if opts.extraCopy {
		extraDir, err = extraDirectory(opts.copyDir, parent, source, info)
		if err != nil {
			return nil, err
		}
	}

	localPending := source
	if !opts.move {
		stage, stageErr := os.MkdirTemp(parent, ".backup-*")
		if stageErr != nil {
			return nil, stageErr
		}
		defer func() { err = errors.Join(err, os.RemoveAll(stage)) }()
		localPending = filepath.Join(stage, "item")
		if err := copyArchive(ctx, source, localPending); err != nil {
			return nil, err
		}
	}

	var extraPending string
	if extraDir != "" {
		stage, stageErr := os.MkdirTemp(extraDir, ".backup-*")
		if stageErr != nil {
			return nil, stageErr
		}
		defer func() { err = errors.Join(err, os.RemoveAll(stage)) }()
		extraPending = filepath.Join(stage, "item")
		if err := copyArchive(ctx, localPending, extraPending); err != nil {
			return nil, err
		}
	}
	return publishBackup(ctx, pattern, parent, localPending, extraDir, extraPending)
}

func extraDirectory(arg, parent, source string, sourceInfo os.FileInfo) (string, error) {
	if arg == "" {
		return "", errors.New("an extra copy requires -c or the copy-dir config setting")
	}
	dir, err := absolutePath(arg)
	if err != nil {
		return "", err
	}
	resolvedDir, err := resolvePath(dir)
	if err != nil {
		return "", err
	}
	resolvedParent, err := filepath.EvalSymlinks(parent)
	if err != nil {
		return "", err
	}
	if resolvedDir == resolvedParent {
		return "", errors.New("the extra copy directory must differ from the source's parent directory")
	}
	if sourceInfo.IsDir() && withinDirectory(filepath.Join(resolvedParent, filepath.Base(source)), resolvedDir) {
		return "", errors.New("the extra copy directory must be outside the source directory")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dirInfo, err := os.Stat(dir)
	if err != nil {
		return "", err
	}
	parentInfo, err := os.Stat(parent)
	if err != nil {
		return "", err
	}
	if os.SameFile(dirInfo, parentInfo) {
		return "", errors.New("the extra copy directory must differ from the source's parent directory")
	}
	return dir, nil
}

// Resolve symlinks in the existing prefix, even if the destination is new.
func resolvePath(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if !errors.Is(err, os.ErrNotExist) {
		return resolved, err
	}
	parent := filepath.Dir(path)
	if parent == path {
		return "", err
	}
	resolved, err = resolvePath(parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(resolved, filepath.Base(path)), nil
}

func withinDirectory(dir, path string) bool {
	return path == dir || strings.HasPrefix(path, strings.TrimRight(dir, string(filepath.Separator))+string(filepath.Separator))
}

func copyArchive(ctx context.Context, source, dest string) error {
	cmd := exec.CommandContext(ctx, "cp", "-aT", "--", source, dest)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	output, err := cmd.CombinedOutput()
	if err != nil {
		if detail := strings.TrimSpace(string(output)); detail != "" {
			return fmt.Errorf("copy %q: %w (%s)", source, err, detail)
		}
		return fmt.Errorf("copy %q: %w", source, err)
	}
	return nil
}

func renameWithoutReplace(oldPath, newPath string) error {
	if err := unix.Renameat2(unix.AT_FDCWD, oldPath, unix.AT_FDCWD, newPath, unix.RENAME_NOREPLACE); err != nil {
		return &os.LinkError{Op: "rename", Old: oldPath, New: newPath, Err: err}
	}
	return nil
}

func publishBackup(ctx context.Context, pattern backupNamePattern, parent, localPending, extraDir, extraPending string) ([]string, error) {
	for sequence := 0; ; sequence++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		name := pattern.name(sequence)
		local := filepath.Join(parent, name)
		var extra string
		if extraPending != "" {
			extra = filepath.Join(extraDir, name)
			if err := renameWithoutReplace(extraPending, extra); errors.Is(err, os.ErrExist) {
				continue
			} else if err != nil {
				return nil, err
			}
		}
		if err := renameWithoutReplace(localPending, local); err != nil {
			// Publish the sibling last so a failed extra copy cannot move the source.
			if extra != "" {
				if rollbackErr := renameWithoutReplace(extra, extraPending); rollbackErr != nil {
					return []string{extra}, errors.Join(err, fmt.Errorf("roll back extra copy %q: %w", extra, rollbackErr))
				}
			}
			if errors.Is(err, os.ErrExist) {
				continue
			}
			return nil, err
		}
		if extra != "" {
			return []string{local, extra}, nil
		}
		return []string{local}, nil
	}
}
