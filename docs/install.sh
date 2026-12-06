#!/usr/bin/env bash
# Bootstrap de cactus:
#   curl -fsSL https://oarpy.github.io/cactus/install.sh | bash
#
# (docs/install.sh es una copia de este archivo para el sitio: make docs la
# actualiza y TestDocsInstallScript revisa que sean iguales.)
#
# Para probar otra rama: CACTUS_REF=<rama> antes de bash, y bajar el script
# de esa rama (la URL lleva la rama en vez de main).
#
# Sobre un Arch o CachyOS instalado: instala lo mínimo con pkexec (nunca
# sudo), clona el repo, compila el CLI y abre el instalador.
# Desde el ISO de Arch (instalación limpia): ahí se es root y no hay
# pkexec, así que instala con pacman directo y abre el instalador limpio.
set -euo pipefail

REPO="${CACTUS_REPO:-https://github.com/oarpy/cactus.git}"
REF="${CACTUS_REF:-main}"
DEST="${CACTUS_DIR:-$HOME/.local/share/cactus}"
export CACTUS_REF="$REF" # para que cactus-continue use la misma rama

die() { printf 'cactus: %s\n' "$*" >&2; exit 1; }

# Idioma de los mensajes: CACTUS_LANG o el locale (es, en, pt o ja; si no,
# español). cactus usa el mismo (CACTUS_LANG primero).
lang=${CACTUS_LANG:-${LC_ALL:-${LC_MESSAGES:-${LANG:-}}}}
lang=${lang:0:2}
case $lang in en|pt|ja) ;; *) lang=es ;; esac

# msg <clave> [datos…]: el mensaje en el idioma elegido.
msg() {
  local k=$1
  shift
  case $lang:$k in
    es:root-iso) echo "en el ISO de Arch hay que correrlo como root (el usuario por defecto)" ;;
    en:root-iso) echo "on the Arch ISO it has to run as root (the default user)" ;;
    pt:root-iso) echo "no ISO do Arch é preciso rodá-lo como root (o usuário padrão)" ;;
    ja:root-iso) echo "Arch の ISO では root（デフォルトのユーザー）で実行してください" ;;
    es:no-root) echo "no lo ejecutes como root ni con sudo; cactus pide permisos con pkexec cuando los necesita" ;;
    en:no-root) echo "don't run it as root or with sudo; cactus asks for permission with pkexec when it needs it" ;;
    pt:no-root) echo "não o execute como root nem com sudo; o cactus pede permissão com pkexec quando precisa" ;;
    ja:no-root) echo "root や sudo で実行しないでください。必要なときは cactus が pkexec で権限を求めます" ;;
    es:no-os-release) echo "no se encontró /etc/os-release" ;;
    en:no-os-release) echo "/etc/os-release not found" ;;
    pt:no-os-release) echo "/etc/os-release não foi encontrado" ;;
    ja:no-os-release) echo "/etc/os-release が見つかりません" ;;
    es:unsupported) echo "${1:-esta distro} todavía no está soportada; por ahora: Arch Linux y CachyOS" ;;
    en:unsupported) echo "${1:-this distro} isn't supported yet; for now: Arch Linux and CachyOS" ;;
    pt:unsupported) echo "${1:-esta distro} ainda não é suportada; por enquanto: Arch Linux e CachyOS" ;;
    ja:unsupported) echo "${1:-このディストリビューション} にはまだ対応していません。現在の対応: Arch Linux と CachyOS" ;;
    es:keyring) echo "Actualizando el llavero…" ;;
    en:keyring) echo "Updating the keyring…" ;;
    pt:keyring) echo "Atualizando o chaveiro…" ;;
    ja:keyring) echo "キーリングを更新しています…" ;;
    es:installing) echo "Instalando $1…" ;;
    en:installing) echo "Installing $1…" ;;
    pt:installing) echo "Instalando $1…" ;;
    ja:installing) echo "$1 をインストールしています…" ;;
    es:no-pkexec) echo "falta pkexec (paquete polkit). Instalalo y volvé a correr este script" ;;
    en:no-pkexec) echo "pkexec is missing (polkit package). Install it and run this script again" ;;
    pt:no-pkexec) echo "falta o pkexec (pacote polkit). Instale e rode este script de novo" ;;
    ja:no-pkexec) echo "pkexec がありません（polkit パッケージ）。インストールしてから、このスクリプトをもう一度実行してください" ;;
    es:installing-pkexec) echo "Instalando $1 con pkexec…" ;;
    en:installing-pkexec) echo "Installing $1 with pkexec…" ;;
    pt:installing-pkexec) echo "Instalando $1 com pkexec…" ;;
    ja:installing-pkexec) echo "pkexec で $1 をインストールしています…" ;;
    es:building) echo "Compilando cactus…" ;;
    en:building) echo "Building cactus…" ;;
    pt:building) echo "Compilando o cactus…" ;;
    ja:building) echo "cactus をビルドしています…" ;;
  esac
}

# as_root corre un comando con pkexec. Si hay una terminal, antes arranca
# pkttyagent para este proceso: el agente de texto que trae pkexec adentro
# falla con polkit 127 y 128 aunque la contraseña sea correcta
# ("AUTHENTICATION FAILED"; polkit-org/polkit#686). pkttyagent corre como el
# usuario y no tiene ese problema.
as_root() {
  local agent="" fifo rc=0 me=$BASHPID # el padre de pkexec
  # Con cactushell corriendo, su ventana pide la contraseña: no hace falta.
  if [[ $(qs -c cactus ipc call polkit registered 2>/dev/null) == true ]]; then
    :
  elif command -v pkttyagent >/dev/null && { : </dev/tty; } 2>/dev/null; then
    fifo=$(mktemp -u)
    if mkfifo -m 600 "$fifo"; then
      pkttyagent --process "$me" --notify-fd 3 3>"$fifo" </dev/tty >/dev/null 2>&1 &
      agent=$!
      # pkttyagent cierra el descriptor 3 cuando quedó registrado.
      read -r -t 10 _ <"$fifo" || true
      rm -f "$fifo"
    fi
  fi
  pkexec "$@" || rc=$?
  if [[ -n $agent ]]; then
    kill "$agent" 2>/dev/null || true
    wait "$agent" 2>/dev/null || true
  fi
  return "$rc"
}

live_iso=false
[[ -d /run/archiso ]] && live_iso=true

if $live_iso; then
  [[ $EUID -eq 0 ]] || die "$(msg root-iso)"
else
  [[ $EUID -ne 0 ]] || die "$(msg no-root)"
fi
[[ -r /etc/os-release ]] || die "$(msg no-os-release)"

# shellcheck source=/dev/null
. /etc/os-release
case "${ID:-}" in
  arch|cachyos) ;;
  *) die "$(msg unsupported "${PRETTY_NAME:-}")" ;;
esac

need=()
for bin in git go; do
  command -v "$bin" >/dev/null || need+=("$bin")
done
# En el ISO, archinstall es el que particiona e instala. Algunos ISO (como
# cachyos-min-install) no lo traen: se instala de los repos de Arch.
if $live_iso && ! command -v archinstall >/dev/null; then
  need+=(archinstall)
fi

if $live_iso; then
  # El ISO guarda los cambios en memoria con poco lugar (256 MB): se agranda
  # para que entren Go y la compilación.
  mount -o remount,size=75% /run/archiso/cowspace 2>/dev/null || true
  # El llavero al día: cactus le pide a archinstall que no espere la
  # sincronización por WKD (en el ISO de CachyOS no arranca nunca).
  msg keyring
  if [[ ${ID:-} == cachyos ]]; then
    # CachyOS: también su llavero, y las dos confiables (cactus usa su
    # pacman.conf con firmas verificadas para el sistema nuevo).
    pacman -Sy --noconfirm archlinux-keyring cachyos-keyring
    pacman-key --populate archlinux cachyos
  else
    pacman -Sy --noconfirm archlinux-keyring
  fi
  if ((${#need[@]})); then
    msg installing "${need[*]}"
    pacman -S --needed --noconfirm "${need[@]}"
  fi
else
  command -v pkexec >/dev/null || die "$(msg no-pkexec)"
  if ((${#need[@]})); then
    msg installing-pkexec "${need[*]}"
    as_root "$(command -v pacman)" -S --needed --noconfirm "${need[@]}"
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
msg building
go build -o "$HOME/.local/bin/cactus" ./cmd/cactus
exec "$HOME/.local/bin/cactus" install
