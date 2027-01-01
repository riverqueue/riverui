#!/bin/bash
#
# Builds the files of a River UI release from HEAD into <dir>, which must not
# exist yet: the zips of both Go modules, and the riverui binary for each
# platform. Two builds of a commit give identical files. Run it from the
# checkout's root:
#
#     packager/build-release-files.sh <version> <dir>

set -euo pipefail

version="${1:-}"

# Make expands the version into a shell command, so check it first. Lowercase,
# because the packager doesn't escape capitals in file names as Go's module
# proxy protocol requires.
if ! [[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9a-z.-]+)?$ ]] || [ -z "${2:-}" ]; then
	echo "usage: $0 <version> <dir>, with a version like v1.2.3 or v1.2.3-rc.1" >&2
	exit 1
fi

unset CDPATH

# Must be new, so that nothing else ends up in the release.
mkdir "$2"
output_dir="$(cd "$2" && pwd)"

temp_dir="$(mktemp -d)"
trap 'rm -rf "$temp_dir"' EXIT

make release/build VERSION="$version" OUT="$temp_dir/modules"
modules="$temp_dir/modules/riverqueue.com"
cp "$modules/riverui/@v/$version.zip" "$output_dir/riverui-$version.zip"
cp "$modules/riverui/riverproui/@v/$version.zip" "$output_dir/riverui-riverproui-$version.zip"

# Build the binaries from the riverui zip, so that they embed the frontend that
# it ships. It has no Git metadata, so pass what the settings page shows.
unzip -q "$output_dir/riverui-$version.zip" -d "$temp_dir"
buildinfo=riverqueue.com/riverui/internal/buildinfo
ldflags="-X $buildinfo.version=$version"
ldflags="$ldflags -X $buildinfo.revision=$(git rev-parse HEAD)"
ldflags="$ldflags -X $buildinfo.commitTime=$(git show -s --format=%cI HEAD)"
go_version="$(awk '$1 == "golang" { print $2 }' packager/.tool-versions)"

for platform in darwin_amd64 darwin_arm64 linux_amd64 linux_arm64; do
	echo "building riverui_$platform"
	(
		cd "$temp_dir/riverqueue.com/riverui@$version"
		env -i HOME="$HOME" PATH="$PATH" GOENV=off GOTOOLCHAIN="go$go_version" \
			CGO_ENABLED=0 GOOS="${platform%_*}" GOARCH="${platform#*_}" \
			go build -trimpath -ldflags "$ldflags" -o "$output_dir/riverui_$platform" ./cmd/riverui
	)
	# Without the timestamp, which would differ between builds.
	gzip -n "$output_dir/riverui_$platform"
done
