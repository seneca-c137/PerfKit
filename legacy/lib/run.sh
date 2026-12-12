init_state() {
  local state_dir="${XDG_STATE_HOME:-$HOME/.local/state}/perfkit"

  mkdir -p -- "$state_dir/runs"
  printf 'State directory: %s\n' "$state_dir"
}
