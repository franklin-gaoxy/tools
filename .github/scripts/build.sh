#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
cd "$repo_root"

staging_dir=$(mktemp -d)
trap 'rm -rf -- "$staging_dir"' EXIT
package_dir="$staging_dir/packages"
archive_dir="$staging_dir/archives"
mkdir -p "$package_dir" "$archive_dir"

for tool_dir in src/*/; do
    tool_dir="${tool_dir%/}"
    dirname="${tool_dir##*/}"
    tool_name="${dirname// /_}"
    dest_dir="$package_dir/$tool_name"
    mkdir -p "$dest_dir"

    if [[ "$dirname" == "install scripts" ]]; then
        git archive --format=tar HEAD -- "$tool_dir" |
            tar -xf - --strip-components=2 -C "$dest_dir"
        if [[ -z "$(find "$dest_dir" -type f -name '*.sh' -print -quit)" ]]; then
            echo "No install scripts found in $tool_dir" >&2
            exit 1
        fi
        find "$dest_dir" -type f -name '*.sh' -exec chmod a+x {} +
    else
        module_dir="$tool_dir"
        if [[ ! -f "$module_dir/go.mod" && -f "$tool_dir/src/go.mod" ]]; then
            module_dir="$tool_dir/src"
        fi
        if [[ ! -f "$module_dir/go.mod" ]]; then
            echo "Go module not found for $tool_dir" >&2
            exit 1
        fi

        for target_arch in amd64 arm64; do
            suffix="linux_${target_arch/amd64/x86}"
            output="$dest_dir/${tool_name}_${suffix}"
            echo "Building $dirname for linux/$target_arch -> ${output##*/}"
            (
                cd "$module_dir"
                env CGO_ENABLED=0 GOOS=linux GOARCH="$target_arch" \
                    go build -o "$output" .
            )
            if [[ ! -s "$output" ]]; then
                echo "Missing or empty binary: $output" >&2
                exit 1
            fi
        done

        case "$tool_name" in
            many_host_command) command_name=mhc ;;
            simulate_host_usage) command_name=shub ;;
            *) command_name="$tool_name" ;;
        esac
        {
            printf 'PACKAGE_NAME := %s\nBINARY_NAME := %s\n\n' "$tool_name" "$command_name"
            cat .github/scripts/release.Makefile
        } > "$dest_dir/Makefile"

        for document in README.md readme.md LICENSE; do
            if [[ -f "$tool_dir/$document" ]]; then
                cp -- "$tool_dir/$document" "$dest_dir/"
            fi
        done
    fi

    if [[ ! -s "$dest_dir/Makefile" ]]; then
        echo "Missing Makefile for $tool_name.zip" >&2
        exit 1
    fi
    echo "Packaging $tool_name.zip"
    (cd "$package_dir" && zip -qr "$archive_dir/$tool_name.zip" "$tool_name")
done

(cd "$package_dir" && zip -qr "$archive_dir/all_tools.zip" .)
mkdir -p dist
cp -- "$archive_dir/"*.zip dist/
ls -lh dist/
