#!/bin/bash
#
# Tags HEAD as a release of both Go modules, by pushing the tags to origin in
# one push. Usage, from the checkout's root:
#
#     scripts/push-release-tags.sh v1.2.3

set -euo pipefail

version="${1:-}"

# The Release workflow accepts only these versions too.
if ! [[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9a-z.-]+)?$ ]]; then
	echo "usage: $0 <version>, like v1.2.3 or v1.2.3-rc.1" >&2
	exit 1
fi

# The check below packages uncommitted changes to tracked files too, so it
# would verify something other than the commit being tagged.
if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
	echo "Uncommitted changes to tracked files; commit or discard them first. No tags were pushed." >&2
	exit 1
fi

# Tags can't be moved, so catch a mistyped version before it is released.
required="$(awk '$1 == "riverqueue.com/riverui" { print $2 }' riverproui/go.mod)"
if [ "$required" != "$version" ]; then
	echo "This commit wasn't prepared for $version: riverproui's go.mod requires riverui $required. No tags were pushed." >&2
	exit 1
fi

commit="$(git rev-parse HEAD)"
for tag in "$version" "riverproui/$version"; do
	if target="$(git rev-parse --quiet --verify "refs/tags/$tag^{}")" && [ "$target" != "$commit" ]; then
		echo "$tag already exists, on $target instead of this commit. No tags were pushed." >&2
		exit 1
	fi
done

# riverproui's go.sum holds the hash of the riverui zip that this release will
# publish. Check it first, so that a release whose riverui changed after
# `make release/prepare` never has its tags pushed.
if ! make release/verify; then
	cat >&2 <<'MESSAGE'

riverproui doesn't build against the riverui in this commit, so no tags were
pushed. A `checksum mismatch` above means riverui's code, frontend, or
CHANGELOG.md changed after `make release/prepare` wrote riverproui's go.sum.
Rerun `make release/prepare` with the same VERSION in a new pull request, and
release its merge commit once it's merged.
MESSAGE
	exit 1
fi

# Push the commit as both tags, or neither. Git refuses to move a tag that origin
# has on another commit, and this leaves no local tags behind if it does.
# push.followTags would add other annotated tags to the push.
git push --atomic --no-follow-tags origin \
	"$commit:refs/tags/riverproui/$version" "$commit:refs/tags/$version"
