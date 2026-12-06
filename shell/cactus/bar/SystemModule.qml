import QtQuick
import qs.theme
import qs.common

// Procesador, memoria y temperatura (SystemStats); clic para el detalle.
// Texto: etiqueta y valor; Mínimo: solo los valores; Barras: medidores.
BarModule {
    id: root

    readonly property string style: root.styleOverride || BarCatalog.moduleStyle("system")
    readonly property var items: {
        const out = [];
        if (BarCatalog.option("system", "cpu"))
            out.push(["CPU", SystemStats.cpu, Math.round(SystemStats.cpu * 100) + "%", SystemStats.cpu > 0.85]);
        if (BarCatalog.option("system", "ram"))
            out.push(["RAM", SystemStats.ram, Math.round(SystemStats.ram * 100) + "%", SystemStats.ram > 0.9]);
        if (BarCatalog.option("system", "temp") && SystemStats.temp >= 0)
            out.push([I18n.tr("TEMP"), SystemStats.temp / 100, Math.round(SystemStats.temp) + "°", SystemStats.temp > 85]);
        return out;
    }

    shown: BarCatalog.option("system", "cpu") || BarCatalog.option("system", "ram") || BarCatalog.option("system", "temp")
    implicitWidth: row.implicitWidth
    implicitHeight: 24

    Component.onCompleted: SystemStats.watch()
    Component.onDestruction: SystemStats.unwatch()

    Row {
        id: row
        anchors.verticalCenter: parent.verticalCenter
        spacing: 10

        Repeater {
            model: root.items

            delegate: Row {
                required property var modelData
                anchors.verticalCenter: parent.verticalCenter
                spacing: 4

                Text {
                    visible: root.style !== "minimal"
                    anchors.verticalCenter: parent.verticalCenter
                    text: parent.modelData[0]
                    color: root.fgDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 14 : 9
                    font.weight: Font.Bold
                }

                // Barras: un medidor chiquito.
                Rectangle {
                    visible: root.style === "bars"
                    anchors.verticalCenter: parent.verticalCenter
                    width: 26
                    height: 6
                    radius: Theme.radius(3)
                    color: root.inNotch ? Theme.notchTrack : Theme.c.surfaceHighest

                    Rectangle {
                        width: parent.width * Math.max(0, Math.min(1, parent.parent.modelData[1]))
                        height: parent.height
                        radius: parent.radius
                        color: parent.parent.modelData[3] ? Theme.c.accent2 : Theme.c.accent
                    }
                }

                Text {
                    visible: root.style !== "bars"
                    anchors.verticalCenter: parent.verticalCenter
                    text: parent.modelData[2]
                    color: parent.modelData[3] ? Theme.c.accent2 : root.fg
                    font.family: Theme.fontBody
                    font.pixelSize: root.fontSize
                    font.weight: Font.DemiBold
                }
            }
        }
    }

    MouseArea {
        anchors.fill: parent
        anchors.margins: -6
        cursorShape: Qt.PointingHandCursor
        onClicked: root.openPanel("system")
    }
}
