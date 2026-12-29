# Source this file in Bash. Completion is local and never runs ctrsploit.
_ctrsploit()
{
    local current=${COMP_WORDS[COMP_CWORD]-} context=root used=" "
    local i word candidate
    local -a candidates
    COMPREPLY=()

    for ((i = 1; i < COMP_CWORD; i++)); do
        word=${COMP_WORDS[i]}
        case "$context:$word" in
            *:--|*:--help|*:-h) return 0 ;;
            root:--colorful|root:--json|root:--debug|root:--experimental)
                used+="$word " ;;
            root:help|root:h) context=help ;;
            root:version|root:spec-version) context=version ;;
            *) return 0 ;;
        esac
    done

    case "$context" in
        root)
            candidates=(help version spec-version --help -h --colorful --json --debug --experimental) ;;
        help)
            candidates=(version spec-version) ;;
        version)
            candidates=(--help -h) ;;
    esac

    for candidate in "${candidates[@]}"; do
        if [[ $candidate == "$current"* && $used != *" $candidate "* ]]; then
            COMPREPLY+=("$candidate")
        fi
    done
    return 0
}

complete -F _ctrsploit ctrsploit
