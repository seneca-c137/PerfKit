#!/usr/bin/env bash
set -u

commands=(help list find doctor collect benchmark complexity memory layout diagnose compare report exit)
purple='' green='' reset=''
if [[ -t 1 && ${TERM:-dumb} != dumb && -z ${NO_COLOR+x} ]]; then
    purple=$'\e[1;35m'
    green=$'\e[1;32m'
    reset=$'\e[0m'
fi

banner() {
    printf '%s' "$purple"
    cat <<'LOGO'
██████╗ ███████╗██████╗ ███████╗██╗  ██╗██╗████████╗
██╔══██╗██╔════╝██╔══██╗██╔════╝██║ ██╔╝██║╚══██╔══╝
██████╔╝█████╗  ██████╔╝█████╗  █████╔╝ ██║   ██║
██╔═══╝ ██╔══╝  ██╔══██╗██╔══╝  ██╔═██╗ ██║   ██║
██║     ███████╗██║  ██║██║     ██║  ██╗██║   ██║
╚═╝     ╚══════╝╚═╝  ╚═╝╚═╝     ╚═╝  ╚═╝╚═╝   ╚═╝
LOGO
    printf '%s\n' "$reset"
    printf '%s\n' 'Java performance toolkit' 'Type help for commands. Press Tab to complete a command.'
}

help_menu() {
    cat <<'HELP'
  list, find TEXT          Browse the tool catalog
  doctor                  Check available tools
  collect                 Open the measurement menu
  benchmark, complexity   Analyze method timing and scaling
  memory, layout           Inspect JVM memory and object layout
  diagnose, compare        Investigate and compare runs
  report                   Open the report menu
  exit                     Leave PerfKit
HELP
}

catalog() {
    cat <<'CATALOG'
api        curl                         HTTP status and request timing
load       k6                           Latency percentiles and throughput
process    pidstat / ps                 CPU, RSS and I/O
jvm        jcmd / jstat                 JVM and GC snapshots
alloc      JFR / JDK Mission Control    Allocation sites, hot methods and GC
heap       Eclipse MAT                  Heap retention
layout     JOL                          Object layout and graph footprint
benchmark  JMH                          Time and allocation per operation
monitor    Micrometer / Prometheus / Grafana
CATALOG
}

ask() {
    local label=$1 default=${2:-}
    if [[ -n $default ]]; then
        printf '%s?%s %s [%s] > ' "$green" "$reset" "$label" "$default" >&2
    else
        printf '%s?%s %s > ' "$green" "$reset" "$label" >&2
    fi
    IFS= read -r REPLY || return 1
    REPLY=${REPLY:-$default}
}

run_command() {
    local backend=${PERFKIT_BACKEND:-}
    if [[ -n $backend ]]; then
        if [[ ! -f $backend || ! -x $backend || $backend -ef ${BASH_SOURCE[0]} ]]; then
            printf '%s\n' 'Set PERFKIT_BACKEND to an executable PerfKit entry point.' >&2
            return 2
        fi
        "$backend" "$@"
        return
    fi
    printf 'Preview: perfkit'
    printf ' %q' "$@"
    printf '\n'
}

ask_number() {
    ask "$@" || return 1
    if [[ ! $REPLY =~ ^[1-9][0-9]*$ ]]; then
        printf '%s\n' 'Enter a positive whole number.' >&2
        return 1
    fi
}

collect_menu() {
    local kind url pid duration interval vus warmup
    printf '%s\n' '1. Single API request' '2. API load test' '3. Linux process' '4. JVM recording' '0. Back'
    ask 'Measurement' 1 || return 0
    case $REPLY in
        0) return 0 ;;
        1) kind=api ;;
        2) kind=load ;;
        3) kind=process ;;
        4) kind=jvm ;;
        *) printf '%s\n' 'Choose a number from 0 to 4.' >&2; return 2 ;;
    esac

    case $kind in
        api|load)
            ask 'Endpoint URL' 'http://localhost:8080/sum/list' || return 0
            url=$REPLY
            if [[ $url != http://?* && $url != https://?* ]]; then
                printf '%s\n' 'Enter an HTTP or HTTPS endpoint.' >&2
                return 2
            fi
            ;;
    esac
    if [[ $kind == api ]]; then
        run_command collect api --url "$url"
        return
    fi

    ask_number 'Java process ID' || return 0
    pid=$REPLY
    case $kind in
        load)
            ask_number 'Virtual users' 5 || return 0
            vus=$REPLY
            ask_number 'Warmup in seconds' 15 || return 0
            warmup=$REPLY
            ask_number 'Measurement in seconds' 60 || return 0
            duration=$REPLY
            run_command collect load --url "$url" --pid "$pid" --vus "$vus" --warmup "$warmup" --duration "$duration"
            ;;
        process)
            ask_number 'Duration in seconds' 30 || return 0
            duration=$REPLY
            ask_number 'Sampling interval in seconds' 1 || return 0
            interval=$REPLY
            run_command collect process --pid "$pid" --duration "$duration" --interval "$interval"
            ;;
        jvm)
            ask_number 'Recording duration in seconds' 30 || return 0
            run_command collect jvm --pid "$pid" --duration "$REPLY"
            ;;
    esac
}

report_menu() {
    local run_id format
    ask 'Run ID' latest || return 0
    run_id=$REPLY
    printf '%s\n' '1. Terminal' '2. JSON' '3. Offline HTML' '0. Back'
    ask 'Report format' 1 || return 0
    case $REPLY in
        0) return 0 ;;
        1) run_command report "$run_id"; return ;;
        2) format=json ;;
        3) format=html ;;
        *) printf '%s\n' 'Choose a number from 0 to 3.' >&2; return 2 ;;
    esac
    run_command report "$run_id" --format "$format"
}

dispatch() {
    local command=$1 tool
    shift
    case $command in
        help|-h|--help) help_menu ;;
        list) catalog ;;
        find)
            if (( $# == 0 )) || [[ -z $* ]]; then
                printf '%s\n' 'Usage: find TEXT' >&2
                return 2
            fi
            catalog | grep -iF -- "$*" || {
                printf '%s\n' 'No matching tool. Try list.' >&2
                return 1
            }
            ;;
        doctor|check)
            for tool in bash curl k6 pidstat ps java jcmd jstat jfr mvn; do
                if command -v "$tool" >/dev/null 2>&1; then
                    printf '%-8s %s\n' "$tool" "$(command -v "$tool")"
                else
                    printf '%-8s %s\n' "$tool" 'missing from PATH'
                fi
            done
            ;;
        collect|report)
            if (( $# )); then
                run_command "$command" "$@"
            elif [[ $command == collect ]]; then
                collect_menu
            else
                report_menu
            fi
            ;;
        benchmark|complexity|memory|layout|diagnose|compare)
            run_command "$command" "$@"
            ;;
        *)
            printf 'Unknown command: %s. Type help for commands.\n' "$command" >&2
            return 2
            ;;
    esac
}

complete_command() {
    local choice matches=()
    if [[ $READLINE_LINE =~ [[:space:]] ]]; then
        return
    fi
    for choice in "${commands[@]}"; do
        [[ $choice == "$READLINE_LINE"* ]] && matches+=("$choice")
    done
    case ${#matches[@]} in
        0) ;;
        1) READLINE_LINE="${matches[0]} "; READLINE_POINT=${#READLINE_LINE} ;;
        *) printf '\n%s\n' "${matches[*]}" ;;
    esac
}

if (( $# )); then
    dispatch "$@"
    exit "$?"
fi

if [[ -t 0 && -t 1 ]]; then
    banner
    bind -x '"\C-i":complete_command'
fi

while true; do
    if [[ -t 0 ]]; then
        IFS= read -er -p '[perfkit]> ' line || break
    else
        IFS= read -r line || break
    fi

    # The shell accepts whitespace-delimited words. Wizards accept whole lines.
    read -r -a words <<< "$line"
    case ${words[0]:-} in
        '') continue ;;
        exit|quit) break ;;
        *) dispatch "${words[@]}" ;;
    esac
done
