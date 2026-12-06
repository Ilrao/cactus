import QtQuick
import qs.theme
import qs.common
import qs.tuna

// Tuna en el notch: escuchando (la onda sigue el volumen de la voz),
// pensando (qué pidió y qué está haciendo), hablando y la respuesta, con
// Deshacer si cambió algo como root. Lo alimenta TunaState.
Item {
    id: root

    readonly property string phase: TunaState.phase
    readonly property bool listening: root.phase === "listening"
    readonly property bool thinking: root.phase === "thinking"

    implicitWidth: Theme.pixel ? 520 : 470
    implicitHeight: column.implicitHeight + 6

    HoverHandler {
        onHoveredChanged: TunaState.hold = hovered
    }

    Column {
        id: column
        width: parent.width
        spacing: 12

        Row {
            width: parent.width
            spacing: 14

            TunaFace {
                id: face
                width: Theme.pixel ? 48 : 50
                anchors.verticalCenter: parent.verticalCenter
                mood: TunaState.mood
                level: TunaState.level
            }

            Column {
                width: parent.width - face.width - 14
                anchors.verticalCenter: parent.verticalCenter
                spacing: 4

                Text {
                    text: ({
                            listening: I18n.tr("Tuna te escucha"),
                            thinking: I18n.tr("Pensando"),
                            speaking: "Tuna",
                            answer: "Tuna",
                            error: I18n.tr("Tuna no pudo")
                        })[root.phase] ?? "Tuna"
                    color: root.phase === "error" ? Theme.c.accent2 : Theme.notchAccent
                    font.family: Theme.fontDisplay
                    font.pixelSize: Theme.pixel ? 10 : 12
                    font.weight: Font.DemiBold
                    font.letterSpacing: Theme.pixel ? 0 : 1
                    font.capitalization: Font.AllUppercase
                }

                // Lo que se escuchó (o la respuesta).
                Text {
                    width: parent.width
                    text: {
                        if (root.listening)
                            return TunaState.heard || I18n.tr("Hablá cuando quieras…");
                        if (root.thinking)
                            return TunaState.heard ? I18n.tr("«%1»").arg(TunaState.heard) : I18n.tr("Un segundo…");
                        return TunaState.text;
                    }
                    color: root.listening && !TunaState.heard ? Theme.notchFgDim : Theme.notchFg
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 22 : (root.listening || root.thinking ? 17 : 15)
                    lineHeight: Theme.pixel ? 0.95 : 1.15
                    wrapMode: Text.Wrap
                    maximumLineCount: root.listening || root.thinking ? 2 : 5
                    elide: Text.ElideRight
                }

                // Qué está haciendo.
                Row {
                    visible: root.thinking && TunaState.tool !== ""
                    spacing: 6

                    Icon {
                        anchors.verticalCenter: parent.verticalCenter
                        name: "bolt"
                        size: 15
                        filled: true
                        color: Theme.notchFgDim
                    }

                    Text {
                        anchors.verticalCenter: parent.verticalCenter
                        width: Math.min(implicitWidth, column.width - face.width - 40)
                        text: TunaState.tool
                        color: Theme.notchFgDim
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 18 : 12
                        elide: Text.ElideRight
                    }
                }
            }
        }

        // La onda de la voz.
        Row {
            id: wave
            visible: root.listening
            width: parent.width
            height: 36
            spacing: Theme.pixel ? 5 : 4

            readonly property int bars: Theme.pixel ? 20 : 28
            readonly property var shape: [0.45, 0.7, 1, 0.6, 0.9, 0.5, 0.8, 1, 0.55, 0.75, 0.4, 0.95, 0.65, 0.85]
            property int tick: 0

            Timer {
                interval: Theme.pixel ? 180 : 110
                repeat: true
                running: wave.visible
                onTriggered: wave.tick++
            }

            Repeater {
                model: wave.bars

                delegate: Rectangle {
                    required property int index
                    readonly property real wobble: 0.55 + 0.45 * Math.abs(Math.sin((index + 1) * 1.7 + wave.tick * 0.9))
                    readonly property real amount: 0.14 + 0.86 * Math.min(1, TunaState.level * 1.3) * wobble * wave.shape[index % wave.shape.length]
                    readonly property real full: Math.max(4, wave.height * amount)

                    anchors.bottom: parent.bottom
                    width: (wave.width - wave.spacing * (wave.bars - 1)) / wave.bars
                    height: Theme.pixel ? Math.ceil(full / 6) * 6 : full
                    radius: Theme.radius(2)
                    color: Theme.notchAccent

                    Behavior on height {
                        enabled: !Theme.pixel
                        NumberAnimation {
                            duration: 100
                        }
                    }
                }
            }
        }

        // Pensando: tres puntos.
        Row {
            visible: root.thinking
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: 8

            Repeater {
                model: 3

                delegate: Rectangle {
                    id: dot
                    required property int index
                    width: 8
                    height: 8
                    radius: Theme.radius(4)
                    color: Theme.notchAccent

                    SequentialAnimation on opacity {
                        running: root.thinking
                        loops: Animation.Infinite
                        PauseAnimation {
                            duration: dot.index * 160
                        }
                        NumberAnimation {
                            from: 0.25
                            to: 1
                            duration: 240
                        }
                        NumberAnimation {
                            from: 1
                            to: 0.25
                            duration: 240
                        }
                        PauseAnimation {
                            duration: (2 - dot.index) * 160
                        }
                    }
                }
            }
        }

        // La respuesta: Deshacer (si cambió algo como root) y Cerrar. Los
        // botones ocupan todo el ancho, como el de los paneles: uno solo va
        // de punta a punta y dos se reparten la fila.
        Text {
            visible: buttons.visible && TunaState.undo > 0
            width: parent.width
            text: I18n.tr("Hay un punto de restauración de antes")
            color: Theme.notchFgDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 18 : 12
        }

        Row {
            id: buttons
            visible: root.phase === "answer" || root.phase === "error"
            width: parent.width
            spacing: 8

            readonly property int count: undo.visible ? 2 : 1
            readonly property real each: (width - spacing * (count - 1)) / count

            NotchChip {
                id: undo
                visible: TunaState.undo > 0 || TunaState.undoing
                width: buttons.each
                implicitHeight: 40
                filled: true
                icon: "undo"
                text: TunaState.undoing ? I18n.tr("Deshaciendo…") : I18n.tr("Deshacer")
                enabled: !TunaState.undoing
                onClicked: TunaState.revert()
            }

            NotchChip {
                width: buttons.each
                implicitHeight: 40
                text: I18n.tr("Cerrar")
                onClicked: TunaState.dismiss()
            }
        }
    }
}
