pragma Singleton

import QtQuick
import Quickshell
import qs.config
import qs.common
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
            title: I18n.tr("Ajustes"),
            subtitle: "Mod+S",
            symbol: "tune",
            extra: I18n.tr("panel control ajustes configuracion settings"),
            command: panel("display")
        },
        {
            title: I18n.tr("Wi-Fi y red"),
            subtitle: I18n.tr("Ajustes"),
            symbol: "wifi",
            extra: I18n.tr("wifi red internet conexion network cable"),
            command: panel("network")
        },
        {
            title: "Bluetooth",
            subtitle: I18n.tr("Ajustes"),
            symbol: "bluetooth",
            extra: I18n.tr("bluetooth auriculares vincular"),
            command: panel("bluetooth")
        },
        {
            title: I18n.tr("Sonido"),
            subtitle: I18n.tr("Ajustes"),
            symbol: "volume_up",
            extra: I18n.tr("sonido volumen audio parlantes microfono"),
            command: panel("sound")
        },
        {
            title: I18n.tr("Pantalla y brillo"),
            subtitle: I18n.tr("Ajustes"),
            symbol: "brightness_6",
            extra: I18n.tr("pantalla brillo monitor escala display"),
            command: panel("display")
        },
        {
            title: I18n.tr("Perfil de energía y batería"),
            subtitle: I18n.tr("Ajustes"),
            symbol: "bolt",
            extra: I18n.tr("energia bateria perfil ahorro rendimiento"),
            command: panel("power")
        },
        {
            title: I18n.tr("Coolers y temperaturas"),
            subtitle: I18n.tr("Ajustes"),
            symbol: "mode_fan",
            extra: I18n.tr("coolers ventiladores temperatura fans"),
            command: panel("fans")
        },
        {
            title: I18n.tr("Luces RGB"),
            subtitle: I18n.tr("Ajustes"),
            symbol: "lightbulb",
            extra: I18n.tr("rgb luces leds colores openrgb"),
            command: panel("rgb")
        },
        {
            title: I18n.tr("Barra y sus módulos"),
            subtitle: I18n.tr("Ajustes"),
            symbol: "toolbar",
            extra: I18n.tr("barra modulos agregar quitar mover reloj bateria bandeja multimedia musica posicion arriba abajo"),
            command: panel("barmodules")
        },
        {
            title: I18n.tr("Dock y animaciones"),
            subtitle: I18n.tr("Ajustes"),
            symbol: "dock_to_bottom",
            extra: I18n.tr("dock ocultar esconder automatico tamaño iconos animaciones transiciones"),
            command: panel("dock")
        },
        {
            title: I18n.tr("Mostrar u ocultar el dock"),
            subtitle: "Mod+D",
            symbol: "visibility_off",
            extra: I18n.tr("dock ocultar esconder mostrar barra de apps"),
            command: ["qs", "-c", "cactus", "ipc", "call", "dock", "toggle"]
        },
        {
            title: I18n.tr("Bloquear la pantalla"),
            subtitle: "Mod+L",
            symbol: "lock",
            extra: I18n.tr("bloquear lock candado"),
            command: [Config.cactus, "lock"]
        },
        {
            title: I18n.tr("Cambiar el tema"),
            subtitle: I18n.tr("Estilo y paleta de colores"),
            symbol: "palette",
            extra: I18n.tr("tema theme paleta colores estilo pixel material oscuro claro"),
            command: panel("themes")
        },
        {
            title: I18n.tr("Elegir fondo de pantalla"),
            subtitle: "Mod+W",
            symbol: "wallpaper",
            extra: I18n.tr("fondo wallpaper imagen"),
            command: [Config.cactus, "wallpaper", "pick"]
        },
        {
            title: I18n.tr("Menú de energía"),
            subtitle: I18n.tr("Apagar, reiniciar, suspender o cerrar sesión"),
            symbol: "power_settings_new",
            extra: I18n.tr("energia apagar reiniciar suspender cerrar sesion power"),
            command: [Config.cactus, "power-menu"]
        },
        {
            title: I18n.tr("Hablarle a Tuna"),
            subtitle: I18n.tr("Ctrl+Espacio o Mod+Shift+T"),
            symbol: "mic",
            extra: I18n.tr("voz tuna hablar microfono"),
            command: Config.tunaVoice
        },
        {
            title: I18n.tr("Deshacer lo último de Tuna"),
            subtitle: I18n.tr("Vuelve al punto de restauración de antes · pide la contraseña"),
            symbol: "undo",
            extra: I18n.tr("tuna deshacer revertir volver atras snapshot"),
            command: [Config.cactus, "tuna", "undo"]
        },
        {
            title: I18n.tr("Sacar un snapshot del sistema"),
            subtitle: I18n.tr("Pide la contraseña"),
            symbol: "history",
            extra: I18n.tr("snapshot respaldo backup"),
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
                    section: I18n.tr("Aplicaciones"),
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
                        section: I18n.tr("Acciones"),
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
                    section: I18n.tr("Paquetes"),
                    title: p.name,
                    subtitle: p.x11 ? I18n.tr("Es de X11: cactus no lo instala") : (p.installed ? I18n.tr("Ya está instalado") : p.description),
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
                section: I18n.tr("Paquetes"),
                title: I18n.tr("Buscar “%1” en paquetes").arg(query.trim()),
                subtitle: I18n.tr("Repos oficiales y AUR"),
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
                title: I18n.tr("Preguntarle a Tuna"),
                subtitle: I18n.tr("“%1”").arg(query.trim()),
                icon: "",
                symbol: "auto_awesome",
                keepOpen: true,
                // La respuesta aparece en el launcher (TunaReply).
                run: () => TunaAsk.ask(query)
            });
        return out;
    }
}
