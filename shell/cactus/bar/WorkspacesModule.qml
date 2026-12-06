import QtQuick
import Quickshell
import Quickshell.WindowManager
import qs.theme
import qs.config

// Escritorios de Niri (protocolo ext-workspace); clic para ir a uno.
// Píldoras: el activo se estira; Números: cada uno con el suyo; Puntos:
// todos iguales, el activo en color.
//
// Al cambiar de escritorio hay un efecto (Ajustes → Barra → Workspaces):
// Explosión (el nuevo revienta en chispas con una onda), Gelatina (el
// marcador se estira hasta el nuevo como un líquido y tiembla al llegar),
// Salto (el nuevo se agacha, salta y levanta polvo al caer), Portal (el
// viejo se va girando y el nuevo sale de un remolino) o Ninguno. En Pixel
// Art avanzan por cuadros; con las animaciones apagadas no hay ninguno.
BarModule {
    id: root

    readonly property string style: root.styleOverride || BarCatalog.moduleStyle("workspaces")
    readonly property string effect: Config.animations ? (BarCatalog.option("workspaces", "effect") ?? "explode") : "none"
    readonly property var sets: {
        const projection = WindowManager.screenProjection(root.screen);
        if (!projection)
            return [];
        return projection.windowsets.filter(w => w.shouldDisplay).sort((a, b) => (a.coordinates[0] ?? 0) - (b.coordinates[0] ?? 0));
    }
    readonly property int activeIndex: root.sets.findIndex(w => w.active)
    property int lastIndex: -1

    implicitWidth: row.implicitWidth
    implicitHeight: 24

    // Pixel Art: los efectos avanzan a saltos, como un sprite.
    function q(t) {
        return Theme.pixel ? Math.round(t * 6) / 6 : t;
    }

    function center(item) {
        return Qt.point(row.x + item.x + item.width / 2, row.y + item.y + item.height / 2);
    }

    // El efecto de pasar del escritorio from al to (Gelatina se mueve sola).
    function play(from, to) {
        const a = rep.itemAt(from), b = rep.itemAt(to);
        if (!b)
            return;
        const c = root.center(b);
        switch (root.effect) {
        case "explode":
            burst.fire(c.x, c.y, "out");
            b.pop();
            break;
        case "bounce":
            b.jump();
            break;
        case "portal":
            if (a && a !== b)
                a.vanish();
            burst.fire(c.x, c.y, "in");
            b.warp();
            break;
        }
    }

    onActiveIndexChanged: {
        const from = root.lastIndex, to = root.activeIndex;
        root.lastIndex = to;
        if (from >= 0 && to >= 0 && from !== to && root.effect !== "none" && root.effect !== "jelly")
            // Después de que la fila se acomode (el activo cambia de ancho).
            Qt.callLater(() => root.play(from, to));
    }

    // Al elegir un efecto en Ajustes, la barra lo muestra una vez.
    Connections {
        target: BarCatalog
        function onEffectDemoChanged() {
            if (root.activeIndex >= 0 && !root.styleOverride)
                root.play(root.activeIndex, root.activeIndex);
        }
    }

    // Gelatina: el marcador del activo es una gota aparte cuyos bordes
    // siguen al escritorio como resortes: el de adelante (hacia donde va)
    // es firme y tira, el de atrás es blando y llega después, así se estira
    // y tiembla al frenar. Se calcula cuadro a cuadro.
    Rectangle {
        id: blob

        readonly property Item target: root.activeIndex >= 0 && rep.count > root.activeIndex ? rep.itemAt(root.activeIndex) : null
        readonly property real tl: target ? row.x + target.x : 0
        readonly property real tr: target ? row.x + target.x + target.width : 0
        readonly property bool jelly: root.effect === "jelly"

        property real l: 0
        property real r: 0
        property real vl: 0
        property real vr: 0
        property bool placed: false

        function snap() {
            blob.l = blob.tl;
            blob.r = blob.tr;
            blob.vl = 0;
            blob.vr = 0;
        }

        onTlChanged: if (!blob.jelly || !blob.placed)
            snap()
        onTrChanged: if (!blob.jelly || !blob.placed)
            snap()
        onTargetChanged: if (blob.target && !blob.placed) {
            blob.snap();
            blob.placed = true;
        }

        Timer {
            interval: 16
            repeat: true
            running: blob.jelly && blob.placed && (Math.abs(blob.tl - blob.l) > 0.3 || Math.abs(blob.tr - blob.r) > 0.3 || Math.abs(blob.vl) > 0.05 || Math.abs(blob.vr) > 0.05)
            onTriggered: {
                // Va a la derecha si el destino está a la derecha de la gota.
                const right = (blob.tl + blob.tr) > (blob.l + blob.r);
                const firm = [0.2, 0.6], soft = [0.045, 0.8];
                const kl = right ? soft : firm, kr = right ? firm : soft;
                blob.vl = (blob.vl + (blob.tl - blob.l) * kl[0]) * kl[1];
                blob.vr = (blob.vr + (blob.tr - blob.r) * kr[0]) * kr[1];
                blob.l += blob.vl;
                blob.r += blob.vr;
                if (Math.abs(blob.tl - blob.l) < 0.3 && Math.abs(blob.vl) < 0.05 && Math.abs(blob.tr - blob.r) < 0.3 && Math.abs(blob.vr) < 0.05)
                    blob.snap();
            }
        }

        // Cuanto más estirada, más finita.
        readonly property real stretch: Math.max(0, Math.abs(r - l) - (tr - tl))
        readonly property real baseH: target ? target.height : 0

        visible: root.effect === "jelly" && target !== null
        readonly property real lo: Math.min(l, r)
        readonly property real span: Math.abs(r - l)
        x: Theme.pixel ? Math.round(lo / 3) * 3 : lo
        width: Theme.pixel ? Math.round(span / 3) * 3 : span
        height: baseH * Math.max(0.55, 1 - stretch / 70)
        y: row.y + (target ? target.y : 0) + (baseH - height) / 2
        radius: Theme.radius(height / 2)
        color: Theme.c.accent
        // Va por encima de las píldoras (pasa por delante de las que cruza).
        z: 1

        // En Números, el número del activo va en la gota.
        Text {
            visible: root.style === "numbers"
            anchors.centerIn: parent
            text: String(root.activeIndex + 1)
            color: Theme.c.onAccent
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 17 : 12
            font.weight: Font.DemiBold
        }
    }

    Row {
        id: row
        anchors.verticalCenter: parent.verticalCenter
        spacing: root.style === "numbers" ? 4 : 6

        Repeater {
            id: rep
            // Por cantidad y no por la lista: sets es un arreglo nuevo cada
            // vez que cambia algo, y con la lista de modelo se volverían a
            // crear todas las píldoras (y se cortarían los efectos).
            model: root.sets.length

            delegate: Rectangle {
                id: slot

                required property int index
                readonly property var modelData: root.sets[index] ?? null
                readonly property bool active: !!modelData && modelData.active

                // Lo que mueven los efectos.
                property real popScale: 1
                property real squash: 1
                property real jumpY: 0
                property real spin: 0

                function pop() {
                    popAnim.restart();
                }
                function jump() {
                    jumpAnim.restart();
                }
                function vanish() {
                    vanishAnim.restart();
                }
                function warp() {
                    warpAnim.restart();
                }

                anchors.verticalCenter: parent.verticalCenter
                width: root.style === "numbers" ? (active ? 26 : 20) : (root.style === "pills" && active && !Theme.pixel ? 24 : 9)
                height: root.style === "numbers" ? 20 : 9
                radius: Theme.radius(height / 2)
                // Con Gelatina el color del activo lo pone la gota.
                color: active ? (root.effect === "jelly" ? "transparent" : Theme.c.accent) : (modelData?.urgent ? Theme.c.accent2 : (root.style === "numbers" ? "transparent" : Theme.mix(root.fgDim, root.inNotch ? Theme.notch : Theme.c.surface, 0.35)))

                transform: [
                    Scale {
                        origin.x: slot.width / 2
                        origin.y: slot.height / 2
                        xScale: root.q(slot.popScale * slot.squash)
                        yScale: root.q(slot.popScale / slot.squash)
                    },
                    Rotation {
                        origin.x: slot.width / 2
                        origin.y: slot.height / 2
                        angle: Theme.pixel ? Math.round(slot.spin / 45) * 45 : slot.spin
                    },
                    Translate {
                        y: Theme.pixel ? Math.round(slot.jumpY / 2) * 2 : slot.jumpY
                    }
                ]

                Behavior on width {
                    NumberAnimation {
                        duration: Theme.animMs
                        easing.type: Easing.OutBack
                    }
                }

                // Explosión: se infla de golpe y vuelve rebotando.
                SequentialAnimation {
                    id: popAnim
                    NumberAnimation {
                        target: slot
                        property: "popScale"
                        to: 1.8
                        duration: 90
                        easing.type: Easing.OutQuad
                    }
                    NumberAnimation {
                        target: slot
                        property: "popScale"
                        to: 1
                        duration: 520
                        easing.type: Easing.OutElastic
                        easing.amplitude: 1.2
                        easing.period: 0.35
                    }
                }

                // Salto: se agacha, sube, cae aplastándose y levanta polvo.
                SequentialAnimation {
                    id: jumpAnim
                    NumberAnimation {
                        target: slot
                        property: "squash"
                        to: 1.45
                        duration: 90
                        easing.type: Easing.OutQuad
                    }
                    ParallelAnimation {
                        NumberAnimation {
                            target: slot
                            property: "jumpY"
                            to: -11
                            duration: 170
                            easing.type: Easing.OutQuad
                        }
                        NumberAnimation {
                            target: slot
                            property: "squash"
                            to: 0.75
                            duration: 170
                        }
                    }
                    ParallelAnimation {
                        NumberAnimation {
                            target: slot
                            property: "jumpY"
                            to: 0
                            duration: 150
                            easing.type: Easing.InQuad
                        }
                        NumberAnimation {
                            target: slot
                            property: "squash"
                            to: 0.85
                            duration: 150
                        }
                    }
                    ScriptAction {
                        script: {
                            const c = root.center(slot);
                            burst.fire(c.x, c.y + slot.height / 2, "dust");
                        }
                    }
                    NumberAnimation {
                        target: slot
                        property: "squash"
                        to: 1.6
                        duration: 60
                    }
                    NumberAnimation {
                        target: slot
                        property: "squash"
                        to: 1
                        duration: 420
                        easing.type: Easing.OutElastic
                        easing.amplitude: 1
                        easing.period: 0.4
                    }
                }

                // Portal: el que se va gira y se achica hasta desaparecer…
                SequentialAnimation {
                    id: vanishAnim
                    ParallelAnimation {
                        NumberAnimation {
                            target: slot
                            property: "spin"
                            from: 0
                            to: -360
                            duration: 260
                            easing.type: Easing.InCubic
                        }
                        NumberAnimation {
                            target: slot
                            property: "popScale"
                            to: 0.05
                            duration: 260
                            easing.type: Easing.InBack
                        }
                    }
                    PropertyAction {
                        target: slot
                        property: "spin"
                        value: 0
                    }
                    NumberAnimation {
                        target: slot
                        property: "popScale"
                        to: 1
                        duration: 220
                        easing.type: Easing.OutBack
                    }
                }

                // …y el nuevo sale del remolino.
                SequentialAnimation {
                    id: warpAnim
                    PropertyAction {
                        target: slot
                        property: "popScale"
                        value: 0
                    }
                    PropertyAction {
                        target: slot
                        property: "spin"
                        value: 360
                    }
                    PauseAnimation {
                        duration: 140
                    }
                    ParallelAnimation {
                        NumberAnimation {
                            target: slot
                            property: "spin"
                            to: 0
                            duration: 480
                            easing.type: Easing.OutCubic
                        }
                        NumberAnimation {
                            target: slot
                            property: "popScale"
                            to: 1
                            duration: 480
                            easing.type: Easing.OutBack
                            easing.overshoot: 3
                        }
                    }
                }

                Text {
                    visible: root.style === "numbers"
                    anchors.centerIn: parent
                    text: String(slot.index + 1)
                    color: slot.active ? Theme.c.onAccent : root.fgDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 17 : 12
                    font.weight: Font.DemiBold
                }

                MouseArea {
                    anchors.fill: parent
                    anchors.margins: -4
                    cursorShape: Qt.PointingHandCursor
                    onClicked: if (slot.modelData?.canActivate)
                        slot.modelData.activate()
                }
            }
        }
    }

    // Las partículas: "out" (chispas y una onda que se abre), "in" (un
    // remolino que se cierra) o "dust" (polvo a los costados).
    Item {
        id: burst

        property real cx
        property real cy
        property string mode: "out"
        property real p: 1

        visible: p < 1
        z: 2

        function fire(x, y, mode) {
            burst.cx = x;
            burst.cy = y;
            burst.mode = mode;
            burstAnim.restart();
        }

        NumberAnimation {
            id: burstAnim
            target: burst
            property: "p"
            from: 0
            to: 1
            duration: burst.mode === "dust" ? 420 : 620
            easing.type: burst.mode === "in" ? Easing.InOutCubic : Easing.OutCubic
        }

        // La onda (o el remolino).
        Rectangle {
            visible: burst.mode !== "dust"
            readonly property real t: root.q(burst.p)
            readonly property real d: burst.mode === "in" ? 40 * (1 - t) : 6 + 34 * t
            x: burst.cx - d / 2
            y: burst.cy - d / 2
            width: d
            height: d
            radius: Theme.radius(d / 2)
            color: "transparent"
            border.width: Theme.pixel ? 3 : 2
            border.color: burst.mode === "in" ? Theme.c.accent2 : Theme.c.accent
            opacity: burst.mode === "in" ? t : 1 - t
            rotation: burst.mode === "in" ? 180 * t : 0
        }

        Repeater {
            model: 12

            delegate: Rectangle {
                required property int index
                readonly property real t: root.q(burst.p)
                readonly property bool dust: burst.mode === "dust"
                // En el remolino, las chispas giran mientras se acercan.
                readonly property real angle: dust ? (index % 2 ? 0.25 : Math.PI - 0.25) - (index % 4 < 2 ? 0 : 0.35) * (index % 2 ? 1 : -1) : index / 12 * 2 * Math.PI + (index % 2) * 0.3 + (burst.mode === "in" ? t * Math.PI : 0)
                readonly property real reach: dust ? 6 + (index % 3) * 4 : (index % 3 === 0 ? 24 : 16)
                readonly property real dist: burst.mode === "in" ? reach * (1 - t) : reach * t
                readonly property real size: (dust ? 3 : (index % 2 ? 4 : 3)) * (burst.mode === "in" ? 0.6 + 0.4 * (1 - t) : 1 - 0.5 * t)

                visible: !dust || index < 8
                x: Math.round(burst.cx + Math.cos(angle) * dist - size / 2)
                y: Math.round(burst.cy + Math.sin(angle) * dist * (dust ? 1 : 0.65) - size / 2 - (dust ? 3 * t : 0))
                width: size
                height: size
                radius: Theme.radius(size / 2)
                color: dust ? root.fgDim : [Theme.c.accent, Theme.c.accent2, root.fg][index % 3]
                opacity: burst.mode === "in" ? Math.min(1, t * 2) * (1 - t * 0.5) : 1 - t
            }
        }
    }
}
