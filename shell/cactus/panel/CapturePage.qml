import QtQuick
import Quickshell
import qs.theme
import qs.common
import qs.capture

// Capturas y grabaciones: qué hace Impr Pant, dónde se guardan, formatos,
// audio y los atajos. Lo elegido va en ~/.config/cactus/capture.toml.
Page {
    id: root

    title: I18n.tr("Capturas")
    subtitle: I18n.tr("Capturas y grabaciones de pantalla")

    readonly property var s: CaptureState.settings
    readonly property string home: Quickshell.env("HOME") ?? ""

    function tilde(p) {
        return root.home !== "" && (p ?? "").startsWith(root.home + "/") ? "~" + p.slice(root.home.length) : (p ?? "");
    }

    Component.onCompleted: CaptureState.reload()

    // Una carpeta que se puede escribir: Enter la guarda.
    component Folder: Row {
        id: folder

        property string key
        property string value
        spacing: 8

        Rectangle {
            width: 260
            height: Theme.hard ? 40 : 44
            radius: Theme.radius(14)
            color: Theme.c.surface
            border.width: Theme.hard ? Theme.border : (input.activeFocus ? 2 : 1)
            border.color: input.activeFocus ? Theme.c.accent : Theme.c.outline

            TextInput {
                id: input
                anchors.fill: parent
                anchors.leftMargin: 14
                anchors.rightMargin: 14
                verticalAlignment: TextInput.AlignVCenter
                text: root.tilde(folder.value)
                color: Theme.c.text
                selectionColor: Theme.c.accentContainer
                selectedTextColor: Theme.c.onAccentContainer
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 18 : 14
                clip: true
                onAccepted: {
                    CaptureState.set(folder.key, text.trim());
                    focus = false;
                }
            }
        }

        Button {
            anchors.verticalCenter: parent.verticalCenter
            icon: "folder_open"
            text: I18n.tr("Abrir")
            onClicked: Quickshell.execDetached(["xdg-open", folder.value])
        }
    }

    SettingsRow {
        icon: "photo_camera"
        title: I18n.tr("Al capturar")
        description: I18n.tr("Lo que elige el selector al abrirse y lo que hace Alt+Impr Pant")

        Segmented {
            options: CaptureState.actions.map(a => ({
                            id: a.id,
                            label: a.label
                        }))
            current: root.s.action
            onPicked: id => CaptureState.set("action", id)
        }
    }

    SettingsRow {
        icon: "folder"
        title: I18n.tr("Carpeta de capturas")
        description: I18n.tr("Escribí otra ruta y apretá Enter")

        Folder {
            key: "image_dir"
            value: root.s.imageDir
        }
    }

    SettingsRow {
        icon: "image"
        title: I18n.tr("Formato de imagen")
        description: I18n.tr("PNG no pierde calidad; JPG ocupa menos")

        Segmented {
            options: [{
                    id: "png",
                    label: "PNG"
                }, {
                    id: "jpg",
                    label: "JPG"
                }]
            current: root.s.imageFormat
            onPicked: id => CaptureState.set("image_format", id)
        }
    }

    SettingsRow {
        icon: "draw"
        title: I18n.tr("Abrir el editor después de capturar")
        description: I18n.tr("Recortar, flechas, texto y tapar datos (satty)")

        Switch {
            checked: root.s.editor ?? false
            onToggled: checked => CaptureState.set("editor", checked)
        }
    }

    SettingsRow {
        icon: "videocam"
        title: I18n.tr("Carpeta de grabaciones")
        description: I18n.tr("Escribí otra ruta y apretá Enter")

        Folder {
            key: "video_dir"
            value: root.s.videoDir
        }
    }

    SettingsRow {
        icon: "movie"
        title: I18n.tr("Formato de video")
        description: I18n.tr("MP4 se abre en todos lados; WebM para la web; MKV aguanta cortes")

        Segmented {
            options: [{
                    id: "mp4",
                    label: "MP4"
                }, {
                    id: "webm",
                    label: "WebM"
                }, {
                    id: "mkv",
                    label: "MKV"
                }]
            current: root.s.videoFormat
            onPicked: id => CaptureState.set("video_format", id)
        }
    }

    SettingsRow {
        icon: "speed"
        title: I18n.tr("Cuadros por segundo")
        description: I18n.tr("60 se ve más fluido; 30 ocupa menos")

        Segmented {
            options: [{
                    id: 30,
                    label: "30"
                }, {
                    id: 60,
                    label: "60 fps"
                }]
            current: root.s.fps
            onPicked: id => CaptureState.set("fps", id)
        }
    }

    SettingsRow {
        icon: "graphic_eq"
        title: I18n.tr("Audio de las grabaciones")
        description: I18n.tr("Una fuente por grabación: el micrófono o lo que suena en la compu")

        Segmented {
            options: [{
                    id: "none",
                    label: I18n.tr("Ninguno")
                }, {
                    id: "mic",
                    label: I18n.tr("Micrófono")
                }, {
                    id: "system",
                    label: I18n.tr("Sistema")
                }]
            current: root.s.audio
            onPicked: id => CaptureState.set("audio", id)
        }
    }

    Card {
        width: parent.width
        title: I18n.tr("Atajos")
        icon: "keyboard"

        Grid {
            width: parent.width
            columns: 2
            columnSpacing: 24
            rowSpacing: 10

            Repeater {
                model: [[I18n.tr("Impr Pant o Mod+Shift+S"), I18n.tr("Abrir el selector")], [I18n.tr("Shift+Impr Pant"), I18n.tr("La pantalla entera al portapapeles")], [I18n.tr("Alt+Impr Pant"), I18n.tr("La ventana enfocada")], ["Mod+Shift+R", I18n.tr("Grabar o detener la grabación")]]

                delegate: Column {
                    required property var modelData
                    width: (parent.width - 24) / 2
                    spacing: 2

                    Text {
                        text: modelData[0]
                        color: Theme.c.text
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 18 : 14
                        font.weight: Font.DemiBold
                    }

                    Text {
                        width: parent.width
                        text: modelData[1]
                        color: Theme.c.textDim
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 18 : 13
                        wrapMode: Text.Wrap
                    }
                }
            }
        }
    }
}
