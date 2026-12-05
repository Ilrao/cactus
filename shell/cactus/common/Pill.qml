import QtQuick
import qs.theme

// Contenedor de la barra y el dock. En Material 3 Expressive es una
// píldora redondeada; en Pixel Art, una caja con borde de 4 px y sombra dura.
Item {
    id: root

    default property alias content: row.data
    property int padding: 16
    property int spacing: 12
    property color color: Theme.c.surface
    // Sin fondo ni sombra (la barra entera ya tiene fondo).
    property bool flat: false
    readonly property real contentWidth: row.implicitWidth

    implicitWidth: row.implicitWidth + padding * 2
    implicitHeight: Math.max(row.implicitHeight + padding, 44)

    Rectangle {
        visible: Theme.pixel && !root.flat
        x: Theme.shadowOffset
        y: Theme.shadowOffset
        width: parent.width
        height: parent.height
        color: Theme.c.shadow
    }

    Rectangle {
        visible: !root.flat
        anchors.fill: parent
        radius: Theme.radius(height / 2)
        color: root.color
        border.width: Theme.border
        border.color: Theme.c.outline
    }

    Row {
        id: row
        anchors.centerIn: parent
        spacing: root.spacing
    }
}
