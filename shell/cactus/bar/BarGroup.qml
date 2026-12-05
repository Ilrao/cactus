import QtQuick
import qs.theme
import qs.common

// Un grupo de módulos de la barra: una píldora con los módulos adentro.
// Dentro del notch, o si son todos botones redondos (energía, cambiar
// diseño), va sin fondo. Si ningún módulo del grupo se ve (la batería en
// una compu de escritorio, la bandeja vacía), el grupo tampoco.
Item {
    id: root

    property var ids: []
    property var barWindow
    property var screen
    property bool flat: false
    property var host: null

    readonly property bool buttons: root.ids.length > 0 && root.ids.every(id => BarCatalog.module(id)?.button ?? false)
    readonly property bool bare: root.buttons || root.host !== null

    visible: pill.contentWidth > 0
    implicitWidth: pill.implicitWidth
    implicitHeight: pill.implicitHeight

    // Crea el módulo con lo que necesita saber.
    function load(loader, id) {
        const m = BarCatalog.module(id);
        if (!m)
            return;
        const props = {
            moduleId: id,
            barWindow: root.barWindow,
            screen: root.screen,
            host: root.host
        };
        if (m.button)
            props.round = root.buttons;
        loader.setSource(Qt.resolvedUrl(m.file), props);
    }

    Pill {
        id: pill
        flat: root.flat || root.bare
        fixedHeight: BarCatalog.pillHeight
        padding: root.bare ? 0 : 12
        spacing: root.buttons ? 6 : 10
        anchors.verticalCenter: parent.verticalCenter

        Repeater {
            model: root.ids

            delegate: Loader {
                id: slot

                required property var modelData

                anchors.verticalCenter: parent ? parent.verticalCenter : undefined
                visible: status === Loader.Ready && (item?.shown ?? false)
                Component.onCompleted: root.load(slot, slot.modelData)
            }
        }
    }
}
