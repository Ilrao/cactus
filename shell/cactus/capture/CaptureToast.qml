import QtQuick
import Quickshell
import qs.theme
import qs.common

// La tarjeta que queda abajo a la derecha después de capturar o grabar: la
// miniatura, dónde quedó, si está en el portapapeles y qué hacer (Editar,
// Copiar, Carpeta o Guardar, Borrar; con un video: Ver, Hacer GIF). Se va
// sola a los 8 s si el mouse no está encima.
PanelWindow {
    id: win

    visible: reveal.active
    anchors {
        bottom: true
        right: true
    }
    margins {
        bottom: 24
        right: 24
    }
    implicitWidth: 470 + Theme.shadowOffset
    implicitHeight: card.height + Theme.shadowOffset
    exclusiveZone: 0
    color: "transparent"

    readonly property var r: CaptureState.result
    readonly property bool video: r?.kind === "video"
    readonly property bool failed: CaptureState.error !== ""

    Reveal {
        id: reveal
        item: win.contentItem
        open: CaptureState.showResult
        distance: 24
    }

    Timer {
        running: CaptureState.showResult && !hover.hovered
        interval: 8000
        onTriggered: CaptureState.showResult = false
    }

    function size(bytes) {
        if (!bytes)
            return "";
        if (bytes < 1024 * 1024)
            return Math.max(1, Math.round(bytes / 1024)) + " KB";
        return (bytes / 1024 / 1024).toFixed(1).replace(".", ",") + " MB";
    }

    function duration(s) {
        const n = Math.round(s ?? 0);
        return String(Math.floor(n / 60)).padStart(2, "0") + ":" + String(n % 60).padStart(2, "0");
    }

    readonly property string title: {
        if (win.failed)
            return win.video ? I18n.tr("No se pudo grabar") : I18n.tr("No se pudo capturar");
        if (!win.r)
            return "";
        if (win.video)
            return win.r.copied ? I18n.tr("Grabación guardada y copiada") : I18n.tr("Grabación guardada");
        if (win.r.saved && win.r.copied)
            return I18n.tr("Captura guardada y copiada");
        return win.r.saved ? I18n.tr("Captura guardada") : I18n.tr("Captura copiada");
    }

    readonly property string home: Quickshell.env("HOME") ?? ""
    readonly property string path: {
        const f = win.r?.file ?? "";
        if (!win.r?.saved)
            return I18n.tr("Solo en el portapapeles: Guardar la deja en la carpeta");
        return win.home !== "" && f.startsWith(win.home + "/") ? "~" + f.slice(win.home.length) : f;
    }

    Item {
        id: card
        width: 470
        height: column.implicitHeight + 32
        y: reveal.shift
        opacity: reveal.opacity
        scale: reveal.scale

        HoverHandler {
            id: hover
        }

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
            radius: Theme.radius(28)
            color: Theme.c.surface
            border.width: Theme.hard ? Theme.border : 1
            border.color: Theme.hard ? Theme.c.outline : Theme.c.surfaceHighest
        }

        Column {
            id: column
            x: 16
            y: 16
            width: parent.width - 32
            spacing: 14

            Row {
                width: parent.width
                spacing: 14

                // Miniatura (de un video, el ícono de reproducir).
                Rectangle {
                    id: thumb
                    width: 160
                    height: 100
                    radius: Theme.radius(16)
                    color: Theme.c.bg
                    clip: true
                    border.width: Theme.hard ? 2 : 0
                    border.color: Theme.c.outline

                    Image {
                        id: shotImage
                        anchors.fill: parent
                        anchors.margins: Theme.hard ? 2 : 0
                        visible: !win.video && !win.failed && status === Image.Ready
                        source: !win.video && win.r?.file ? "file://" + win.r.file : ""
                        fillMode: Image.PreserveAspectCrop
                        asynchronous: true
                        cache: false
                        sourceSize.width: 320
                    }

                    // Sin miniatura (un video, un error o una imagen que no se pudo leer).
                    Icon {
                        visible: win.video || win.failed || shotImage.status !== Image.Ready
                        anchors.centerIn: parent
                        name: win.failed ? "error" : (win.video ? "play_circle" : "image")
                        size: 40
                        filled: true
                        color: win.failed ? Theme.c.accent2 : Theme.c.text
                    }

                    Rectangle {
                        visible: win.video && !win.failed
                        anchors.right: parent.right
                        anchors.bottom: parent.bottom
                        anchors.margins: 8
                        width: len.implicitWidth + 12
                        height: 20
                        radius: Theme.radius(10)
                        color: Theme.c.surfaceHighest

                        Text {
                            id: len
                            anchors.centerIn: parent
                            text: win.duration(win.r?.seconds)
                            color: Theme.c.text
                            font.family: Theme.fontBody
                            font.pixelSize: Theme.pixel ? 15 : 11
                        }
                    }
                }

                Column {
                    width: parent.width - thumb.width - 14
                    spacing: 4

                    Row {
                        spacing: 6

                        Icon {
                            anchors.verticalCenter: parent.verticalCenter
                            name: win.video ? "videocam" : "photo_camera"
                            size: 16
                            color: win.video ? Theme.c.accent2 : Theme.c.accent
                        }

                        Text {
                            anchors.verticalCenter: parent.verticalCenter
                            text: win.video ? I18n.tr("Grabación · ahora") : I18n.tr("Captura · ahora")
                            color: Theme.c.textDim
                            font.family: Theme.fontBody
                            font.pixelSize: Theme.pixel ? 16 : 12
                        }
                    }

                    Text {
                        width: parent.width
                        text: win.title
                        color: Theme.c.text
                        font.family: Theme.fontDisplay
                        font.pixelSize: Theme.pixel ? 12 : 16
                        font.weight: Font.DemiBold
                        elide: Text.ElideRight
                    }

                    Text {
                        width: parent.width
                        text: win.failed ? CaptureState.error : win.path
                        color: Theme.c.textDim
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 16 : 12
                        wrapMode: Text.WrapAnywhere
                        maximumLineCount: 3
                        elide: Text.ElideRight
                    }

                    Flow {
                        visible: !win.failed
                        width: parent.width
                        spacing: 6
                        topPadding: 4

                        Rectangle {
                            visible: win.r?.copied ?? false
                            width: copiedRow.implicitWidth + 20
                            height: 24
                            radius: Theme.radius(12)
                            color: Theme.c.accentContainer

                            Row {
                                id: copiedRow
                                anchors.centerIn: parent
                                spacing: 4

                                Icon {
                                    anchors.verticalCenter: parent.verticalCenter
                                    name: "content_paste"
                                    size: 14
                                    color: Theme.c.onAccentContainer
                                }

                                Text {
                                    anchors.verticalCenter: parent.verticalCenter
                                    text: win.video ? I18n.tr("Archivo copiado") : I18n.tr("En el portapapeles")
                                    color: Theme.c.onAccentContainer
                                    font.family: Theme.fontBody
                                    font.pixelSize: Theme.pixel ? 15 : 12
                                }
                            }
                        }

                        Rectangle {
                            readonly property string info: [win.r?.width ? win.r.width + " × " + win.r.height : "", win.video ? (win.r?.file ?? "").split(".").pop().toUpperCase() : "", win.size(win.r?.bytes)].filter(x => x !== "").join(" · ")
                            visible: info !== ""
                            width: infoText.implicitWidth + 20
                            height: 24
                            radius: Theme.radius(12)
                            color: Theme.c.surfaceHigh

                            Text {
                                id: infoText
                                anchors.centerIn: parent
                                text: parent.info
                                color: Theme.c.textDim
                                font.family: Theme.fontBody
                                font.pixelSize: Theme.pixel ? 15 : 12
                            }
                        }
                    }
                }
            }

            Row {
                visible: !win.failed && win.r !== null
                width: parent.width
                spacing: 6

                Button {
                    filled: true
                    icon: win.video ? "play_circle" : "draw"
                    text: win.video ? I18n.tr("Ver") : I18n.tr("Editar")
                    onClicked: win.video ? CaptureState.openFile() : CaptureState.edit()
                }

                Button {
                    visible: win.video
                    icon: "gif_box"
                    text: win.r?.gif ? I18n.tr("GIF listo") : I18n.tr("Hacer GIF")
                    enabled: !win.r?.gif
                    onClicked: CaptureState.gif()
                }

                Button {
                    visible: !win.video
                    icon: "content_copy"
                    text: I18n.tr("Copiar")
                    onClicked: CaptureState.copy()
                }

                Button {
                    icon: win.r?.saved ? "folder_open" : "save"
                    text: win.r?.saved ? I18n.tr("Carpeta") : I18n.tr("Guardar")
                    onClicked: win.r?.saved ? CaptureState.openFolder() : CaptureState.keep()
                }
            }
        }

        // Borrar el archivo, abajo a la derecha.
        Row {
            anchors.right: parent.right
            anchors.bottom: parent.bottom
            anchors.margins: 14
            visible: !win.failed && (win.r?.saved ?? false)

            Item {
                width: 40
                height: 40
                Accessible.role: Accessible.Button
                Accessible.name: I18n.tr("Borrar el archivo")

                Rectangle {
                    anchors.fill: parent
                    radius: Theme.radius(20)
                    color: del.containsMouse ? Theme.c.surfaceHigh : "transparent"
                }

                Icon {
                    anchors.centerIn: parent
                    name: "delete"
                    size: 20
                    color: del.containsMouse ? Theme.c.accent2 : Theme.c.textDim
                }

                MouseArea {
                    id: del
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: CaptureState.remove()
                }
            }
        }
    }
}
