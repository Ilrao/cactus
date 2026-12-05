#!/usr/bin/env bash
# Bootstrap de cactus:
#   curl -fsSL https://raw.githubusercontent.com/Ilrao/cactus/main/install.sh | bash
#
# Detecta la distro, instala lo mínimo con pkexec (nunca sudo), clona el
# repo, compila el CLI y abre el instalador.
set -euo pipefail

REPO="${CACTUS_REPO:-https://github.com/Ilrao/cactus.git}"
DEST="${CACTUS_DIR:-$HOME/.local/share/cactus}"

die() { printf 'cactus: %s\n' "$*" >&2; exit 1; }

[[ $EUID -ne 0 ]] || die "no lo ejecutes como root ni con sudo; cactus pide permisos con pkexec cuando los necesita"
[[ -r /etc/os-release ]] || die "no se encontró /etc/os-release"

# shellcheck source=/dev/null
. /etc/os-release
case "${ID:-}" in
  arch|cachyos) ;;
  *) die "${PRETTY_NAME:-esta distro} todavía no está soportada; por ahora: Arch Linux y CachyOS" ;;
esac

command -v pkexec >/dev/null || die "falta pkexec (paquete polkit). Instalalo y volvé a correr este script"

need=()
for bin in git go gum; do
  command -v "$bin" >/dev/null || need+=("$bin")
done
if ((${#need[@]})); then
  echo "Instalando ${need[*]} con pkexec…"
  pkexec "$(command -v pacman)" -S --needed --noconfirm "${need[@]}"
fi

if [[ -d $DEST/.git ]]; then
  git -C "$DEST" pull --ff-only
else
  git clone --depth 1 "$REPO" "$DEST"
fi

cd "$DEST"
mkdir -p "$HOME/.local/bin"
go build -o "$HOME/.local/bin/cactus" ./cmd/cactus
exec "$HOME/.local/bin/cactus" install
