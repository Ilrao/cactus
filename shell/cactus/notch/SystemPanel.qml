import QtQuick
import qs.theme
import qs.common
import qs.bar

// El sistema desde el notch: procesador, memoria, temperatura y disco, con
// barras, más el tiempo encendido y la carga.
Item {
    id: root

    implicitWidth: 300
    implicitHeight: column.implicitHeight

    Component.onCompleted: SystemStats.watch()
    Component.onDestruction: SystemStats.unwatch()

    readonly property var rows: {
        const out = [[I18n.tr("Procesador"), SystemStats.cpu, Math.round(SystemStats.cpu * 100) + "%"], [I18n.tr("Memoria"), SystemStats.ram, Math.round(SystemStats.ram * 100) + "%"]];
        if (SystemStats.temp >= 0)
            out.push([I18n.tr("Temperatura"), SystemStats.temp / 100, Math.round(SystemStats.temp) + " °C"]);
        out.push([I18n.tr("Disco /"), SystemStats.disk, Math.round(SystemStats.disk * 100) + "%"]);
        return out;
    }

    function uptime(s) {
        const h = Math.floor(s / 3600), m = Math.floor(s % 3600 / 60);
        return h > 0 ? I18n.tr("%1 h %2 min").arg(h).arg(m) : I18n.tr("%1 min").arg(m);
    }

    Column {
        id: column
        width: parent.width
        spacing: 10

        NotchHeader {
            text: I18n.tr("Sistema")
        }

        Repeater {
            model: root.rows

            delegate: Column {
                required property var modelData
                width: column.width
                spacing: 4

                Item {
                    width: parent.width
                    height: 16

                    Text {
                        x: 4
                        text: parent.parent.modelData[0]
                        color: Theme.notchFg
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 17 : 12
                    }

                    Text {
                        anchors.right: parent.right
                        text: parent.parent.modelData[2]
                        color: Theme.notchFgDim
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 17 : 12
                    }
                }

                Rectangle {
                    width: parent.width
                    height: 6
                    radius: Theme.radius(3)
                    color: Theme.notchTrack

                    Rectangle {
                        width: parent.width * Math.max(0, Math.min(1, parent.parent.modelData[1]))
                        height: parent.height
                        radius: parent.radius
                        color: parent.parent.modelData[1] > 0.85 ? Theme.c.accent2 : Theme.notchAccent
                    }
                }
            }
        }

        Text {
            width: parent.width
            leftPadding: 4
            wrapMode: Text.Wrap
            text: (SystemStats.load ? I18n.tr("Encendido hace %1 · carga %2").arg(root.uptime(SystemStats.uptime)).arg(SystemStats.load) : I18n.tr("Encendido hace %1").arg(root.uptime(SystemStats.uptime)))
            color: Theme.notchFgDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 16 : 11
        }
    }
}
