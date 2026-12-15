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

const version = "v1.0.0"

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
		Use:           "backup [选项] <文件或目录>",
		Short:         "为文件或目录创建带时间后缀的备份",
		Version:       version,
		Args:          cobra.ExactArgs(1),
		SilenceErrors: true,
		SilenceUsage:  true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}
	flags := root.Flags()
	flags.BoolVarP(&opts.move, "move", "m", false, "移动原件到同级备份路径")
	flags.BoolVarP(&opts.extraCopy, "extra-copy", "n", false, "在 --copy-dir 中额外保留一份同名副本")
	flags.StringVarP(&opts.copyDir, "copy-dir", "c", "", "指定目录并额外保留一份同名副本")
	flags.BoolVarP(&opts.print, "print", "p", true, "输出生成的备份路径")
	flags.StringVarP(&opts.timeFormat, "time-format", "t", "%Y%m%d-%H%M%S", "时间后缀格式，使用 %Y、%m 等占位符，%N 表示重名序号")
	flags.StringVar(&opts.timeZone, "time-zone", "Local", "时间后缀的时区，例如 UTC 或 Asia/Shanghai")
	flags.StringVar(&opts.separator, "separator", ".", "原文件名与时间后缀之间的分隔符")
	flags.BoolVar(&opts.record, "record", false, "将备份操作写入历史")
	flags.StringVarP(&opts.description, "description", "d", "", "写入历史的备份描述")
	root.PersistentFlags().StringVar(&opts.historyFile, "history-file", "", "历史文件路径，默认使用 XDG 状态目录")

	settings := pflag.NewFlagSet("settings", pflag.ContinueOnError)
	settings.AddFlagSet(flags)
	settings.AddFlagSet(root.PersistentFlags())
	root.PersistentFlags().StringVar(&configFile, "config", "", "指定配置文件路径")
	root.PersistentPreRunE = func(_ *cobra.Command, _ []string) error {
		if root.PersistentFlags().Changed("config") && configFile == "" {
			return errors.New("--config 的路径不能为空")
		}
		return nil
	}

	root.Example = "  backup report.txt -c /mnt/backups\n  backup --config /opt/backup/backup.conf -m ./project\n  backup init\n  backup history project 发版"
	root.RunE = func(cmd *cobra.Command, args []string) error {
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
		return runBackup(cmd, args[0], opts)
	}
	root.AddCommand(&cobra.Command{
		Use:     "init",
		Short:   "生成配置模板，默认写入 ~/.backup.conf",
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
		Use:   "history [关键词...]",
		Short: "查看和模糊搜索备份历史",
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := loadConfig(systemConfig, configFile, settings); err != nil {
				return err
			}
			path, err := historyPath(opts.historyFile)
			if err != nil {
				return err
			}
			return searchHistory(cmd.OutOrStdout(), path, args)
		},
	})
	return root
}

func runBackup(cmd *cobra.Command, arg string, opts options) error {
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

	entry.Destinations, err = createBackup(cmd.Context(), source, opts, entry.Time)
	entry.Status = "ok"
	if err != nil {
		entry.Status = "failed"
		entry.Error = err.Error()
	}
	if journal != nil {
		if logErr := appendHistory(journal, entry); logErr != nil {
			err = errors.Join(err, fmt.Errorf("写入历史 %q: %w", journal.Name(), logErr))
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
