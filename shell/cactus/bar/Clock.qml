import QtQuick
import Quickshell
import qs.theme
import qs.common

Pill {
    SystemClock {
        id: clock
        precision: SystemClock.Minutes
    }

    Text {
        anchors.verticalCenter: parent.verticalCenter
        text: Qt.formatDateTime(clock.date, "HH:mm")
        color: Theme.c.text
        font.family: Theme.fontDisplay
        font.pixelSize: Theme.pixel ? 14 : 20
        font.weight: Font.DemiBold
    }

    Text {
        anchors.verticalCenter: parent.verticalCenter
        text: clock.date.toLocaleDateString(Qt.locale(), "ddd d MMM")
        color: Theme.c.textDim
        font.family: Theme.fontBody
        font.pixelSize: Theme.fontSize
    }
}
