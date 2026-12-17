#!/bin/sh
set -eu
cli=$1
expected=ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad

# Match exact bytes at the limit. Changing line endings changes the commitment.
test "$(printf abc | "$cli" -max 3 "$expected")" = "MATCH bytes=3 sha256=$expected assurance=bytes-only"
reject() {
    want=$1
    input=$2
    shift 2
    if result=$(printf '%s' "$input" | "$cli" "$@" 2>&1); then
        echo "unexpected match" >&2
        exit 1
    fi
    test "$result" = "$want"
}
# Distinguish digest, byte limit, malformed address and invalid local budget.
reject 'content address mismatch' 'abc
' "$expected"
reject 'object exceeds budget' abc -max 2 "$expected"
reject 'expected 64 lowercase hexadecimal characters' abc "$(printf %s "$expected" | tr a-f A-F)"
reject 'budget outside local range' abc -max 0 "$expected"
echo 'Byte-address controls passed'
