---
name: cactus-system
description: Administrar un sistema cactus (Arch o CachyOS con Niri) sin sudo. Usala para instalar o sacar paquetes, manejar servicios de systemd, editar archivos de root, sacar o deshacer snapshots y diagnosticar problemas del sistema.
---

# Administrar el sistema en cactus

## Privilegios

- Nunca `sudo`. Lo que necesita root va con `pkexec`; el usuario confirma en
  el diálogo de contraseña de cactushell.
- Juntá todos los pasos de root en uno solo para pedir la contraseña una vez:

  ```bash
  pkexec bash -c 'set -e; pacman -S --needed --noconfirm foo; systemctl enable --now foo.service'
  ```

- Sin sesión gráfica (por SSH o en una TTY), arrancá antes un agente de texto:
  `pkttyagent --process $$ &` y después `pkexec …`.
- Nunca agregues reglas de polkit para saltear la contraseña.

## Paquetes

- Repos oficiales: `pkexec pacman -S --needed --noconfirm <paquete>`.
- AUR: `paru -S --needed --noconfirm --sudo pkexec <paquete>` (o `yay` con los
  mismos flags). Nunca compiles AUR como root.
- Buscar: `cactus pkg search <texto>` (repos y AUR). Instalar con el mismo
  camino que el launcher: `cactus pkg install <paquete>`.
- `cactus pkg install` rechaza paquetes de X11; no lo fuerces con `--x11` salvo
  que el usuario lo pida explícitamente.
- Para saber de qué paquete es un archivo: `pacman -Qo <ruta>`; qué archivos
  trae: `pacman -Ql <paquete>`.

## Snapshots (btrfs + snapper)

- `cactus snapshot list` muestra los snapshots.
- Antes de un cambio como root que no sea de pacman (pacman ya los saca solo
  con snap-pac): `cactus snapshot create "<descripción>"`.
- Deshacer: `cactus snapshot undo <n>` (pide la contraseña).
- No cubren `/home`: antes de tocar archivos del usuario en masa, copialos.

## Servicios

- Del sistema: `pkexec systemctl enable --now <unidad>`.
- Del usuario (sin root): `systemctl --user …`. Los de cactus:
  `cactus-tuna-listen.service`.
- Registros: `journalctl -b -u <unidad>`, `journalctl --user -b`, y los de
  cactus en `~/.local/state/cactus/` (`install.log`, `shell.log`, `tuna.log`).

## Diagnóstico

1. `cactus doctor` revisa la distro, la sesión Wayland y las dependencias.
2. `cactus setup` vuelve a aplicar toda la configuración de cactus sin pisar la
   del usuario. Es seguro correrlo de nuevo.
3. Si la shell no responde: `cactus shell --restart-if-down`.
