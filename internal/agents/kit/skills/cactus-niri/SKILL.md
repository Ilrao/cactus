---
name: cactus-niri
description: Configurar el compositor Niri en cactus (atajos, reglas de ventanas, diseño, monitores, arranque) y manejarlo con niri msg. Usala para cualquier cambio de ventanas, escritorios o atajos de teclado.
---

# Niri en cactus

## Dónde va cada cosa

- `~/.config/niri/config.kdl` es del usuario. cactus solo agrega al final
  `include "cactus.kdl"` (requiere Niri 25.11 o más nuevo).
- `~/.config/niri/cactus.kdl` lo escribe `cactus setup`: **no lo edites**, se
  pisa. Los cambios del usuario van en `config.kdl`.
- `~/.config/niri/cactus-outputs.kdl` lo escribe `cactus display` (monitores).
- En Niri, para un mismo monitor gana el **primer** bloque `output`; para
  atajos, el último `binds` que define la tecla. Si el usuario quiere cambiar un
  atajo de cactus, agregalo en `config.kdl` después del `include`.
- La sintaxis de referencia es `resources/default-config.kdl` del repo de Niri.

## Validar y aplicar

- Siempre validá antes de dar por hecho un cambio: `niri validate`.
- Niri recarga la config solo al guardar; si hay un error, sigue con la anterior
  y lo muestra en pantalla.

## Manejarlo en vivo

- Ventanas y escritorios: `niri msg --json windows`, `niri msg --json workspaces`.
- Acciones: `niri msg action focus-workspace 2`, `move-column-to-workspace 3`,
  `close-window`, `toggle-window-floating`, `switch-layout next`.
- Monitores: `niri msg --json outputs` (mejor con `cactus display`, que guarda).
- Eventos: `niri msg --json event-stream`.

## Convenciones de cactus

- Terminales (Ghostty, foot, kitty, Alacritty) abren flotantes al 30 % × 33 %.
- Las ventanas propias de cactus usan app-id `dev.cactus.*`.
- `always-center-single-column` está prendido.
- Atajos de cactus: Mod+Space launcher, Mod+S ajustes, Mod+A centro de control,
  Mod+N notificaciones, Mod+W fondo, Mod+L bloqueo, Mod+Esc energía, Mod+D dock,
  Ctrl+Space voz de Tuna, Mod+T Tuna.
- Comandos al arrancar van con `spawn-at-startup`; cactus corre `cactus shell`,
  no `qs` directo.
