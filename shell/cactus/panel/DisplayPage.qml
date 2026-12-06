import QtQuick
import Quickshell
import Quickshell.Io
import qs.theme
import qs.config
import qs.common

// Brillo (brightnessctl) y monitores: resolución, tasa de refresco, escala,
// rotación, posición, VRR, bits de color y HDR. Los cambios los aplica y
// guarda `cactus display set`; los que pueden dejar la pantalla en negro se
// deshacen solos si no se confirman.
Page {
    id: root

    title: I18n.tr("Pantalla")
    subtitle: I18n.tr("Brillo y monitores")

    property bool hasBacklight: false
    property real brightness: 0
    property var outputs: []
    property string selected: ""
    property string error: ""

    readonly property var output: outputs.find(o => o.name === selected) ?? outputs[0] ?? null
    readonly property var enabledOutputs: outputs.filter(o => o.current >= 0)

    // ---- Brillo -------------------------------------------------------

    // brightnessctl -m: "dispositivo,clase,actual,porcentaje,máximo".
    Process {
        command: ["brightnessctl", "-m", "-c", "backlight", "info"]
        running: true
        stdout: StdioCollector {
            onStreamFinished: {
                const f = text.trim().split(",");
                root.hasBacklight = f.length >= 5 && f[1] === "backlight";
                if (root.hasBacklight)
                    root.brightness = Number(f[2]) / Number(f[4]);
            }
        }
    }

    // El brillo se manda como mucho cada 80 ms mientras se arrastra.
    property real pendingBrightness: -1
    Timer {
        id: brightnessThrottle
        interval: 80
        onTriggered: {
            if (root.pendingBrightness < 0)
                return;
            const pct = Math.max(1, Math.round(root.pendingBrightness * 100));
            Quickshell.execDetached(["brightnessctl", "-q", "-c", "backlight", "set", pct + "%"]);
            root.pendingBrightness = -1;
        }
    }

    // ---- Monitores ----------------------------------------------------

    Process {
        id: reader
        command: [Config.cactus, "display", "status", "--json"]
        running: true
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    root.outputs = JSON.parse(text);
                } catch (e) {
                    root.outputs = [];
                }
            }
        }
    }

    Process {
        id: setter
        stderr: StdioCollector {
            id: setterErr
        }
        onExited: code => {
            root.error = code === 0 ? "" : setterErr.text.trim().replace(/^cactus: /, "");
            if (code !== 0)
                confirm.stop();
            reader.running = true;
        }
    }

    // Cambio a confirmar: si no se confirma en 15 s, se vuelve atrás.
    property var revert: null
    property int countdown: 0
    Timer {
        id: confirm
        interval: 1000
        repeat: true
        onTriggered: {
            root.countdown -= 1;
            if (root.countdown <= 0)
                root.undo();
        }
    }

    function set(name, key, value, previous) {
        if (previous !== undefined && previous !== null && String(previous) !== String(value)) {
            root.revert = {
                name: name,
                key: key,
                value: String(previous)
            };
            root.countdown = 15;
            confirm.restart();
        }
        setter.command = [Config.cactus, "display", "set", name, key, String(value)];
        setter.running = true;
    }

    function keep() {
        confirm.stop();
        root.revert = null;
    }

    function undo() {
        confirm.stop();
        const r = root.revert;
        root.revert = null;
        if (r) {
            setter.command = [Config.cactus, "display", "set", r.name, r.key, r.value];
            setter.running = true;
        }
    }

    // ---- Ayudas -------------------------------------------------------

    function modeString(m) {
        return m.width + "x" + m.height + "@" + (m.refresh_rate / 1000).toFixed(3);
    }

    function hz(m) {
        return (m.refresh_rate / 1000).toFixed(m.refresh_rate % 1000 > 50 && m.refresh_rate % 1000 < 950 ? 2 : 0).replace(".", ",") + " Hz";
    }

    readonly property var currentMode: output && output.current >= 0 ? output.modes[output.current] : null

    // Resoluciones distintas, de la más grande a la más chica.
    readonly property var resolutions: {
        if (!output)
            return [];
        const seen = {};
        const out = [];
        for (const m of output.modes) {
            const id = m.width + "x" + m.height;
            if (seen[id])
                continue;
            seen[id] = true;
            out.push({
                id: id,
                w: m.width,
                h: m.height,
                label: (m.is_preferred ? I18n.tr("%1 × %2 (recomendada)") : "%1 × %2").arg(m.width).arg(m.height)
            });
        }
        return out.sort((a, b) => b.w * b.h - a.w * a.h || b.w - a.w);
    }

    // Tasas de refresco disponibles para la resolución actual.
    // Tasas de refresco de la resolución actual, una por cada valor que se ve.
    // Los monitores suelen declarar casi la misma tasa varias veces (143,998 y
    // 144 Hz, 59,95 y 60 Hz, o la misma con otros tiempos de señal): de cada
    // grupo queda la que está en uso o, si no, la recomendada o la más alta.
    readonly property var rates: {
        if (!currentMode)
            return [];
        const groups = {};
        const order = [];
        const same = output.modes.filter(m => m.width === currentMode.width && m.height === currentMode.height).sort((a, b) => b.refresh_rate - a.refresh_rate);
        for (const m of same) {
            const label = root.hz(m);
            if (!groups[label]) {
                groups[label] = [];
                order.push(label);
            }
            groups[label].push(m);
        }
        return order.map(label => {
            const g = groups[label];
            const pick = g.find(m => m === currentMode) ?? g.find(m => m.is_preferred) ?? g[0];
            return {
                id: root.modeString(pick),
                label: label
            };
        });
    }

    // La mejor tasa de refresco de una resolución.
    function bestMode(id) {
        const size = id.split("x").map(Number);
        const w = size[0], h = size[1];
        return output.modes.filter(m => m.width === w && m.height === h).sort((a, b) => (b.is_preferred - a.is_preferred) || (b.refresh_rate - a.refresh_rate))[0];
    }

    // De la rotación que informa Niri ("Normal", "90", "Flipped90") a la de la config.
    function transformId(t) {
        if (!t || t === "Normal")
            return "normal";
        return t.toLowerCase().replace(/^flipped(\d+)$/, "flipped-$1");
    }

    // Posición respecto de otro monitor.
    readonly property var other: outputs.find(o => o.name !== output?.name && o.logical) ?? null
    function placeNext(side) {
        const a = output.logical, b = other.logical;
        let x = b.x, y = b.y;
        if (side === "left")
            x = b.x - a.width;
        else if (side === "right")
            x = b.x + b.width;
        else if (side === "above")
            y = b.y - a.height;
        else
            y = b.y + b.height;
        root.set(output.name, "position", x + "," + y, a.x + "," + a.y);
    }

    readonly property string side: {
        if (!output?.logical || !other)
            return "";
        const a = output.logical, b = other.logical;
        if (a.x + a.width <= b.x)
            return "left";
        if (a.x >= b.x + b.width)
            return "right";
        if (a.y + a.height <= b.y)
            return "above";
        return a.y >= b.y + b.height ? "below" : "";
    }

    readonly property string vrrMode: output ? (output.saved.vrr || (output.vrrEnabled ? "on" : "off")) : "off"

    // ---- Vista --------------------------------------------------------

    // Confirmación después de un cambio que puede dejar la pantalla en negro.
    Card {
        visible: root.revert !== null
        width: parent.width
        title: I18n.tr("¿Se ve bien?")
        icon: "help"
        subtitle: I18n.tr("Si no confirmás, vuelve a como estaba en %1 s").arg(root.countdown)

        Row {
            spacing: 10

            Button {
                text: I18n.tr("Mantener")
                icon: "check"
                filled: true
                onClicked: root.keep()
            }

            Button {
                text: I18n.tr("Volver atrás")
                icon: "undo"
                onClicked: root.undo()
            }
        }
    }

    Card {
        width: parent.width
        title: I18n.tr("Brillo")
        icon: "brightness_6"
        subtitle: root.hasBacklight ? Math.round(root.brightness * 100) + " %" : ""

        Slider {
            visible: root.hasBacklight
            width: parent.width
            value: root.brightness
            onMoved: v => {
                root.brightness = v;
                root.pendingBrightness = v;
                if (!brightnessThrottle.running)
                    brightnessThrottle.start();
            }
        }

        Text {
            visible: !root.hasBacklight
            width: parent.width
            text: I18n.tr("Este monitor no deja cambiar el brillo desde la compu: usá sus botones.")
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 15
            wrapMode: Text.Wrap
        }
    }

    // Disposición: los monitores a escala; clic para elegir cuál configurar.
    Card {
        visible: root.outputs.length > 1
        width: parent.width
        title: I18n.tr("Disposición")
        icon: "view_quilt"
        subtitle: I18n.tr("Elegí un monitor para configurarlo")

        Item {
            id: map

            width: parent.width
            height: 150

            readonly property var rects: root.enabledOutputs.map(o => o.logical).filter(l => !!l)
            readonly property real minX: Math.min(...rects.map(l => l.x), 0)
            readonly property real minY: Math.min(...rects.map(l => l.y), 0)
            readonly property real maxX: Math.max(...rects.map(l => l.x + l.width), 1)
            readonly property real maxY: Math.max(...rects.map(l => l.y + l.height), 1)
            readonly property real k: Math.min(width / (maxX - minX), height / (maxY - minY))

            Repeater {
                model: root.enabledOutputs

                Rectangle {
                    id: screen

                    required property var modelData
                    readonly property bool active: modelData.name === root.output?.name

                    x: (modelData.logical.x - map.minX) * map.k + (map.width - (map.maxX - map.minX) * map.k) / 2
                    y: (modelData.logical.y - map.minY) * map.k
                    width: modelData.logical.width * map.k - 6
                    height: modelData.logical.height * map.k - 6
                    radius: Theme.radius(12)
                    color: active ? Theme.c.accentContainer : Theme.c.surfaceHighest
                    border.width: active ? (Theme.hard ? Theme.border : 3) : Theme.border
                    border.color: active ? Theme.c.accent : Theme.c.outline

                    Text {
                        anchors.centerIn: parent
                        text: screen.modelData.name
                        color: screen.active ? Theme.c.onAccentContainer : Theme.c.text
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 22 : 15
                        font.weight: Font.DemiBold
                    }

                    MouseArea {
                        anchors.fill: parent
                        cursorShape: Qt.PointingHandCursor
                        onClicked: root.selected = screen.modelData.name
                    }
                }
            }
        }
    }

    Card {
        visible: !!root.output
        width: parent.width
        spacing: 18

        ItemRow {
            width: parent.width
            icon: root.output ? "monitor" : ""
            title: root.output?.title ?? ""
            detail: {
                const o = root.output;
                if (!o)
                    return "";
                const parts = [o.name];
                if (o.inches > 0)
                    parts.push(String(o.inches).replace(".", ",") + "\"");
                parts.push(root.currentMode ? I18n.tr("%1 × %2 a %3").arg(root.currentMode.width).arg(root.currentMode.height).arg(root.hz(root.currentMode)) : I18n.tr("Apagado"));
                return parts.join(" · ");
            }
            highlighted: (root.output?.current ?? -1) >= 0

            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: I18n.tr("Encendido")
                color: Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 20 : 13
            }

            Switch {
                anchors.verticalCenter: parent.verticalCenter
                checked: (root.output?.current ?? -1) >= 0
                // El único monitor prendido no se puede apagar.
                enabled: !checked || root.enabledOutputs.length > 1
                opacity: enabled ? 1 : 0.4
                onToggled: on => root.set(root.output.name, "power", on ? "on" : "off", on ? null : "on")
            }
        }

        Text {
            visible: root.output?.overridden ?? false
            width: parent.width
            text: I18n.tr("Tu config.kdl ya configura %1: los cambios se ven ahora, pero al reiniciar Niri gana lo de config.kdl.").arg(root.output?.name ?? "")
            color: Theme.c.accent2
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 13
            wrapMode: Text.Wrap
        }

        Text {
            visible: root.error !== ""
            width: parent.width
            text: root.error
            color: Theme.c.accent2
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 13
            wrapMode: Text.Wrap
        }

        Setting {
            visible: !!root.currentMode
            label: I18n.tr("Resolución")

            Chips {
                width: parent.width
                options: root.resolutions
                current: root.currentMode ? root.currentMode.width + "x" + root.currentMode.height : ""
                onPicked: id => root.set(root.output.name, "mode", root.modeString(root.bestMode(id)), root.output.currentMode)
            }
        }

        Setting {
            visible: !!root.currentMode
            label: I18n.tr("Tasa de refresco")

            Chips {
                width: parent.width
                options: root.rates
                current: root.currentMode ? root.modeString(root.currentMode) : ""
                onPicked: id => root.set(root.output.name, "mode", id, root.output.currentMode)
            }
        }

        Setting {
            visible: !!root.output?.logical
            label: I18n.tr("Escala")
            hint: I18n.tr("Tamaño de textos y ventanas")

            Segmented {
                options: [1, 1.25, 1.5, 1.75, 2].map(s => ({
                            id: s,
                            label: String(s).replace(".", ",") + "×"
                        }))
                current: root.output?.logical?.scale ?? 1
                onPicked: id => root.set(root.output.name, "scale", id, root.output.logical.scale)
            }
        }

        Setting {
            visible: !!root.output?.logical
            label: I18n.tr("Rotación")

            Segmented {
                options: [
                    {
                        id: "normal",
                        label: I18n.tr("Normal")
                    },
                    {
                        id: "90",
                        label: "90°"
                    },
                    {
                        id: "180",
                        label: "180°"
                    },
                    {
                        id: "270",
                        label: "270°"
                    }
                ]
                current: root.transformId(root.output?.logical?.transform)
                onPicked: id => root.set(root.output.name, "transform", id, root.transformId(root.output.logical.transform))
            }
        }

        Setting {
            visible: !!root.output?.logical && !!root.other
            label: I18n.tr("Ubicación")
            hint: root.other ? I18n.tr("Respecto de %1").arg(root.other.name) : ""

            Segmented {
                options: [
                    {
                        id: "left",
                        label: I18n.tr("Izquierda")
                    },
                    {
                        id: "right",
                        label: I18n.tr("Derecha")
                    },
                    {
                        id: "above",
                        label: I18n.tr("Arriba")
                    },
                    {
                        id: "below",
                        label: I18n.tr("Abajo")
                    }
                ]
                current: root.side
                onPicked: id => root.placeNext(id)
            }
        }

        Setting {
            visible: !!root.output?.logical
            label: "VRR"
            hint: root.output?.vrrSupported ? I18n.tr("Frecuencia variable: menos cortes en juegos y videos") : ""

            Segmented {
                visible: root.output?.vrrSupported ?? false
                options: [
                    {
                        id: "off",
                        label: I18n.tr("Apagado")
                    },
                    {
                        id: "on-demand",
                        label: I18n.tr("Solo en juegos")
                    },
                    {
                        id: "on",
                        label: I18n.tr("Siempre")
                    }
                ]
                current: root.vrrMode
                onPicked: id => root.set(root.output.name, "vrr", id)
            }

            Text {
                visible: !(root.output?.vrrSupported ?? false)
                y: Theme.hard ? 6 : 8
                text: I18n.tr("Este monitor no tiene VRR.")
                color: Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 22 : 15
            }
        }

        Setting {
            visible: (root.output?.bpcSupported ?? false) && !!root.output?.logical
            label: I18n.tr("Color")
            hint: I18n.tr("Bits por canal")

            Segmented {
                options: [8, 10, 12].map(b => ({
                            id: b,
                            label: I18n.tr("%1 bits").arg(b)
                        }))
                current: root.output?.maxBpc ?? 8
                onPicked: id => root.set(root.output.name, "bpc", id, root.output.maxBpc || 8)
            }
        }

        Setting {
            label: "HDR"

            Text {
                width: parent.width
                y: Theme.hard ? 6 : 8
                text: {
                    const h = root.output?.hdr;
                    if (!h || !h.supported)
                        return I18n.tr("Este monitor no es compatible con HDR.");
                    const f = h.formats.length > 1 ? I18n.tr("%1 y %2").arg(h.formats.slice(0, -1).join(", ")).arg(h.formats[h.formats.length - 1]) : h.formats.join("");
                    if (h.maxNits)
                        return I18n.tr("Compatible con %1 (hasta %2 nits). Niri todavía no usa HDR: por ahora se ve en SDR.").arg(f).arg(h.maxNits);
                    return I18n.tr("Compatible con %1. Niri todavía no usa HDR: por ahora se ve en SDR.").arg(f);
                }
                color: Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 22 : 15
                wrapMode: Text.Wrap
            }
        }

        Button {
            visible: !!root.output && Object.keys(root.output.saved).length > 0
            text: I18n.tr("Restablecer este monitor")
            icon: "restart_alt"
            onClicked: {
                setter.command = [Config.cactus, "display", "reset", root.output.name];
                setter.running = true;
            }
        }
    }

    Text {
        visible: root.outputs.length === 0
        text: I18n.tr("No se pudo consultar a Niri.")
        color: Theme.c.textDim
        font.family: Theme.fontBody
        font.pixelSize: Theme.pixel ? 22 : 15
    }
}
