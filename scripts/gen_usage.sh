#!/bin/sh

########################################################################
# Regenerates two fenced blocks from the CLI's own output, so the docs
# never drift from the real flags and examples:
#
#   docs/usage.md    from `pqc-probe -h`
#   docs/example.md  from `pqc-probe -ex`
#
# Each block is delimited by marker lines in its file:
#   <!-- BEGIN GENERATED USAGE: DO NOT EDIT BY HAND, run scripts/gen_usage.sh -->
#   <!-- END GENERATED USAGE -->
# Everything else in the files is left untouched.
########################################################################
set -e

cd "$(dirname "$0")/.."

BINARY=./pqc-probe
if [ ! -x "$BINARY" ]; then
    echo ">>>> Building $BINARY ..."
    go build -o "$BINARY" .
fi

BEGIN_MARK='<!-- BEGIN GENERATED USAGE: DO NOT EDIT BY HAND, run scripts/gen_usage.sh -->'
END_MARK='<!-- END GENERATED USAGE -->'

TEXT_TMP=$(mktemp)
OUT_TMP=$(mktemp)
trap 'rm -f "$TEXT_TMP" "$OUT_TMP"' EXIT

# regen FILE FLAG: replace the block in FILE with the output of BINARY FLAG.
regen() {
    file=$1
    flag=$2

    if [ ! -f "$file" ]; then
        echo "*** ERROR: $file not found" >&2
        exit 1
    fi
    if ! grep -qF "$BEGIN_MARK" "$file" || ! grep -qF "$END_MARK" "$file"; then
        echo "*** ERROR: $file must contain both marker lines:" >&2
        echo "    $BEGIN_MARK" >&2
        echo "    $END_MARK" >&2
        exit 1
    fi

    "$BINARY" "$flag" >"$TEXT_TMP" 2>&1

    awk -v begin="$BEGIN_MARK" -v end="$END_MARK" -v textfile="$TEXT_TMP" '
    BEGIN {
        while ((getline line < textfile) > 0) {
            text = text line "\n"
        }
        close(textfile)
    }
    $0 == begin {
        print
        print "```"
        printf "%s", text
        print "```"
        skip = 1
        next
    }
    $0 == end {
        print
        skip = 0
        next
    }
    skip { next }
    { print }
    ' "$file" >"$OUT_TMP"

    mv "$OUT_TMP" "$file"
    echo ">>>> Regenerated block in $file from $BINARY $flag"
}

regen docs/usage.md -h
regen docs/example.md -ex
