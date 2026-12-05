import QtQuick
import qs.theme
import qs.common
import qs.bar

// Barra → Módulos: arriba, la barra con sus tres zonas y sus píldoras (clic
// en un módulo para moverlo, juntarlo con la píldora anterior, separarlo o
// quitarlo); después, las opciones del módulo elegido y los que se pueden
// agregar.
Page {
    id: root

    title: "Módulos de la barra"
    subtitle: "Qué se ve, en qué orden y agrupado cómo"

    // El módulo que se tocó en el diseño; current es ese mismo mientras siga
    // en la barra (si se quita, no queda ninguno elegido).
    property string selected: ""
    readonly property string current: BarCatalog.available.some(m => m.id === root.selected) ? "" : root.selected
    // Dónde se agrega un módulo nuevo.
    property string addTo: "right"

    readonly property var selectedInfo: BarCatalog.module(root.current)
    readonly property var can: BarCatalog.can(root.current)
    readonly property var zoneNames: ({
            left: "Izquierda",
            center: "Centro",
            right: "Derecha"
        })

    // Un módulo en el diseño: ícono y nombre; el elegido, con color de acento.
    component Chip: Rectangle {
        id: chip

        property string moduleId
        readonly property var info: BarCatalog.module(moduleId)
        readonly property bool active: root.current === moduleId

        width: chipRow.implicitWidth + 20
        height: Theme.pixel ? 34 : 32
        radius: Theme.radius(16)
        color: active ? Theme.c.accent : (chipArea.containsMouse ? Theme.c.surfaceHighest : Theme.c.surfaceHigh)
        border.width: Theme.pixel ? 2 : 0
        border.color: Theme.c.outline

        Behavior on color {
            ColorAnimation {
                duration: Theme.animMs / 2
            }
        }

        Row {
            id: chipRow
            anchors.centerIn: parent
            spacing: 6

            Icon {
                anchors.verticalCenter: parent.verticalCenter
                name: chip.info?.icon ?? ""
                size: 18
                filled: chip.active
                color: chip.active ? Theme.c.onAccent : Theme.c.accent
            }

            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: chip.info?.label ?? chip.moduleId
                color: chip.active ? Theme.c.onAccent : Theme.c.text
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 20 : 13
                font.weight: chip.active ? Font.DemiBold : Font.Normal
            }
        }

        MouseArea {
            id: chipArea
            anchors.fill: parent
            hoverEnabled: true
            cursorShape: Qt.PointingHandCursor
            onClicked: root.selected = root.current === chip.moduleId ? "" : chip.moduleId
        }
    }

    Card {
        width: parent.width
        icon: "toolbar"
        title: "Diseño"
        subtitle: "Cada recuadro es una píldora de la barra"

        // La barra en chiquito: tres zonas lado a lado.
        Row {
            id: zones
            width: parent.width
            spacing: 12

            Repeater {
                model: ["left", "center", "right"]

                Rectangle {
                    id: zoneBox

                    required property string modelData

                    width: (zones.width - zones.spacing * 2) / 3
                    height: Math.max(zoneColumn.implicitHeight + 24, 132)
                    radius: Theme.radius(18)
                    color: Theme.pixel ? Theme.c.surface : Theme.c.surface
                    border.width: Theme.pixel ? Theme.border : 1
                    border.color: Theme.pixel ? Theme.c.outline : Theme.c.surfaceHighest

                    Column {
                        id: zoneColumn
                        x: 12
                        y: 12
                        width: parent.width - 24
                        spacing: 10

                        Text {
                            text: root.zoneNames[zoneBox.modelData]
                            color: Theme.c.textDim
                            font.family: Theme.fontBody
                            font.pixelSize: Theme.pixel ? 18 : 12
                            font.weight: Font.DemiBold
                            font.capitalization: Font.AllUppercase
                        }

                        Repeater {
                            model: BarCatalog.layout[zoneBox.modelData] ?? []

                            // Una píldora: sus módulos, uno al lado del otro (o abajo si no entran).
                            Rectangle {
                                id: group

                                required property var modelData

                                width: zoneColumn.width
                                height: groupFlow.implicitHeight + 12
                                radius: Theme.radius(22)
                                color: "transparent"
                                border.width: Theme.pixel ? 2 : 1
                                border.color: group.modelData.includes(root.current) ? Theme.c.accent : Theme.c.outline

                                Flow {
                                    id: groupFlow
                                    x: 6
                                    y: 6
                                    width: parent.width - 12
                                    spacing: 6

                                    Repeater {
                                        model: group.modelData

                                        Chip {
                                            required property string modelData
                                            moduleId: modelData
                                        }
                                    }
                                }
                            }
                        }

                        Text {
                            visible: (BarCatalog.layout[zoneBox.modelData] ?? []).length === 0
                            width: parent.width
                            text: "Vacía"
                            color: Theme.c.textDim
                            font.family: Theme.fontBody
                            font.pixelSize: Theme.pixel ? 18 : 12
                        }
                    }
                }
            }
        }

        // Lo que se puede hacer con el módulo elegido.
        Flow {
            width: parent.width
            spacing: 8

            Text {
                visible: root.current === ""
                height: 40
                verticalAlignment: Text.AlignVCenter
                text: "Tocá un módulo para moverlo, juntarlo con otra píldora, separarlo, quitarlo o ver sus opciones."
                color: Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 20 : 13
            }

            Button {
                visible: root.current !== ""
                icon: "chevron_left"
                text: "Mover"
                enabled: root.can.left
                onClicked: BarCatalog.move(root.current, -1)
            }

            Button {
                visible: root.current !== ""
                icon: "chevron_right"
                text: "Mover"
                enabled: root.can.right
                onClicked: BarCatalog.move(root.current, 1)
            }

            Button {
                visible: root.current !== ""
                icon: "link"
                text: "Juntar con la anterior"
                enabled: root.can.join
                onClicked: BarCatalog.joinPrevious(root.current)
            }

            Button {
                visible: root.current !== ""
                icon: "link_off"
                text: "Separar"
                enabled: root.can.split
                onClicked: BarCatalog.split(root.current)
            }

            Button {
                visible: root.current !== ""
                icon: "delete"
                text: "Quitar"
                onClicked: {
                    BarCatalog.remove(root.current);
                    root.selected = "";
                }
            }

            Button {
                visible: root.current === ""
                icon: "restart_alt"
                text: "Volver al diseño de cactus"
                onClicked: BarCatalog.resetLayout()
            }
        }
    }

    // Opciones del módulo elegido.
    Repeater {
        model: root.selectedInfo?.options ?? []

        SettingsRow {
            id: optionRow
            required property var modelData
            icon: root.selectedInfo?.icon ?? ""
            title: modelData.label
            description: modelData.description

            Switch {
                checked: BarCatalog.option(root.current, optionRow.modelData.key) === true
                onToggled: checked => BarCatalog.setOption(root.current, optionRow.modelData.key, checked)
            }
        }
    }

    Text {
        visible: root.selectedInfo !== null && (root.selectedInfo?.options ?? []).length === 0
        text: (root.selectedInfo?.label ?? "") + " no tiene opciones."
        color: Theme.c.textDim
        font.family: Theme.fontBody
        font.pixelSize: Theme.pixel ? 20 : 13
    }

    Card {
        width: parent.width
        icon: "add_circle"
        title: "Agregar"
        subtitle: BarCatalog.available.length === 0 ? "Ya están todos en la barra" : "Cada uno entra como una píldora nueva"

        Row {
            visible: BarCatalog.available.length > 0
            spacing: 12

            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: "En la zona"
                color: Theme.c.text
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 22 : 14
            }

            Segmented {
                anchors.verticalCenter: parent.verticalCenter
                options: [
                    {
                        id: "left",
                        label: "Izquierda"
                    },
                    {
                        id: "center",
                        label: "Centro"
                    },
                    {
                        id: "right",
                        label: "Derecha"
                    }
                ]
                current: root.addTo
                onPicked: id => root.addTo = id
            }
        }

        Repeater {
            model: BarCatalog.available

            ItemRow {
                id: availableRow
                required property var modelData
                width: parent.width
                icon: modelData.icon
                title: modelData.label
                detail: modelData.description

                Button {
                    text: "Agregar"
                    icon: "add"
                    onClicked: {
                        BarCatalog.add(availableRow.modelData.id, root.addTo);
                        root.selected = availableRow.modelData.id;
                    }
                }
            }
        }
    }
}
