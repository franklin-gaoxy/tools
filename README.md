# Common Tool Collection

[![Download](https://img.shields.io/github/v/release/franklin-gaoxy/tools?label=Download&style=for-the-badge&logo=github)](https://github.com/franklin-gaoxy/tools/releases)


> **[👉 Download Release Packages](https://github.com/franklin-gaoxy/tools/releases)**
>
> **[Download Latest main Build](https://github.com/franklin-gaoxy/tools/releases/tag/main-latest)**
>
> Release binaries are available for Linux x86-64 and Linux ARM64.

## Install from a release

Extract an individual ZIP or `all_tools.zip` and run `sudo make install` inside a tool's directory. Each directory includes a Makefile. Binary installers select the prebuilt Linux x86-64 or ARM64 executable and install it under `/usr/local/bin` by default. Set `PREFIX` to use a different installation prefix.

`many_host_command` installs as `mhc`, and `simulate_host_usage` installs as `shub`. The `install_scripts` package installs `install-docker` and places its template under `/usr/local/share/install_scripts`.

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
