import QtQuick
import qs.theme
import qs.config
import qs.common

// Idioma de la interfaz. Se aplica al tocarlo, sin reiniciar: todos los
// textos pasan por I18n.tr.
Page {
    id: root

    title: I18n.tr("Idioma")
    subtitle: I18n.tr("El idioma de la barra, Ajustes, el launcher y la pantalla de bloqueo")

    Card {
        width: parent.width
        icon: "translate"
        title: I18n.tr("Idioma de la interfaz")
        spacing: 4

        Repeater {
            model: I18n.languages

            ItemRow {
                id: row

                required property var modelData
                readonly property bool current: I18n.language === modelData.id

                glyph: modelData.id.toUpperCase()
                title: modelData.name
                // El nombre en el idioma que se está usando, si es otro.
                detail: {
                    const names = {
                        es: I18n.tr("Español"),
                        en: I18n.tr("Inglés"),
                        pt: I18n.tr("Portugués"),
                        ja: I18n.tr("Japonés")
                    };
                    return names[modelData.id] === modelData.name ? "" : names[modelData.id];
                }
                highlighted: current

                Icon {
                    visible: row.current
                    anchors.verticalCenter: parent.verticalCenter
                    name: "check"
                    size: 22
                    color: Theme.c.accent
                }

                MouseArea {
                    parent: row
                    anchors.fill: parent
                    cursorShape: Qt.PointingHandCursor
                    onClicked: Config.setLanguage(row.modelData.id)
                }
            }
        }
    }

    Row {
        spacing: 8

        Icon {
            anchors.verticalCenter: parent.verticalCenter
            name: "info"
            size: 18
            color: Theme.c.textDim
        }

        Text {
            anchors.verticalCenter: parent.verticalCenter
            text: I18n.tr("El japonés necesita una tipografía con sus letras (noto-fonts-cjk).")
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 13
        }
    }
}
