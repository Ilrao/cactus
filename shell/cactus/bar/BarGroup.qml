import QtQuick
import qs.theme
import qs.common

// Un grupo de módulos de la barra: una píldora con los módulos adentro. Un
// botón "bare" solo en su grupo (Tuna) va sin píldora. Si ningún módulo del
// grupo se ve (la batería en una compu de escritorio, la bandeja vacía), el
// grupo tampoco.
Item {
    id: root

    property var ids: []
    property var barWindow
    property var screen
    property bool flat: false

    readonly property bool bare: root.ids.length === 1 && (BarCatalog.module(root.ids[0])?.bare ?? false)
    // Un módulo con fondo propio, solo en su píldora: la llena dejando un
    // borde finito (más el borde de 4 px en Pixel Art).
    readonly property bool fills: root.ids.length === 1 && slots.count > 0 && (slots.itemAt(0)?.item?.fillsPill ?? false)

    visible: root.bare ? (single.item?.shown ?? false) : pill.contentWidth > 0
    implicitWidth: root.bare ? single.implicitWidth : pill.implicitWidth
    implicitHeight: root.bare ? single.implicitHeight : pill.implicitHeight

    // Crea el módulo con lo que necesita saber.
    function load(loader, id, bare) {
        const m = BarCatalog.module(id);
        if (!m)
            return;
        const props = {
            moduleId: id,
            barWindow: root.barWindow,
            screen: root.screen
        };
        if (m.file === "ButtonModule.qml")
            props.bare = bare;
        loader.setSource(Qt.resolvedUrl(m.file), props);
    }

    Loader {
        id: single
        active: root.bare
        anchors.verticalCenter: parent.verticalCenter
        Component.onCompleted: if (root.bare)
            root.load(single, root.ids[0], true)
    }

    Pill {
        id: pill
        visible: !root.bare
        flat: root.flat
        fixedHeight: BarCatalog.pillHeight
        padding: root.fills ? Theme.border + 4 : 16
        anchors.verticalCenter: parent.verticalCenter

        Repeater {
            id: slots
            model: root.bare ? [] : root.ids

            delegate: Loader {
                id: slot

                required property var modelData

                anchors.verticalCenter: parent ? parent.verticalCenter : undefined
                visible: status === Loader.Ready && (item?.shown ?? false)
                Component.onCompleted: root.load(slot, slot.modelData, false)
            }
        }
    }
}
