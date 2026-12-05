import QtQuick

// Una zona de la barra (izquierda, centro o derecha) con sus grupos.
Row {
    id: root

    property string zone
    property var barWindow
    property var screen
    property bool flat: false
    // El NotchBar si la zona va dentro del notch.
    property var host: null

    spacing: root.host ? 14 : 8

    Repeater {
        model: BarCatalog.layout[root.zone] ?? []

        delegate: BarGroup {
            required property var modelData
            anchors.verticalCenter: parent ? parent.verticalCenter : undefined
            ids: modelData
            barWindow: root.barWindow
            screen: root.screen
            flat: root.flat
            host: root.host
        }
    }
}
