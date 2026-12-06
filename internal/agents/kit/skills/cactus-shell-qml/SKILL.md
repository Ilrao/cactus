---
name: cactus-shell-qml
description: Modificar o extender cactushell, la shell de cactus hecha en Quickshell 0.3 y QML (barra, dock, notch, launcher, paneles de ajustes, bloqueo, notificaciones). Usala al tocar archivos .qml de cactus o al controlar la shell por IPC.
---

# cactushell

## Dónde está

- Código fuente: `shell/cactus` del repo de cactus (github.com/oarpy/cactus),
  embebido en el binario. `cactus setup` lo copia a `~/.config/quickshell/cactus`
  de una sola vez: **editar la copia no sirve**, se pisa.
- Correr: `cactus shell` (una sola a la vez); registro en
  `~/.local/state/cactus/shell.log`.

## Controlarla por IPC

`qs -c cactus ipc call <objetivo> <función> [args]`. Objetivos: `launcher`,
`panel` (`open <sección>`), `notch` (`toggle <panel>`), `notifications`, `dock`,
`lock`, `power`, `polkit`, `tuna`, `osd`. `qs -c cactus ipc show` lista todo.

## Reglas para el QML

- Sin colores fijos: `Theme.c.<rol>`; en el notch, `Theme.notch*`.
- `Theme.hard` es lo de forma (Pixel Art y Neobrutalismo); `Theme.pixel` solo lo
  propio de Pixel Art. Títulos con `Theme.fontDisplay`.
- Íconos: `Icon { name: "…" }` con nombres de Material Symbols, siempre en una
  propiedad `icon`/`symbol`, en el `name` de un `Icon` o en una función con
  "icon" en el nombre (lo revisa `TestIconNames`).
- Animaciones con `Reveal` y las duraciones de `Theme.enterMs|exitMs|animMs`.
- Nada de `LazyLoader` con `source`.
- Una propiedad que empieza con `on` + mayúscula es un manejador de señal.
- Hover con `onPositionChanged`, no con `onEntered`. En listas, la fila elegida
  es `ListView.isCurrentItem`.

## Probar

- `go test ./...` valida la sintaxis (`qmlformat`), los íconos y corre las
  pruebas de QtTest (`shell/preview/tests/tst_*.qml`).
- `make preview` renderiza capturas sin pantalla; si usás un tipo nuevo de
  Quickshell, sumalo a `shell/preview/mocks`.
