#!/usr/bin/env bash
# Installs the tools used by the quick outside check under $HOME (no sudo):
# Go 1.27.5 in ~/.local/go and the pnpm 11.28.9 corepack shim in ~/.local/bin.
set -euo pipefail

# Go stable tarball (sha256 from https://go.dev/dl/?mode=json on 2026-12-18)
mkdir -p "$HOME/.local/src"
cd "$HOME/.local/src"
curl -fL --retry 3 -o go1.27.5.linux-amd64.tar.gz \
  https://go.dev/dl/go1.27.5.linux-amd64.tar.gz
echo "174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91  go1.27.5.linux-amd64.tar.gz" \
  | sha256sum -c -
rm -rf "$HOME/.local/go"
tar -C "$HOME/.local" -xzf go1.27.5.linux-amd64.tar.gz
"$HOME/.local/go/bin/go" version

# pnpm at the version named by Karakeep's packageManager ("pnpm@11.28.9")
mkdir -p "$HOME/.local/bin"
corepack enable --install-directory "$HOME/.local/bin" pnpm
cd /tmp/research/karakeep
"$HOME/.local/bin/pnpm" --version
