pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import qs.common
import qs.theme

// Estado de Ajustes (el panel de control). Se abre con Mod+S, desde la barra
// o con `qs -c cactus ipc call panel open <sección>`.
Singleton {
    id: root

    property bool open: false
    property string section: "bar"

    // La barra lateral: secciones sueltas, grupos que se despliegan (con
    // children) y separadores. keywords es lo que encuentra el buscador.
    readonly property var nav: [
        {
            id: "bar",
            label: I18n.tr("Barra"),
            icon: "toolbar",
            keywords: I18n.tr("barra notch posicion arriba abajo estilo modular solida alto ocultar modulos agregar quitar mover orden reloj clima bateria red volumen bandeja multimedia musica bluetooth microfono sistema cpu memoria teclado workspaces")
        },
        {
            id: "display",
            label: I18n.tr("Pantalla"),
            icon: "desktop_windows",
            keywords: I18n.tr("monitor resolucion brillo escala rotacion tasa refresco hz vrr hdr")
        },
        {
            id: "themes",
            label: I18n.tr("Temas"),
            icon: "palette",
            keywords: I18n.tr("tema estilo paleta colores material pixel art bento neobrutalismo claro oscuro terminal animaciones transiciones efectos")
        },
        {
            id: "wallpapers",
            label: I18n.tr("Fondo de pantalla"),
            icon: "wallpaper",
            keywords: I18n.tr("fondo de pantalla imagen wallpaper carpeta")
        },
        {
            id: "capture",
            label: I18n.tr("Capturas"),
            icon: "screenshot_region",
            keywords: I18n.tr("captura de pantalla screenshot grabar grabacion video portapapeles carpeta imprimir pantalla impr pant gif editor")
        },
        {
            id: "dock",
            label: I18n.tr("Dock"),
            icon: "dock_to_bottom",
            keywords: I18n.tr("dock ocultar esconder automatico tamaño iconos")
        },
        {
            separator: true
        },
        {
            id: "network",
            label: I18n.tr("Red"),
            icon: "wifi",
            keywords: I18n.tr("wifi internet cable ethernet conexion contraseña")
        },
        {
            id: "bluetooth",
            label: I18n.tr("Bluetooth"),
            icon: "bluetooth",
            keywords: I18n.tr("vincular auriculares mouse teclado joystick")
        },
        {
            id: "sound",
            label: I18n.tr("Sonido"),
            icon: "volume_up",
            keywords: I18n.tr("volumen audio parlantes auriculares microfono silenciar")
        },
        {
            separator: true
        },
        {
            id: "power",
            label: I18n.tr("Energía"),
            icon: "bolt",
            keywords: I18n.tr("bateria perfil ahorro rendimiento bloqueo automatico suspender")
        },
        {
            id: "fans",
            label: I18n.tr("Coolers"),
            icon: "mode_fan",
            keywords: I18n.tr("ventiladores temperatura curvas coolercontrol rpm")
        },
        {
            id: "rgb",
            label: I18n.tr("RGB"),
            icon: "lightbulb",
            keywords: I18n.tr("luces leds color openrgb")
        },
        {
            separator: true
        },
        {
            id: "language",
            label: I18n.tr("Idioma"),
            icon: "translate",
            keywords: I18n.tr("idioma lenguaje traduccion español ingles portugues japones language english")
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
        // "barmodules" era la página de módulos, que ahora está en Barra.
        if (id === "barmodules")
            id = "bar";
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

        // bar, display, themes, wallpapers, dock, network, bluetooth, sound,
        // power, fans, rgb o language.
        function open(section: string): void {
            root.show(section);
        }

        // Los fondos de pantalla (Mod+W).
        function wallpaper(): void {
            root.showWallpapers();
        }
    }
}
