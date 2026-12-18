#!/usr/bin/env sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
INSTALLER="$ROOT/install.sh"
TMPROOT=$(mktemp -d)
ASSERTIONS=0

cleanup() {
  rm -rf "$TMPROOT" 2>/dev/null || true
}
trap cleanup EXIT HUP INT TERM

fail() {
  printf 'FAIL: %s\n' "$*" >&2
  exit 1
}

assert_contains() {
  file=$1
  needle=$2
  if ! grep -qF "$needle" "$file"; then
    printf '--- output ---\n' >&2
    sed 's/^/  /' "$file" >&2
    fail "missing \"$needle\""
  fi
  ASSERTIONS=$((ASSERTIONS + 1))
}

assert_not_contains() {
  file=$1
  needle=$2
  if grep -qF "$needle" "$file"; then
    printf '--- output ---\n' >&2
    sed 's/^/  /' "$file" >&2
    fail "unexpected \"$needle\""
  fi
  ASSERTIONS=$((ASSERTIONS + 1))
}

extract_helpers() {
  awk '
    /^bash_writable_rc\(\) \{/,/^\}/ { print }
    /^shell_rc_for_path\(\) \{/,/^\}/ { print }
    /^shell_path_line\(\) \{/,/^\}/ { print }
    /^shell_refresh_command\(\) \{/,/^\}/ { print }
    /^installer_script_url\(\) \{/,/^\}/ { print }
    /^print_manual_path_block\(\) \{/,/^\}/ { print }
    /^add_to_path\(\) \{/,/^\}/ { print }
  ' "$INSTALLER"
}

run_case() {
  name=$1
  shell_path=$2
  body=$3
  case_dir="$TMPROOT/$name"
  helper_file="$case_dir/helpers.sh"
  output_file="$case_dir/output.txt"
  home_dir="$case_dir/home"
  install_dir="$home_dir/.local/bin"

  mkdir -p "$case_dir" "$home_dir"
  extract_helpers > "$helper_file"

  (
    set -eu
    QUIET=0
    BOLD=""
    RESET=""
    DIM=""
    GREEN=""
    DOCS_URL="https://github.com/AgoraIO/cli#readme"
    GITHUB_REPO="AgoraIO/cli"
    INSTALLER_BASE_URL="https://dl.agora.io/cli"
    HOME=$home_dir
    SHELL=$shell_path
    INSTALL_DIR=$install_dir
    BINARY_NAME=agora
    DESTINATION="$INSTALL_DIR/$BINARY_NAME"
    DRY_RUN=0
    XDG_CONFIG_HOME=""
    export HOME SHELL INSTALL_DIR BINARY_NAME DESTINATION DRY_RUN XDG_CONFIG_HOME DOCS_URL GITHUB_REPO INSTALLER_BASE_URL
    say() { printf '%s\n' "$*"; }
    warn() { printf 'Warning: %s\n' "$*" >&2; }
    . "$helper_file"
    eval "$body"
  ) >"$output_file" 2>&1

  printf '%s\n' "$output_file"
}

# Exercise the full installer without tar, unzip, cygpath or a real downloader.
tools="$TMPROOT/tools"
mkdir "$tools"
for tool in awk cut dirname grep mktemp rm sed tr; do
  ln -s "$(command -v "$tool")" "$tools/$tool"
done
cat > "$tools/uname" <<'EOF'
#!/bin/sh
case "$1" in
  -s) echo "$TEST_OS" ;;
  -m) echo x86_64 ;;
esac
EOF
printf '%s\n' '#!/bin/sh' 'exit 1' > "$tools/curl"
chmod +x "$tools/uname" "$tools/curl"

check_missing_extractor() {
  os=$1
  archive=$2
  missing=$3
  output="$TMPROOT/$os.log"
  target="$TMPROOT/$os-bin"
  run_installer() {
    env -i PATH="$tools" TEST_OS="$os" HOME="$TMPROOT" INSTALL_DIR="$target" \
      VERSION=0.0.0-ci /bin/sh "$INSTALLER" --skip-shell --force "$@"
  }

  run_installer --dry-run > "$output" 2>&1 || { cat "$output" >&2; fail "$os dry-run"; }
  assert_contains "$output" "agora-cli_v0.0.0-ci_$archive"
  [ ! -e "$target" ] || fail "$os dry-run created the install directory"

  status=0
  run_installer > "$output" 2>&1 || status=$?
  [ "$status" -eq 3 ] || fail "$os install exited with $status, expected 3"
  assert_contains "$output" "Missing required command: $missing"
}

check_missing_extractor Linux linux_amd64.tar.gz tar
check_missing_extractor MINGW64_NT windows_amd64.zip "unzip or Windows tar.exe"

success_output=$(run_case "success-zsh" "/bin/zsh" '
  : > "$HOME/.zshrc"
  mkdir -p "$INSTALL_DIR"
  add_to_path
')
assert_contains "$success_output" "Added $TMPROOT/success-zsh/home/.local/bin to PATH in $TMPROOT/success-zsh/home/.zshrc."
assert_contains "$success_output" "To use agora in this shell now, run:"
assert_contains "$success_output" "exec /bin/zsh"
assert_contains "$success_output" "(Or open a new terminal - the change takes effect either way.)"

failure_output=$(run_case "unwritable-zsh" "/bin/zsh" '
  : > "$HOME/.zshrc"
  chmod 444 "$HOME/.zshrc"
  mkdir -p "$INSTALL_DIR"
  if add_to_path; then
    echo "expected add_to_path to fail"
    exit 1
  fi
')
assert_not_contains "$failure_output" "Warning:"
assert_not_contains "$failure_output" "warn:"
assert_contains "$failure_output" "$TMPROOT/unwritable-zsh/home/.zshrc is not writable, so the installer can't add agora to your PATH automatically."
assert_contains "$failure_output" "agora is installed at $TMPROOT/unwritable-zsh/home/.local/bin/agora and is ready to run."
assert_contains "$failure_output" "export PATH=\"$TMPROOT/unwritable-zsh/home/.local/bin:\$PATH\""
assert_contains "$failure_output" "For other options (custom INSTALL_DIR, containers), see https://github.com/AgoraIO/cli#readme"

bash_walk_output=$(run_case "bash-walk" "/bin/bash" '
  : > "$HOME/.bashrc"
  chmod 444 "$HOME/.bashrc"
  : > "$HOME/.bash_profile"
  mkdir -p "$INSTALL_DIR"
  add_to_path
  grep -qF "$INSTALL_DIR" "$HOME/.bash_profile"
')
assert_contains "$bash_walk_output" "Added $TMPROOT/bash-walk/home/.local/bin to PATH in $TMPROOT/bash-walk/home/.bash_profile."

canonical_installer_url_output=$(run_case "canonical-installer-url" "/bin/sh" '
  installer_script_url
')
assert_contains "$canonical_installer_url_output" "https://dl.agora.io/cli/install.sh"

fork_installer_url_output=$(run_case "fork-installer-url" "/bin/sh" '
  GITHUB_REPO="Example/fork"
  installer_script_url
')
assert_contains "$fork_installer_url_output" "https://raw.githubusercontent.com/Example/fork/main/install.sh"

printf 'OK: %s installer message assertions passed\n' "$ASSERTIONS"
