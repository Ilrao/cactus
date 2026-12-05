# Cactus: reglas del proyecto

## Reglas duras
- **Comandos en inglés.** Subcomandos, flags, scripts instalados, nombres de archivos de configuración y sus claves van en inglés. Los textos que ve el usuario en la interfaz van en español.
- **Solo Wayland.** Todo lo que se instale, configure o ejecute tiene que funcionar sobre Wayland. No se agrega nada de X11. La única excepción es que el dueño del proyecto lo pida en MAYÚSCULAS ("X11").
- **Los commits no mencionan IA.** Ningún mensaje de commit, PR ni changelog lleva referencias a IA, asistentes ni coautoría (nada de `Co-Authored-By` de ningún modelo ni enlaces de sesión).

## Alcance inicial
- Distros base soportadas al arrancar: Arch Linux y CachyOS. Debian queda para más adelante.
- Dos modos de instalación:
  - Sobre un sistema existente: `curl ... | bash` detecta la distro y abre la TUI.
  - Limpia desde el ISO de Arch: la TUI pide disco, usuario, idioma, etc. y genera la configuración de archinstall 4.0, que es quien particiona. Solo UEFI.

## Decisiones técnicas
- **Compositor:** Niri (Wayland).
- **CLI `cactus`:** escrito en Go. El instalador es una TUI en Go con Bubble Tea (`internal/tui`).
- **Agente de IA:** se llama **Tuna**. Tiene autonomía total sobre el sistema. Funciona con modelos locales o con proveedores externos, y soporta voz de entrada y salida.
- **Privilegios:** nada de `sudo`. Todo lo que necesite root se pide con `pkexec`, y el usuario nunca tiene que ejecutar `sudo` a mano.
- **Temas:** un tema es un estilo más una paleta. Estilos iniciales: Material 3 Expressive y Pixel Art.
- **Hardware:** RGB con OpenRGB y ventiladores con CoolerControl, integrados en el panel de cactushell.
- **Pantalla de inicio:** greetd con tuigreet (modo texto) que abre `niri-session`.
- **Niri:** cactus escribe `~/.config/niri/cactus.kdl` y agrega `include "cactus.kdl"` al final del `config.kdl` del usuario (requiere Niri 25.11+). La sintaxis sale de `resources/default-config.kdl` del repo de Niri.
- **Pasos como root:** se agrupan en un solo `pkexec bash -c` para pedir la contraseña una vez.
- **Tuna:** sin API de Claude. Usa la suscripción del usuario a través del binario oficial de Claude Code (`claude -p`, herramientas propias apagadas con `--tools ""`, y las de cactus por MCP con `cactus tuna mcp`), o Ollama con las mismas herramientas (`open_app`, `run_command`). OpenCode y pi no pueden usar la suscripción de Claude (las condiciones de Anthropic no permiten que terceros manejen esas credenciales). Config en `~/.config/cactus/tuna.toml`; registro en `~/.local/state/cactus/tuna.log`.
- **Voz de Tuna:** todo local. Graba con `parecord` y corta sola al detectar silencio (`internal/voice`), transcribe con whisper.cpp (`whisper-cli`, modelo `ggml-small`) y habla con Piper (`piper-tts` del paquete AUR piper-tts-bin, voz `es_AR-daniela-high`), reproduciendo con `pw-play`.
- **Palabra de activación "Tuna":** servicio de systemd del usuario `cactus-tuna-listen.service` (`cactus tuna listen`). Corta el audio en frases, las transcribe con `ggml-base` y `--prompt Tuna`, y se activa si la frase empieza con "Tuna" (con "che"/"hola" opcional). El pedido se vuelve a transcribir con `ggml-small`. Cierra el micrófono mientras responde y no ejecuta nada con swaylock activo. Opcional: `cactus tuna wake on|off`.
- **Tuna con la pantalla bloqueada** (swaylock activo): agente aparte con `LockedPrompt` y solo `system_info` (lectura: hora, batería, volumen, música, red) y `media_control` (acciones fijas de playerctl y wpctl, volumen limitado a 0–100 %, lo mismo que las teclas multimedia). El servidor MCP va con `--locked`, Claude Code con `--no-session-persistence` y sin `--resume`. Además, `Agent.run` niega toda herramienta sin `AllowLocked` si la pantalla se bloquea a mitad de un pedido.
- **Snapshots:** snapper + snap-pac en la base. `snapshot.SetupScript` (en el script de root) configura `root` solo si `/` es btrfs; si `/.snapshots` ya es un subvolumen montado, sigue el procedimiento de la wiki de Arch. `cactus install` y los comandos de Tuna con `as_root` corren dentro de `snapshot.Wrap` (pre/post; el comando va como argumento, no interpolado). Los de pacman/paru/yay no se envuelven: ya los cubre snap-pac.
- **cactushell:** Quickshell 0.3 (repo extra de Arch), QML en `shell/cactus` embebido con `go:embed` y copiado por `cactus setup` a `~/.config/quickshell/cactus`. Escritorios por `Quickshell.WindowManager` (ext-workspace de Niri), ventanas por `ToplevelManager` (wlr-foreign-toplevel), audio por `Quickshell.Services.Pipewire`, batería por `UPower` (`percentage` va de 0 a 1). El tema sale de `theme.toml` (singleton `qs.theme`). La API se verificó leyendo el código de Quickshell v0.3.2; la sintaxis QML se valida con `qmlformat` en `TestQMLSyntax`.
- **Vista previa de cactushell:** `make preview` (`shell/preview/render.sh`) renderiza los QML reales con Qt 6 sin pantalla y con Quickshell simulado en `shell/preview/mocks`. Si un componente usa un tipo nuevo de Quickshell, hay que sumarlo a los mocks. Regenerar las capturas de `docs/capturas/` después de cambiar la shell.
- **Launcher de cactushell:** `qs.launcher` (ventana en la capa Overlay con foco de teclado exclusivo). Se abre por IPC (`qs -c cactus ipc call launcher toggle`, que usa `Mod+Space`) o desde el dock con `LauncherState.show()`. "Preguntarle a Tuna" corre `cactus tuna chat <pedido>` en la ventana flotante de Tuna.
- **Paquetes desde el launcher:** `cactus pkg search --json` (`internal/pkgsearch`) busca en `pacman -Ss` y en la API de AUR (`/rpc/v5/search`, también con guiones si la búsqueda tiene espacios) y devuelve la búsqueda en la respuesta para descartar las viejas. `cactus pkg install` se niega a instalar paquetes de X11 (`IsX11`) salvo con `--x11`. El launcher abre la instalación en una ventana flotante con app-id `dev.cactus.tool`. La vista previa usa una respuesta real de AUR guardada en `shell/preview/data/packages.json`.
- **Notificaciones de cactushell:** `qs.notifications` usa `NotificationServer` de Quickshell (no instalar mako ni dunst: se pelearían el nombre de D-Bus). `Notifs` guarda los ids de los avisos emergentes; la lista sale de `trackedNotifications`. IPC: `qs -c cactus ipc call notifications toggle|show|hide|dnd|clear` (`Mod+N`).
