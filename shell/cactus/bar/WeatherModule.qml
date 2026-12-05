import QtQuick
import qs.theme
import qs.common

// El clima de donde estás (cactus weather); clic para el pronóstico, en el
// calendario. Hasta que llega el primer dato no se muestra.
BarModule {
    id: root

    readonly property var report: WeatherState.report

    shown: WeatherState.ready
    implicitWidth: row.implicitWidth
    implicitHeight: 24

    Component.onCompleted: WeatherState.watch()
    Component.onDestruction: WeatherState.unwatch()

    Row {
        id: row
        anchors.verticalCenter: parent.verticalCenter
        spacing: 4

        Icon {
            anchors.verticalCenter: parent.verticalCenter
            name: root.report?.icon ?? "cloud"
            size: Theme.pixel ? 18 : 16
            color: root.fgDim
        }

        Text {
            anchors.verticalCenter: parent.verticalCenter
            text: root.report ? root.report.temp + "°" : ""
            color: root.fgDim
            font.family: Theme.fontBody
            font.pixelSize: root.fontSize
        }
    }

    MouseArea {
        anchors.fill: parent
        anchors.margins: -6
        cursorShape: Qt.PointingHandCursor
        onClicked: root.openPanel("calendar")
    }
}
