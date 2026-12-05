# Probar cactus en una máquina virtual

La forma más completa de probarlo es la instalación limpia desde el ISO de Arch: pasa por el instalador, archinstall, el primer inicio y la configuración. Todo esto corre en una VM con QEMU, UEFI y aceleración 3D, que Niri necesita para andar fluido.

## Lo que hace falta

- Una compu con Linux y la virtualización activada en el BIOS (KVM). Tu usuario tiene que estar en el grupo `kvm`.
- QEMU y el firmware UEFI. En Arch: `qemu-desktop` y `edk2-ovmf`. En Debian o Ubuntu: `qemu-system-x86`, `qemu-utils` y `ovmf`. En Fedora: `qemu-kvm` y `edk2-ovmf`.
- Unos 6 GB de RAM libres, 40 GB de disco y unos 3 GB de descarga (el ISO y los paquetes).

En Windows sirve VMware Workstation con UEFI y "Aceleración 3D" prendida. VirtualBox no se recomienda: su aceleración 3D no alcanza para Niri. Una Mac con Apple Silicon no sirve, porque Arch para PC es x86.

## 1. Instalación limpia

Desde la carpeta del repo:

```bash
scripts/cactus-vm.sh iso
```

La primera vez baja el ISO de Arch y verifica su suma SHA-256. Cuando arranca, elegí la primera opción del menú y esperá a que aparezca `root@archiso`.

La ventana de QEMU no deja pegar texto. Para no tipear la URL a mano, entrá por SSH desde tu máquina. Adentro de la VM, poné una contraseña temporal:

```bash
passwd
```

Y desde una terminal de tu máquina:

```bash
ssh -p 2222 -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null root@127.0.0.1
```

Ya adentro, corré cactus (es la rama de prueba; cuando esté en `main` alcanza con la URL corta):

```bash
curl -fsSL https://raw.githubusercontent.com/Oarrrr/cactus/claude/trusting-wright-iwl2jq/install.sh | CACTUS_REF=claude/trusting-wright-iwl2jq bash
```

El script instala Git y Go en el ISO, compila cactus y abre el instalador limpio. Ahí:

- El disco es `/dev/vda` (40 GB).
- Elegí idioma, teclado, zona horaria, nombre de la máquina, usuario y contraseña, y lo que quieras instalar.
- Para confirmar que se borra el disco, escribí `erase`.

archinstall particiona e instala, y después cactus sigue adentro del sistema nuevo: compila lo de AUR (Zen Browser tarda un rato), configura el sistema y tu usuario y deja la pantalla de inicio. Cuando diga que terminó, apagá la VM:

```bash
poweroff
```

Conviene guardar este punto para poder repetir lo que sigue sin reinstalar:

```bash
scripts/cactus-vm.sh save recien-instalado
```

## 2. Primer inicio

```bash
scripts/cactus-vm.sh run
```

1. Aparece la pantalla de inicio de cactus: entrá con tu usuario.
2. Arranca Niri con cactushell, ya configurado. En segundo plano, `cactus setup --pending` completa lo que necesita la sesión abierta (queda registrado en `~/.local/state/cactus/setup-pending.log`).
3. Si la instalación dijo que cactus no terminó, en vez de eso aparece tuigreet y Niri abre una terminal con `cactus-continue`: pide tu contraseña una vez, muestra el instalador con lo que elegiste y, al confirmar, instala lo que falta. Al terminar, cerrá la sesión con `Super+Shift+E` y volvé a entrar.

Para que las teclas con `Super` lleguen a la VM, hacé clic en la ventana de QEMU (o `Ctrl+Alt+G`): así QEMU toma el teclado. `Ctrl+Alt+G` de nuevo lo suelta. Para cambiar a otra consola de la VM sin que tu máquina se quede con la combinación:

```bash
scripts/cactus-vm.sh key ctrl-alt-f2
```

## 3. Qué probar

- [ ] **Instalador:** idioma, teclado, zona horaria con búsqueda, disco, usuario y contraseña; la confirmación con `erase`.
- [ ] **Primer inicio:** la pantalla de inicio de cactus, cactushell andando sin pasos extra, y `~/.local/state/cactus/setup-pending.log` sin errores.
- [ ] **Pantalla de inicio de cactus:** cerrá sesión (`Super+Shift+E`): tiene que aparecer la de cactus. Probá una contraseña mal y una bien, y Reiniciar.
- [ ] **Barra y dock:** escritorios de Niri, reloj, red ("Cable"), volumen con la rueda, apps fijadas y abiertas.
- [ ] **Launcher** (`Super+Espacio`): apps, acciones, "Preguntarle a Tuna" y el filtro Paquetes (buscá "zen browser" y probá instalar algo chico).
- [ ] **Notificaciones** (`Super+N`): mandá una con `notify-send "Hola" "Prueba"`; probá No molestar y Limpiar todo.
- [ ] **Bloqueo** (`Super+L`): contraseña incorrecta y correcta; "Suspender" del menú de energía (`Super+Esc`).
- [ ] **Ajustes** (`Super+S`): cada sección y el buscador. En Pantalla, cambiá la resolución y dejá que vuelva sola a los 15 segundos.
- [ ] **Dock** (Ajustes → Dock, o `Super+D`): probá Automático (llevá el mouse al borde de abajo) y Oculto. Abrí una sola ventana: tiene que quedar en el medio.
- [ ] **Temas** (`Super+W` o en el panel): probá Cactus día y Pixel Art; aplicá uno con una terminal y tmux abiertos y mirá que cambien en el momento; elegí un fondo.
- [ ] **Terminal con tmux** (`Super+Enter`): vuelve siempre a la sesión `main`; atajos de Omarchy.
- [ ] **Tuna** (`Super+T`): con Claude hace falta iniciar sesión con `claude`; el modelo local (Ollama) anda, pero lento sin GPU.
- [ ] **Voz** (`Ctrl+Espacio` o `Super+Shift+T`): el micrófono de tu máquina llega a la VM con el audio por PulseAudio (`CACTUS_VM_AUDIO=pa`, el valor por defecto).
- [ ] **Snapshots:** `cactus snapshot list` después de instalar un paquete.
- [ ] **Capturas** (`Super+Shift+S`).

En una VM no se puede probar: el brillo (no hay pantalla con luz de fondo), la batería, el Wi-Fi y el Bluetooth (no hay placas), los coolers y las luces RGB reales, el VRR y el HDR.

## 4. Si algo falla

Lo que más me sirve para arreglarlo:

- **La instalación limpia:** `/var/log/archinstall/install.log` (en el ISO, antes de apagar).
- **cactushell:** lo que imprime queda en `~/.local/state/cactus/shell.log` (la corre `cactus shell`, que además la reabre si se cae):

  ```bash
  tail -n 40 ~/.local/state/cactus/shell.log
  ```

  Si no se ve la barra, ese archivo dice por qué.
- **Niri:** `journalctl --user -b -u niri`.
- **Tuna:** `~/.local/state/cactus/tuna.log`.
- **cactus:** lo que imprime en la terminal (`cactus setup` muestra cada paso con ✓ o ✗).
- Una captura de pantalla (`Super+Shift+S` las guarda en `~/Pictures/Screenshots`).

Para volver al punto guardado o empezar de cero:

```bash
scripts/cactus-vm.sh restore recien-instalado
```

```bash
scripts/cactus-vm.sh reset
```

Si la VM arranca pero Niri no muestra nada, probá sin aceleración 3D (más lento, pero anda en más máquinas):

```bash
CACTUS_VM_GL=0 scripts/cactus-vm.sh run
```
