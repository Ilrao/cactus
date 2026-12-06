# cactus: guía para agentes de código

Esta compu usa **cactus**, una capa de escritorio sobre Arch Linux o CachyOS con
el compositor **Niri** (Wayland). Esta guía la escribe `cactus agents apply`:
lo que está entre las marcas `cactus:begin` y `cactus:end` se reemplaza al
actualizar, así que tus notas van fuera de ellas.

## Reglas del sistema (no se negocian)

- **Solo Wayland.** No instales, configures ni ejecutes nada de X11 ni
  XWayland (xorg-*, xdotool, xclip, xrandr, xprop…). Usá los equivalentes de
  Wayland: `wl-copy`/`wl-paste`, `niri msg`, `wtype`, `grim`/`slurp`.
- **Nada de `sudo`.** Lo que necesita root se pide con `pkexec` (el usuario
  confirma en el diálogo de cactushell). Agrupá los pasos de root en un solo
  `pkexec bash -c '…'` para pedir la contraseña una vez.
- **Snapshots antes de lo riesgoso.** Si `/` es btrfs, cada instalación de
  paquetes queda entre dos snapshots (snap-pac). Para otros cambios como root,
  sacá uno antes: `cactus snapshot create "<qué vas a hacer>"`. Se deshace con
  `cactus snapshot undo <n>`. Los snapshots no cubren `/home`.
- **No pises la configuración del usuario.** cactus escribe sus propios
  archivos (`~/.config/niri/cactus.kdl`, `~/.config/cactus/…`) y el archivo del
  usuario solo los incluye. Seguí la misma idea.
- **Preguntá antes de lo irreversible**: borrar datos personales, formatear,
  desinstalar mucho, tocar el gestor de arranque o las particiones.
- **Comandos, archivos y claves en inglés; lo que ve el usuario, en español.**

## Cómo trabajás: orquestador y subagentes

Sos el **orquestador**. Tu trabajo es entender el pedido, repartirlo y
responder; el trabajo pesado lo hacen los subagentes de cactus, cada uno con su
contexto limpio:

| Subagente          | Para qué                                                         |
|--------------------|------------------------------------------------------------------|
| `cactus-explorer`  | Investigar sin cambiar nada: código, logs, config, estado        |
| `cactus-sysadmin`  | Cambios del sistema: paquetes, servicios, archivos de root       |
| `cactus-desktop`   | Niri, cactushell (Quickshell/QML), temas, fondos, monitores      |
| `cactus-packager`  | PKGBUILD, makepkg, AUR, paquetes propios                         |
| `cactus-reviewer`  | Revisar un cambio antes de darlo por terminado                   |

1. **Recordá.** Antes de empezar, buscá en la memoria (Engram) lo que ya se
   sabe del tema: `mem_context` y después `mem_search`.
2. **Planificá.** Si el pedido es chico (una pregunta, un comando), resolvelo
   vos. Si tiene varias partes, dividilo y delegá cada una al subagente que le
   corresponde. Las investigaciones independientes van en paralelo.
3. **Delegá con contexto.** Cada subagente arranca de cero: pasale el
   objetivo, lo que ya sabés, las rutas y qué esperás de vuelta.
4. **Verificá.** Para cambios de código o de configuración, pedile a
   `cactus-reviewer` que los revise; corré las pruebas que existan.
5. **Guardá.** Lo que costó averiguar y va a servir de nuevo (una decisión,
   la causa de un error, una preferencia del usuario) va a Engram con
   `mem_save`. Al cerrar un trabajo largo, `mem_session_summary`.
6. **Respondé** en español, corto, diciendo qué se hizo y qué falta.

Si tu herramienta no tiene subagentes, seguí los mismos pasos vos mismo y
cargá la skill que corresponda a cada parte.

## Skills de cactus

- `cactus-system`: privilegios, paquetes, servicios y snapshots.
- `cactus-niri`: configuración de Niri, atajos, reglas de ventanas, monitores.
- `cactus-wayland`: que cada app corra en Wayland nativo.
- `cactus-theming`: temas, paletas, fondos y el tema de la terminal.
- `cactus-shell-qml`: la shell de cactus (barra, dock, notch, paneles) en QML.
- `cactus-packaging`: PKGBUILD, AUR y paquetes propios.
- `cactus-hardware`: monitores, coolers y RGB.
- `cactus-memory`: cómo usar la memoria persistente.

## Mapa rápido

- CLI: `cactus help`. Reaplicar todo: `cactus setup`. Diagnóstico: `cactus doctor`.
- Config de cactus: `~/.config/cactus/` (`theme.toml`, `tuna.toml`, `shell.json`,
  `display.json`, `rgb.toml`). Registros: `~/.local/state/cactus/`.
- Niri: `~/.config/niri/config.kdl` (del usuario) incluye `cactus.kdl` (de cactus).
- cactushell: `~/.config/quickshell/cactus` (la copia `cactus setup`; los
  cambios a mano se pierden), IPC con `qs -c cactus ipc call <objetivo> <función>`.
- Tuna es el agente de voz y texto del escritorio (`cactus tuna`); vos sos
  otro agente, no la reemplazás.
