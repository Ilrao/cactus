import QtQuick
import Quickshell
import qs.theme
import qs.common
import qs.tuna

// Una notificación: ícono (o la inicial de la app), app y hace cuánto,
// título, texto, barra de avance (si la app la manda) y acciones a la
// derecha. Como aviso emergente es una tarjeta grande; en el centro (dentro
// del notch) va más compacta y con los colores del notch.
Item {
    id: root

    required property var notification
    // Los avisos emergentes se van solos; en el centro quedan.
    property bool popup: false

    readonly property bool critical: Notifs.isCritical(notification)
    readonly property var actions: (notification.actions ?? []).filter(a => a.identifier !== "default")
    // Avance que mandan las descargas y copias (hint "value", de 0 a 100).
    readonly property int progress: {
        const v = notification.hints ? notification.hints.value : undefined;
        return typeof v === "number" ? Math.max(0, Math.min(100, v)) : -1;
    }
    readonly property color fg: popup ? Theme.c.text : Theme.notchFg
    readonly property color fgDim: popup ? Theme.c.textDim : Theme.notchFgDim
    readonly property int pad: popup ? 14 : 12

    width: 380
    height: content.implicitHeight + pad * 2

    // Un aviso nuevo entra desde la derecha (una sola vez: la lista se
    // rearma cada vez que llega otro).
    property real enter: 1
    opacity: Theme.hard ? 1 : Math.min(1, enter * 1.4)
    transform: Translate {
        x: (1 - Theme.frames(root.enter)) * 24
    }

    NumberAnimation {
        id: enterAnim
        target: root
        property: "enter"
        from: 0
        to: 1
        duration: Theme.enterMs
        easing.type: Theme.hard ? Easing.Linear : Easing.OutCubic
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
        visible: Theme.hard && root.popup
        x: Theme.shadowOffset
        y: Theme.shadowOffset
        width: parent.width
        height: parent.height
        color: Theme.c.shadow
    }

    Rectangle {
        anchors.fill: parent
        radius: Theme.radius(root.popup ? 24 : 16)
        color: root.popup ? Theme.c.surfaceHigh : Theme.notchRaised
        border.width: root.popup ? Theme.border : 0
        border.color: root.critical && Theme.hard ? Theme.c.accent2 : Theme.c.outline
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

        x: root.pad
        y: root.pad
        width: parent.width - root.pad * 2
        spacing: 10

        Item {
            width: parent.width
            height: Math.max(tile.height, texts.implicitHeight)

            Rectangle {
                id: tile

                // Sin ícono, la inicial de la app sobre un color que sale de su
                // nombre (cada app queda siempre con el mismo).
                readonly property var tints: [[Theme.c.accentContainer, Theme.c.onAccentContainer], [Theme.mix(Theme.c.surfaceHighest, Theme.c.accent2, 0.45), Theme.c.text], [Theme.mix(Theme.c.surfaceHighest, Theme.c.accent, 0.35), Theme.c.text]]
                readonly property var tint: {
                    const name = root.notification.appName || "?";
                    let h = 0;
                    for (let i = 0; i < name.length; i++)
                        h = (h * 31 + name.charCodeAt(i)) % 997;
                    return tints[h % tints.length];
                }

                width: root.popup ? 40 : 36
                height: width
                radius: Theme.radius(root.popup ? 14 : 12)
                color: root.critical ? Theme.c.accent2 : tint[0]

                // Los avisos de Tuna llevan su cara.
                readonly property bool tuna: (root.notification.appName || "").toLowerCase() === "tuna"

                TunaFace {
                    visible: tile.tuna
                    anchors.centerIn: parent
                    width: parent.width - 12
                    mood: "happy"
                }

                Image {
                    id: icon
                    visible: !tile.tuna
                    anchors.centerIn: parent
                    width: parent.width - 14
                    height: width
                    sourceSize: Qt.size(64, 64)
                    smooth: !Theme.pixel
                    source: {
                        const n = root.notification;
                        if (n.image)
                            return n.image;
                        return n.appIcon ? Quickshell.iconPath(n.appIcon, true) : "";
                    }
                }

                Text {
                    visible: icon.status !== Image.Ready && !root.critical && !tile.tuna
                    anchors.centerIn: parent
                    text: (root.notification.appName || "?").charAt(0).toUpperCase()
                    color: tile.tint[1]
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 22 : (root.popup ? 16 : 15)
                    font.weight: Font.DemiBold
                }

                Icon {
                    visible: icon.status !== Image.Ready && root.critical
                    anchors.centerIn: parent
                    name: "warning"
                    size: 22
                    filled: true
                    color: Theme.c.onAccent
                }
            }

            Column {
                id: texts

                anchors.left: tile.right
                anchors.leftMargin: 12
                anchors.right: close.left
                anchors.rightMargin: 6
                spacing: 2

                Item {
                    width: parent.width
                    height: app.implicitHeight

                    Text {
                        id: app
                        width: parent.width - when.implicitWidth - 8
                        elide: Text.ElideRight
                        text: root.notification.appName || I18n.tr("Notificación")
                        color: root.fgDim
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 17 : 12
                    }

                    Text {
                        id: when
                        anchors.right: parent.right
                        text: Notifs.ago(root.notification)
                        color: root.fgDim
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 17 : 12
                    }
                }

                Text {
                    width: parent.width
                    visible: text !== ""
                    wrapMode: Text.Wrap
                    maximumLineCount: 2
                    elide: Text.ElideRight
                    text: root.notification.summary
                    color: root.fg
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 21 : (root.popup ? 15 : 14)
                    font.weight: Font.Medium
                }

                Text {
                    width: parent.width
                    visible: text !== ""
                    wrapMode: Text.Wrap
                    maximumLineCount: root.popup ? 4 : 2
                    elide: Text.ElideRight
                    textFormat: Text.PlainText
                    lineHeight: Theme.pixel ? 1 : 1.15
                    text: root.notification.body
                    color: root.fgDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 18 : 13
                }
            }

            // Cerrar.
            Rectangle {
                id: close
                anchors.right: parent.right
                width: 28
                height: 28
                radius: Theme.radius(14)
                color: closeArea.containsMouse ? (root.popup ? Theme.c.surfaceHighest : Theme.notchTrack) : "transparent"

                Icon {
                    anchors.centerIn: parent
                    name: "close"
                    size: 18
                    color: root.fgDim
                }

                MouseArea {
                    id: closeArea
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: root.notification.dismiss()
                }
            }
        }

        Rectangle {
            visible: root.progress >= 0
            width: parent.width
            height: 6
            radius: Theme.radius(3)
            color: root.popup ? Theme.c.surfaceHighest : Theme.notchTrack

            Rectangle {
                width: parent.width * root.progress / 100
                height: parent.height
                radius: parent.radius
                color: Theme.c.accent
            }
        }

        Row {
            visible: root.actions.length > 0
            anchors.right: parent.right
            spacing: 8

            Repeater {
                model: root.actions

                delegate: Rectangle {
                    required property var modelData
                    required property int index
                    readonly property bool primary: index === 0

                    width: actionLabel.implicitWidth + 32
                    height: 36
                    radius: Theme.radius(18)
                    color: primary ? Theme.c.accent : (Theme.hard ? Theme.c.surfaceHighest : "transparent")

                    Text {
                        id: actionLabel
                        anchors.centerIn: parent
                        text: parent.modelData.text
                        color: parent.primary ? Theme.c.onAccent : Theme.c.accent
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 19 : 13
                        font.weight: Font.Medium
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
