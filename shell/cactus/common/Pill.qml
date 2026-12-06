import QtQuick
import qs.theme

// Contenedor de la barra y el dock. En Material 3 Expressive es una
// píldora redondeada; en Bento, un tile; en Pixel Art y Neobrutalismo, una
// caja con borde y sombra dura.
Item {
    id: root

    default property alias content: row.data
    property int padding: 16
    property int spacing: 12
    property color color: Theme.c.surface
    // Sin fondo ni sombra (la barra entera ya tiene fondo).
    property bool flat: false
    // Alto fijo (la barra lo elige según su alto); 0 = según el contenido.
    property int fixedHeight: 0
    readonly property real contentWidth: row.implicitWidth

    implicitWidth: row.implicitWidth + padding * 2
    implicitHeight: fixedHeight > 0 ? fixedHeight : Math.max(row.implicitHeight + padding, 44)

    Rectangle {
        visible: Theme.hard && !root.flat
        x: Theme.shadowOffset
        y: Theme.shadowOffset
        width: parent.width
        height: parent.height
        color: Theme.c.shadow
    }

    Rectangle {
        visible: !root.flat
        anchors.fill: parent
        // En Bento, un tile (esquinas grandes pero no una píldora) con un
        // borde finito.
        radius: Theme.bento ? Math.min(height / 2, 18) : Theme.radius(height / 2)
        color: root.color
        border.width: Theme.bento ? 1 : Theme.border
        border.color: Theme.bento ? Theme.mix(Theme.c.surfaceHighest, Theme.c.outline, 0.3) : Theme.c.outline
    }

    Row {
        id: row
        anchors.centerIn: parent
        spacing: root.spacing
    }
}
