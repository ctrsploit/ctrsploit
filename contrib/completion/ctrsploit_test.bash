#!/usr/bin/env bash
set -eu

source "$(dirname "${BASH_SOURCE[0]}")/ctrsploit.bash"
[[ $(complete -p ctrsploit) == *'-F _ctrsploit ctrsploit' ]]

expect()
{
    local expected=$1
    shift
    COMP_WORDS=(ctrsploit "$@")
    COMP_CWORD=$#
    COMPREPLY=(stale)
    _ctrsploit
    if [[ ${COMPREPLY[*]-} != "$expected" ]]; then
        printf 'For %s expected "%s", got "%s"\n' "${COMP_WORDS[*]}" "$expected" "${COMPREPLY[*]-}" >&2
        exit 1
    fi
}

expect 'version' v
expect 'spec-version' help spec
expect 'version spec-version' h ''
expect '--help' version --h
expect '--json' --colorful --j
expect 'help' --json h
expect '' --json --j
expect '' -- --h
expect '' --help ''
expect '' unknown ''
expect '' '*'
expect '' '$(echo v)'
