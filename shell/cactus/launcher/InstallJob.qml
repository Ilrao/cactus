import QtQuick
import qs.theme
import qs.config
import qs.common
import qs.polkit

// La instalación de un paquete dentro del launcher, sin terminal, como en
// el diseño: la tarjeta crece al aparecer; arriba el paquete, qué está
// pasando y Cancelar (o Listo al terminar); una barra de carga que va y
// viene mientras espera la autorización y después el avance; cuando polkit
// pide la contraseña, el formulario ahí mismo (AuthForm); y el registro de
// pacman (las últimas líneas, en español), que queda al terminar.
// Mientras espera la autorización se puede cancelar; una vez que pacman
// empezó, no (cortarlo dejaría el sistema a medias).
Rectangle {
    id: job

    readonly property bool active: Packages.phase !== ""
    readonly property bool asking: Packages.busy && PolkitState.pending && PolkitState.inLauncher
    readonly property bool waiting: Packages.busy && Packages.percent <= 0
    readonly property bool done: Packages.phase === "done"
    readonly property bool failed: Packages.phase === "error"
    readonly property bool installing: Packages.busy && !job.waiting
    readonly property bool showLog: (job.installing || job.done || job.failed) && Packages.log.length > 0

    // Crece al aparecer (y cuando suma la contraseña o el registro).
    readonly property real wanted: job.active ? column.implicitHeight + 32 : 0
    height: job.wanted
    Behavior on height {
        NumberAnimation {
            duration: Config.animations ? 380 : 0
            easing.type: Easing.BezierSpline
            easing.bezierCurve: [0.2, 0, 0, 1, 1, 1]
        }
    }
    visible: job.height > 0.5
    opacity: job.active ? 1 : 0
    Behavior on opacity {
        NumberAnimation {
            duration: Config.animations ? 240 : 0
        }
    }
    clip: true

    radius: Theme.radius(20)
    color: Theme.hard ? Theme.c.bg : Theme.mix(Theme.c.surface, Theme.c.bg, 0.55)
    border.width: Theme.hard ? Theme.border : 0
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

        x: 16
        y: 16
        width: parent.width - 32
        spacing: 12

        // El paquete, qué está pasando y el botón.
        Item {
            width: parent.width
            height: 40

            Rectangle {
                id: badge
                width: 40
                height: 40
                radius: Theme.radius(14)
                color: job.done ? Theme.c.accentContainer : Theme.c.surfaceHighest
                border.width: Theme.hard ? 2 : 0
                border.color: Theme.c.outline

                Icon {
                    anchors.centerIn: parent
                    name: job.done ? "check" : job.failed ? "error" : "package_2"
                    size: 20
                    color: job.done ? Theme.c.onAccentContainer : job.failed ? Theme.c.accent2 : Theme.c.accent
                }
            }

            Column {
                anchors.left: badge.right
                anchors.leftMargin: 12
                anchors.right: action.left
                anchors.rightMargin: 12
                anchors.verticalCenter: parent.verticalCenter
                spacing: 2

                Text {
                    width: parent.width
                    elide: Text.ElideRight
                    text: job.done ? I18n.tr("%1 instalado").arg(Packages.job) : job.failed ? I18n.tr("No se pudo instalar %1").arg(Packages.job) : I18n.tr("Instalando %1").arg(Packages.job)
                    color: Theme.c.text
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 22 : 15
                    font.weight: Font.DemiBold
                }

                Text {
                    width: parent.width
                    elide: Text.ElideRight
                    text: {
                        if (job.done)
                            return I18n.tr("Listo. Ya podés abrirlo desde Aplicaciones.");
                        if (job.failed)
                            return Packages.message;
                        if (job.asking)
                            return I18n.tr("Ingresá tu contraseña para continuar");
                        if (job.waiting)
                            return I18n.tr("Esperando autorización…");
                        return (Packages.label || I18n.tr("Descargando e instalando")) + " · " + Math.round(Packages.percent) + "%";
                    }
                    color: job.failed ? Theme.c.accent2 : Theme.c.textDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 18 : 13
                }
            }

            // Cancelar (solo antes de que empiece pacman), Listo al terminar
            // o Cerrar si falló.
            Rectangle {
                id: action
                visible: job.waiting || !Packages.busy
                anchors.right: parent.right
                anchors.verticalCenter: parent.verticalCenter
                width: actionText.implicitWidth + 28
                height: 36
                radius: Theme.radius(18)
                color: job.done ? Theme.c.accentContainer : (actionArea.containsMouse ? Theme.c.surfaceHighest : "transparent")
                border.width: Theme.hard && job.done ? 2 : 0
                border.color: Theme.c.outline

                Text {
                    id: actionText
                    anchors.centerIn: parent
                    text: Packages.busy ? I18n.tr("Cancelar") : (job.done ? I18n.tr("Listo") : I18n.tr("Cerrar"))
                    color: job.done ? Theme.c.onAccentContainer : Theme.c.accent
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 18 : 14
                    font.weight: Font.DemiBold
                }

                MouseArea {
                    id: actionArea
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: Packages.busy ? job.cancel() : Packages.dismiss()
                }
            }
        }

        // La barra: va y viene mientras espera la autorización (no se sabe
        // cuánto falta) y después muestra el avance.
        Rectangle {
            id: track
            width: parent.width
            height: Theme.hard ? 8 : 6
            radius: Theme.radius(3)
            color: Theme.c.surfaceHighest
            clip: true

            Rectangle {
                visible: !job.waiting
                width: parent.width * Math.min(1, job.done ? 1 : Packages.percent / 100)
                height: parent.height
                radius: parent.radius
                color: job.failed ? Theme.c.accent2 : Theme.c.accent

                Behavior on width {
                    NumberAnimation {
                        duration: Config.animations ? 300 : 0
                    }
                }
            }

            Rectangle {
                id: sweep
                visible: job.waiting
                width: parent.width * 0.4
                height: parent.height
                radius: parent.radius
                color: Theme.c.accent
                x: Config.animations ? 0 : track.width * 0.3

                // En Pixel Art salta por cuadros, como un sprite.
                NumberAnimation on x {
                    running: job.waiting && job.visible && Config.animations
                    loops: Animation.Infinite
                    from: -track.width * 0.4
                    to: track.width
                    duration: 1200
                    easing.type: Theme.pixel ? Easing.Linear : Easing.InOutSine
                }
            }
        }

        // La contraseña, ahí mismo.
        Rectangle {
            visible: job.asking
            width: parent.width
            height: visible ? form.implicitHeight + 32 : 0
            radius: Theme.radius(16)
            color: Theme.c.surface
            border.width: Theme.hard ? 2 : 0
            border.color: Theme.c.outline

            AuthForm {
                id: form
                x: 16
                y: 16
                width: parent.width - 32
                detail: I18n.tr("Para instalar %1 como administrador").arg(Packages.job)
            }
        }

        // El registro: las últimas líneas de pacman (o paru/yay), el comando
        // en color y el final en el de acento.
        Rectangle {
            visible: job.showLog
            width: parent.width
            height: visible ? logColumn.implicitHeight + 20 : 0
            radius: Theme.radius(12)
            color: Theme.light ? Qt.darker(Theme.c.bg, 1.06) : Qt.darker(Theme.c.bg, 1.5)
            border.width: Theme.hard ? 2 : 0
            border.color: Theme.c.outline

            Column {
                id: logColumn
                x: 12
                y: 10
                width: parent.width - 24
                spacing: 2

                Repeater {
                    model: Packages.log.slice(-6)

                    delegate: Text {
                        required property string modelData
                        required property int index
                        width: logColumn.width
                        elide: Text.ElideRight
                        text: modelData
                        // Al terminar bien, el último renglón es "<paquete> se instaló
                        // correctamente" (en el idioma de la interfaz): se
                        // reconoce por el evento done, no por el texto.
                        color: modelData.startsWith("$") ? Theme.c.accent2 : (job.done && index === Math.min(Packages.log.length, 6) - 1 ? Theme.c.accent : Theme.c.textDim)
                        font.family: Theme.pixel ? Theme.fontBody : "JetBrainsMono Nerd Font"
                        font.pixelSize: Theme.pixel ? 16 : 11
                        lineHeight: Theme.pixel ? 1 : 1.3
                    }
                }
            }
        }
    }
}
