import QtQuick
import qs.theme
import qs.common
import qs.bar

// El calendario del mes (con flechas para cambiar de mes) y, si hay, el
// pronóstico de los próximos días.
Item {
    id: root

    property date today: new Date()
    // El mes que se ve (el día 1).
    property date month: new Date(today.getFullYear(), today.getMonth(), 1)
    readonly property var report: WeatherState.report

    implicitWidth: 300
    implicitHeight: column.implicitHeight

    Component.onCompleted: WeatherState.watch()
    Component.onDestruction: WeatherState.unwatch()

    // Días a mostrar: los huecos antes del 1 (la semana empieza el lunes) y
    // los del mes.
    readonly property var cells: {
        const first = (root.month.getDay() + 6) % 7;
        const days = new Date(root.month.getFullYear(), root.month.getMonth() + 1, 0).getDate();
        const out = [];
        for (let i = 0; i < first; i++)
            out.push(0);
        for (let d = 1; d <= days; d++)
            out.push(d);
        return out;
    }
    readonly property bool thisMonth: root.month.getFullYear() === root.today.getFullYear() && root.month.getMonth() === root.today.getMonth()

    function shift(n) {
        root.month = new Date(root.month.getFullYear(), root.month.getMonth() + n, 1);
    }

    function capitalize(s) {
        return s.charAt(0).toUpperCase() + s.slice(1);
    }

    Column {
        id: column
        width: parent.width
        spacing: 10

        Item {
            width: parent.width
            height: 30

            Text {
                anchors.verticalCenter: parent.verticalCenter
                x: 4
                text: root.capitalize(root.month.toLocaleDateString(I18n.locale, I18n.tr("MMMM yyyy")))
                color: Theme.notchFg
                font.family: Theme.fontDisplay
                font.pixelSize: Theme.pixel ? 12 : 15
                font.weight: Font.Medium
            }

            Row {
                anchors.right: parent.right
                anchors.verticalCenter: parent.verticalCenter
                spacing: 4

                Text {
                    anchors.verticalCenter: parent.verticalCenter
                    rightPadding: 6
                    text: root.capitalize(root.today.toLocaleDateString(I18n.locale, I18n.tr("dddd d")))
                    color: Theme.notchFgDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 16 : 11
                }

                Repeater {
                    model: [["chevron_left", -1], ["chevron_right", 1]]

                    delegate: Rectangle {
                        required property var modelData
                        width: 26
                        height: 26
                        radius: Theme.radius(13)
                        color: navArea.containsMouse ? Theme.notchRaised : "transparent"

                        Icon {
                            anchors.centerIn: parent
                            name: parent.modelData[0]
                            size: 18
                            color: Theme.notchFgDim
                        }

                        MouseArea {
                            id: navArea
                            anchors.fill: parent
                            hoverEnabled: true
                            cursorShape: Qt.PointingHandCursor
                            onClicked: root.shift(parent.modelData[1])
                        }
                    }
                }
            }
        }

        Grid {
            id: grid
            width: parent.width
            columns: 7
            readonly property real cell: width / 7

            Repeater {
                model: I18n.tr("L M M J V S D").split(" ")

                delegate: Text {
                    required property string modelData
                    width: grid.cell
                    height: 26
                    horizontalAlignment: Text.AlignHCenter
                    verticalAlignment: Text.AlignVCenter
                    text: modelData
                    color: Theme.notchFgDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 15 : 11
                    font.weight: Font.Medium
                }
            }

            Repeater {
                model: root.cells

                delegate: Item {
                    required property int modelData
                    readonly property bool isToday: root.thisMonth && modelData === root.today.getDate()
                    width: grid.cell
                    height: 32

                    Rectangle {
                        visible: parent.isToday
                        anchors.centerIn: parent
                        width: 36
                        height: 26
                        radius: Theme.radius(13)
                        color: Theme.notchAccent
                    }

                    Text {
                        anchors.centerIn: parent
                        text: parent.modelData > 0 ? String(parent.modelData) : ""
                        color: parent.isToday ? Theme.notchOnAccent : Theme.notchFg
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 17 : 12
                        font.weight: parent.isToday ? Font.Bold : Font.Normal
                    }
                }
            }
        }

        Rectangle {
            visible: forecast.visible
            width: parent.width
            height: 1
            color: Theme.notchTrack
        }

        Row {
            id: forecast
            visible: (root.report?.days ?? []).length > 0
            width: parent.width
            spacing: 8

            Repeater {
                model: (root.report?.days ?? []).slice(0, 3)

                delegate: Rectangle {
                    required property var modelData
                    width: (forecast.width - 16) / 3
                    height: 72
                    radius: Theme.radius(14)
                    color: Theme.notchRaised

                    Column {
                        anchors.centerIn: parent
                        spacing: 4

                        Text {
                            anchors.horizontalCenter: parent.horizontalCenter
                            text: I18n.tr(parent.parent.modelData.label)
                            color: Theme.notchFgDim
                            font.family: Theme.fontBody
                            font.pixelSize: Theme.pixel ? 15 : 11
                        }

                        Icon {
                            anchors.horizontalCenter: parent.horizontalCenter
                            name: parent.parent.modelData.icon
                            size: 18
                            color: Theme.notchFg
                        }

                        Text {
                            anchors.horizontalCenter: parent.horizontalCenter
                            text: parent.parent.modelData.max + "° / " + parent.parent.modelData.min + "°"
                            color: Theme.notchFg
                            font.family: Theme.fontBody
                            font.pixelSize: Theme.pixel ? 16 : 12
                            font.weight: Font.Medium
                        }
                    }
                }
            }
        }
    }
}
