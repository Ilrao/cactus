import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme
import qs.common

// El selector de capturas, uno por pantalla: oscurece todo menos lo que se
// va a capturar y, en la pantalla donde está el mouse, muestra la barra con
// Captura o Grabar, Región, Ventana o Pantalla, el destino (Archivo,
// Portapapeles o Ambos), el temporizador, el audio o el puntero y el botón
// de capturar. Región: arrastrar dibuja (y adentro mueve); Ventana: la que
// está bajo el mouse; Pantalla: esta. Enter captura, C copia, S guarda,
// Tab cambia de modo y Esc cierra.
PanelWindow {
    id: win

    required property var modelData
    screen: modelData

    readonly property string name: modelData?.name ?? ""
    readonly property real sx: modelData?.x ?? 0
    readonly property real sy: modelData?.y ?? 0
    // La barra va en la pantalla del mouse (o la enfocada al abrir).
    readonly property bool main: CaptureState.screenName === "" ? Quickshell.screens[0]?.name === win.name : CaptureState.screenName === win.name

    visible: reveal.active
    anchors {
        top: true
        bottom: true
        left: true
        right: true
    }
    exclusionMode: ExclusionMode.Ignore
    focusable: true
    color: "transparent"
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.keyboardFocus: win.main ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None
    WlrLayershell.namespace: "cactus-capture"

    Reveal {
        id: reveal
        item: win.contentItem
        open: CaptureState.open
        distance: 24
    }

    onVisibleChanged: if (visible)
        keys.forceActiveFocus()

    // Lo que se va a capturar, en coordenadas de esta pantalla (o null si
    // está en otra).
    readonly property rect hole: {
        const t = CaptureState.target;
        if (!t)
            return Qt.rect(0, 0, 0, 0);
        if (CaptureState.area === "region" && CaptureState.selScreen !== win.name)
            return Qt.rect(0, 0, 0, 0);
        if (CaptureState.area === "screen" && t.output !== win.name)
            return Qt.rect(0, 0, 0, 0);
        if (CaptureState.area === "window" && t.screen !== win.name)
            return Qt.rect(0, 0, 0, 0);
        return Qt.rect(t.rect.x - win.sx, t.rect.y - win.sy, t.rect.width, t.rect.height);
    }
    readonly property bool hasHole: hole.width > 0 && hole.height > 0
    readonly property bool wholeScreen: CaptureState.area === "screen" && hasHole

    // Oscuro alrededor del hueco: cuatro rectángulos.
    Item {
        anchors.fill: parent
        opacity: reveal.opacity

        readonly property color shade: Theme.mix(Theme.c.shadow, Theme.c.bg, 0.2)
        readonly property real alpha: Theme.pixel ? 0.7 : 0.55

        Rectangle {
            visible: !win.hasHole || win.wholeScreen
            anchors.fill: parent
            color: parent.shade
            opacity: win.wholeScreen ? 0.12 : parent.alpha
        }
        Rectangle {
            visible: win.hasHole && !win.wholeScreen
            x: 0
            y: 0
            width: parent.width
            height: Math.max(0, win.hole.y)
            color: parent.shade
            opacity: parent.alpha
        }
        Rectangle {
            visible: win.hasHole && !win.wholeScreen
            x: 0
            y: win.hole.y + win.hole.height
            width: parent.width
            height: Math.max(0, parent.height - y)
            color: parent.shade
            opacity: parent.alpha
        }
        Rectangle {
            visible: win.hasHole && !win.wholeScreen
            x: 0
            y: win.hole.y
            width: Math.max(0, win.hole.x)
            height: win.hole.height
            color: parent.shade
            opacity: parent.alpha
        }
        Rectangle {
            visible: win.hasHole && !win.wholeScreen
            x: win.hole.x + win.hole.width
            y: win.hole.y
            width: Math.max(0, parent.width - x)
            height: win.hole.height
            color: parent.shade
            opacity: parent.alpha
        }
    }

    Item {
        id: keys
        anchors.fill: parent
        focus: true

        Keys.onPressed: event => {
            if (event.key === Qt.Key_Escape) {
                CaptureState.hide();
            } else if (event.key === Qt.Key_Return || event.key === Qt.Key_Enter) {
                CaptureState.fire("");
            } else if (event.key === Qt.Key_Tab || event.key === Qt.Key_Backtab) {
                const ids = CaptureState.areas.map(a => a.id);
                const step = event.key === Qt.Key_Backtab ? ids.length - 1 : 1;
                CaptureState.area = ids[(ids.indexOf(CaptureState.area) + step) % ids.length];
            } else if (event.key === Qt.Key_C && CaptureState.kind === "photo") {
                CaptureState.fire("clipboard");
            } else if (event.key === Qt.Key_S) {
                CaptureState.fire("file");
            } else {
                return;
            }
            event.accepted = true;
        }

        // Elegir: dibujar una región, mover la elegida, o tocar una ventana o la pantalla.
        MouseArea {
            id: picker
            anchors.fill: parent
            hoverEnabled: true
            cursorShape: CaptureState.area === "region" ? (picker.inside ? Qt.SizeAllCursor : Qt.CrossCursor) : Qt.PointingHandCursor

            property point start
            property rect startSel
            property bool moving: false
            property bool dragged: false
            readonly property bool inside: CaptureState.area === "region" && win.hasHole && picker.mouseX >= win.hole.x && picker.mouseX <= win.hole.x + win.hole.width && picker.mouseY >= win.hole.y && picker.mouseY <= win.hole.y + win.hole.height

            function track(x, y) {
                CaptureState.screenName = win.name;
                if (CaptureState.area === "screen")
                    CaptureState.hoverScreen = win.modelData;
                else if (CaptureState.area === "window") {
                    const gx = win.sx + x, gy = win.sy + y;
                    CaptureState.hoverWindow = CaptureState.windows.find(w => gx >= w.x && gx <= w.x + w.width && gy >= w.y && gy <= w.y + w.height) ?? null;
                }
            }

            onPositionChanged: mouse => {
                track(mouse.x, mouse.y);
                if (!pressed || CaptureState.area !== "region")
                    return;
                dragged = true;
                if (moving) {
                    const r = startSel;
                    const nx = Math.max(0, Math.min(win.width - r.width, r.x + mouse.x - start.x));
                    const ny = Math.max(0, Math.min(win.height - r.height, r.y + mouse.y - start.y));
                    CaptureState.select(win.name, Qt.rect(nx, ny, r.width, r.height));
                } else {
                    const x = Math.max(0, Math.min(mouse.x, win.width)), y = Math.max(0, Math.min(mouse.y, win.height));
                    CaptureState.select(win.name, Qt.rect(Math.min(start.x, x), Math.min(start.y, y), Math.abs(x - start.x), Math.abs(y - start.y)));
                }
            }
            onPressed: mouse => {
                track(mouse.x, mouse.y);
                start = Qt.point(mouse.x, mouse.y);
                startSel = CaptureState.selection;
                moving = inside;
                dragged = false;
            }
            onClicked: mouse => {
                if (CaptureState.area !== "region")
                    CaptureState.fire("");
            }
            onDoubleClicked: mouse => {
                if (CaptureState.area === "region" && inside)
                    CaptureState.fire("");
            }
        }
    }

    // El borde de lo elegido, con manijas en las esquinas (región) y su tamaño.
    Item {
        visible: win.hasHole
        x: win.hole.x
        y: win.hole.y
        width: win.hole.width
        height: win.hole.height
        opacity: reveal.opacity

        Rectangle {
            anchors.fill: parent
            anchors.margins: win.wholeScreen ? 6 : -2
            color: "transparent"
            radius: win.wholeScreen ? Theme.radius(12) : (CaptureState.area === "window" ? Theme.radius(16) : 0)
            border.width: win.wholeScreen || CaptureState.area === "window" ? 3 : 2
            border.color: Theme.c.accent
        }

        Repeater {
            model: CaptureState.area === "region" ? [[0, 0], [1, 0], [0, 1], [1, 1]] : []

            delegate: Rectangle {
                required property var modelData
                x: modelData[0] * parent.width - width / 2
                y: modelData[1] * parent.height - height / 2
                width: 12
                height: 12
                radius: Theme.radius(6)
                color: Theme.c.accent
                border.width: Theme.hard ? 2 : 0
                border.color: Theme.c.outline
            }
        }

        Rectangle {
            id: tag
            x: win.wholeScreen ? (parent.width - width) / 2 : 0
            y: win.wholeScreen ? 60 : (win.hole.y > height + 12 ? -height - 10 : 10)
            width: tagRow.implicitWidth + 24
            height: 30
            radius: Theme.radius(15)
            color: Theme.c.accentContainer
            border.width: Theme.border > 0 ? 2 : 0
            border.color: Theme.c.outline

            Row {
                id: tagRow
                anchors.centerIn: parent
                spacing: 6

                Icon {
                    anchors.verticalCenter: parent.verticalCenter
                    name: CaptureState.areas.find(a => a.id === CaptureState.area)?.icon ?? "crop_free"
                    size: 16
                    color: Theme.c.onAccentContainer
                }

                Text {
                    anchors.verticalCenter: parent.verticalCenter
                    text: CaptureState.target?.label ?? ""
                    color: Theme.c.onAccentContainer
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 18 : 13
                    font.weight: Font.DemiBold
                    elide: Text.ElideRight
                    width: Math.min(implicitWidth, 420)
                }
            }
        }
    }

    // Lo que se pide hacer cuando todavía no hay nada elegido.
    Text {
        visible: win.main && !CaptureState.target
        anchors.centerIn: parent
        opacity: reveal.opacity
        text: CaptureState.area === "window" ? (CaptureState.windows.length === 0 ? I18n.tr("No hay ventanas a la vista") : I18n.tr("Elegí una ventana")) : I18n.tr("Arrastrá para elegir una región")
        color: Theme.c.text
        font.family: Theme.fontDisplay
        font.pixelSize: Theme.pixel ? 16 : 24
        font.weight: Font.DemiBold
    }

    // La barra de opciones.
    Column {
        visible: win.main
        anchors.horizontalCenter: parent.horizontalCenter
        anchors.bottom: parent.bottom
        anchors.bottomMargin: 40 - reveal.shift
        opacity: reveal.opacity
        scale: reveal.scale
        spacing: 10

        Item {
            anchors.horizontalCenter: parent.horizontalCenter
            width: bar.implicitWidth + 16
            height: bar.implicitHeight + 16

            Rectangle {
                visible: Theme.hard
                x: Theme.shadowOffset
                y: Theme.shadowOffset
                width: parent.width
                height: parent.height
                color: Theme.c.shadow
            }

            Rectangle {
                anchors.fill: parent
                radius: Theme.radius(height / 2)
                color: Theme.c.surface
                border.width: Theme.hard ? Theme.border : 1
                border.color: Theme.hard ? Theme.c.outline : Theme.c.surfaceHighest
            }

            // Que un clic en la barra no dibuje una región.
            MouseArea {
                anchors.fill: parent
                hoverEnabled: true
            }

            Row {
                id: bar
                anchors.centerIn: parent
                spacing: 8

                Rectangle {
                    anchors.verticalCenter: parent.verticalCenter
                    width: kinds.implicitWidth + 4
                    height: kinds.implicitHeight + 4
                    radius: Theme.radius(height / 2)
                    color: Theme.c.surfaceHigh

                    Row {
                        id: kinds
                        anchors.centerIn: parent
                        spacing: 2

                        CaptureChip {
                            icon: "photo_camera"
                            label: I18n.tr("Captura")
                            active: CaptureState.kind === "photo"
                            onClicked: CaptureState.kind = "photo"
                        }
                        CaptureChip {
                            icon: "videocam"
                            label: I18n.tr("Grabar")
                            active: CaptureState.kind === "video"
                            onClicked: CaptureState.kind = "video"
                        }
                    }
                }

                Rectangle {
                    anchors.verticalCenter: parent.verticalCenter
                    width: 1
                    height: 28
                    color: Theme.c.surfaceHighest
                }

                Repeater {
                    model: CaptureState.areas

                    delegate: CaptureChip {
                        required property var modelData
                        anchors.verticalCenter: parent.verticalCenter
                        icon: modelData.icon
                        label: modelData.label
                        active: CaptureState.area === modelData.id
                        onClicked: CaptureState.area = modelData.id
                    }
                }

                Rectangle {
                    anchors.verticalCenter: parent.verticalCenter
                    width: 1
                    height: 28
                    color: Theme.c.surfaceHighest
                }

                Repeater {
                    // Una grabación no se puede copiar sola: se guarda y, con
                    // portapapeles, también se copia el archivo.
                    model: CaptureState.kind === "video" ? CaptureState.actions.filter(a => a.id !== "clipboard") : CaptureState.actions

                    delegate: CaptureChip {
                        required property var modelData
                        anchors.verticalCenter: parent.verticalCenter
                        icon: modelData.icon
                        label: modelData.label
                        active: CaptureState.action === modelData.id || (CaptureState.kind === "video" && CaptureState.action === "clipboard" && modelData.id === "both")
                        onClicked: CaptureState.action = modelData.id
                    }
                }

                Rectangle {
                    anchors.verticalCenter: parent.verticalCenter
                    width: 1
                    height: 28
                    color: Theme.c.surfaceHighest
                }

                CaptureChip {
                    anchors.verticalCenter: parent.verticalCenter
                    icon: "timer"
                    label: CaptureState.delay > 0 ? CaptureState.delay + " s" : I18n.tr("Ya")
                    hint: I18n.tr("Temporizador")
                    active: CaptureState.delay > 0
                    onClicked: CaptureState.cycleDelay()
                }

                CaptureChip {
                    visible: CaptureState.kind === "video"
                    anchors.verticalCenter: parent.verticalCenter
                    icon: CaptureState.audioMode.icon
                    label: ""
                    hint: CaptureState.audioMode.label
                    active: CaptureState.audio !== "none"
                    onClicked: CaptureState.cycleAudio()
                }

                CaptureChip {
                    visible: CaptureState.kind === "photo"
                    anchors.verticalCenter: parent.verticalCenter
                    icon: "arrow_selector_tool"
                    label: ""
                    hint: I18n.tr("Mostrar el puntero")
                    active: CaptureState.cursor
                    onClicked: CaptureState.cursor = !CaptureState.cursor
                }

                // Capturar o grabar.
                Item {
                    id: go
                    anchors.verticalCenter: parent.verticalCenter
                    width: goRow.implicitWidth + 40
                    height: Theme.hard ? 44 : 48
                    opacity: CaptureState.target ? 1 : 0.45

                    readonly property bool video: CaptureState.kind === "video"
                    Accessible.role: Accessible.Button
                    Accessible.name: goLabel.text

                    Rectangle {
                        visible: Theme.hard
                        x: 4
                        y: 4
                        width: parent.width
                        height: parent.height
                        color: Theme.c.shadow
                    }

                    Rectangle {
                        anchors.fill: parent
                        radius: Theme.radius(height / 2)
                        color: go.video ? Theme.c.accent2 : Theme.c.accent
                        border.width: Theme.border
                        border.color: Theme.c.outline
                        scale: !Theme.hard && goArea.pressed ? 0.95 : 1
                    }

                    Row {
                        id: goRow
                        anchors.centerIn: parent
                        spacing: 8

                        Icon {
                            anchors.verticalCenter: parent.verticalCenter
                            name: go.video ? "radio_button_checked" : "photo_camera"
                            size: 20
                            filled: true
                            color: Theme.c.onAccent
                        }

                        Text {
                            id: goLabel
                            anchors.verticalCenter: parent.verticalCenter
                            text: go.video ? I18n.tr("Grabar") : I18n.tr("Capturar")
                            color: Theme.c.onAccent
                            font.family: Theme.fontBody
                            font.pixelSize: Theme.pixel ? 18 : 14
                            font.weight: Font.DemiBold
                        }
                    }

                    MouseArea {
                        id: goArea
                        anchors.fill: parent
                        cursorShape: Qt.PointingHandCursor
                        onClicked: CaptureState.fire("")
                    }
                }
            }
        }

        Row {
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: 18

            Repeater {
                model: [["Enter", CaptureState.kind === "video" ? I18n.tr("grabar") : I18n.tr("capturar")], ["Tab", I18n.tr("región, ventana o pantalla")], CaptureState.kind === "video" ? ["S", I18n.tr("solo guardar")] : ["C", I18n.tr("copiar · S guardar")], ["Esc", I18n.tr("cancelar")]]

                delegate: Text {
                    required property var modelData
                    text: "<b>" + modelData[0] + "</b> " + modelData[1]
                    textFormat: Text.StyledText
                    color: Theme.c.textDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 17 : 12
                    style: Text.Outline
                    styleColor: Theme.mix(Theme.c.shadow, Theme.c.bg, 0.5)
                }
            }
        }
    }
}
