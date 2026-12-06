import QtQuick
import Quickshell
import qs.theme
import qs.common

// La hora y la fecha; clic para el calendario. Clásico: fecha corta y
// hora; Compacto: hora arriba y fecha numérica abajo; Solo hora. En el
// notch, al pasar el mouse muestra la fecha completa.
BarModule {
    id: root

    readonly property string style: root.styleOverride || BarCatalog.moduleStyle("clock")
    readonly property bool seconds: BarCatalog.option("clock", "seconds")
    readonly property string time: Qt.formatDateTime(clock.date, root.seconds ? "HH:mm:ss" : "HH:mm")

    implicitWidth: root.style === "stacked" ? stacked.implicitWidth : row.implicitWidth
    implicitHeight: 24

    SystemClock {
        id: clock
        precision: root.seconds ? SystemClock.Seconds : SystemClock.Minutes
    }

    Row {
        id: row
        visible: root.style !== "stacked"
        anchors.verticalCenter: parent.verticalCenter
        spacing: 10

        Text {
            visible: root.style === "classic" || root.expanded
            anchors.verticalCenter: parent.verticalCenter
            text: root.expanded ? clock.date.toLocaleDateString(I18n.locale, I18n.tr("dddd d 'de' MMMM")) : clock.date.toLocaleDateString(I18n.locale, I18n.tr("ddd d MMM"))
            color: root.fgDim
            font.family: Theme.fontBody
            font.pixelSize: root.fontSize
        }

        Text {
            anchors.verticalCenter: parent.verticalCenter
            text: root.time
            color: root.fg
            font.family: Theme.fontDisplay
            font.pixelSize: Theme.pixel ? 13 : 16
            font.weight: Font.Bold
        }
    }

    Column {
        id: stacked
        visible: root.style === "stacked"
        anchors.verticalCenter: parent.verticalCenter
        spacing: -2

        Text {
            anchors.horizontalCenter: parent.horizontalCenter
            text: root.time
            color: root.fg
            font.family: Theme.fontDisplay
            font.pixelSize: Theme.pixel ? 11 : 14
            font.weight: Font.Bold
        }

        Text {
            anchors.horizontalCenter: parent.horizontalCenter
            text: Qt.formatDate(clock.date, I18n.tr("dd/MM"))
            color: root.fgDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 15 : 10
        }
    }

    MouseArea {
        anchors.fill: parent
        anchors.margins: -6
        cursorShape: Qt.PointingHandCursor
        onClicked: root.openPanel("calendar")
    }
}
