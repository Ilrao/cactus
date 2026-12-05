#!/usr/bin/env bash
# Bootstrap de cactus:
#   curl -fsSL https://raw.githubusercontent.com/Ilrao/cactus/main/install.sh | bash
#
# Para probar otra rama: CACTUS_REF=<rama> antes de bash, y bajar el script
# de esa rama (la URL lleva la rama en vez de main).
#
# Sobre un Arch o CachyOS instalado: instala lo mínimo con pkexec (nunca
# sudo), clona el repo, compila el CLI y abre el instalador.
# Desde el ISO de Arch (instalación limpia): ahí se es root y no hay
# pkexec, así que instala con pacman directo y abre el instalador limpio.
set -euo pipefail

REPO="${CACTUS_REPO:-https://github.com/Ilrao/cactus.git}"
REF="${CACTUS_REF:-main}"
DEST="${CACTUS_DIR:-$HOME/.local/share/cactus}"
export CACTUS_REF="$REF" # para que cactus-continue use la misma rama

die() { printf 'cactus: %s\n' "$*" >&2; exit 1; }

live_iso=false
[[ -d /run/archiso ]] && live_iso=true

if $live_iso; then
  [[ $EUID -eq 0 ]] || die "en el ISO de Arch hay que correrlo como root (el usuario por defecto)"
else
  [[ $EUID -ne 0 ]] || die "no lo ejecutes como root ni con sudo; cactus pide permisos con pkexec cuando los necesita"
fi
[[ -r /etc/os-release ]] || die "no se encontró /etc/os-release"

# shellcheck source=/dev/null
. /etc/os-release
case "${ID:-}" in
  arch|cachyos) ;;
  *) die "${PRETTY_NAME:-esta distro} todavía no está soportada; por ahora: Arch Linux y CachyOS" ;;
esac

need=()
for bin in git go; do
  command -v "$bin" >/dev/null || need+=("$bin")
done

if $live_iso; then
  # El ISO guarda los cambios en memoria con poco lugar (256 MB): se agranda
  # para que entren Go y la compilación.
  mount -o remount,size=75% /run/archiso/cowspace 2>/dev/null || true
  # El llavero al día: cactus le pide a archinstall que no espere la
  # sincronización por WKD (en el ISO de CachyOS no arranca nunca).
  echo "Actualizando el llavero…"
  if [[ ${ID:-} == cachyos ]]; then
    # CachyOS: también su llavero, y las dos confiables (cactus usa su
    # pacman.conf con firmas verificadas para el sistema nuevo).
    pacman -Sy --noconfirm archlinux-keyring cachyos-keyring
    pacman-key --populate archlinux cachyos
  else
    pacman -Sy --noconfirm archlinux-keyring
  fi
  if ((${#need[@]})); then
    echo "Instalando ${need[*]}…"
    pacman -S --needed --noconfirm "${need[@]}"
  fi
else
  command -v pkexec >/dev/null || die "falta pkexec (paquete polkit). Instalalo y volvé a correr este script"
  if ((${#need[@]})); then
    echo "Instalando ${need[*]} con pkexec…"
    pkexec "$(command -v pacman)" -S --needed --noconfirm "${need[@]}"
  fi
fi

if [[ -d $DEST/.git ]]; then
  git -C "$DEST" fetch --depth 1 origin "$REF"
  git -C "$DEST" checkout -q -B "$REF" FETCH_HEAD
else
  git clone --depth 1 --branch "$REF" "$REPO" "$DEST"
fi

cd "$DEST"
mkdir -p "$HOME/.local/bin"
echo "Compilando cactus…"
go build -o "$HOME/.local/bin/cactus" ./cmd/cactus
exec "$HOME/.local/bin/cactus" install
