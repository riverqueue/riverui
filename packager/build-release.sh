#!/bin/sh
#
# Builds the riverui and riverproui modules from a commit into <dir>, laid out
# like a Go module proxy, and prints the `h1:` hash that go.sum records for
# each. The commit defaults to HEAD. Run it from the checkout's root:
#
#     packager/build-release.sh <version> <dir> [<commit>]
#
# It builds an export of the commit, packager included, so that local changes
# and untracked files have no effect. Tailwind, for one, looks for class names
# in every file it finds.

set -eu

# CDPATH can redirect `cd`, and NODE_OPTIONS can change what `node` does.
unset CDPATH NODE_OPTIONS

if [ $# -lt 2 ]; then
	echo "usage: $0 <version> <dir> [<commit>]" >&2
	exit 1
fi

version="$1"
mkdir -p "$2"
output_dir="$(cd "$2" && pwd)"
commit="$(git rev-parse --verify "${3:-HEAD}")"
timestamp="$(git log -1 --format=%ct "$commit")"

temp_dir="$(mktemp -d)"
trap 'rm -rf "$temp_dir"' EXIT
export_dir="$temp_dir/riverui"
mkdir "$export_dir"
git -c core.attributesFile=/dev/null -c core.autocrlf=false \
	archive -o "$temp_dir/riverui.tar" "$commit"
tar -xf "$temp_dir/riverui.tar" -C "$export_dir"
cd "$export_dir"

# Version managers choose a version by directory, so ask for Node.js in the
# one with .tool-versions.
node_version="$(awk '$1 == "nodejs" { print $2 }' packager/.tool-versions)"
go_version="$(awk '$1 == "golang" { print $2 }' packager/.tool-versions)"
node="$(cd packager && node -p process.execPath)" || node=missing
if [ "$("$node" --version 2>/dev/null)" != "v$node_version" ]; then
	echo "building a release needs Node.js $node_version" >&2
	exit 1
fi

# Go downloads the toolchain that GOTOOLCHAIN names if it isn't installed. npm
# ignores a missing global config file, but refuses the same path as the user's.
clean_env() {
	env -i HOME="$HOME" PATH="$(dirname "$node"):$PATH" \
		GOENV=off GOTOOLCHAIN="go$go_version" \
		npm_config_globalconfig="$temp_dir/npmrc" npm_config_userconfig=/dev/null "$@"
}

echo "building $version from $commit"
(cd packager && clean_env go build -o "$temp_dir/packager" .)
clean_env npm ci
# Otherwise the bundle falls back to the development API URL in .env.local.
clean_env VITE_RIVER_API_BASE_URL=/api npm exec vite build -- --sourcemap false
clean_env ./packager/remove-unpackaged-files.sh

package() {
	"$temp_dir/packager" -output "$output_dir" -timestamp "$timestamp" -version "$version" "$@"
}

package -dir "$export_dir" -mod riverqueue.com/riverui -require-frontend
package -dir "$export_dir/riverproui" -mod riverqueue.com/riverui/riverproui
