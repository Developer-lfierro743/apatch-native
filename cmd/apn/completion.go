package main

import "fmt"

const bashCompletion = `
_apn_completion() {
    local cur prev cmd
    local i

    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"
    cmd=""

    for ((i=1; i<COMP_CWORD; i++)); do
        case "${COMP_WORDS[i]}" in
            --no-color) ;;
            *) cmd="${COMP_WORDS[i]}"; break ;;
        esac
    done

    COMPREPLY=()

    case "$cmd" in
        ports)
            case "$prev" in
                --bind)
                    COMPREPLY=( $(compgen -W "127.0.0.1 0.0.0.0" -- "$cur") )
                    ;;
                ports)
                    COMPREPLY=( $(compgen -W "list status add remove reload help" -- "$cur") )
                    ;;
                remove)
                    local published
                    published=$("${COMP_WORDS[0]}" __complete-ports 2>/dev/null) || return 0
                    COMPREPLY=( $(compgen -W "$published" -- "$cur") )
                    ;;
                add)
                    ;;
                *)
                    COMPREPLY=( $(compgen -W "--bind" -- "$cur") )
                    ;;
            esac
            ;;
        info)
            COMPREPLY=( $(compgen -W "--json" -- "$cur") )
            ;;
        status)
            COMPREPLY=( $(compgen -W "--json --no-color" -- "$cur") )
            ;;
        stats)
            if [[ "$prev" == "--interval" ]]; then
                COMPREPLY=( $(compgen -W "1 2 5 10 30 60" -- "$cur") )
            else
                COMPREPLY=( $(compgen -W "--live --json --interval" -- "$cur") )
            fi
            ;;
        logs)
            COMPREPLY=( $(compgen -W "--follow -f" -- "$cur") )
            ;;
        completion)
            COMPREPLY=( $(compgen -W "bash zsh" -- "$cur") )
            ;;
        "")
            COMPREPLY=( $(compgen -W "start stop exit restart login exec status stats ports doctor info logs version help completion --no-color" -- "$cur") )
            ;;
    esac
}

complete -F _apn_completion apn
complete -F _apn_completion apn12
`

const zshCompletion = `
_apn_completion() {
    local -a commands

    commands=(
        'start:Start native Ubuntu'
        'stop:Gracefully stop Ubuntu'
        'exit:Gracefully stop Ubuntu'
        'restart:Restart Ubuntu'
        'login:Enter Ubuntu'
        'exec:Execute a guest command'
        'status:Runtime dashboard'
        'stats:Resource monitor'
        'ports:Port management'
        'doctor:System diagnostics'
        'info:System information'
        'logs:Container logs'
        'version:Show version'
        'help:Show help'
        'completion:Generate shell completion'
    )

    local cmdindex=2

    while [[ "${words[cmdindex]}" == "--no-color" ]]; do
        ((cmdindex++))
    done

    if (( CURRENT <= cmdindex )); then
        _describe 'command' commands
        return
    fi

    case "${words[cmdindex]}" in
        ports)
            if (( CURRENT == cmdindex + 1 )); then
                compadd list status add remove reload help
            elif [[ "${words[cmdindex+1]}" == "remove" ]] && (( CURRENT == cmdindex + 2 )); then
                local published
                local -a published_ports
                published=$("${words[1]}" __complete-ports 2>/dev/null) || return 0
                published_ports=("${(@f)published}")
                compadd -- "${published_ports[@]}"
            elif [[ "${words[CURRENT-1]}" == "--bind" ]]; then
                compadd 127.0.0.1 0.0.0.0
            elif [[ "${words[cmdindex+1]}" == "add" ]]; then
                compadd -- --bind
            fi
            ;;
        info)
            compadd -- --json
            ;;
        status)
            compadd -- --json --no-color
            ;;
        stats)
            if [[ "${words[CURRENT-1]}" == "--interval" ]]; then
                compadd 1 2 5 10 30 60
            else
                compadd -- --live --json --interval
            fi
            ;;
        logs)
            compadd -- --follow -f
            ;;
        completion)
            compadd bash zsh
            ;;
    esac
}

compdef _apn_completion apn apn12
`

func completionCommand(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf(
			"usage: apn completion bash|zsh",
		)
	}

	switch args[0] {
	case "bash":
		fmt.Print(bashCompletion)
	case "zsh":
		fmt.Print(zshCompletion)
	default:
		return fmt.Errorf(
			"unsupported shell %q; use bash or zsh",
			args[0],
		)
	}

	return nil
}
