import QtQuick
import qs.theme
import qs.common
import qs.polkit

// La instalación de un paquete dentro del launcher, sin terminal: qué se
// instala, el avance y, cuando polkit pide la contraseña, el formulario
// ahí mismo (AuthForm). Mientras espera la autorización se puede cancelar;
// una vez que pacman empezó, no (cortarlo dejaría el sistema a medias).
Rectangle {
    id: job

    readonly property bool active: Packages.phase !== ""
    readonly property bool asking: Packages.busy && PolkitState.pending && PolkitState.inLauncher
    readonly property bool waiting: Packages.busy && Packages.percent <= 0
    readonly property bool done: Packages.phase === "done"
    readonly property bool failed: Packages.phase === "error"

    visible: active
    height: active ? column.implicitHeight + 28 : 0
    radius: Theme.radius(24)
    color: Theme.pixel ? Theme.c.bg : Theme.c.surfaceHigh
    border.width: Theme.pixel ? Theme.border : 0
    border.color: Theme.c.outline

    // Cuando polkit pide la contraseña, el campo toma el foco.
    onAskingChanged: if (asking)
        Qt.callLater(form.focusInput)

    function cancel() {
        if (job.asking)
            form.cancel(); // pkexec termina y Packages lo toma como cancelado
        else
            Packages.cancel();
    }

    Column {
        id: column

        x: 14
        y: 14
        width: parent.width - 28
        spacing: 12

        Item {
            width: parent.width
            height: 40

            Rectangle {
                id: badge
                width: 40
                height: 40
                radius: Theme.radius(12)
                color: job.done ? Theme.c.accentContainer : Theme.c.surfaceHighest

                Icon {
                    anchors.centerIn: parent
                    name: job.done ? "check" : job.failed ? "error" : "package_2"
                    size: 22
                    color: job.done ? Theme.c.onAccentContainer : job.failed ? Theme.c.accent2 : Theme.c.accent
                }
            }

            Column {
                anchors.left: badge.right
                anchors.leftMargin: 12
                anchors.right: close.left
                anchors.rightMargin: 12
                anchors.verticalCenter: parent.verticalCenter
                spacing: 2

                Text {
                    width: parent.width
                    elide: Text.ElideRight
                    text: job.done ? Packages.job + " instalado" : job.failed ? "No se pudo instalar " + Packages.job : "Instalando " + Packages.job
                    color: Theme.c.text
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 22 : 15
                    font.weight: Font.DemiBold
                }

                Text {
                    width: parent.width
                    elide: Text.ElideRight
                    text: job.done ? "Listo. Ya podés abrirlo desde Aplicaciones." : job.failed ? Packages.message : job.asking ? "Ingresá tu contraseña para continuar" : job.waiting ? "Esperando autorización…" : Packages.label + " · " + Math.round(Packages.percent) + "%"
                    color: job.failed ? Theme.c.accent2 : Theme.c.textDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 18 : 13
                }
            }

            // Cancelar (solo antes de que empiece pacman) o cerrar el aviso.
            Text {
                id: close
                visible: job.waiting || !Packages.busy
                anchors.right: parent.right
                anchors.verticalCenter: parent.verticalCenter
                text: Packages.busy ? "Cancelar" : "Cerrar"
                color: Theme.c.accent
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 18 : 14
                font.weight: Font.DemiBold

                MouseArea {
                    anchors.fill: parent
                    anchors.margins: -8
                    cursorShape: Qt.PointingHandCursor
                    onClicked: Packages.busy ? job.cancel() : Packages.dismiss()
                }
            }
        }

        // Avance: mientras espera la autorización no se sabe cuánto falta.
        Rectangle {
            id: track
            width: parent.width
            height: Theme.pixel ? 8 : 6
            radius: Theme.radius(3)
            color: Theme.pixel ? Theme.c.surfaceHigh : Theme.c.surfaceHighest
            clip: true

            Rectangle {
                visible: !job.waiting
                width: parent.width * Math.min(1, Packages.percent / 100)
                height: parent.height
                radius: parent.radius
                color: job.failed ? Theme.c.accent2 : Theme.c.accent

                Behavior on width {
                    NumberAnimation {
                        duration: Theme.animMs
                    }
                }
            }

            Rectangle {
                id: sweep
                visible: job.waiting
                width: parent.width * 0.3
                height: parent.height
                radius: parent.radius
                color: Theme.c.accent

                NumberAnimation on x {
                    running: job.waiting && Theme.animMs > 0
                    loops: Animation.Infinite
                    from: -track.width * 0.3
                    to: track.width
                    duration: 1400
                }
            }
        }

        // La contraseña, ahí mismo.
        Rectangle {
            visible: job.asking
            width: parent.width
            height: visible ? form.implicitHeight + 28 : 0
            radius: Theme.radius(20)
            color: Theme.c.surface
            border.width: Theme.pixel ? 2 : 0
            border.color: Theme.c.outline

            AuthForm {
                id: form
                x: 14
                y: 14
                width: parent.width - 28
                detail: "Para instalar " + Packages.job + " como administrador"
            }
        }

        // Las últimas líneas de pacman.
        Column {
            visible: Packages.busy && !job.waiting && Packages.log.length > 0
            width: parent.width
            spacing: 2

            Repeater {
                model: Packages.log.slice(-3)

                Text {
                    required property string modelData
                    width: parent.width
                    elide: Text.ElideRight
                    text: modelData
                    color: Theme.c.textDim
                    font.family: "monospace"
                    font.pixelSize: Theme.pixel ? 14 : 11
                }
            }
        }
    }
}
