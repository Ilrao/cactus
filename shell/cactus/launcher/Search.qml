pragma Singleton

import QtQuick
import Quickshell
import qs.config
import qs.tuna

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
            title: "Ajustes",
            subtitle: "Mod+S",
            symbol: "tune",
            extra: "panel control ajustes configuracion settings",
            command: panel("display")
        },
        {
            title: "Wi-Fi y red",
            subtitle: "Ajustes",
            symbol: "wifi",
            extra: "wifi red internet conexion network cable",
            command: panel("network")
        },
        {
            title: "Bluetooth",
            subtitle: "Ajustes",
            symbol: "bluetooth",
            extra: "bluetooth auriculares vincular",
            command: panel("bluetooth")
        },
        {
            title: "Sonido",
            subtitle: "Ajustes",
            symbol: "volume_up",
            extra: "sonido volumen audio parlantes microfono",
            command: panel("sound")
        },
        {
            title: "Pantalla y brillo",
            subtitle: "Ajustes",
            symbol: "brightness_6",
            extra: "pantalla brillo monitor escala display",
            command: panel("display")
        },
        {
            title: "Perfil de energía y batería",
            subtitle: "Ajustes",
            symbol: "bolt",
            extra: "energia bateria perfil ahorro rendimiento",
            command: panel("power")
        },
        {
            title: "Coolers y temperaturas",
            subtitle: "Ajustes",
            symbol: "mode_fan",
            extra: "coolers ventiladores temperatura fans",
            command: panel("fans")
        },
        {
            title: "Luces RGB",
            subtitle: "Ajustes",
            symbol: "lightbulb",
            extra: "rgb luces leds colores openrgb",
            command: panel("rgb")
        },
        {
            title: "Barra y sus módulos",
            subtitle: "Ajustes",
            symbol: "toolbar",
            extra: "barra modulos agregar quitar mover reloj bateria bandeja multimedia musica posicion arriba abajo",
            command: panel("barmodules")
        },
        {
            title: "Dock y animaciones",
            subtitle: "Ajustes",
            symbol: "dock_to_bottom",
            extra: "dock ocultar esconder automatico tamaño iconos animaciones transiciones",
            command: panel("dock")
        },
        {
            title: "Mostrar u ocultar el dock",
            subtitle: "Mod+D",
            symbol: "visibility_off",
            extra: "dock ocultar esconder mostrar barra de apps",
            command: ["qs", "-c", "cactus", "ipc", "call", "dock", "toggle"]
        },
        {
            title: "Bloquear la pantalla",
            subtitle: "Mod+L",
            symbol: "lock",
            extra: "bloquear lock candado",
            command: [Config.cactus, "lock"]
        },
        {
            title: "Cambiar el tema",
            subtitle: "Estilo y paleta de colores",
            symbol: "palette",
            extra: "tema theme paleta colores estilo pixel material oscuro claro",
            command: panel("themes")
        },
        {
            title: "Elegir fondo de pantalla",
            subtitle: "Mod+W",
            symbol: "wallpaper",
            extra: "fondo wallpaper imagen",
            command: [Config.cactus, "wallpaper", "pick"]
        },
        {
            title: "Menú de energía",
            subtitle: "Apagar, reiniciar, suspender o cerrar sesión",
            symbol: "power_settings_new",
            extra: "energia apagar reiniciar suspender cerrar sesion power",
            command: [Config.cactus, "power-menu"]
        },
        {
            title: "Hablarle a Tuna",
            subtitle: "Ctrl+Espacio o Mod+Shift+T",
            symbol: "mic",
            extra: "voz tuna hablar microfono",
            command: Config.tunaVoice
        },
        {
            title: "Deshacer lo último de Tuna",
            subtitle: "Vuelve al punto de restauración de antes · pide la contraseña",
            symbol: "undo",
            extra: "tuna deshacer revertir volver atras snapshot",
            command: [Config.cactus, "tuna", "undo"]
        },
        {
            title: "Sacar un snapshot del sistema",
            subtitle: "Pide la contraseña",
            symbol: "history",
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
                    symbol: "",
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
                        symbol: a.symbol,
                        run: () => Quickshell.execDetached(a.command)
                    });
            }
        }

        if (mode === "packages") {
            for (const p of Packages.results) {
                const tags = [p.source === "aur" ? "AUR" : p.repo];
                out.push({
                    section: "Paquetes",
                    title: p.name,
                    subtitle: p.x11 ? "Es de X11: cactus no lo instala" : (p.installed ? "Ya está instalado" : p.description),
                    icon: "",
                    symbol: p.source === "aur" ? "deployed_code_account" : "package_2",
                    badge: tags.join(", "),
                    // Se instala ahí mismo (Packages.install): sin terminal y
                    // con el launcher abierto. Los instalados y los de X11 no
                    // hacen nada al elegirlos.
                    keepOpen: true,
                    pkg: p.name,
                    installed: p.installed,
                    x11: p.x11,
                    run: p.installed || p.x11 ? null : () => Packages.install(p.name)
                });
            }
        } else if (mode === "all" && q.length >= 2) {
            out.push({
                section: "Paquetes",
                title: "Buscar “" + query.trim() + "” en paquetes",
                subtitle: "Repos oficiales y AUR",
                icon: "",
                symbol: "travel_explore",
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
                symbol: "auto_awesome",
                keepOpen: true,
                // La respuesta aparece en el launcher (TunaReply).
                run: () => TunaAsk.ask(query)
            });
        return out;
    }
}
