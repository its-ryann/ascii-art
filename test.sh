#!/usr/bin/env bash

function generate_ascii_from {
    from="${1-32}"
    to="${2-126}"
    for ((i = from; i <= to; i++))
    do  ascii_char=$(printf "\x$(printf '%02x' "$i")")
        input+=("$ascii_char")
    done
}

# Source - https://stackoverflow.com/a
# Posted by Nicholas Sushkin, modified by community. See post 'Timeline' for change history
# Retrieved 2026-01-29, License - CC BY-SA 4.0
function join_by {
    local delim=${1-} first=${2-}
    if shift 2; then
        printf %s "$first" "${@/#/$delim}"
    fi
}


generate_ascii_from 32 126

bin=ascii-art
go build -o "$bin" .
./"$bin" "$(join_by "" "${input[@]}")" | cat -e
./"$bin" "$(join_by "\n" "${input[@]}")" | cat -e
