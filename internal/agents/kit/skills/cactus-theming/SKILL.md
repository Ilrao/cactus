---
name: cactus-theming
description: Cambiar el tema de cactus (estilo y paleta), el fondo de pantalla y los colores de la terminal, tmux, apps GTK, luces RGB y la pantalla de inicio. Usala para cualquier pedido de colores, aspecto o fondo.
---

# Temas en cactus

Un tema es un **estilo** más una **paleta**.

- Estilos: `m3-expressive`, `pixel-art`, `bento`, `neo-brutalism`.
- Paletas: `cactus-noche`, `desierto`, `flor-de-tuna`, `oasis`, `cactus-pixel`,
  `cactus-dia` (clara), `papel` (clara) y `fondo` (sale del fondo actual).

## Comandos

- Ver: `cactus theme list` (con `--json` para leerlo).
- Cambiar y aplicar todo: `cactus theme set --style <s> --palette <p>`.
  Opciones: `--terminal on|off`, `--apps on|off`, `--rgb on|off`,
  `--greeter on|off`.
- Fondos: `cactus wallpaper list`, `cactus wallpaper set <imagen>`,
  `cactus wallpaper pick`. Los del usuario van en `~/Pictures/Wallpapers`.

## Archivos

- `~/.config/cactus/theme.toml`: lo elegido. `palette.json`, al lado: la paleta
  resuelta que lee la shell. No los edites a mano: usá `cactus theme set`.
- Terminal: cactus escribe un archivo propio de cada terminal y lo incluye;
  tmux en `~/.config/tmux/cactus-colors.conf`.

## Reglas

- En la shell (QML) no hay colores fijos: todo sale de `Theme.c`.
- Las paletas tienen que pasar contraste WCAG (`TestPalettes`).
- Para una paleta nueva hay que tocar `internal/theme` del repo de cactus; para
  algo puntual del usuario, preferí elegir otra paleta o un fondo y usar `fondo`.
