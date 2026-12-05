import QtQuick
import Quickshell
import qs.theme
import qs.common

// Una notificación: ícono, app, hace cuánto, título, texto y acciones.
Item {
    id: root

    required property var notification
    // Los avisos emergentes se van solos; en el centro quedan.
    property bool popup: false

    readonly property bool critical: Notifs.isCritical(notification)
    readonly property var actions: (notification.actions ?? []).filter(a => a.identifier !== "default")

    width: 380
    height: content.implicitHeight + 32

    // Un aviso nuevo entra desde la derecha (una sola vez: la lista se
    // rearma cada vez que llega otro).
    property real enter: 1
    opacity: Theme.pixel ? 1 : Math.min(1, enter * 1.4)
    transform: Translate {
        x: (1 - Theme.frames(root.enter)) * 48
    }

    NumberAnimation {
        id: enterAnim
        target: root
        property: "enter"
        from: 0
        to: 1
        duration: Theme.enterMs
        easing.type: Theme.pixel ? Easing.Linear : Easing.OutBack
    }

    Component.onCompleted: if (root.popup && Notifs.firstShow(root.notification.id))
        enterAnim.start()

    // Aviso emergente: se va solo, salvo los críticos. Con el mouse encima
    // se queda.
    Timer {
        running: root.popup && !root.critical && !hover.containsMouse
        interval: root.notification.expireTimeout > 0 ? root.notification.expireTimeout * 1000 : 6000
        onTriggered: Notifs.hidePopup(root.notification)
    }

    Rectangle {
        visible: Theme.pixel
        x: Theme.shadowOffset
        y: Theme.shadowOffset
        width: parent.width
        height: parent.height
        color: Theme.c.shadow
    }

    Rectangle {
        anchors.fill: parent
        radius: Theme.radius(28)
        color: Theme.c.surfaceHigh
        border.width: Theme.border
        border.color: root.critical && Theme.pixel ? Theme.c.accent2 : Theme.c.outline
    }

    MouseArea {
        id: hover
        anchors.fill: parent
        hoverEnabled: true
        // Clic en la tarjeta: la acción por defecto de la app, si tiene.
        onClicked: {
            const def = (root.notification.actions ?? []).find(a => a.identifier === "default");
            if (def)
                def.invoke();
        }
    }

    Column {
        id: content

        x: 16
        y: 16
        width: parent.width - 32
        spacing: 8

        Row {
            width: parent.width
            spacing: 12

            Rectangle {
                id: tile
                width: 40
                height: 40
                radius: Theme.radius(14)
                // En Pixel Art el contenedor de acento es igual a la tarjeta:
                // se usa la tinta oscura para que el recuadro se vea.
                color: root.critical ? Theme.c.accent2 : (Theme.pixel ? Theme.c.outline : Theme.c.accentContainer)

                Image {
                    id: icon
                    anchors.centerIn: parent
                    width: 26
                    height: 26
                    sourceSize: Qt.size(64, 64)
                    smooth: !Theme.pixel
                    source: {
                        const n = root.notification;
                        if (n.image)
                            return n.image;
                        return n.appIcon ? Quickshell.iconPath(n.appIcon, true) : "";
                    }
                }

                // Sin ícono de la app: una campanita (o un aviso, si es urgente).
                Icon {
                    visible: icon.status !== Image.Ready
                    anchors.centerIn: parent
                    name: root.critical ? "warning" : "notifications"
                    size: 22
                    filled: true
                    color: root.critical ? Theme.c.onAccent : (Theme.pixel ? Theme.c.accent : Theme.c.onAccentContainer)
                }
            }

            Text {
                anchors.verticalCenter: tile.verticalCenter
                width: parent.width - tile.width - when.implicitWidth - close.width - 36
                elide: Text.ElideRight
                text: root.notification.appName || "Notificación"
                color: Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 18 : 13
            }

            Text {
                id: when
                anchors.verticalCenter: tile.verticalCenter
                text: Notifs.ago(root.notification)
                color: Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 18 : 12
            }

            // Cerrar.
            Text {
                id: close
                anchors.verticalCenter: tile.verticalCenter
                width: 20
                horizontalAlignment: Text.AlignHCenter
                text: "×"
                color: Theme.c.textDim
                font.pixelSize: 20

                MouseArea {
                    anchors.fill: parent
                    anchors.margins: -8
                    cursorShape: Qt.PointingHandCursor
                    onClicked: root.notification.dismiss()
                }
            }
        }

        Text {
            width: parent.width
            visible: text !== ""
            wrapMode: Text.Wrap
            maximumLineCount: 2
            elide: Text.ElideRight
            text: root.notification.summary
            color: Theme.c.text
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 15
            font.weight: Font.DemiBold
        }

        Text {
            width: parent.width
            visible: text !== ""
            wrapMode: Text.Wrap
            maximumLineCount: 4
            elide: Text.ElideRight
            textFormat: Text.PlainText
            text: root.notification.body
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 19 : 14
        }

        Row {
            visible: root.actions.length > 0
            spacing: 8
            topPadding: 2

            Repeater {
                model: root.actions

                delegate: Rectangle {
                    required property var modelData
                    required property int index
                    readonly property bool primary: index === 0

                    width: actionLabel.implicitWidth + 32
                    height: 36
                    radius: Theme.radius(18)
                    color: primary ? Theme.c.accent : (Theme.pixel ? Theme.c.surfaceHighest : "transparent")

                    Text {
                        id: actionLabel
                        anchors.centerIn: parent
                        text: parent.modelData.text
                        color: parent.primary ? Theme.c.onAccent : Theme.c.accent
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 19 : 14
                        font.weight: Font.DemiBold
                    }

                    MouseArea {
                        anchors.fill: parent
                        cursorShape: Qt.PointingHandCursor
                        onClicked: parent.modelData.invoke()
                    }
                }
            }
        }
    }
}
