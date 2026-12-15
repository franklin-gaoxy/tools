# backup

`backup` 是用 Go 和 Cobra 编写的 Linux 命令。它为文件或目录创建带时间后缀的备份，也可以保留第二份副本并记录备份历史。

## 构建与安装

在 Linux 上使用 Go 1.23 或更新版本构建。运行环境的 `cp` 需要支持 `-aT`，例如 GNU coreutils 提供的 `cp`。备份目录所在的文件系统需要支持 Linux `renameat2` 的 `RENAME_NOREPLACE`。用 `backup --help` 查看命令行帮助。

```bash
go build -o backup .
sudo install -m 0755 backup /usr/local/bin/backup
```

也可以运行 `make` 构建，或运行 `sudo make install` 安装。使用 `backup -v` 或 `backup --version` 查看版本。

从 Windows 或其他平台交叉编译时，在对应终端设置 `GOOS=linux`、`GOARCH=amd64` 或 `GOARCH=arm64`，以及 `CGO_ENABLED=0`，再执行 `go build -o backup .`。

## 使用示例

```bash
backup report.txt
backup -m report.txt
backup report.txt -c /mnt/backups
backup -m -c /mnt/backups ./project
backup -p=false -t '%Y-%m-%d_%H-%M-%S' --time-zone Asia/Shanghai --separator '_' report.txt
backup -t '%F_%N' report.txt
backup --record -d '升级前备份数据库' ./database
backup history
backup history data 升级
backup -- -name.txt
```

默认在原件同级生成备份，例如 `report.txt.20261215-093000`。目录会递归复制，符号链接按链接本身复制，文件的权限和修改时间由 `cp -a` 尽可能保留。`-m` 把原件重命名为同级备份，原路径随之消失。

`-c` 单独使用即可在指定目录生成额外的同名副本，目录不存在时会创建。配合 `-m` 时会先准备额外副本，再重命名原件。`-n` 可以显式启用额外副本，目录可从配置的 `copy-dir` 取得。命令行上的 `-n=false` 可以关闭额外副本。额外目录需要与原件的父目录不同，备份整个目录时也不能位于该目录内。

如果任一目标位置已经有同名文件，命令会尝试下一个可用序号，两份备份始终使用同一个名称。可以用 `%N` 指定序号的位置，首次使用 `0`，重名后依次尝试 `1`、`2` 等。格式中省略 `%N` 时，重名后会在末尾追加 `.1`、`.2` 等序号。

## 配置文件与参数

```bash
backup init
backup init --config /data/config/backup.conf
backup --config /data/config/backup.conf report.txt
backup history --config /data/config/backup.conf
```

`backup init` 生成 `~/.backup.conf`，配合 `--config` 可以在其他路径生成。命令会创建缺失的父目录，已有配置文件会保留。生成的模板列出了默认值，取消所需行的注释即可设置对应选项。

显式传入 `--config` 时，备份和历史查询都读取指定文件，文件缺失或无法读取时会报错。省略 `--config` 时，先检查 `/etc/backup.conf`，缺失时再检查 `~/.backup.conf`。找到第一份就使用该文件，未填的配置项使用内置默认值。显式命令行参数优先，例如 `--move=false` 可覆盖配置中的 `move=true`。

配置使用 `键=值`，支持空行和以 `#` 开头的整行注释。字符串可以用双引号包裹，以保留首尾空格或使用 `\n` 等转义。只设置 `copy-dir` 就会启用额外副本，配置中的 `extra-copy=false` 可以关闭它。命令行显式传入 `-c` 时会启用额外副本，除非同时传入 `-n=false`。

| 参数 | 配置键 | 默认值 | 用途 |
| --- | --- | --- | --- |
| `-m`, `--move` | `move` | `false` | 移动原件到同级备份路径 |
| `-n`, `--extra-copy` | `extra-copy` | `false` | 额外复制一份 |
| `-c`, `--copy-dir` | `copy-dir` | 空 | 指定额外副本目录并启用第二份备份 |
| `-p`, `--print` | `print` | `true` | 每行输出一个备份的绝对路径 |
| `-t`, `--time-format` | `time-format` | `%Y%m%d-%H%M%S` | 时间后缀格式，`%N` 可指定序号位置 |
| `--time-zone` | `time-zone` | `Local` | 时区，可用 `UTC` 或 `Asia/Shanghai` |
| `--separator` | `separator` | `.` | 原文件名与时间后缀之间的分隔符 |
| `--record` | `record` | `false` | 启用历史记录 |
| `-d`, `--description` | `description` | 空 | 记录到历史中的描述 |
| `--history-file` | `history-file` | XDG 状态目录中的 `backup/history.jsonl` | 读写历史的文件路径 |

### 配置示例

```ini
# /etc/backup.conf 或 ~/.backup.conf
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

### 时间后缀

| 占位符 | 含义 | 示例 |
| --- | --- | --- |
| `%Y` / `%y` | 四位 / 两位年份 | `2025` / `25` |
| `%m` / `%d` | 两位月份 / 日期 | `04` / `05` |
| `%H` / `%I` | 24 小时制 / 12 小时制小时 | `14` / `02` |
| `%M` / `%S` | 两位分钟 / 秒 | `30` / `25` |
| `%F` | 等价于 `%Y-%m-%d` | `2025-04-05` |
| `%T` | 等价于 `%H:%M:%S` | `14:30:25` |
| `%N` | 重名序号 | `0`、`1`、`2` |
| `%%` | 字面百分号 | `%` |

例如 `time-format=%F_%N` 会生成 `report.txt.2025-04-05_0`，重名时会尝试 `report.txt.2025-04-05_1`。格式中含 `%` 时按上表解析，不支持的指令会报错。不含 `%` 的旧版 Go 布局也可以使用，例如 `2006-01-02_15-04-05.000`。时间后缀和分隔符不能含 `/`。

`--config`、`copy-dir` 和 `history-file` 支持 `~/`，相对路径以命令的当前工作目录为准。

## 历史查询

`--record` 启用后，历史以 JSON Lines 保存，每行一条记录。默认路径为 `$XDG_STATE_HOME/backup/history.jsonl`，未设置有效的 XDG 状态目录时使用 `~/.local/state/backup/history.jsonl`。可用 `--history-file` 指定其他路径，查询时使用同一个路径。

每条记录包含操作时间、执行用户和 UID、复制或移动、原件路径、实际生成的备份路径、描述以及状态。历史文件成功打开后发生的备份错误也会被记录。移动目录时，历史文件需要位于该目录之外。

`backup history` 按写入顺序列出记录。搜索忽略大小写，支持关键词片段和按字符顺序匹配，例如 `backup history db 升级` 可从路径和描述中分别匹配两个关键词。
