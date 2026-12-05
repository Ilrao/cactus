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
    // Ajustes → Barra → Módulos.
    readonly property var modules: [
        {
            id: "workspaces",
            label: "Escritorios",
            icon: "space_dashboard",
            description: "Los escritorios de Niri; clic para ir a uno",
            file: "WorkspacesModule.qml",
            options: [
                {
                    key: "numbers",
                    label: "Mostrar números",
                    description: "Cada escritorio con su número en vez de un punto",
                    default: false
                }
            ]
        },
        {
            id: "clock",
            label: "Hora y fecha",
            icon: "schedule",
            description: "La hora y, si querés, la fecha",
            file: "ClockModule.qml",
            options: [
                {
                    key: "date",
                    label: "Mostrar la fecha",
                    description: "El día al lado de la hora",
                    default: true
                },
                {
                    key: "seconds",
                    label: "Mostrar los segundos",
                    description: "",
                    default: false
                }
            ]
        },
        {
            id: "network",
            label: "Red",
            icon: "wifi",
            description: "Wi-Fi o cable; clic para ver las redes",
            file: "NetworkModule.qml",
            options: [
                {
                    key: "name",
                    label: "Mostrar el nombre",
                    description: "El nombre de la red al lado del ícono",
                    default: true
                }
            ]
        },
        {
            id: "volume",
            label: "Volumen",
            icon: "volume_up",
            description: "Rueda para cambiarlo, clic para silenciar",
            file: "VolumeModule.qml",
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
            id: "microphone",
            label: "Micrófono",
            icon: "mic",
            description: "Clic para silenciarlo, rueda para el volumen",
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
            id: "bluetooth",
            label: "Bluetooth",
            icon: "bluetooth",
            description: "Si está prendido y qué hay conectado",
            file: "BluetoothModule.qml",
            options: [
                {
                    key: "name",
                    label: "Mostrar el dispositivo",
                    description: "El nombre de lo que está conectado",
                    default: true
                }
            ]
        },
        {
            id: "media",
            label: "Multimedia",
            icon: "music_note",
            description: "Lo que suena (Spotify, el navegador, mpv) con sus controles",
            file: "MediaModule.qml",
            options: [
                {
                    key: "controls",
                    label: "Mostrar los controles",
                    description: "Anterior, reproducir o pausar y siguiente",
                    default: true
                },
                {
                    key: "artist",
                    label: "Mostrar el artista",
                    description: "",
                    default: true
                },
                {
                    key: "cover",
                    label: "Carátula de fondo",
                    description: "La tapa del disco que suena, de fondo y al lado del título",
                    default: true
                }
            ]
        },
        {
            id: "system",
            label: "Sistema",
            icon: "monitoring",
            description: "Uso del procesador y de la memoria",
            file: "SystemModule.qml",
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
                }
            ]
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
            id: "launcher",
            label: "Launcher",
            icon: "apps",
            description: "Botón para buscar apps (Mod+Espacio)",
            file: "ButtonModule.qml",
            options: []
        },
        {
            id: "settings",
            label: "Ajustes",
            icon: "settings",
            description: "Botón para abrir Ajustes (Mod+S)",
            file: "ButtonModule.qml",
            options: []
        },
        {
            id: "power",
            label: "Energía",
            icon: "power_settings_new",
            description: "Botón del menú para apagar, reiniciar o cerrar sesión",
            file: "ButtonModule.qml",
            options: []
        },
        {
            id: "tuna",
            label: "Tuna",
            icon: "auto_awesome",
            description: "Botón para escribirle a Tuna (Mod+T)",
            file: "ButtonModule.qml",
            bare: true,
            options: []
        }
    ]

    readonly property var ids: modules.map(m => m.id)

    function module(id) {
        return root.modules.find(m => m.id === id) ?? null;
    }

    readonly property var defaultLayout: ({
            left: [["workspaces"]],
            center: [["clock"]],
            right: [["tray"], ["network", "volume", "battery"], ["notifications"], ["tuna"]]
        })

    readonly property var layout: Layout.normalize(Config.bar.layout ?? root.defaultLayout, root.ids)
    readonly property string position: Config.bar.position === "bottom" ? "bottom" : "top"
    readonly property string style: Config.bar.style === "solid" ? "solid" : "pills"
    readonly property bool autohide: Config.bar.autohide === true

    // Alto de la barra en px (bar.height de shell.json). Sin elegir: 64 con
    // píldoras y 56 la barra entera. Mientras se arrastra el deslizador de
    // Ajustes se muestra draftHeight, sin escribir shell.json en cada paso.
    readonly property int minHeight: 40
    readonly property int maxHeight: 80
    property int draftHeight: 0
    readonly property int height: {
        const h = root.draftHeight || Number(Config.bar.height) || (root.style === "solid" ? 56 : 64);
        return Math.max(root.minHeight, Math.min(root.maxHeight, Math.round(h)));
    }
    // Alto de las píldoras (y del botón suelto de Tuna): el de la barra menos
    // el margen, que en la barra entera es más chico.
    readonly property int pillHeight: Math.max(28, root.height - (root.style === "solid" ? 12 : 20))

    // Los módulos que no están en la barra.
    readonly property var available: root.modules.filter(m => !Layout.contains(root.layout, m.id))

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
