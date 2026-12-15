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

        platforms=(linux/amd64 linux/arm64)
        if [[ "$dirname" != "backup" ]]; then
            platforms+=(darwin/arm64)
        fi
        if [[ "$dirname" == "disk_not_sleep" ]]; then
            platforms+=(windows/amd64)
        fi

        for platform in "${platforms[@]}"; do
            target_os="${platform%/*}"
            target_arch="${platform#*/}"
            build_flags=()
            case "$platform" in
                linux/amd64) suffix=linux_x86 ;;
                darwin/arm64) suffix=macos_arm64 ;;
                windows/amd64)
                    suffix=windows_x86.exe
                    build_flags=(-ldflags=-H=windowsgui)
                    ;;
                *) suffix="${target_os}_${target_arch}" ;;
            esac

            output="$dest_dir/${tool_name}_${suffix}"
            echo "Building $dirname for $platform -> ${output##*/}"
            (
                cd "$module_dir"
                env CGO_ENABLED=0 GOOS="$target_os" GOARCH="$target_arch" \
                    go build "${build_flags[@]}" -o "$output" .
            )
            if [[ ! -s "$output" ]]; then
                echo "Missing or empty binary: $output" >&2
                exit 1
            fi
        done

        for document in README.md readme.md LICENSE; do
            if [[ -f "$tool_dir/$document" ]]; then
                cp -- "$tool_dir/$document" "$dest_dir/"
            fi
        done
    fi

    echo "Packaging $tool_name.zip"
    (cd "$package_dir" && zip -qr "$archive_dir/$tool_name.zip" "$tool_name")
done

(cd "$package_dir" && zip -qr "$archive_dir/all_tools.zip" .)
mkdir -p dist
cp -- "$archive_dir/"*.zip dist/
ls -lh dist/
