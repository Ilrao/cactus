// Package catalog define las opciones que ofrece el instalador y los
// paquetes que instala cada una.
//
// Regla del proyecto: solo se ofrecen apps que funcionan en Wayland nativo.
// Las que necesitan XWayland quedan afuera.
package catalog

import "slices"

// Source dice de dónde sale un paquete.
type Source int

const (
	Repo  Source = iota // repos oficiales de la distro (pacman)
	AUR                 // Arch User Repository (paru o yay)
	Local               // PKGBUILD propio de cactus (carpeta packaging/), con makepkg
)

// Package es un paquete a instalar.
type Package struct {
	Name   string
	Source Source
	// Replaces son paquetes viejos que choca con este y se sacan antes de
	// instalarlo (pacman -U --noconfirm no los saca solo).
	Replaces []string
	// MakeDepends son los paquetes de los repos que hacen falta para
	// compilar un paquete propio desde el código (por ejemplo rust). Ese
	// paquete se compila dentro del paso de root, después de instalarlos, así
	// la contraseña se pide una sola vez; si no estaban, se sacan al final.
	MakeDepends []string
	// KernelHeaders: el paquete trae un módulo DKMS y necesita los headers
	// de los kernels instalados antes de instalarse.
	KernelHeaders bool
}

func repo(names ...string) []Package {
	out := make([]Package, len(names))
	for i, n := range names {
		out[i] = Package{Name: n, Source: Repo}
	}
	return out
}

func aur(names ...string) []Package {
	out := make([]Package, len(names))
	for i, n := range names {
		out[i] = Package{Name: n, Source: AUR}
	}
	return out
}

func local(names ...string) []Package {
	out := make([]Package, len(names))
	for i, n := range names {
		out[i] = Package{Name: n, Source: Local}
	}
	return out
}

// piper es Piper 1.8 desde el wheel oficial; reemplaza a piper-tts-bin (1.2).
var piper = Package{Name: "piper-tts-whl", Source: Local, Replaces: []string{"piper-tts-bin"}}

// Engram es la memoria persistente que comparten los agentes de código
// (github.com/Gentleman-Programming/engram): binario oficial de las releases.
var Engram = Package{Name: "engram-bin", Source: AUR}

// Facecam es facecam-vcam (github.com/oarpy/facecam-4k-elgato): la Elgato
// Facecam o Facecam 4K como cámara virtual (v4l2loopback) que aceptan el
// navegador, Zoom y OBS, con ícono en la bandeja. No tiene releases: se
// compila del código con cargo.
var Facecam = Package{Name: "facecam-vcam-git", Source: Local, MakeDepends: []string{"rust"}, KernelHeaders: true}

// Option es una elección dentro de una categoría.
type Option struct {
	ID       string
	Label    string
	Desc     string
	Packages []Package
}

// Category agrupa opciones. Si Multi es true se pueden elegir varias.
type Category struct {
	ID       string
	Title    string
	Help     string
	Multi    bool
	Filter   bool // lista larga: se puede escribir para buscar
	Options  []Option
	Defaults []string // IDs elegidos de entrada
}

// Option devuelve la opción con ese ID.
func (c Category) Option(id string) (Option, bool) {
	for _, o := range c.Options {
		if o.ID == id {
			return o, true
		}
	}
	return Option{}, false
}

// Base son los paquetes que cactus instala siempre.
var Base = repo(
	"niri",                     // compositor
	"xdg-desktop-portal-gnome", // portales (capturas, selector de archivos)
	"polkit",
	// El diálogo de contraseña para pkexec es el agente de polkit de
	// cactushell (qs.polkit): no hace falta polkit-kde-agent.
	"pipewire",
	"pipewire-pulse", // sonido para las apps que hablan PulseAudio (navegadores, etc.)
	"wireplumber",
	"libpulse", // parecord: Tuna graba el micrófono con él
	"git",
	"base-devel",    // makepkg: AUR y los paquetes propios de cactus
	"quickshell",    // cactushell
	"fuzzel",        // buscador de apps hasta que esté el launcher de cactushell
	"brightnessctl", // teclas de brillo
	"playerctl",     // teclas de música
	"tmux",          // la terminal de Mod+Enter abre dentro de tmux
	"swaylock",      // bloqueo de respaldo si cactushell no está corriendo
	"swaybg",        // fondo de pantalla
	// Capturas y grabación de pantalla (cactus capture y el selector de
	// cactushell): grim saca la captura, slurp elige la región sin la shell,
	// wl-copy la copia, wf-recorder graba, satty la edita y ffmpeg hace GIF.
	"grim",
	"slurp",
	"wl-clipboard",
	"wf-recorder",
	"satty",
	"ffmpeg",
	// Tipografía de las terminales: JetBrains Mono con los íconos de Nerd
	// Fonts (los usan yazi, neovim y muchos prompts).
	"ttf-jetbrains-mono-nerd",
	"snapper",  // snapshots de btrfs antes de cambios grandes
	"snap-pac", // snapshot automático antes y después de cada instalación de paquetes
	// Panel de control de cactushell.
	"bluez",                 // Bluetooth
	"bluez-utils",           // bluetoothctl, por si hace falta a mano
	"power-profiles-daemon", // perfiles Ahorro, Equilibrado y Rendimiento
)

// Categories es el catálogo completo, en el orden en que se muestra.
var Categories = []Category{
	{
		ID:    "style",
		Title: "Estilo del escritorio",
		Help:  "Define formas, letras y animaciones de cactushell. La paleta se elige después.",
		Options: []Option{
			{ID: "m3-expressive", Label: "Material 3 Expressive", Desc: "Formas redondeadas, colores del fondo y animaciones elásticas"},
			{ID: "pixel-art", Label: "Pixel Art", Desc: "Bordes duros, íconos pixelados y animaciones por cuadros"},
			{ID: "bento", Label: "Bento", Desc: "Todo en tiles de distintos tamaños, como un tablero"},
			{ID: "neo-brutalism", Label: "Neobrutalismo", Desc: "Bordes negros, colores planos y sombras duras"},
		},
		Defaults: []string{"m3-expressive"},
	},
	{
		ID:    "shell",
		Title: "Shell",
		Help:  "La shell de la terminal.",
		Options: []Option{
			// Cada una con su "oh my", autocompletado y el prompt de cactus
			// (setup.shellConfigStep). oh-my-fish se baja en el home: ver
			// setup.OhMyFishURL.
			{ID: "zsh", Label: "zsh", Desc: "Con oh-my-zsh, sugerencias mientras escribís y colores", Packages: append(repo("zsh", "zsh-autosuggestions", "zsh-syntax-highlighting", "zsh-completions"), aur("oh-my-zsh-git")...)},
			{ID: "fish", Label: "fish", Desc: "Con oh-my-fish; autocompletado y colores de fábrica", Packages: repo("fish")},
			{ID: "bash", Label: "bash", Desc: "Con oh-my-bash y bash-completion", Packages: append(repo("bash-completion"), aur("oh-my-bash-git")...)},
		},
		Defaults: []string{"zsh"},
	},
	{
		ID:    "terminal",
		Title: "Terminal",
		Help:  "Todas corren en Wayland nativo.",
		Options: []Option{
			{ID: "ghostty", Label: "Ghostty", Desc: "Rápida, con pestañas y divisiones", Packages: repo("ghostty")},
			{ID: "foot", Label: "foot", Desc: "Mínima y liviana, hecha solo para Wayland", Packages: repo("foot")},
			{ID: "kitty", Label: "kitty", Desc: "Con GPU, imágenes y mucha configuración", Packages: repo("kitty")},
			{ID: "alacritty", Label: "Alacritty", Desc: "Simple y con GPU", Packages: repo("alacritty")},
		},
		Defaults: []string{"ghostty"},
	},
	{
		ID:    "browser",
		Title: "Navegador",
		Options: []Option{
			{ID: "zen", Label: "Zen Browser", Desc: "Basado en Firefox, con pestañas verticales", Packages: aur("zen-browser-bin")},
			{ID: "firefox", Label: "Firefox", Desc: "Wayland nativo sin configurar nada", Packages: repo("firefox")},
			{ID: "brave", Label: "Brave", Desc: "Basado en Chromium; cactus lo abre en modo Wayland", Packages: aur("brave-bin")},
		},
		Defaults: []string{"zen"},
	},
	{
		ID:    "files",
		Title: "Gestor de archivos",
		Options: []Option{
			{ID: "nautilus", Label: "Nautilus", Desc: "El de GNOME, simple y completo", Packages: repo("nautilus")},
			{ID: "thunar", Label: "Thunar", Desc: "Liviano y rápido", Packages: repo("thunar")},
			{ID: "ski", Label: "Ski", Desc: "Rápido y cómodo de teclado, hecho en Rust (de ilyamiro)", Packages: local("ski-bin")},
			{ID: "yazi", Label: "Yazi", Desc: "En la terminal, con vista previa", Packages: repo("yazi")},
		},
		Defaults: []string{"ski"},
	},
	{
		ID:    "ide",
		Title: "Editores e IDEs",
		Multi: true,
		Options: []Option{
			{ID: "code", Label: "VS Code (Code - OSS)", Desc: "cactus lo abre en modo Wayland", Packages: repo("code")},
			{ID: "zed", Label: "Zed", Desc: "Rápido, escrito en Rust", Packages: repo("zed")},
			{ID: "neovim", Label: "Neovim", Desc: "En la terminal", Packages: repo("neovim")},
			{ID: "android-studio", Label: "Android Studio", Desc: "cactus activa su modo Wayland nativo", Packages: aur("android-studio")},
		},
		Defaults: []string{"neovim"},
	},
	{
		ID:    "office",
		Title: "Oficina y creatividad",
		Help:  "Krita y OnlyOffice no están porque todavía necesitan XWayland.",
		Multi: true,
		Options: []Option{
			{ID: "libreoffice", Label: "LibreOffice", Desc: "Documentos, planillas y presentaciones", Packages: repo("libreoffice-fresh")},
			{ID: "gimp", Label: "GIMP", Desc: "Edición de imágenes", Packages: repo("gimp")},
			{ID: "inkscape", Label: "Inkscape", Desc: "Gráficos vectoriales", Packages: repo("inkscape")},
			{ID: "blender", Label: "Blender", Desc: "3D y animación", Packages: repo("blender")},
		},
	},
	{
		ID:    "tuna",
		Title: "Tuna (agente de IA)",
		Help:  "Claude se usa con tu suscripción (Pro o Max) a través de Claude Code: el inicio de sesión lo hacés vos con claude, cactus no ve tus credenciales.",
		Options: []Option{
			{ID: "both", Label: "Claude y modelo local", Desc: "Claude con tu suscripción; el modelo local si no hay conexión o se terminó el límite", Packages: repo("ollama")},
			{ID: "claude", Label: "Claude", Desc: "Con tu suscripción, a través de Claude Code"},
			{ID: "local", Label: "Modelo local", Desc: "Corre en tu máquina con Ollama, sin conexión", Packages: repo("ollama")},
			{ID: "none", Label: "Más tarde", Desc: "Se configura en ~/.config/cactus/tuna.toml"},
		},
		Defaults: []string{"both"},
	},
	{
		ID:    "voice",
		Title: "Voz de Tuna",
		Help:  "Reconocimiento y síntesis de voz, todo local. La palabra de activación deja el micrófono escuchando, pero el audio nunca sale de tu compu.",
		Options: []Option{
			{ID: "on", Label: "Con atajo", Desc: "Ctrl+Espacio para hablarle; Whisper escucha y Piper responde", Packages: append(repo("whisper-cpp"), piper)},
			{ID: "wake", Label: "Con atajo y diciendo \"Tuna\"", Desc: "Además, se activa cuando decís su nombre", Packages: append(repo("whisper-cpp"), piper)},
			{ID: "off", Label: "Desactivada", Desc: "Solo texto"},
		},
		Defaults: []string{"on"},
	},
	{
		ID:    "agents",
		Title: "Agentes de código",
		Help:  "Agentes de IA para programar y manejar la compu desde la terminal. Cada uno se instala con el kit de cactus (orquestador, skills y subagentes que conocen el sistema) y con memoria compartida entre todos (Engram). El inicio de sesión de cada cuenta lo hacés vos.",
		Multi: true,
		Options: []Option{
			// Claude Code se instala con el instalador oficial (setup.agentsStep),
			// igual que para Tuna.
			{ID: "claude-code", Label: "Claude Code", Desc: "De Anthropic; con tu suscripción de Claude (Pro o Max)"},
			{ID: "codex", Label: "Codex", Desc: "De OpenAI; con tu cuenta de ChatGPT", Packages: repo("openai-codex")},
			{ID: "gemini", Label: "Gemini CLI", Desc: "De Google; con tu cuenta de Google", Packages: repo("gemini-cli")},
			{ID: "opencode", Label: "OpenCode", Desc: "Libre; usa muchos proveedores o modelos locales con Ollama", Packages: repo("opencode")},
			{ID: "qwen", Label: "Qwen Code", Desc: "De Alibaba; también con modelos locales", Packages: repo("qwen-code")},
			{ID: "copilot", Label: "GitHub Copilot CLI", Desc: "De GitHub; con tu suscripción de Copilot", Packages: aur("github-copilot-cli")},
			{ID: "kiro", Label: "Kiro CLI", Desc: "De Amazon; con tu cuenta de Kiro", Packages: aur("kiro-cli")},
		},
		Defaults: []string{"claude-code"},
	},
	{
		ID:    "login",
		Title: "Pantalla de inicio",
		Help:  "Donde ponés tu usuario y contraseña al prender la compu. Si ya tenés otra, se reemplaza.",
		Options: []Option{
			// La de cactus: el diseño del bloqueo, con Niri y Quickshell (que ya
			// están). tuigreet queda de respaldo si no arranca.
			{ID: "cactus", Label: "cactus", Desc: "Con el diseño de tu tema (el del bloqueo), elegís usuario y entrás a Niri", Packages: repo("greetd", "greetd-tuigreet")},
			{ID: "tuigreet", Label: "tuigreet", Desc: "Liviana, en modo texto, y entra directo a Niri", Packages: repo("greetd", "greetd-tuigreet")},
			{ID: "none", Label: "Ninguna", Desc: "Entrás por la consola y abrís Niri con niri-session"},
		},
		Defaults: []string{"cactus"},
	},
	{
		ID:    "hardware",
		Title: "Hardware",
		Help:  "Coolers y RGB se manejan desde el panel de control de cactushell (Super+S); las temperaturas se ven igual sin elegir nada. La Facecam se maneja desde su ícono en la bandeja.",
		Multi: true,
		Options: []Option{
			{ID: "fans", Label: "Coolers con CoolerControl", Desc: "Curvas y modos de ventilación, también de AIOs", Packages: repo("coolercontrold", "coolercontrol", "liquidctl")},
			{ID: "rgb", Label: "Luces RGB con OpenRGB", Desc: "Placa madre, memorias, coolers y periféricos; pueden seguir el color del tema", Packages: repo("openrgb", "i2c-tools")},
			{ID: "facecam", Label: "Elgato Facecam como cámara virtual", Desc: "facecam-vcam: la Facecam o Facecam 4K en el navegador, Zoom y OBS; se compila del código", Packages: []Package{Facecam}},
		},
	},
	{
		ID:    "drivers",
		Title: "Drivers de video",
		Options: []Option{
			{ID: "auto", Label: "Detectar automáticamente", Desc: "Según la placa de video que encuentre"},
			{ID: "skip", Label: "No tocar", Desc: "Dejar los drivers como están"},
		},
		Defaults: []string{"auto"},
	},
}

// GPU identifica el fabricante de la placa de video.
type GPU string

const (
	GPUIntel  GPU = "intel"
	GPUAMD    GPU = "amd"
	GPUNvidia GPU = "nvidia"
)

// DriverPackages devuelve los drivers para una GPU en Arch.
func DriverPackages(g GPU) []Package {
	switch g {
	case GPUIntel:
		return repo("mesa", "vulkan-intel", "intel-media-driver")
	case GPUAMD:
		return repo("mesa", "vulkan-radeon") // mesa ya trae la aceleración de video (VA-API)
	case GPUNvidia:
		return repo("nvidia-open", "nvidia-utils", "egl-wayland")
	}
	return nil
}

// OllamaGPUPackages devuelve el motor de Ollama para la placa de video: el
// paquete ollama solo usa el procesador. Va uno solo, el de la placa más
// rápida: NVIDIA con CUDA; AMD e Intel con Vulkan (ROCm solo anda en
// algunas placas de AMD y pesa varios GB más).
func OllamaGPUPackages(gpus []GPU) []Package {
	switch {
	case slices.Contains(gpus, GPUNvidia):
		return repo("ollama-cuda")
	case slices.Contains(gpus, GPUAMD), slices.Contains(gpus, GPUIntel):
		return repo("ollama-vulkan")
	}
	return nil
}
