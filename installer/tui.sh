#!/usr/bin/env bash
# Instalador interactivo de cactus (bash + gum).
# Cada paso elige opciones; al final se instalan los paquetes con pkexec.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

gum style --border rounded --padding "1 2" --border-foreground 112 \
  "cactus" "Capa de escritorio sobre $(. /etc/os-release && echo "$PRETTY_NAME")"

style=$(gum choose --header "Estilo del escritorio" "m3-expressive" "pixel-art")
shell=$(gum choose --header "Shell" "zsh" "fish" "bash")
browser=$(gum choose --header "Navegador" "zen-browser" "firefox" "brave")
files=$(gum choose --header "Gestor de archivos" "nautilus" "thunar")
extras=$(gum choose --no-limit --header "Extras (espacio para marcar)" "IDE" "Agentes IA" "Ofimática" "Drivers" || true)

mapfile -t base < <(grep -Ev '^\s*(#|$)' "$ROOT/packages/arch.txt")

echo
gum style --bold "Resumen"
printf '  Estilo: %s\n  Shell: %s\n  Navegador: %s\n  Archivos: %s\n  Extras: %s\n' \
  "$style" "$shell" "$browser" "$files" "${extras//$'\n'/, }"
echo

gum confirm "¿Instalar? Te va a pedir la contraseña con pkexec" || exit 0

# Algunos paquetes (zen-browser, brave) vienen de AUR o de los repos de
# CachyOS: se resuelven en una etapa posterior.
pkexec "$(command -v pacman)" -S --needed --noconfirm "${base[@]}" "$shell" "$files"
