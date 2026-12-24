#!/bin/sh
#
# Builds the riverui and riverproui modules from a commit into <dir>, laid out
# like a Go module proxy, and prints the `h1:` hash that go.sum records for
# each. The commit defaults to HEAD. Run it from the checkout's root:
#
#     packager/build-release.sh <version> <dir> [<commit>]
#
# It builds an export of the commit, because Tailwind looks for class names in
# every file it finds.

set -eu

if [ $# -lt 2 ]; then
	echo "usage: $0 <version> <dir> [<commit>]" >&2
	exit 1
fi

version="$1"
mkdir -p "$2"
output_dir="$(cd "$2" && pwd)"
commit="$(git rev-parse --verify "${3:-HEAD}")"

# Version managers choose a version by directory, so ask for Node.js in the
# one with .tool-versions.
node_version="$(awk '$1 == "nodejs" { print $2 }' packager/.tool-versions)"
go_version="$(awk '$1 == "golang" { print $2 }' packager/.tool-versions)"
node="$(cd packager && node -p process.execPath)" || node=missing
if [ "$("$node" --version 2>/dev/null)" != "v$node_version" ]; then
	echo "building a release needs Node.js $node_version" >&2
	exit 1
fi

# Go downloads the toolchain that GOTOOLCHAIN names if it isn't installed.
clean_env() {
	env -i HOME="$HOME" PATH="$(dirname "$node"):$PATH" \
		GOTOOLCHAIN="go$go_version" npm_config_userconfig=/dev/null "$@"
}

export_dir="$(mktemp -d)"
trap 'rm -rf "$export_dir"' EXIT
git -c core.autocrlf=false archive "$commit" | tar -x -C "$export_dir"

echo "building $version from $commit"
(
	cd "$export_dir"
	clean_env npm ci
	clean_env npm exec vite build -- --sourcemap false
	clean_env ./packager/remove-unpackaged-files.sh
)

package() {
	(cd packager && clean_env go run . \
		-output "$output_dir" \
		-timestamp "$(git log -1 --format=%ct "$commit")" \
		-version "$version" \
		"$@")
}

package -dir "$export_dir" -mod riverqueue.com/riverui -require-frontend
package -dir "$export_dir/riverproui" -mod riverqueue.com/riverui/riverproui
