package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const batchTimeFile = "batch-time"

func newBatchCommand() *cobra.Command {
	batch := &cobra.Command{
		Use:     "batch <file-or-directory>",
		Short:   "Back up a file or directory using a shared timestamp",
		Example: "  backup batch init\n  backup batch report.txt -c /mnt/backups\n  backup batch -m ./project\n  backup batch end",
		Args:    cobra.ExactArgs(1),
	}
	batch.AddCommand(&cobra.Command{
		Use:   "init",
		Short: "Start a batch or refresh its timestamp",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			now := time.Now().UTC()
			if err := writeBatchTime(now); err != nil {
				return err
			}
			_, err := fmt.Fprintln(cmd.OutOrStdout(), "Batch timestamp:", now.Format(time.RFC3339Nano))
			return err
		},
	}, &cobra.Command{
		Use:   "end",
		Short: "End the current batch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			dir, err := backupStateDir()
			if err != nil {
				return err
			}
			if err := os.Remove(filepath.Join(dir, batchTimeFile)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("end batch: %w", err)
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), "Batch ended.")
			return err
		},
	})
	return batch
}

func backupStateDir() (string, error) {
	state := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(state) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		state = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(state, "backup"), nil
}

func writeBatchTime(now time.Time) error {
	dir, err := backupStateDir()
	if err != nil {
		return fmt.Errorf("locate batch state: %w", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".batch-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := fmt.Fprintln(file, now.UTC().Format(time.RFC3339Nano))
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return fmt.Errorf("write batch timestamp: %w", err)
	}
	// Replace the timestamp atomically so concurrent backups read a complete value.
	return os.Rename(file.Name(), filepath.Join(dir, batchTimeFile))
}

func readBatchTime() (time.Time, error) {
	dir, err := backupStateDir()
	if err != nil {
		return time.Time{}, fmt.Errorf("locate batch state: %w", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, batchTimeFile))
	if errors.Is(err, os.ErrNotExist) {
		return time.Time{}, errors.New("no active batch. Run backup batch init first")
	}
	if err != nil {
		return time.Time{}, err
	}
	now, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(string(data)))
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid batch timestamp (run backup batch init to refresh it): %w", err)
	}
	return now, nil
}
