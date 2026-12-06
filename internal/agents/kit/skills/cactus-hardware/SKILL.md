---
name: cactus-hardware
description: Monitores (resolución, escala, frecuencia, VRR, posición), ventiladores con CoolerControl y luces RGB con OpenRGB en cactus. Usala para pedidos de pantallas, temperaturas, coolers o luces.
---

# Hardware en cactus

## Monitores (`cactus display`)

- Estado: `cactus display status --json`.
- Cambiar y guardar: `cactus display set <monitor> <opción> <valor>`, con
  `mode 2560x1440@143.998`, `scale 1.25`, `transform 90`, `vrr on|on-demand|off`,
  `bpc 10`, `position X,Y|auto`, `power on|off`.
- `cactus display reset <monitor>` vuelve a lo automático.
- Guarda en `~/.config/cactus/display.json` y `~/.config/niri/cactus-outputs.kdl`.
- No apagues el único monitor prendido. Niri no soporta HDR.

## Coolers (`cactus fans`)

- `cactus fans status --json`: temperaturas y ventiladores (CoolerControl o
  `/sys/class/hwmon`).
- `cactus fans mode <nombre>`; `cactus fans connect` crea el token de la API.

## RGB (`cactus rgb`)

- `cactus rgb status --json`; `cactus rgb set static|breathing|spectrum|off [RRGGBB]`;
  `cactus rgb theme` sigue el color del tema.
- Guarda en `~/.config/cactus/rgb.toml`; `cactus rgb restore` corre al iniciar.
