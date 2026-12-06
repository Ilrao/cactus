pragma Singleton

import QtQuick
import Quickshell
import qs.common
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
            label: I18n.tr("Launcher"),
            icon: "apps",
            description: I18n.tr("Botón para buscar apps (Mod+Espacio)"),
            file: "ButtonModule.qml",
            button: true,
            options: []
        },
        {
            id: "workspaces",
            label: I18n.tr("Workspaces"),
            icon: "space_dashboard",
            description: I18n.tr("Los escritorios de Niri; clic para ir a uno"),
            file: "WorkspacesModule.qml",
            styles: [
                {
                    id: "pills",
                    label: I18n.tr("Píldoras"),
                    description: I18n.tr("El activo se estira")
                },
                {
                    id: "numbers",
                    label: I18n.tr("Números"),
                    description: I18n.tr("Cada workspace con su número")
                },
                {
                    id: "dots",
                    label: I18n.tr("Puntos"),
                    description: I18n.tr("Todos iguales, el activo en color")
                }
            ],
            options: [
                {
                    key: "effect",
                    label: I18n.tr("Animación al cambiar"),
                    description: I18n.tr("Qué pasa cuando vas a otro escritorio"),
                    default: "explode",
                    choices: [
                        {
                            id: "explode",
                            label: I18n.tr("Explosión")
                        },
                        {
                            id: "jelly",
                            label: I18n.tr("Gelatina")
                        },
                        {
                            id: "bounce",
                            label: I18n.tr("Salto")
                        },
                        {
                            id: "portal",
                            label: I18n.tr("Portal")
                        },
                        {
                            id: "none",
                            label: I18n.tr("Ninguna")
                        }
                    ]
                }
            ]
        },
        {
            id: "media",
            label: I18n.tr("Multimedia"),
            icon: "music_note",
            description: I18n.tr("Lo que suena (Spotify, el navegador, mpv); clic para el reproductor"),
            file: "MediaModule.qml",
            styles: [
                {
                    id: "classic",
                    label: I18n.tr("Clásico"),
                    description: I18n.tr("Carátula, título y controles")
                },
                {
                    id: "compact",
                    label: I18n.tr("Compacto"),
                    description: I18n.tr("Carátula y título")
                },
                {
                    id: "hidden",
                    label: I18n.tr("Oculto sin música"),
                    description: I18n.tr("Desaparece cuando no suena nada")
                }
            ],
            options: [
                {
                    key: "cover",
                    label: I18n.tr("Carátula"),
                    description: I18n.tr("La tapa del disco en vez de la nota"),
                    default: true
                }
            ]
        },
        {
            id: "clock",
            label: I18n.tr("Hora"),
            icon: "schedule",
            description: I18n.tr("La hora y la fecha; clic para el calendario"),
            file: "ClockModule.qml",
            styles: [
                {
                    id: "classic",
                    label: I18n.tr("Clásico"),
                    description: I18n.tr("Fecha corta y hora")
                },
                {
                    id: "stacked",
                    label: I18n.tr("Compacto"),
                    description: I18n.tr("Hora y fecha numérica")
                },
                {
                    id: "time",
                    label: I18n.tr("Solo hora"),
                    description: I18n.tr("Lo mínimo")
                }
            ],
            options: [
                {
                    key: "seconds",
                    label: I18n.tr("Mostrar los segundos"),
                    description: "",
                    default: false
                }
            ]
        },
        {
            id: "weather",
            label: I18n.tr("Clima"),
            icon: "partly_cloudy_day",
            description: I18n.tr("Temperatura de donde estás (wttr.in); clic para el pronóstico"),
            file: "WeatherModule.qml",
            options: []
        },
        {
            id: "tray",
            label: I18n.tr("Bandeja"),
            icon: "widgets",
            description: I18n.tr("Los íconos de las apps en segundo plano (Discord, Steam)"),
            file: "TrayModule.qml",
            options: []
        },
        {
            id: "system",
            label: I18n.tr("Sistema"),
            icon: "monitoring",
            description: I18n.tr("Procesador, memoria y temperatura; clic para el detalle"),
            file: "SystemModule.qml",
            styles: [
                {
                    id: "text",
                    label: I18n.tr("Texto"),
                    description: I18n.tr("Etiqueta y valor")
                },
                {
                    id: "minimal",
                    label: I18n.tr("Mínimo"),
                    description: I18n.tr("Solo los valores")
                },
                {
                    id: "bars",
                    label: I18n.tr("Barras"),
                    description: I18n.tr("Medidores pequeños")
                }
            ],
            options: [
                {
                    key: "cpu",
                    label: I18n.tr("Procesador"),
                    description: "",
                    default: true
                },
                {
                    key: "ram",
                    label: I18n.tr("Memoria"),
                    description: "",
                    default: true
                },
                {
                    key: "temp",
                    label: I18n.tr("Temperatura"),
                    description: "",
                    default: true
                }
            ]
        },
        {
            id: "keyboard",
            label: I18n.tr("Teclado"),
            icon: "keyboard",
            description: I18n.tr("La distribución del teclado; clic para cambiarla"),
            file: "KeyboardModule.qml",
            options: []
        },
        {
            id: "network",
            label: I18n.tr("Red"),
            icon: "wifi",
            description: I18n.tr("Wi-Fi o cable; clic para ver las redes"),
            file: "NetworkModule.qml",
            styles: [
                {
                    id: "both",
                    label: I18n.tr("Ícono y nombre"),
                    description: I18n.tr("Muestra la red")
                },
                {
                    id: "icon",
                    label: I18n.tr("Solo ícono"),
                    description: I18n.tr("Más compacto")
                },
                {
                    id: "text",
                    label: I18n.tr("Solo texto"),
                    description: I18n.tr("Sin ícono")
                }
            ],
            options: []
        },
        {
            id: "bluetooth",
            label: "Bluetooth",
            icon: "bluetooth",
            description: I18n.tr("Si está prendido y qué hay conectado; clic para los dispositivos"),
            file: "BluetoothModule.qml",
            options: [
                {
                    key: "name",
                    label: I18n.tr("Mostrar el dispositivo"),
                    description: I18n.tr("El nombre de lo que está conectado"),
                    default: false
                }
            ]
        },
        {
            id: "volume",
            label: I18n.tr("Volumen"),
            icon: "volume_up",
            description: I18n.tr("Clic para el sonido, rueda para cambiarlo"),
            file: "VolumeModule.qml",
            styles: [
                {
                    id: "both",
                    label: I18n.tr("Ícono y porcentaje"),
                    description: I18n.tr("Por defecto")
                },
                {
                    id: "icon",
                    label: I18n.tr("Solo ícono"),
                    description: I18n.tr("Más compacto")
                },
                {
                    id: "text",
                    label: I18n.tr("Solo porcentaje"),
                    description: I18n.tr("Sin ícono")
                }
            ],
            options: []
        },
        {
            id: "microphone",
            label: I18n.tr("Micrófono"),
            icon: "mic",
            description: I18n.tr("Clic para el sonido, rueda para el volumen"),
            file: "MicrophoneModule.qml",
            options: [
                {
                    key: "percent",
                    label: I18n.tr("Mostrar el porcentaje"),
                    description: "",
                    default: false
                }
            ]
        },
        {
            id: "battery",
            label: I18n.tr("Batería"),
            icon: "battery_full",
            description: I18n.tr("Solo en compus con batería"),
            file: "BatteryModule.qml",
            options: [
                {
                    key: "percent",
                    label: I18n.tr("Mostrar el porcentaje"),
                    description: "",
                    default: true
                }
            ]
        },
        {
            id: "notifications",
            label: I18n.tr("Notificaciones"),
            icon: "notifications",
            description: I18n.tr("La campanita: abre el centro de notificaciones"),
            file: "NotificationsModule.qml",
            options: [
                {
                    key: "count",
                    label: I18n.tr("Mostrar la cantidad"),
                    description: "",
                    default: true
                }
            ]
        },
        {
            id: "capture",
            label: I18n.tr("Capturas"),
            icon: "screenshot_region",
            description: I18n.tr("Botón para capturar o grabar la pantalla (Impr Pant); grabando, muestra el tiempo y la detiene"),
            file: "CaptureModule.qml",
            button: true,
            options: []
        },
        {
            id: "layout",
            label: I18n.tr("Cambiar diseño"),
            icon: "splitscreen_top",
            description: I18n.tr("Botón que cambia entre barra completa y notch único"),
            file: "ButtonModule.qml",
            button: true,
            options: []
        },
        {
            id: "control",
            label: I18n.tr("Centro de control"),
            icon: "dashboard",
            description: I18n.tr("Botón para el centro de control, en tiles (Mod+A)"),
            file: "ButtonModule.qml",
            button: true,
            options: []
        },
        {
            id: "settings",
            label: I18n.tr("Ajustes"),
            icon: "settings",
            description: I18n.tr("Botón para abrir Ajustes (Mod+S)"),
            file: "ButtonModule.qml",
            button: true,
            options: []
        },
        {
            id: "power",
            label: I18n.tr("Energía"),
            icon: "power_settings_new",
            description: I18n.tr("Botón del menú para apagar, reiniciar o cerrar sesión"),
            file: "ButtonModule.qml",
            button: true,
            options: []
        },
        {
            id: "tuna",
            label: "Tuna",
            icon: "auto_awesome",
            description: I18n.tr("Botón para escribirle a Tuna (Mod+T)"),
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
