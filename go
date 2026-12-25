#!/usr/bin/env bash
# Sets up a new Arch computer for ELVIN, from nothing:
#
#   curl -fsSL https://raw.githubusercontent.com/jmelovich/elvin-start/main/go | bash
#
# This file is public, because ELVIN's own repo is private and can't be read before a sign-in. The public copy is made
# with scripts/publish-start.sh. It asks for the password once, signs in to GitHub, and hands over to ELVIN's setup.
# Running it again goes on where it stopped.
set -euo pipefail

REPO=jmelovich/elvin
PLACE="$HOME/.local/share/elvin"

say() { printf '\n\033[1m%s\033[0m\n' "$*"; }
stop() { printf '\n\033[1;31m%s\033[0m\n' "$*" >&2; exit 1; }

# It runs from a pipe, so what is typed has to come from the terminal.
main() {
  [ "$(id -u)" != 0 ] || stop "Run this as yourself, not as root. If there is only root yet, make a user first: useradd -m -G wheel NAME; passwd NAME"
  command -v pacman >/dev/null || stop "This only works on Arch Linux so far."
  command -v sudo >/dev/null || stop "sudo is missing. As root: pacman -S sudo, and let the group wheel use it with visudo."
  systemctl --user show-environment >/dev/null 2>&1 || stop "Sign in to this computer normally (not with su), and run this there."
  id -nG | grep -qw wheel || sudo -n true 2>/dev/null || echo "If your password is refused below, your account may not use sudo yet."

  missing=()
  for need in git gh:github-cli ssh:openssh python3:python flock:util-linux curl qrencode; do
    command -v "${need%%:*}" >/dev/null || missing+=("${need##*:}")
  done
  say "Setting up ELVIN on $(cat /proc/sys/kernel/hostname)"
  echo "You enter your password once, and sign in to GitHub, Tailscale and Claude. Your phone works for the first two."
  if [ "${#missing[@]}" != 0 ]; then
    echo "First this updates the system and installs: ${missing[*]}"
  fi
  sudo -v || stop "Without the password it can't go on. Nothing was changed."
  # Keep it, so that it isn't asked for again. It ends with this script.
  while sleep 50; do sudo -n -v 2>/dev/null && kill -0 "$$" 2>/dev/null || exit; done &
  keeper=$!
  trap 'kill "$keeper" 2>/dev/null || true' EXIT
  curl -fsI -m 15 https://github.com >/dev/null || stop "There is no internet here yet. Connect it, for example with nmtui, and run this again."
  # Arch has no supported way to install something without updating the rest.
  [ "${#missing[@]}" = 0 ] || sudo pacman -Syu --needed --noconfirm "${missing[@]}"

  if ! gh api "repos/$REPO" --hostname github.com --silent 2>/dev/null; then
    say "Sign in to GitHub"
    echo "On this computer or your phone, open the page below and enter the code that appears. Don't mind a browser that can't be opened here."
    qrencode -t ANSIUTF8 -m 1 https://github.com/login/device
    gh auth login --hostname github.com --web --git-protocol https --skip-ssh-key --clipboard=false </dev/null
    gh api "repos/$REPO" --hostname github.com --silent 2>/dev/null || stop "This GitHub account can't read $REPO. Sign out with 'gh auth logout' and run this again with the right one."
  fi

  if [ ! -d "$PLACE/.git" ]; then
    mkdir -p "$(dirname "$PLACE")"
    git -c credential.helper= -c 'credential.https://github.com.helper=!gh auth git-credential' clone --quiet "https://github.com/$REPO.git" "$PLACE"
  fi
  "$PLACE/scripts/bootstrap-arch.sh" "$@"
}

if [ -t 0 ] || [ ! -e /dev/tty ]; then main "$@"; else main "$@" </dev/tty; fi
