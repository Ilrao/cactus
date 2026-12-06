---
name: cactus-wayland
description: Hacer que una app corra en Wayland nativo en cactus, sin X11 ni XWayland. Usala al instalar o configurar apps (Electron, Chromium, Qt, GTK, Java, juegos) o cuando una app abre borrosa o no abre.
---

# Apps en Wayland nativo

cactus es **solo Wayland**: no hay XWayland ni xwayland-satellite. Una app que
solo anda en X11 no se instala; buscá una alternativa nativa y decíselo al
usuario.

## Variables de la sesión

`~/.config/environment.d/90-cactus-wayland.conf` (lo escribe cactus):
`ELECTRON_OZONE_PLATFORM_HINT=wayland`, `QT_QPA_PLATFORM=wayland`,
`MOZ_ENABLE_WAYLAND=1`. Si hace falta otra variable para todas las apps, va en
un archivo propio en la misma carpeta, no en ese.

## Por tipo de app

- **Electron/Chromium**: flags en `~/.config/<app>-flags.conf`, una por línea:
  `--ozone-platform=wayland` y `--enable-features=WaylandWindowDecorations`.
- **Qt**: `QT_QPA_PLATFORM=wayland` (ya está). Si no arranca, falta `qt6-wayland`
  o `qt5-wayland`.
- **GTK**: nativo. El tema oscuro sale de `gsettings set
  org.gnome.desktop.interface color-scheme prefer-dark`.
- **Java/JetBrains**: `-Dawt.toolkit.name=WLToolkit` (JetBrains Runtime 21+).
  cactus lo hace para Android Studio con un `.desktop` propio en
  `~/.local/share/applications/`.
- **SDL/juegos**: `SDL_VIDEODRIVER=wayland`; Steam y gamescope ya tienen regla de
  VRR en Niri.
- **Accesos directos**: para cambiar cómo se abre una app, copiá su `.desktop`
  de `/usr/share/applications/` a `~/.local/share/applications/` y editá `Exec=`.

## Herramientas equivalentes

| X11            | Wayland                         |
|----------------|---------------------------------|
| xclip / xsel   | `wl-copy`, `wl-paste`           |
| xdotool type   | `wtype`                         |
| xrandr         | `cactus display`, `niri msg outputs` |
| scrot / import | `grim`, `grim -g "$(slurp)"`    |
| xprop / wmctrl | `niri msg --json windows`       |

## Comprobar

`niri msg --json windows` lista solo ventanas Wayland. Si una app no aparece
ahí o no abre, revisá `journalctl --user -b` y la salida de la app en terminal.
