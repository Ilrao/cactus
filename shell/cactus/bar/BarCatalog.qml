pragma Singleton

import QtQuick
import Quickshell
import qs.config
import "layout.js" as Layout

// Los módulos que puede tener la barra, sus opciones y el diseño elegido
// (Ajustes → Barra). Todo se guarda en "bar" de shell.json.
Singleton {
    id: root

    // file: el QML del módulo. bare: si queda solo en su grupo, va sin
    // píldora (un botón redondo). options: lo que se puede cambiar en
    // Ajustes → Barra → Módulos (un interruptor; con choices, elegir uno).
    // styles: los diseños de "Diseño de cada módulo" (el primero es el de
    // siempre); se guardan en options[id].style.
    readonly property var modules: [
        {
            id: "launcher",
            label: "Launcher",
            icon: "apps",
            description: "Botón para buscar apps (Mod+Espacio)",
            file: "ButtonModule.qml",
            button: true,
            options: []
        },
        {
            id: "workspaces",
            label: "Workspaces",
            icon: "space_dashboard",
            description: "Los escritorios de Niri; clic para ir a uno",
            file: "WorkspacesModule.qml",
            styles: [
                {
                    id: "pills",
                    label: "Píldoras",
                    description: "El activo se estira"
                },
                {
                    id: "numbers",
                    label: "Números",
                    description: "Cada workspace con su número"
                },
                {
                    id: "dots",
                    label: "Puntos",
                    description: "Todos iguales, el activo en color"
                }
            ],
            options: [
                {
                    key: "effect",
                    label: "Animación al cambiar",
                    description: "Qué pasa cuando vas a otro escritorio",
                    default: "explode",
                    choices: [
                        {
                            id: "explode",
                            label: "Explosión"
                        },
                        {
                            id: "jelly",
                            label: "Gelatina"
                        },
                        {
                            id: "bounce",
                            label: "Salto"
                        },
                        {
                            id: "portal",
                            label: "Portal"
                        },
                        {
                            id: "none",
                            label: "Ninguna"
                        }
                    ]
                }
            ]
        },
        {
            id: "media",
            label: "Multimedia",
            icon: "music_note",
            description: "Lo que suena (Spotify, el navegador, mpv); clic para el reproductor",
            file: "MediaModule.qml",
            styles: [
                {
                    id: "classic",
                    label: "Clásico",
                    description: "Carátula, título y controles"
                },
                {
                    id: "compact",
                    label: "Compacto",
                    description: "Carátula y título"
                },
                {
                    id: "hidden",
                    label: "Oculto sin música",
                    description: "Desaparece cuando no suena nada"
                }
            ],
            options: [
                {
                    key: "cover",
                    label: "Carátula",
                    description: "La tapa del disco en vez de la nota",
                    default: true
                }
            ]
        },
        {
            id: "clock",
            label: "Hora",
            icon: "schedule",
            description: "La hora y la fecha; clic para el calendario",
            file: "ClockModule.qml",
            styles: [
                {
                    id: "classic",
                    label: "Clásico",
                    description: "Fecha corta y hora"
                },
                {
                    id: "stacked",
                    label: "Compacto",
                    description: "Hora y fecha numérica"
                },
                {
                    id: "time",
                    label: "Solo hora",
                    description: "Lo mínimo"
                }
            ],
            options: [
                {
                    key: "seconds",
                    label: "Mostrar los segundos",
                    description: "",
                    default: false
                }
            ]
        },
        {
            id: "weather",
            label: "Clima",
            icon: "partly_cloudy_day",
            description: "Temperatura de donde estás (wttr.in); clic para el pronóstico",
            file: "WeatherModule.qml",
            options: []
        },
        {
            id: "tray",
            label: "Bandeja",
            icon: "widgets",
            description: "Los íconos de las apps en segundo plano (Discord, Steam)",
            file: "TrayModule.qml",
            options: []
        },
        {
            id: "system",
            label: "Sistema",
            icon: "monitoring",
            description: "Procesador, memoria y temperatura; clic para el detalle",
            file: "SystemModule.qml",
            styles: [
                {
                    id: "text",
                    label: "Texto",
                    description: "Etiqueta y valor"
                },
                {
                    id: "minimal",
                    label: "Mínimo",
                    description: "Solo los valores"
                },
                {
                    id: "bars",
                    label: "Barras",
                    description: "Medidores pequeños"
                }
            ],
            options: [
                {
                    key: "cpu",
                    label: "Procesador",
                    description: "",
                    default: true
                },
                {
                    key: "ram",
                    label: "Memoria",
                    description: "",
                    default: true
                },
                {
                    key: "temp",
                    label: "Temperatura",
                    description: "",
                    default: true
                }
            ]
        },
        {
            id: "keyboard",
            label: "Teclado",
            icon: "keyboard",
            description: "La distribución del teclado; clic para cambiarla",
            file: "KeyboardModule.qml",
            options: []
        },
        {
            id: "network",
            label: "Red",
            icon: "wifi",
            description: "Wi-Fi o cable; clic para ver las redes",
            file: "NetworkModule.qml",
            styles: [
                {
                    id: "both",
                    label: "Ícono y nombre",
                    description: "Muestra la red"
                },
                {
                    id: "icon",
                    label: "Solo ícono",
                    description: "Más compacto"
                },
                {
                    id: "text",
                    label: "Solo texto",
                    description: "Sin ícono"
                }
            ],
            options: []
        },
        {
            id: "bluetooth",
            label: "Bluetooth",
            icon: "bluetooth",
            description: "Si está prendido y qué hay conectado; clic para los dispositivos",
            file: "BluetoothModule.qml",
            options: [
                {
                    key: "name",
                    label: "Mostrar el dispositivo",
                    description: "El nombre de lo que está conectado",
                    default: false
                }
            ]
        },
        {
            id: "volume",
            label: "Volumen",
            icon: "volume_up",
            description: "Clic para el sonido, rueda para cambiarlo",
            file: "VolumeModule.qml",
            styles: [
                {
                    id: "both",
                    label: "Ícono y porcentaje",
                    description: "Por defecto"
                },
                {
                    id: "icon",
                    label: "Solo ícono",
                    description: "Más compacto"
                },
                {
                    id: "text",
                    label: "Solo porcentaje",
                    description: "Sin ícono"
                }
            ],
            options: []
        },
        {
            id: "microphone",
            label: "Micrófono",
            icon: "mic",
            description: "Clic para el sonido, rueda para el volumen",
            file: "MicrophoneModule.qml",
            options: [
                {
                    key: "percent",
                    label: "Mostrar el porcentaje",
                    description: "",
                    default: false
                }
            ]
        },
        {
            id: "battery",
            label: "Batería",
            icon: "battery_full",
            description: "Solo en compus con batería",
            file: "BatteryModule.qml",
            options: [
                {
                    key: "percent",
                    label: "Mostrar el porcentaje",
                    description: "",
                    default: true
                }
            ]
        },
        {
            id: "notifications",
            label: "Notificaciones",
            icon: "notifications",
            description: "La campanita: abre el centro de notificaciones",
            file: "NotificationsModule.qml",
            options: [
                {
                    key: "count",
                    label: "Mostrar la cantidad",
                    description: "",
                    default: true
                }
            ]
        },
        {
            id: "capture",
            label: "Capturas",
            icon: "screenshot_region",
            description: "Botón para capturar o grabar la pantalla (Impr Pant); grabando, muestra el tiempo y la detiene",
            file: "CaptureModule.qml",
            button: true,
            options: []
        },
        {
            id: "layout",
            label: "Cambiar diseño",
            icon: "splitscreen_top",
            description: "Botón que cambia entre barra completa y notch único",
            file: "ButtonModule.qml",
            button: true,
            options: []
        },
        {
            id: "control",
            label: "Centro de control",
            icon: "dashboard",
            description: "Botón para el centro de control, en tiles (Mod+A)",
            file: "ButtonModule.qml",
            button: true,
            options: []
        },
        {
            id: "settings",
            label: "Ajustes",
            icon: "settings",
            description: "Botón para abrir Ajustes (Mod+S)",
            file: "ButtonModule.qml",
            button: true,
            options: []
        },
        {
            id: "power",
            label: "Energía",
            icon: "power_settings_new",
            description: "Botón del menú para apagar, reiniciar o cerrar sesión",
            file: "ButtonModule.qml",
            button: true,
            options: []
        },
        {
            id: "tuna",
            label: "Tuna",
            icon: "auto_awesome",
            description: "Botón para escribirle a Tuna (Mod+T)",
            file: "ButtonModule.qml",
            button: true,
            options: []
        }
    ]

    readonly property var ids: modules.map(m => m.id)

    function module(id) {
        return root.modules.find(m => m.id === id) ?? null;
    }

    readonly property var defaultLayout: ({
            left: [["launcher"], ["workspaces"], ["media"]],
            center: [["clock", "weather"]],
            right: [["notifications"], ["tray"], ["system"], ["keyboard", "network", "bluetooth", "volume", "battery"], ["capture", "control", "layout", "power"], ["tuna"]]
        })

    readonly property var layout: Layout.normalize(Config.bar.layout ?? root.defaultLayout, root.ids)
    readonly property string position: Config.bar.position === "bottom" ? "bottom" : "top"
    // "pills": cada grupo en su píldora (Modular); "solid": una franja de fondo.
    readonly property string style: Config.bar.style === "solid" ? "solid" : "pills"
    // "split": píldoras a los lados y notch en el medio (Barra completa);
    // "island": todo dentro de un notch (Notch único).
    readonly property string mode: Config.bar.mode === "island" ? "island" : "split"
    // El centro en un notch pegado al borde, del que se despliegan los
    // paneles (en "island" siempre).
    readonly property bool notch: root.mode === "island" || (Config.bar.notch !== false && root.position === "top")
    // Al pasar el mouse por el notch, la fecha completa.
    readonly property bool expand: Config.bar.expand !== false
    readonly property bool autohide: Config.bar.autohide === true

    // Alto de la barra en px (bar.height de shell.json); sin elegir, 44.
    // Mientras se arrastra el deslizador de Ajustes se muestra draftHeight,
    // sin escribir shell.json en cada paso.
    readonly property int minHeight: 32
    readonly property int maxHeight: 64
    property int draftHeight: 0
    readonly property int height: {
        const h = root.draftHeight || Number(Config.bar.height) || 44;
        return Math.max(root.minHeight, Math.min(root.maxHeight, Math.round(h)));
    }
    // Alto de las píldoras y de los botones redondos.
    readonly property int pillHeight: Math.max(24, root.height - 10)

    // El diseño elegido de un módulo (o el primero). Los guardados antes de
    // los diseños se traducen: workspaces.numbers, network.name, volume.percent.
    function moduleStyle(id) {
        const m = root.module(id);
        const styles = m?.styles ?? [];
        if (styles.length === 0)
            return "";
        const saved = ((Config.bar.options ?? {})[id] ?? {});
        if (styles.some(st => st.id === saved.style))
            return saved.style;
        if (id === "workspaces" && saved.numbers === true)
            return "numbers";
        if ((id === "network" && saved.name === false) || (id === "volume" && saved.percent === false))
            return "icon";
        return styles[0].id;
    }

    function setModuleStyle(id, value) {
        root.setOption(id, "style", value);
    }

    function setMode(value) {
        Config.setBar("mode", value);
    }

    // Los módulos que no están en la barra.
    readonly property var available: root.modules.filter(m => !Layout.contains(root.layout, m.id))

    // Sube cuando se elige el efecto de los workspaces en Ajustes: la barra
    // lo muestra una vez.
    property int effectDemo: 0

    function option(id, key) {
        const saved = (Config.bar.options ?? {})[id] ?? {};
        if (saved[key] !== undefined)
            return saved[key];
        const o = (root.module(id)?.options ?? []).find(x => x.key === key);
        return o ? o.default : undefined;
    }

    function setOption(id, key, value) {
        const all = Object.assign({}, Config.bar.options ?? {});
        all[id] = Object.assign({}, all[id] ?? {});
        all[id][key] = value;
        Config.setBar("options", all);
    }

    function setLayout(layout) {
        Config.setBar("layout", Layout.normalize(layout, root.ids));
    }

    function resetLayout() {
        Config.setBar("layout", root.defaultLayout);
    }

    // Ediciones del diseño (ver layout.js).
    function add(id, zone) {
        setLayout(Layout.add(root.layout, id, zone));
    }
    function remove(id) {
        setLayout(Layout.remove(root.layout, id));
    }
    function move(id, dir) {
        setLayout(Layout.move(root.layout, id, dir));
    }
    // Arrastrar y soltar: el módulo va a esa píldora y posición (group -1:
    // píldora nueva en la posición index de la zona).
    function place(id, zone, group, index) {
        setLayout(Layout.place(root.layout, id, zone, group, index));
    }
    function moveZone(id, dir) {
        setLayout(Layout.moveZone(root.layout, id, dir));
    }
    function step(id, dir) {
        setLayout(Layout.step(root.layout, id, dir));
    }
    function joinPrevious(id) {
        setLayout(Layout.joinPrevious(root.layout, id));
    }
    function split(id) {
        setLayout(Layout.split(root.layout, id));
    }
    function can(id) {
        return Layout.can(root.layout, id);
    }
}
