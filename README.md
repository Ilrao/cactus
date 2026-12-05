# cactus

Capa de escritorio para Linux que se instala sobre una distro existente. Por ahora soporta Arch Linux y CachyOS.

Tiene tres partes:

- **cactos**: el instalador. Detecta la distro, te deja elegir shell, navegador, gestor de archivos y extras, e instala todo.
- **cactushell**: la shell de escritorio sobre Niri, con dock, launcher, notificaciones, bloqueo y panel de control (pantalla, red, Bluetooth, energía, coolers y RGB).
- **Tuna**: el agente de IA. Se le habla por texto o por voz, usa modelos locales o externos y actúa sobre el sistema.

## Reglas

- Solo Wayland, nada de X11.
- Nunca `sudo`: lo que necesita root se pide con `pkexec`.

## Instalación

```bash
curl -fsSL https://raw.githubusercontent.com/Ilrao/cactus/main/install.sh | bash
```

## Desarrollo

```bash
make build   # compila bin/cactus
make test
make lint
```

Para probar el instalador sin instalar nada, en cualquier distro:

```bash
go run ./cmd/cactus install --dry-run
```

## Estructura

| Carpeta | Contenido |
|---|---|
| `cmd/cactus` | CLI en Go |
| `internal/distro` | Detección de la distro |
| `internal/pkg` | Abstracción del gestor de paquetes |
| `internal/privilege` | Ejecución con `pkexec` |
| `internal/wayland` | Chequeo de sesión y flags para forzar Wayland |
| `internal/theme` | Modelo de temas: estilo más paleta |
| `internal/tuna` | Agente de IA |
| `internal/tui` | Instalador interactivo (Bubble Tea) |
| `internal/catalog` | Opciones del instalador y sus paquetes |
| `internal/plan` | Arma y ejecuta la lista de paquetes |
| `internal/hardware` | Detección de la placa de video |
| `shell` | cactushell |
| `themes` | Estilos (`m3-expressive`, `pixel-art`) y paletas |
| `data/polkit` | Política de polkit para `cactus-helper` |
