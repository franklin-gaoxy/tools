# backup

`backup` is a Linux command written in Go with Cobra. It creates timestamped file and directory backups, supports secondary copies, and can record searchable history.

## Build and install

Download `backup.zip` from the [latest main build](https://github.com/franklin-gaoxy/tools/releases/tag/main-latest), extract it, and run `sudo make install` from the `backup` directory. The included Makefile selects the Linux x86-64 or ARM64 binary and installs it as `/usr/local/bin/backup`. Installation from the archive requires `make` and `install`.

To build from source, use Go 1.23 or later and run `make` or `go build -o backup .`. The source Makefile also supports `sudo make install`. When cross-compiling, set `GOOS=linux`, `GOARCH=amd64` or `GOARCH=arm64`, and `CGO_ENABLED=0` before running `go build`.

At runtime, `cp` must support `-aT`, as GNU coreutils `cp` does. Backup destinations must support Linux `renameat2` with `RENAME_NOREPLACE`. Run `backup --help` for available commands and `backup -v` for the version.

## Back up files and directories

```bash
backup report.txt
backup -m report.txt
backup report.txt -c /mnt/backups
backup -m -c /mnt/backups ./project
backup -p=false -t '%Y-%m-%d_%H-%M-%S' --time-zone Asia/Shanghai --separator '_' report.txt
backup -t '%F_%N' report.txt
backup --record -d 'Before the database upgrade' ./database
backup history data upgrade
backup -- -name.txt
```

By default, the backup goes next to the original as `report.txt.20261215-093000`. Directories are copied recursively and symbolic links are copied as links. `cp -a` preserves file attributes where possible. `-m` renames the original to its sibling backup path.

`-c` creates a same-named second copy in the selected directory and creates the directory if needed. With `-m`, the secondary copy is prepared before the original is renamed. `-n` also enables the secondary copy and can take its directory from the `copy-dir` config setting. Set `-n=false` to disable it for a command. The secondary directory must differ from the source's parent and lie outside any source directory being backed up.

If either destination already has the candidate name, both copies use the next available number. `%N` places the number inside the suffix, starting at `0`. With `%N` omitted, collisions append `.1`, `.2`, and so on.

## Reuse a timestamp across backups

```bash
backup batch init
backup batch report.txt -c /mnt/backups
backup batch -m ./project
backup batch end
```

`backup batch init` saves one timestamp for the active batch across separate invocations. Each `backup batch <file-or-directory>` accepts the regular backup options and formats the saved time using the same command-line and config precedence. Use consistent time formats, time zones, and separators to give every file the same suffix. History records the time each operation actually ran.

Run `backup batch init` again to refresh the timestamp, or run `backup batch end` to clear it. The timestamp is stored in `$XDG_STATE_HOME/backup/batch-time` or `~/.local/state/backup/batch-time`. Run `backup init` to generate a configuration file.

## Configuration and options

```bash
backup init
backup init --config /data/config/backup.conf
backup --config /data/config/backup.conf report.txt
backup config
backup config --config /data/config/backup.conf --move=false
backup history --config /data/config/backup.conf
```

`backup init` writes `~/.backup.conf` by default. Use `--config` to write a template at another path. The command creates missing parent directories and preserves existing config files. Uncomment settings in the English template to override the built-in defaults.

`backup config` prints the effective backup settings as reusable `key=value` lines. Command-line overrides, config values, and built-in defaults use the same precedence as a backup. An empty setting such as `history-file=""` requests its automatic location.

When `--config` selects a path, backup operations and history queries read that file and report an error if it is unavailable. Otherwise, they read `/etc/backup.conf`, falling back to `~/.backup.conf` if the system file is missing. Omitted settings take their built-in values. Explicit command-line options take precedence. For example, `--move=false` overrides `move=true`.

Configuration uses `key=value`, with blank lines and `#` comments supported. Use double quotes to preserve leading or trailing spaces or include escapes such as `\n`. Setting `copy-dir` enables a secondary copy unless `extra-copy=false` is set. An explicit `-c` enables it unless the command also sets `-n=false`.

| Option | Config key | Default | Purpose |
| --- | --- | --- | --- |
| `-m`, `--move` | `move` | `false` | Move the original to its sibling backup path |
| `-n`, `--extra-copy` | `extra-copy` | `false` | Create a secondary copy |
| `-c`, `--copy-dir` | `copy-dir` | Empty | Set the directory and enable a secondary copy |
| `-p`, `--print` | `print` | `true` | Print the absolute backup paths, one per line |
| `-t`, `--time-format` | `time-format` | `%Y%m%d-%H%M%S` | Format the time suffix and optional `%N` sequence |
| `--time-zone` | `time-zone` | `Local` | Time zone, such as `UTC` or `Asia/Shanghai` |
| `--separator` | `separator` | `.` | Separator between the original name and suffix |
| `--record` | `record` | `false` | Write a history entry |
| `-d`, `--description` | `description` | Empty | Description for the history entry |
| `--history-file` | `history-file` | `backup/history.jsonl` under the XDG state directory | History file path |

```ini
# /etc/backup.conf or ~/.backup.conf
move=false
copy-dir=/mnt/backups
print=true
time-format=%Y-%m-%d_%H-%M-%S
time-zone=Asia/Shanghai
separator=.
record=true
description=
history-file=~/.local/state/backup/history.jsonl
```

### Time suffix

| Directive | Meaning | Example |
| --- | --- | --- |
| `%Y` / `%y` | Four-digit / two-digit year | `2025` / `25` |
| `%m` / `%d` | Two-digit month / day | `04` / `05` |
| `%H` / `%I` | 24-hour / 12-hour clock | `14` / `02` |
| `%M` / `%S` | Two-digit minutes / seconds | `30` / `25` |
| `%F` | Equivalent to `%Y-%m-%d` | `2025-04-05` |
| `%T` | Equivalent to `%H:%M:%S` | `14:30:25` |
| `%N` | Collision sequence number | `0`, `1`, `2` |
| `%%` | Literal percent sign | `%` |

For example, `time-format=%F_%N` gives `report.txt.2025-04-05_0` and tries `report.txt.2025-04-05_1` after a collision. Formats containing `%` use these directives. Go layouts without `%` also work, such as `2006-01-02_15-04-05.000`. Keep `/` out of the time suffix and separator.

`--config`, `copy-dir`, and `history-file` support `~/`. Relative paths are resolved from the current working directory.

## Print the current time

```bash
backup time
backup time --config /data/config/backup.conf
backup time -t '%Y-%m-%d %H:%M:%S' --time-zone UTC
```

`backup time` prints the current time with the effective `time-format` and `time-zone`. `-t` and `--time-zone` override the config settings for that invocation. `%N` prints `0` because the command does not allocate a backup name.

## Search backup history

`--record` writes one JSON Lines entry per operation. The default file is `$XDG_STATE_HOME/backup/history.jsonl`, falling back to `~/.local/state/backup/history.jsonl`. Use the same `--history-file` path for writes and searches when choosing a custom file.

Entries contain the operation time, user and UID, whether the source was copied or moved, source and backup paths, description, and status. Failures after opening the history file are also recorded. Keep the history file outside a source directory being moved.

`backup history` lists entries in write order. Searches ignore case, support substrings and ordered character matches, and require all supplied terms to match. For example, `backup history db upgrade` can match a path and a description in the same entry.
