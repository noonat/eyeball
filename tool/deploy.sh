#!/bin/sh
# Builds the daemon from the checkout's HEAD, backs up the installed binary,
# installs the new one and restarts the daemon. Run it through make deploy,
# which documents the variables.
#
# The build is from a git clone, not from the checkout. A clone stamps
# vcs.revision into the binary, so daemon.build names the commit, and it holds
# only what is committed. A linked worktree stamps nothing here, which is how
# every earlier deploy reported "unknown".
set -eu

: "${BINDIR:?BINDIR is not set}"
: "${BACKUPS:?BACKUPS is not set}"
# The status check is bounded by what is read from eyeball.log: across 55
# daemon starts, the tailnet node logged its first state within 19s at worst
# and 1.1s at median. The log has no line for the surface reaching serving, so
# the bound is that worst case with 3x margin, not a measured start-to-serving
# time.
SERVING_BOUND=${SERVING_BOUND:-60}

checkout=$(git rev-parse --show-toplevel)
rev=$(git -C "$checkout" rev-parse HEAD)

if [ -n "$(git -C "$checkout" status --porcelain)" ]; then
	echo "deploy: uncommitted changes are not deployed"
fi
echo "deploy: deploying commit $rev"

work=$(mktemp -d "${TMPDIR:-/tmp}/eyeball-deploy.XXXXXX")
trap 'rm -rf "$work"' EXIT
git clone --quiet "$checkout" "$work/src"
git -C "$work/src" checkout --quiet --detach "$rev"
(cd "$work/src" && go build -buildvcs=true -o "$work/eyeball" ./cmd/eyeball)
# go build prints no error when it skips the stamp, so a binary with no
# revision is caught here instead of failing the status check later.
go version -m "$work/eyeball" | grep -q "vcs.revision=$rev" ||
	{ echo "deploy: the build did not stamp revision $rev"; exit 1; }

mkdir -p "$BINDIR" "$BACKUPS"
installed="$BINDIR/eyeball"
if [ -e "$installed" ]; then
	old=$(go version -m "$installed" | sed -n 's/.*vcs\.revision=\(.\{12\}\).*/\1/p')
	if [ -z "$old" ]; then
		old=$(date -u -d "@$(stat -c %Y "$installed")" +%Y%m%dT%H%M%SZ)
	fi
	if [ -e "$BACKUPS/eyeball-$old" ]; then
		echo "deploy: backup eyeball-$old exists, left as it is"
	else
		cp -p "$installed" "$BACKUPS/eyeball-$old"
		echo "deploy: backed up the installed binary as $BACKUPS/eyeball-$old"
	fi
fi
install -m755 "$work/eyeball" "$installed"
echo "deploy: installed $installed"

if [ -n "${SKIP_RESTART:-}" ]; then
	echo "deploy: SKIP_RESTART is set, the daemon is not restarted or checked"
	exit 0
fi

"$installed" stop
"$installed" start
deadline=$(($(date +%s) + SERVING_BOUND))
while :; do
	status=$("$installed" status --format \
		'{{.daemon.build}}|{{.daemon.surface.state}}|{{.daemon.surface.url}}|{{.daemon.surface.reason}}' 2>/dev/null) || status=
	if [ -n "$status" ]; then
		build=${status%%|*}
		rest=${status#*|}
		state=${rest%%|*}
		rest=${rest#*|}
		url=${rest%%|*}
		reason=${rest#*|}
		case $build in
		"$rev"*) ;;
		*) echo "deploy: the daemon reports build \"$build\", not revision $rev"; exit 1 ;;
		esac
		case $state in
		serving) echo "deploy: serving at $url"; exit 0 ;;
		failed) echo "deploy: the surface failed: $reason"; exit 1 ;;
		esac
	fi
	if [ "$(date +%s)" -ge "$deadline" ]; then
		echo "deploy: the surface was not serving after ${SERVING_BOUND}s"
		exit 1
	fi
	sleep 1
done
