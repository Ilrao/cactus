import QtQuick
import qs.theme
import qs.common
import qs.bar

// Barra → Módulos: arriba, la barra con sus tres zonas y sus píldoras. Los
// módulos se arrastran: a otra posición de una píldora, a otra píldora, a
// una zona (queda en una píldora nueva) o a "Agregar" (se saca). También
// se arrastran desde "Agregar" a la barra. Clic en un módulo: botones para
// moverlo con precisión y sus opciones.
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

    // Arrastrar y soltar: el módulo que se arrastra y dónde caería
    // ({zone, group, index}; group -1 es una píldora nueva; remove: true lo saca).
    property string dragId: ""
    property var target: null
    readonly property bool dragging: root.dragId !== ""
    readonly property string dragKey: "cactus-bar-module"

    // Mientras se arrastra, la página no se desplaza.
    interactive: !root.dragging

    // Al apretar: la copia queda centrada donde se apretó, lista para
    // arrastrar (así sigue al mouse aunque se agarre una fila ancha).
    function prepareDrag(id, from, x, y) {
        root.pendingId = id;
        const p = from.mapToItem(root.contentItem, x, y);
        ghost.x = p.x - ghost.width / 2;
        ghost.y = p.y - ghost.height / 2;
        root.target = null;
    }
    property string pendingId: ""

    function endDrag() {
        const id = root.dragId;
        const t = root.target;
        root.dragId = "";
        root.target = null;
        if (!id || !t)
            return;
        if (t.remove) {
            BarCatalog.remove(id);
            if (root.selected === id)
                root.selected = "";
            return;
        }
        BarCatalog.place(id, t.zone, t.group, t.index);
        root.selected = id;
    }

    // Lo que se arrastra: una copia del módulo que sigue al mouse.
    Rectangle {
        id: ghost

        parent: root.contentItem
        z: 1000
        visible: root.dragging
        width: ghostRow.implicitWidth + 20
        height: Theme.pixel ? 34 : 32
        radius: Theme.radius(16)
        color: Theme.c.accent
        border.width: Theme.pixel ? 2 : 0
        border.color: Theme.c.outline
        opacity: 0.92
        scale: Theme.pixel ? 1 : 1.06

        Drag.active: root.dragging
        Drag.keys: [root.dragKey]
        Drag.hotSpot.x: width / 2
        Drag.hotSpot.y: height / 2

        Row {
            id: ghostRow
            anchors.centerIn: parent
            spacing: 6

            Icon {
                anchors.verticalCenter: parent.verticalCenter
                name: BarCatalog.module(root.pendingId)?.icon ?? ""
                size: 18
                filled: true
                color: Theme.c.onAccent
            }

            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: BarCatalog.module(root.pendingId)?.label ?? ""
                color: Theme.c.onAccent
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 20 : 13
                font.weight: Font.DemiBold
            }
        }
    }

    // Lo que hace arrastrable a un módulo: en el diseño o en "Agregar". Un
    // clic sin arrastrar llama a tapped.
    component DragArea: MouseArea {
        id: area

        property string moduleId
        signal tapped

        property bool moved: false

        anchors.fill: parent
        hoverEnabled: true
        cursorShape: root.dragging ? Qt.ClosedHandCursor : Qt.OpenHandCursor
        preventStealing: true
        drag.target: ghost
        drag.threshold: 6
        // Sin esto, la copia arranca corrida la distancia del umbral.
        drag.smoothed: false
        drag.onActiveChanged: {
            if (drag.active) {
                area.moved = true;
                root.dragId = root.pendingId;
            } else if (area.moved) {
                root.endDrag();
            }
        }
        onPressed: mouse => {
            area.moved = false;
            root.prepareDrag(area.moduleId, area, mouse.x, mouse.y);
        }
        onReleased: if (!area.moved)
            area.tapped()
        onCanceled: {
            root.dragId = "";
            root.target = null;
        }
    }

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

        // Soltar sobre un módulo: antes o después de él, según la mitad.
        property string zone
        property int groupIndex: -1
        property int chipIndex: -1
        readonly property bool dropHere: root.target !== null && !root.target.remove && root.target.zone === chip.zone && root.target.group === chip.groupIndex && (root.target.index === chip.chipIndex || root.target.index === chip.chipIndex + 1)
        opacity: root.dragId === chip.moduleId ? 0.35 : 1

        DropArea {
            anchors.fill: parent
            keys: [root.dragKey]
            onEntered: drag => update(drag)
            onPositionChanged: drag => update(drag)
            function update(drag) {
                root.target = {
                    zone: chip.zone,
                    group: chip.groupIndex,
                    index: chip.chipIndex + (drag.x > chip.width / 2 ? 1 : 0)
                };
            }
        }

        // Dónde entraría el módulo que se arrastra.
        Rectangle {
            visible: chip.dropHere
            x: root.target && root.target.index === chip.chipIndex ? -5 : parent.width + 2
            y: 2
            width: 3
            height: parent.height - 4
            radius: 1
            color: Theme.c.accent2
        }

        DragArea {
            id: chipArea
            moduleId: chip.moduleId
            onTapped: root.selected = root.current === chip.moduleId ? "" : chip.moduleId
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
                    border.width: Theme.pixel ? Theme.border : (zoneDrop.newPillHere ? 2 : 1)
                    border.color: zoneDrop.newPillHere ? Theme.c.accent2 : (Theme.pixel ? Theme.c.outline : Theme.c.surfaceHighest)

                    readonly property var groups: BarCatalog.layout[zoneBox.modelData] ?? []

                    // Soltar en la zona, fuera de las píldoras: una píldora nueva
                    // donde se soltó (entre las que hay).
                    DropArea {
                        id: zoneDrop

                        readonly property bool newPillHere: root.target !== null && !root.target.remove && root.target.zone === zoneBox.modelData && root.target.group === -1

                        anchors.fill: parent
                        keys: [root.dragKey]
                        onEntered: drag => update(drag)
                        onPositionChanged: drag => update(drag)
                        function update(drag) {
                            let index = zoneBox.groups.length;
                            for (let i = 0; i < groupRepeater.count; i++) {
                                const g = groupRepeater.itemAt(i);
                                if (g && drag.y < zoneColumn.y + g.y + g.height / 2) {
                                    index = i;
                                    break;
                                }
                            }
                            root.target = {
                                zone: zoneBox.modelData,
                                group: -1,
                                index: index
                            };
                        }
                    }

                    // La línea donde quedaría la píldora nueva.
                    Rectangle {
                        visible: zoneDrop.newPillHere
                        x: 12
                        width: parent.width - 24
                        height: 3
                        radius: 1
                        color: Theme.c.accent2
                        y: {
                            const t = root.target;
                            if (!t || groupRepeater.count === 0)
                                return zoneColumn.y + 30;
                            const i = Math.min(t.index, groupRepeater.count);
                            const g = groupRepeater.itemAt(i < groupRepeater.count ? i : groupRepeater.count - 1);
                            if (!g)
                                return zoneColumn.y + 30;
                            return zoneColumn.y + (i < groupRepeater.count ? g.y - 6 : g.y + g.height + 4);
                        }
                    }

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
                            id: groupRepeater
                            model: zoneBox.groups

                            // Una píldora: sus módulos, uno al lado del otro (o abajo si no entran).
                            Rectangle {
                                id: group

                                required property var modelData
                                required property int index
                                readonly property bool dropHere: root.target !== null && !root.target.remove && root.target.zone === zoneBox.modelData && root.target.group === group.index

                                width: zoneColumn.width
                                height: groupFlow.implicitHeight + 12
                                radius: Theme.radius(22)
                                color: group.dropHere ? Qt.rgba(Theme.c.accent2.r, Theme.c.accent2.g, Theme.c.accent2.b, 0.12) : "transparent"
                                border.width: Theme.pixel ? 2 : (group.dropHere ? 2 : 1)
                                border.color: group.dropHere ? Theme.c.accent2 : (group.modelData.includes(root.current) ? Theme.c.accent : Theme.c.outline)

                                // Soltar en la píldora (no sobre un módulo): al final.
                                DropArea {
                                    anchors.fill: parent
                                    keys: [root.dragKey]
                                    onEntered: root.target = {
                                        zone: zoneBox.modelData,
                                        group: group.index,
                                        index: group.modelData.length
                                    }
                                }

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
                                            required property int index
                                            moduleId: modelData
                                            zone: zoneBox.modelData
                                            groupIndex: group.index
                                            chipIndex: index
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
                text: "Arrastrá los módulos para ordenarlos; soltalos en Agregar para sacarlos. Con un clic, sus opciones."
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
        id: addCard
        width: parent.width
        icon: "add_circle"
        title: "Agregar"
        subtitle: root.dragging && !BarCatalog.available.some(m => m.id === root.dragId) ? "Soltalo acá para sacarlo de la barra" : (BarCatalog.available.length === 0 ? "Ya están todos en la barra" : "Arrastralos a la barra, o con Agregar entran como una píldora nueva")

        // Soltar un módulo de la barra acá lo saca.
        DropArea {
            id: removeDrop
            parent: addCard
            anchors.fill: parent
            keys: [root.dragKey]
            onEntered: root.target = BarCatalog.available.some(m => m.id === root.dragId) ? null : {
                remove: true
            }
        }

        Rectangle {
            parent: addCard
            anchors.fill: parent
            visible: root.target?.remove === true
            radius: Theme.radius(20)
            color: Qt.rgba(Theme.c.accent2.r, Theme.c.accent2.g, Theme.c.accent2.b, 0.12)
            border.width: 2
            border.color: Theme.c.accent2
        }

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
                opacity: root.dragId === modelData.id ? 0.35 : 1

                // Arrastrar la fila a la barra la agrega ahí (debajo del botón).
                DragArea {
                    parent: availableRow
                    z: -1
                    moduleId: availableRow.modelData.id
                }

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
