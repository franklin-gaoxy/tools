# Common Tool Collection

[![Download](https://img.shields.io/github/v/release/franklin-gaoxy/tools?label=Download&style=for-the-badge&logo=github)](https://github.com/franklin-gaoxy/tools/releases)

> All tools support make and make install
> 
> **[👉 Download Latest Release (All Platforms)](https://github.com/franklin-gaoxy/tools/releases)**  
> **[Download Latest main Build](https://github.com/franklin-gaoxy/tools/releases/tag/main-latest)**
>
> Platforms vary by tool. The collection includes Linux (x86/ARM), macOS (ARM), and a Windows (x86-64) build of disk_not_sleep.

## macOS Usage Note
If you encounter a "developer cannot be verified" error on macOS, please run the following command to remove the quarantine attribute:

```bash
xattr -d com.apple.quarantine <your_tool_name>
# Example:
xattr -d com.apple.quarantine printline_macos_arm64
```

## tools list:

[printline](https://github.com/franklin-gaoxy/tools/blob/main/src/printline/readme.md)
> A CLI tool to generate and print separator lines or centered text in the terminal.

[simulate host usage tools](https://github.com/franklin-gaoxy/tools/tree/main/src/simulate%20host%20usage)
> A tool to simulate system resource usage, including CPU load, Memory consumption, and Disk I/O.

[Write Disk](https://github.com/franklin-gaoxy/tools/tree/main/src/write%20disk)
> A high-performance file generator tool designed to create large files or fill up disk space for testing purposes.

[localweb](https://github.com/franklin-gaoxy/tools/tree/main/src/localweb)
> A simple static file server that exposes a local directory over HTTP.

[many host command](https://github.com/franklin-gaoxy/tools/tree/main/src/many%20host%20command)
> A powerful SSH automation tool to execute commands or copy files across multiple hosts in parallel, serially, or in batches.

[host info](https://github.com/franklin-gaoxy/tools/tree/main/src/hostinfo)
> A lightweight host information collection server based on Gin framework (CPU, Memory, Disk, Network, etc).

[disk not sleep](https://github.com/franklin-gaoxy/tools/blob/main/src/disk_not_sleep/README.md)
> A utility tool designed to prevent hard drives (especially external HDDs) from entering sleep/spin-down mode.

[install scripts](https://github.com/franklin-gaoxy/tools/tree/main/src/install%20scripts)
> Linux installation scripts and templates, distributed as shell source.

[backup](https://github.com/franklin-gaoxy/tools/blob/main/src/backup/readme.md)
> A Linux CLI for timestamped file and directory backups, with optional secondary copies and searchable history.
