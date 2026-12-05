pragma Singleton

import QtQuick
import Quickshell
import qs.config

// Arma los resultados del launcher: apps instaladas, acciones de cactus y
// la opción de preguntarle a Tuna.
Singleton {
    id: root

    function normalize(s) {
        return (s ?? "").toLowerCase().normalize("NFD").replace(/[̀-ͯ]/g, "").trim();
    }

    // 3: el nombre empieza igual; 2: lo contiene; 1: coincide con
    // descripción, palabras clave o id; 0: no coincide.
    function score(fields, q) {
        if (q === "")
            return 1;
        const name = normalize(fields.name);
        if (name.startsWith(q))
            return 3;
        if (name.includes(q))
            return 2;
        return normalize(fields.extra).includes(q) ? 1 : 0;
    }

    function panel(section) {
        return ["qs", "-c", "cactus", "ipc", "call", "panel", "open", section];
    }

    readonly property var actions: [
        {
            title: "Panel de control",
            subtitle: "Mod+S",
            glyph: "P",
            extra: "panel control ajustes configuracion settings",
            command: panel("display")
        },
        {
            title: "Wi-Fi y red",
            subtitle: "Panel de control",
            glyph: "R",
            extra: "wifi red internet conexion network cable",
            command: panel("network")
        },
        {
            title: "Bluetooth",
            subtitle: "Panel de control",
            glyph: "B",
            extra: "bluetooth auriculares vincular",
            command: panel("bluetooth")
        },
        {
            title: "Sonido",
            subtitle: "Panel de control",
            glyph: "S",
            extra: "sonido volumen audio parlantes microfono",
            command: panel("sound")
        },
        {
            title: "Pantalla y brillo",
            subtitle: "Panel de control",
            glyph: "P",
            extra: "pantalla brillo monitor escala display",
            command: panel("display")
        },
        {
            title: "Perfil de energía y batería",
            subtitle: "Panel de control",
            glyph: "E",
            extra: "energia bateria perfil ahorro rendimiento",
            command: panel("power")
        },
        {
            title: "Coolers y temperaturas",
            subtitle: "Panel de control",
            glyph: "C",
            extra: "coolers ventiladores temperatura fans",
            command: panel("fans")
        },
        {
            title: "Luces RGB",
            subtitle: "Panel de control",
            glyph: "L",
            extra: "rgb luces leds colores openrgb",
            command: panel("rgb")
        },
        {
            title: "Bloquear la pantalla",
            subtitle: "Mod+L",
            glyph: "L",
            extra: "bloquear lock candado",
            command: [Config.cactus, "lock"]
        },
        {
            title: "Cambiar el tema",
            subtitle: "Estilo y paleta de colores",
            glyph: "T",
            extra: "tema theme paleta colores estilo pixel material oscuro claro",
            command: panel("themes")
        },
        {
            title: "Elegir fondo de pantalla",
            subtitle: "Mod+W",
            glyph: "F",
            extra: "fondo wallpaper imagen",
            command: [Config.cactus, "wallpaper", "pick"]
        },
        {
            title: "Menú de energía",
            subtitle: "Apagar, reiniciar, suspender o cerrar sesión",
            glyph: "E",
            extra: "energia apagar reiniciar suspender cerrar sesion power",
            command: [Config.cactus, "power-menu"]
        },
        {
            title: "Hablarle a Tuna",
            subtitle: "Mod+Shift+T",
            glyph: "T",
            extra: "voz tuna hablar microfono",
            command: Config.tunaVoice
        },
        {
            title: "Sacar un snapshot del sistema",
            subtitle: "Pide la contraseña",
            glyph: "S",
            extra: "snapshot respaldo backup",
            command: [Config.cactus, "snapshot", "create", "Desde el launcher"]
        }
    ]

    function results(query, mode) {
        const q = normalize(query);
        const out = [];

        if (mode === "all" || mode === "apps") {
            const apps = [];
            for (const e of DesktopEntries.applications.values) {
                if (e.noDisplay)
                    continue;
                const s = score({
                    name: e.name,
                    extra: [e.genericName, e.comment, (e.keywords ?? []).join(" "), e.id].join(" ")
                }, q);
                if (s > 0)
                    apps.push({
                        entry: e,
                        score: s
                    });
            }
            apps.sort((a, b) => b.score - a.score || a.entry.name.localeCompare(b.entry.name));
            for (const a of apps.slice(0, mode === "apps" ? 12 : 6))
                out.push({
                    section: "Aplicaciones",
                    title: a.entry.name,
                    subtitle: a.entry.genericName || a.entry.comment || "",
                    icon: a.entry.icon,
                    glyph: "",
                    run: () => a.entry.execute()
                });
        }

        if (mode === "all" || mode === "actions") {
            for (const a of actions) {
                if (q === "" && mode === "all")
                    break; // sin búsqueda, "Todo" muestra solo apps
                if (score(a, q) > 0)
                    out.push({
                        section: "Acciones",
                        title: a.title,
                        subtitle: a.subtitle,
                        icon: "",
                        glyph: a.glyph,
                        run: () => Quickshell.execDetached(a.command)
                    });
            }
        }

        if (mode === "packages") {
            for (const p of Packages.results) {
                const tags = [p.source === "aur" ? "AUR" : p.repo];
                if (p.installed)
                    tags.push("instalado");
                if (p.x11)
                    tags.push("X11");
                out.push({
                    section: "Paquetes",
                    title: p.name,
                    subtitle: p.x11 ? "Es de X11: cactus no lo instala" : (p.installed ? "Ya está instalado" : p.description),
                    icon: "",
                    glyph: p.source === "aur" ? "A" : "P",
                    badge: tags.join(", "),
                    // Los instalados y los de X11 no hacen nada al elegirlos.
                    run: p.installed || p.x11 ? null : () => Quickshell.execDetached(Config.pkgInstall.concat([p.name]))
                });
            }
        } else if (mode === "all" && q.length >= 2) {
            out.push({
                section: "Paquetes",
                title: "Buscar “" + query.trim() + "” en paquetes",
                subtitle: "Repos oficiales y AUR",
                icon: "",
                glyph: "P",
                keepOpen: true,
                run: () => {
                    LauncherState.mode = "packages";
                }
            });
        }

        if ((mode === "all" || mode === "tuna") && q !== "")
            out.push({
                section: "Tuna",
                title: "Preguntarle a Tuna",
                subtitle: "“" + query.trim() + "”",
                icon: "",
                glyph: "T",
                run: () => Quickshell.execDetached(Config.tunaChat.concat([query.trim()]))
            });
        return out;
    }
}
