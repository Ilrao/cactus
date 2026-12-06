import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme
import qs.common

// Menú de energía: cinco botones grandes en el medio de la pantalla.
// Flechas o Tab para moverse, Enter para elegir, la letra subrayada como
// atajo, Esc o clic afuera para cerrar. Cerrar sesión, reiniciar y apagar
// piden un segundo Enter (o clic).
PanelWindow {
    id: win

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
    WlrLayershell.keyboardFocus: WlrKeyboardFocus.Exclusive
    WlrLayershell.namespace: "cactus-power"

    Reveal {
        id: reveal
        item: win.contentItem
        open: PowerState.open
        distance: 32
    }

    onVisibleChanged: if (visible)
        frame.forceActiveFocus()

    Connections {
        target: PowerState

        function onOpenChanged() {
            if (PowerState.open)
                frame.forceActiveFocus();
        }
    }

    readonly property var armedAction: PowerState.actions.find(a => a.id === PowerState.armed) ?? null

    Rectangle {
        anchors.fill: parent
        color: Theme.c.shadow
        opacity: (Theme.pixel ? 0.75 : 0.6) * Theme.frames(Math.min(1, reveal.value))

        MouseArea {
            anchors.fill: parent
            onClicked: PowerState.hide()
        }
    }

    Item {
        id: frame

        focus: true
        anchors.centerIn: parent
        anchors.verticalCenterOffset: reveal.shift
        width: column.implicitWidth
        height: column.implicitHeight
        opacity: reveal.opacity
        scale: reveal.scale

        Keys.onPressed: event => {
            const n = PowerState.actions.length;
            if (event.key === Qt.Key_Escape) {
                if (PowerState.armed !== "")
                    PowerState.armed = "";
                else
                    PowerState.hide();
            } else if (event.key === Qt.Key_Left || event.key === Qt.Key_Backtab || (event.key === Qt.Key_Tab && (event.modifiers & Qt.ShiftModifier))) {
                PowerState.selected = (PowerState.selected - 1 + n) % n;
                PowerState.armed = "";
            } else if (event.key === Qt.Key_Right || event.key === Qt.Key_Tab) {
                PowerState.selected = (PowerState.selected + 1) % n;
                PowerState.armed = "";
            } else if (event.key === Qt.Key_Return || event.key === Qt.Key_Enter || event.key === Qt.Key_Space) {
                PowerState.choose(PowerState.selected);
            } else {
                const i = PowerState.actions.findIndex(a => a.key === event.text.toUpperCase());
                if (i < 0)
                    return;
                PowerState.choose(i);
            }
            event.accepted = true;
        }

        Column {
            id: column
            spacing: Theme.pixel ? 28 : 32

            Text {
                anchors.horizontalCenter: parent.horizontalCenter
                text: Theme.hard ? I18n.tr("ENERGÍA") : I18n.tr("¿Qué querés hacer?")
                color: "#FFFFFF"
                font.family: Theme.fontDisplay
                font.pixelSize: Theme.pixel ? 18 : 30
                font.weight: Font.DemiBold
            }

            Row {
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: Theme.pixel ? 20 : 16

                Repeater {
                    model: PowerState.actions

                    Item {
                        id: tile

                        required property var modelData
                        required property int index
                        readonly property bool current: PowerState.selected === index
                        readonly property bool armed: PowerState.armed === modelData.id
                        readonly property bool danger: modelData.confirm

                        width: Theme.hard ? 132 : 140
                        height: Theme.hard ? 132 : 140

                        // Pixel Art: sombra dura.
                        Rectangle {
                            visible: Theme.hard
                            x: Theme.shadowOffset
                            y: Theme.shadowOffset
                            width: parent.width
                            height: parent.height
                            color: Theme.c.shadow
                        }

                        Rectangle {
                            id: face

                            anchors.fill: parent
                            // Material: la elegida se vuelve círculo; el resto, cuadrados redondeados.
                            radius: Theme.radius(tile.current ? width / 2 : 36)
                            color: tile.armed ? Theme.c.accent2 : (tile.current ? Theme.c.accent : Theme.c.surfaceHigh)
                            border.width: Theme.border
                            border.color: Theme.c.outline
                            scale: !Theme.hard && area.pressed ? 0.94 : 1

                            Behavior on radius {
                                NumberAnimation {
                                    duration: Theme.animMs
                                    easing.type: Easing.OutBack
                                }
                            }
                            Behavior on color {
                                ColorAnimation {
                                    duration: Theme.animMs / 2
                                }
                            }
                            Behavior on scale {
                                NumberAnimation {
                                    duration: Theme.animMs / 2
                                }
                            }

                            Column {
                                anchors.centerIn: parent
                                spacing: Theme.pixel ? 12 : 10

                                Icon {
                                    anchors.horizontalCenter: parent.horizontalCenter
                                    name: tile.modelData.icon
                                    size: 44
                                    filled: tile.current
                                    color: tile.current || tile.armed ? Theme.c.onAccent : Theme.c.text
                                }

                                Text {
                                    anchors.horizontalCenter: parent.horizontalCenter
                                    text: tile.armed ? I18n.tr("¿Seguro?") : tile.modelData.label
                                    color: tile.current || tile.armed ? Theme.c.onAccent : Theme.c.text
                                    font.family: Theme.fontBody
                                    font.pixelSize: Theme.pixel ? 20 : 15
                                    font.weight: Font.DemiBold
                                }
                            }
                        }

                        MouseArea {
                            id: area
                            anchors.fill: parent
                            hoverEnabled: true
                            cursorShape: Qt.PointingHandCursor
                            // Solo si el mouse se mueve (al abrirse debajo del mouse quieto, no).
                            onPositionChanged: if (PowerState.selected !== tile.index) {
                                PowerState.selected = tile.index;
                                PowerState.armed = "";
                            }
                            onClicked: PowerState.choose(tile.index)
                        }
                    }
                }
            }

            Text {
                anchors.horizontalCenter: parent.horizontalCenter
                text: win.armedAction ? I18n.tr("Enter o clic de nuevo para %1; Esc para cancelar.").arg(win.armedAction.label.toLowerCase()) : I18n.tr("Flechas para elegir, Enter para confirmar, Esc para cerrar. Atajos: B, S, C, R, A.")
                color: win.armedAction ? Theme.c.accent2 : "#D0FFFFFF"
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 20 : 14
            }
        }
    }
}
