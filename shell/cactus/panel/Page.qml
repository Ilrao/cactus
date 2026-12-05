import QtQuick
import qs.theme

// Página del panel: título, bajada y el contenido en una columna con scroll.
Flickable {
    id: root

    property string title
    property string subtitle
    // Lo que va a la derecha del título (un interruptor, por ejemplo).
    property alias header: headerSlot.data
    default property alias content: body.data

    contentHeight: column.implicitHeight
    clip: true
    boundsBehavior: Flickable.StopAtBounds

    Column {
        id: column

        width: root.width
        spacing: Theme.pixel ? 20 : 16

        Item {
            width: parent.width
            height: Math.max(titles.implicitHeight, headerSlot.childrenRect.height)

            Column {
                id: titles
                spacing: Theme.pixel ? 10 : 6

                Text {
                    text: root.title
                    color: Theme.c.text
                    font.family: Theme.fontDisplay
                    font.pixelSize: Theme.pixel ? 22 : 30
                    font.weight: Font.DemiBold
                }

                Text {
                    visible: root.subtitle !== ""
                    text: root.subtitle
                    color: Theme.c.textDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 22 : 15
                }
            }

            Item {
                id: headerSlot
                anchors.right: parent.right
                anchors.bottom: parent.bottom
                width: childrenRect.width
                height: childrenRect.height
            }
        }

        Column {
            id: body
            width: parent.width
            spacing: Theme.pixel ? 20 : 12
        }
    }
}
