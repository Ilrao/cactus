import QtQuick
import QtQuick.Effects
import qs.theme

// Carátula de lo que suena (la tapa del disco): recortada para llenar el
// lugar, con las esquinas redondeadas y, si es de fondo, desenfocada. En
// Pixel Art va pixelada (se carga con pocos píxeles y se agranda sin
// suavizar) y sin desenfoque.
Item {
    id: root

    property url source
    property real radius: 0
    property bool blurred: false
    readonly property bool ready: img.status === Image.Ready

    Image {
        id: img
        anchors.fill: parent
        visible: false
        source: root.source
        fillMode: Image.PreserveAspectCrop
        asynchronous: true
        smooth: !Theme.pixel
        sourceSize: Theme.pixel ? Qt.size(root.blurred ? 16 : 10, root.blurred ? 16 : 10) : Qt.size(256, 256)
    }

    MultiEffect {
        anchors.fill: parent
        visible: root.ready
        source: img
        autoPaddingEnabled: false
        blurEnabled: root.blurred && !Theme.pixel
        blur: 1.0
        blurMax: 32
        maskEnabled: root.radius > 0
        maskSource: mask
        maskThresholdMin: 0.5
        maskSpreadAtMin: 1.0
    }

    Item {
        id: mask
        anchors.fill: parent
        layer.enabled: true
        visible: false

        Rectangle {
            anchors.fill: parent
            radius: root.radius
            color: Theme.c.shadow
        }
    }
}
