import QtQuick
import Quickshell
import qs.theme

// La hora y, si se eligió, la fecha y los segundos.
BarModule {
    id: root

    readonly property bool seconds: BarCatalog.option("clock", "seconds")
    readonly property bool date: BarCatalog.option("clock", "date")

    implicitWidth: row.implicitWidth
    implicitHeight: row.implicitHeight

    SystemClock {
        id: clock
        precision: root.seconds ? SystemClock.Seconds : SystemClock.Minutes
    }

    Row {
        id: row
        anchors.verticalCenter: parent.verticalCenter
        spacing: 10

        Text {
            anchors.verticalCenter: parent.verticalCenter
            text: Qt.formatDateTime(clock.date, root.seconds ? "HH:mm:ss" : "HH:mm")
            color: Theme.c.text
            font.family: Theme.fontDisplay
            font.pixelSize: Theme.pixel ? 14 : 20
            font.weight: Font.DemiBold
        }

        Text {
            visible: root.date
            anchors.verticalCenter: parent.verticalCenter
            text: clock.date.toLocaleDateString(Qt.locale(), "ddd d MMM")
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.fontSize
        }
    }
}
