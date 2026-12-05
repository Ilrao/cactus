import QtQuick
import Quickshell
import qs.theme
import qs.osd

// La distribución del teclado (de Niri, en OsdState); clic para pasar a la
// siguiente. Con una sola distribución se muestra igual.
BarModule {
    id: root

    readonly property string name: OsdState.layouts[OsdState.layoutIndex] ?? ""

    // "Spanish (Latin American)" → "ES", "English (US)" → "US".
    function abbrev(name) {
        const m = name.match(/\(([A-Z]{2})\)/);
        if (m)
            return m[1];
        const known = {
            Spanish: "ES",
            English: "EN",
            Portuguese: "PT",
            French: "FR",
            German: "DE",
            Italian: "IT",
            Russian: "RU",
            Japanese: "JA",
            Catalan: "CA"
        };
        const first = name.split(" ")[0];
        return known[first] ?? first.slice(0, 2).toUpperCase();
    }

    shown: root.name !== ""
    implicitWidth: label.implicitWidth
    implicitHeight: 24

    Text {
        id: label
        anchors.verticalCenter: parent.verticalCenter
        text: root.abbrev(root.name)
        color: root.fg
        font.family: Theme.fontBody
        font.pixelSize: root.fontSize
        font.weight: Font.Bold
    }

    MouseArea {
        anchors.fill: parent
        anchors.margins: -6
        cursorShape: Qt.PointingHandCursor
        onClicked: Quickshell.execDetached(["niri", "msg", "action", "switch-layout", "next"])
    }
}
