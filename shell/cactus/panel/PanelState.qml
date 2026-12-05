pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import qs.theme

// Estado de Ajustes (el panel de control). Se abre con Mod+S, desde la barra
// o con `qs -c cactus ipc call panel open <sección>`.
Singleton {
    id: root

    property bool open: false
    property string section: "display"

    // La barra lateral: secciones sueltas, grupos que se despliegan (con
    // children) y separadores. keywords es lo que encuentra el buscador.
    readonly property var nav: [
        {
            id: "display",
            label: "Pantalla",
            icon: "desktop_windows",
            keywords: "monitor resolucion brillo escala rotacion tasa refresco hz vrr hdr"
        },
        {
            id: "sound",
            label: "Sonido",
            icon: "volume_up",
            keywords: "volumen audio parlantes auriculares microfono silenciar"
        },
        {
            id: "network",
            label: "Red",
            icon: "wifi",
            keywords: "wifi internet cable ethernet conexion contraseña"
        },
        {
            id: "bluetooth",
            label: "Bluetooth",
            icon: "bluetooth",
            keywords: "vincular auriculares mouse teclado joystick"
        },
        {
            id: "power",
            label: "Energía",
            icon: "bolt",
            keywords: "bateria perfil ahorro rendimiento bloqueo automatico suspender"
        },
        {
            separator: true
        },
        {
            id: "appearance",
            label: "Tema",
            icon: "palette",
            children: [
                {
                    id: "themes",
                    label: "Apariencia",
                    icon: "format_paint",
                    keywords: "tema estilo paleta colores material pixel art claro oscuro terminal"
                },
                {
                    id: "wallpapers",
                    label: "Fondos",
                    icon: "wallpaper",
                    keywords: "fondo de pantalla imagen wallpaper carpeta"
                }
            ]
        },
        {
            id: "barGroup",
            label: "Barra",
            icon: "toolbar",
            children: [
                {
                    id: "bar",
                    label: "General",
                    icon: "tune",
                    keywords: "barra posicion arriba abajo estilo pildoras fondo ocultar"
                },
                {
                    id: "barmodules",
                    label: "Módulos",
                    icon: "widgets",
                    keywords: "barra modulos agregar quitar mover orden reloj bateria red volumen bandeja multimedia musica bluetooth microfono sistema cpu memoria"
                }
            ]
        },
        {
            id: "dock",
            label: "Dock",
            icon: "dock_to_bottom",
            keywords: "dock ocultar esconder automatico tamaño iconos animaciones transiciones"
        },
        {
            separator: true
        },
        {
            id: "fans",
            label: "Coolers",
            icon: "mode_fan",
            keywords: "ventiladores temperatura curvas coolercontrol rpm"
        },
        {
            id: "rgb",
            label: "RGB",
            icon: "lightbulb",
            keywords: "luces leds color openrgb"
        }
    ]

    // Todas las secciones que se pueden abrir, sin grupos ni separadores.
    readonly property var sections: {
        const out = [];
        for (const n of root.nav) {
            if (n.separator)
                continue;
            if (n.children)
                for (const c of n.children)
                    out.push(Object.assign({
                        group: n.id
                    }, c));
            else
                out.push(n);
        }
        return out;
    }

    // Grupos desplegados.
    property var expanded: ({
            appearance: true
        })

    function toggleGroup(id) {
        const e = Object.assign({}, root.expanded);
        e[id] = !e[id];
        root.expanded = e;
    }

    // Buscador de la barra lateral.
    property bool searching: false
    property string query: ""

    function normalize(s) {
        return (s ?? "").toLowerCase().normalize("NFD").replace(/[̀-ͯ]/g, "").trim();
    }

    function matches(s) {
        const q = normalize(root.query);
        return q === "" || normalize(s.label + " " + (s.keywords ?? "")).includes(q);
    }

    // Lo que muestra la barra lateral: con una búsqueda, solo las secciones
    // que coinciden; si no, todo, con los hijos de cada grupo debajo.
    readonly property var rows: {
        const out = [];
        if (normalize(root.query) !== "") {
            for (const s of root.sections)
                if (matches(s))
                    out.push({
                        kind: "item",
                        entry: s,
                        depth: 0,
                        group: ""
                    });
            return out;
        }
        for (const n of root.nav) {
            if (n.separator) {
                out.push({
                    kind: "separator"
                });
            } else if (n.children) {
                out.push({
                    kind: "group",
                    entry: n,
                    depth: 0,
                    group: ""
                });
                for (const c of n.children)
                    out.push({
                        kind: "item",
                        entry: c,
                        depth: 1,
                        group: n.id
                    });
            } else {
                out.push({
                    kind: "item",
                    entry: n,
                    depth: 0,
                    group: ""
                });
            }
        }
        return out;
    }

    // Al abrir Temas desde Mod+W, la página baja hasta los fondos.
    property bool focusWallpapers: false

    // Al cerrar el panel, un tema que se estaba probando se descarta y la
    // búsqueda se limpia.
    onOpenChanged: if (!open) {
        Theme.discardPreview();
        root.searching = false;
        root.query = "";
    }

    function select(id) {
        const s = root.sections.find(x => x.id === id);
        if (!s)
            return false;
        if (s.group && !root.expanded[s.group])
            root.toggleGroup(s.group);
        root.focusWallpapers = id === "wallpapers";
        root.section = id;
        return true;
    }

    function show(section) {
        if (section)
            root.select(section);
        root.open = true;
    }

    function showWallpapers() {
        root.show("wallpapers");
    }

    IpcHandler {
        target: "panel"

        function toggle(): void {
            root.open = !root.open;
        }

        function show(): void {
            root.show("");
        }

        function hide(): void {
            root.open = false;
        }

        // display, sound, network, bluetooth, power, themes, wallpapers,
        // bar, barmodules, dock, fans o rgb.
        function open(section: string): void {
            root.show(section);
        }

        // Los fondos de pantalla (Mod+W).
        function wallpaper(): void {
            root.showWallpapers();
        }
    }
}
