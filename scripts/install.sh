#!/usr/bin/env sh
set -eu

VERSION=${VERSION:-dev}
PREFIX=${PREFIX:-/usr/local}
TMPDIR=${TMPDIR:-/tmp}
case "$PREFIX" in
    /*) ;;
    *) PREFIX="$PWD/$PREFIX" ;;
esac
case "$TMPDIR" in
    /*) ;;
    *) TMPDIR="$PWD/$TMPDIR" ;;
esac
export TMPDIR

SOURCE=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
BUILD_DIR=$(mktemp -d "$TMPDIR/logc.XXXXXX")
CHILD_PID=

cleanup() {
    trap '' INT TERM
    if [ -n "$CHILD_PID" ]; then
        kill -TERM "$CHILD_PID" 2>/dev/null || :
        wait "$CHILD_PID" 2>/dev/null || :
    fi
    rm -rf "$BUILD_DIR"
}
trap cleanup 0
trap 'exit 130' INT
trap 'exit 143' TERM

wait_child() {
    CHILD_PID=$!
    STATUS=0
    wait "$CHILD_PID" || STATUS=$?
    CHILD_PID=
    return "$STATUS"
}

echo "building logc ${VERSION}"
(
    cd "$SOURCE"
    exec go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o "$BUILD_DIR/logc" .
) &
wait_child
install -d "${PREFIX}/bin" &
wait_child
install -m 755 "$BUILD_DIR/logc" "${PREFIX}/bin/logc" &
wait_child
echo "installed ${PREFIX}/bin/logc"
