package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const version = "v1.2.0"

type options struct {
	move        bool
	extraCopy   bool
	copyDir     string
	print       bool
	timeFormat  string
	timeZone    string
	separator   string
	record      bool
	description string
	historyFile string
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := newCommand("/etc/backup.conf").ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "backup:", err)
		os.Exit(1)
	}
}

func newCommand(systemConfig string) *cobra.Command {
	var opts options
	var configFile string
	root := &cobra.Command{
		Use:           "backup <file-or-directory>",
		Short:         "Create timestamped backups of files and directories",
		Version:       version,
		Args:          cobra.ExactArgs(1),
		SilenceErrors: true,
		SilenceUsage:  true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}
	root.PersistentFlags().StringVar(&opts.historyFile, "history-file", "", "Path to the history file (defaults to the XDG state directory)")
	root.PersistentFlags().StringVar(&configFile, "config", "", "Path to the configuration file")
	root.PersistentPreRunE = func(_ *cobra.Command, _ []string) error {
		if root.PersistentFlags().Changed("config") && configFile == "" {
			return errors.New("--config requires a nonempty path")
		}
		return nil
	}

	settingsFor := func(command *cobra.Command) *pflag.FlagSet {
		settings := pflag.NewFlagSet("settings", pflag.ContinueOnError)
		settings.AddFlagSet(command.Flags())
		settings.AddFlag(root.PersistentFlags().Lookup("history-file"))
		return settings
	}
	readSettings := func(settings *pflag.FlagSet) error {
		configured, err := loadConfig(systemConfig, configFile, settings)
		if err != nil {
			return err
		}
		if !settings.Changed("extra-copy") {
			if settings.Changed("copy-dir") {
				opts.extraCopy = true
			} else if !configured["extra-copy"] {
				opts.extraCopy = opts.copyDir != ""
			}
		}
		return nil
	}
	configureBackup := func(command *cobra.Command, useBatchTime bool) *pflag.FlagSet {
		addBackupFlags(command.Flags(), &opts)
		settings := settingsFor(command)
		command.RunE = func(cmd *cobra.Command, args []string) error {
			if err := readSettings(settings); err != nil {
				return err
			}
			var batchTime time.Time
			if useBatchTime {
				var err error
				batchTime, err = readBatchTime()
				if err != nil {
					return err
				}
			}
			return runBackup(cmd, args[0], opts, batchTime)
		}
		return settings
	}
	settings := configureBackup(root, false)
	batch := newBatchCommand()
	configureBackup(batch, true)
	root.AddCommand(batch)
	root.Example = "  backup report.txt -c /mnt/backups\n  backup --config /opt/backup/backup.conf -m ./project\n  backup batch init\n  backup history project release"
	root.AddCommand(&cobra.Command{
		Use:     "init",
		Short:   "Write a config template (defaults to ~/.backup.conf)",
		Example: "  backup init\n  backup init --config /opt/backup/backup.conf",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := initializeConfig(configFile, settings)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), path)
			return err
		},
	})
	root.AddCommand(&cobra.Command{
		Use:   "history [keywords...]",
		Short: "List and search backup history",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := readSettings(settings); err != nil {
				return err
			}
			path, err := historyPath(opts.historyFile)
			if err != nil {
				return err
			}
			return searchHistory(cmd.OutOrStdout(), path, args)
		},
	})
	showConfig := &cobra.Command{
		Use:     "config",
		Short:   "Print the effective configuration, including defaults",
		Example: "  backup config\n  backup config --config /opt/backup/backup.conf --move=false",
		Args:    cobra.NoArgs,
	}
	addBackupFlags(showConfig.Flags(), &opts)
	configSettings := settingsFor(showConfig)
	showConfig.RunE = func(cmd *cobra.Command, _ []string) error {
		if err := readSettings(configSettings); err != nil {
			return err
		}
		return printConfig(cmd.OutOrStdout(), configSettings)
	}
	showTime := &cobra.Command{
		Use:     "time",
		Short:   "Print the current time using the configured time format",
		Example: "  backup time\n  backup time -t '%Y-%m-%d %H:%M:%S' --time-zone UTC",
		Args:    cobra.NoArgs,
	}
	addTimeFlags(showTime.Flags(), &opts)
	timeSettings := settingsFor(showTime)
	timeSettings.AddFlagSet(settings)
	showTime.RunE = func(cmd *cobra.Command, _ []string) error {
		if err := readSettings(timeSettings); err != nil {
			return err
		}
		pattern, err := formatTime(opts.timeFormat, opts.timeZone, time.Now())
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), pattern.name(0))
		return err
	}
	root.AddCommand(showConfig, showTime)
	return root
}

func addBackupFlags(flags *pflag.FlagSet, opts *options) {
	flags.BoolVarP(&opts.move, "move", "m", false, "Move the source to its backup path next to the original")
	flags.BoolVarP(&opts.extraCopy, "extra-copy", "n", false, "Create a second copy in --copy-dir")
	flags.StringVarP(&opts.copyDir, "copy-dir", "c", "", "Create a second copy in this directory")
	flags.BoolVarP(&opts.print, "print", "p", true, "Print the backup paths")
	addTimeFlags(flags, opts)
	flags.StringVar(&opts.separator, "separator", ".", "Separator between the original name and time suffix")
	flags.BoolVar(&opts.record, "record", false, "Write the operation to backup history")
	flags.StringVarP(&opts.description, "description", "d", "", "Description to write to backup history")
}

func addTimeFlags(flags *pflag.FlagSet, opts *options) {
	flags.StringVarP(&opts.timeFormat, "time-format", "t", "%Y%m%d-%H%M%S", "Time format (%Y, %m, etc.). Use %N for the collision number")
	flags.StringVar(&opts.timeZone, "time-zone", "Local", "Time zone, such as UTC or Asia/Shanghai")
}

func runBackup(cmd *cobra.Command, arg string, opts options, batchTime time.Time) error {
	source, err := sourcePath(arg)
	if err != nil {
		return err
	}
	entry := historyEntry{
		Time:        time.Now(),
		Operation:   "copy",
		Source:      source,
		Description: opts.description,
	}
	if opts.move {
		entry.Operation = "move"
	}

	var journal *os.File
	if opts.record {
		path, err := historyPath(opts.historyFile)
		if err != nil {
			return err
		}
		journal, err = openHistoryForBackup(path, source, opts.move)
		if err != nil {
			return err
		}
		defer journal.Close()
		entry.User, entry.UID = currentUser()
	}

	nameTime := entry.Time
	if !batchTime.IsZero() {
		nameTime = batchTime
	}
	entry.Destinations, err = createBackup(cmd.Context(), source, opts, nameTime)
	entry.Status = "ok"
	if err != nil {
		entry.Status = "failed"
		entry.Error = err.Error()
	}
	if journal != nil {
		if logErr := appendHistory(journal, entry); logErr != nil {
			err = errors.Join(err, fmt.Errorf("write history %q: %w", journal.Name(), logErr))
		}
	}
	if opts.print {
		for _, path := range entry.Destinations {
			_, printErr := fmt.Fprintln(cmd.OutOrStdout(), path)
			err = errors.Join(err, printErr)
		}
	}
	return err
}
