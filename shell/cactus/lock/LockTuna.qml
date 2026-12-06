import QtQuick
import Quickshell.Services.Mpris
import qs.theme
import qs.config
import qs.common
import qs.tuna

// Abajo en el bloqueo: Tuna dormida (con la pantalla bloqueada solo
// contesta la hora, la batería y la música, y maneja la música) y, si algo
// suena, qué es. Nada de las notificaciones ni de lo que se le pidió antes.
Rectangle {
    id: root

    readonly property var player: Mpris.players.values.find(p => p.isPlaying) ?? null

    implicitWidth: 440
    implicitHeight: row.implicitHeight + 28
    radius: Theme.radius(28)
    color: Theme.pixel ? Theme.c.surface : Theme.mix(Theme.c.surface, Theme.c.bg, 0.25)
    border.width: Theme.border
    border.color: Theme.c.outline

    Row {
        id: row
        x: 18
        y: 14
        spacing: 16

        Item {
            width: face.width + 18
            height: face.height + 10
            anchors.verticalCenter: parent.verticalCenter

            TunaFace {
                id: face
                y: 10
                width: Theme.pixel ? 40 : 42
                mood: "sleep"
            }

            // Zzz.
            Repeater {
                model: 2

                delegate: Text {
                    id: z
                    required property int index
                    x: face.width - 6 + index * 10
                    y: 6 - index * 8
                    text: "z"
                    color: Theme.c.accent
                    font.family: Theme.pixel ? Theme.fontDisplay : Theme.fontBody
                    font.pixelSize: Theme.pixel ? 10 - index * 2 : 16 - index * 3
                    font.weight: Font.Bold

                    SequentialAnimation on opacity {
                        running: Config.animations && root.visible
                        loops: Animation.Infinite
                        PauseAnimation {
                            duration: z.index * 700
                        }
                        NumberAnimation {
                            from: 0
                            to: 1
                            duration: 600
                        }
                        NumberAnimation {
                            from: 1
                            to: 0
                            duration: 900
                        }
                        PauseAnimation {
                            duration: (1 - z.index) * 700
                        }
                    }
                }
            }
        }

        Column {
            width: root.width - face.width - 70
            anchors.verticalCenter: parent.verticalCenter
            spacing: 6

            Text {
                width: parent.width
                text: "Tuna duerme: con la pantalla bloqueada solo te dice la hora, la batería y qué suena, y maneja la música."
                color: Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 19 : 13
                lineHeight: Theme.pixel ? 0.95 : 1.2
                wrapMode: Text.Wrap
            }

            Row {
                visible: !!root.player
                spacing: 8

                Icon {
                    anchors.verticalCenter: parent.verticalCenter
                    name: "music_note"
                    size: 16
                    filled: true
                    color: Theme.c.accent2
                }

                Text {
                    anchors.verticalCenter: parent.verticalCenter
                    width: Math.min(implicitWidth, root.width - face.width - 94)
                    text: root.player ? (root.player.trackTitle || "Sin título") + (root.player.trackArtist ? " · " + root.player.trackArtist : "") : ""
                    color: Theme.c.text
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 19 : 13
                    font.weight: Font.Medium
                    elide: Text.ElideRight
                }
            }
        }
    }
}
