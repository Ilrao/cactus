import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme
import qs.common

// Ajustes: una barra lateral con las secciones (con buscador y grupos que se
// despliegan) y, a la derecha, la página elegida. Esc o clic afuera lo
// cierra; escribir empieza a buscar.
PanelWindow {
    id: win

    visible: reveal.active
    anchors {
        top: true
        bottom: true
        left: true
        right: true
    }
    exclusionMode: ExclusionMode.Ignore
    focusable: true
    color: "transparent"
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.keyboardFocus: WlrKeyboardFocus.OnDemand
    WlrLayershell.namespace: "cactus-panel"

    // La página abierta (la usa la vista previa).
    readonly property var currentPage: page.item
    readonly property bool searchShown: Theme.hard || PanelState.searching

    Reveal {
        id: reveal
        item: win.contentItem
        open: PanelState.open
    }

    function startSearch(text) {
        PanelState.searching = true;
        search.text = text;
        search.forceActiveFocus();
    }

    function stopSearch() {
        PanelState.searching = false;
        search.text = "";
        frame.forceActiveFocus();
    }

    Rectangle {
        anchors.fill: parent
        color: Theme.c.shadow
        opacity: 0.45 * Theme.frames(Math.min(1, reveal.value))
    }

    MouseArea {
        anchors.fill: parent
        onClicked: PanelState.open = false
    }

    Item {
        id: frame

        focus: true
        Keys.onEscapePressed: PanelState.open = false
        // Escribir en cualquier momento empieza una búsqueda.
        Keys.onPressed: event => {
            if (event.text.length === 1 && event.text >= " " && !(event.modifiers & (Qt.ControlModifier | Qt.AltModifier | Qt.MetaModifier))) {
                win.startSearch(event.text);
                event.accepted = true;
            }
        }

        anchors.centerIn: parent
        anchors.verticalCenterOffset: reveal.shift
        width: Math.min(parent.width - 80, 1180)
        height: Math.min(parent.height - 60, 760)
        opacity: reveal.opacity
        scale: reveal.scale

        MouseArea {
            anchors.fill: parent
        }

        Rectangle {
            visible: Theme.hard
            x: Theme.shadowOffset
            y: Theme.shadowOffset
            width: parent.width
            height: parent.height
            color: Theme.c.shadow
        }

        Rectangle {
            anchors.fill: parent
            radius: Theme.radius(28)
            color: Theme.c.surface
            border.width: Theme.border
            border.color: Theme.c.outline
        }

        // Pixel Art: barra de título de ventana.
        Rectangle {
            id: titleBar
            visible: Theme.hard
            x: Theme.border
            y: Theme.border
            width: parent.width - Theme.border * 2
            height: Theme.hard ? 40 : 0
            color: Theme.c.accent

            Text {
                anchors.verticalCenter: parent.verticalCenter
                x: 14
                text: I18n.tr("Ajustes").toUpperCase()
                color: Theme.c.onAccent
                font.family: Theme.fontDisplay
                font.pixelSize: Theme.pixel ? 12 : 18
            }

            Icon {
                anchors.verticalCenter: parent.verticalCenter
                anchors.right: parent.right
                anchors.rightMargin: 14
                name: "close"
                size: 22
                color: Theme.c.onAccent

                MouseArea {
                    anchors.fill: parent
                    anchors.margins: -8
                    cursorShape: Qt.PointingHandCursor
                    onClicked: PanelState.open = false
                }
            }
        }

        // Barra lateral.
        Item {
            id: nav

            anchors.top: Theme.hard ? titleBar.bottom : parent.top
            anchors.bottom: parent.bottom
            anchors.bottomMargin: Theme.border
            x: Theme.border
            width: 256

            // Fondo de la barra lateral (con las esquinas de la izquierda del panel).
            Rectangle {
                anchors.fill: parent
                visible: Theme.hard
                color: Theme.c.bg
            }

            Rectangle {
                visible: !Theme.hard
                anchors.fill: parent
                anchors.rightMargin: -28
                radius: 28
                color: Theme.mix(Theme.c.surface, Theme.c.bg, 0.45)

                Rectangle {
                    anchors.right: parent.right
                    width: 28
                    height: parent.height
                    color: Theme.c.surface
                }
            }

            // Título y buscador.
            Item {
                id: header

                x: 14
                y: Theme.hard ? 14 : 18
                width: parent.width - 28
                height: 40

                Rectangle {
                    id: gear
                    visible: !win.searchShown && !Theme.hard
                    anchors.verticalCenter: parent.verticalCenter
                    x: 6
                    width: 40
                    height: 40
                    radius: 14
                    color: Theme.c.accentContainer

                    Icon {
                        anchors.centerIn: parent
                        name: "settings"
                        size: 22
                        color: Theme.c.onAccentContainer
                    }
                }

                Text {
                    visible: !win.searchShown
                    anchors.verticalCenter: parent.verticalCenter
                    x: Theme.hard ? 10 : 58
                    text: I18n.tr("Ajustes")
                    color: Theme.c.text
                    font.family: Theme.fontDisplay
                    font.pixelSize: 20
                    font.weight: Font.DemiBold
                }

                // Botón de buscar (Material): abre el campo.
                Rectangle {
                    visible: !win.searchShown
                    anchors.verticalCenter: parent.verticalCenter
                    anchors.right: parent.right
                    width: 36
                    height: 36
                    radius: 12
                    color: searchArea.containsMouse ? Theme.c.surfaceHighest : Theme.c.surfaceHigh

                    Icon {
                        anchors.centerIn: parent
                        name: "search"
                        size: 20
                    }

                    MouseArea {
                        id: searchArea
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onClicked: win.startSearch("")
                    }
                }

                Rectangle {
                    visible: win.searchShown
                    anchors.fill: parent
                    radius: Theme.radius(12)
                    color: Theme.hard ? Theme.c.surface : Theme.c.surfaceHigh
                    border.width: Theme.hard ? Theme.border : (search.activeFocus ? 2 : 0)
                    border.color: Theme.hard ? Theme.c.outline : Theme.c.accent

                    Icon {
                        id: searchIcon
                        anchors.verticalCenter: parent.verticalCenter
                        x: 10
                        name: "search"
                        size: 18
                        color: Theme.c.textDim
                    }

                    TextInput {
                        id: search

                        anchors.left: searchIcon.right
                        anchors.leftMargin: 8
                        anchors.right: clear.left
                        anchors.rightMargin: 6
                        anchors.verticalCenter: parent.verticalCenter
                        clip: true
                        color: Theme.c.text
                        selectionColor: Theme.c.accent
                        selectedTextColor: Theme.c.onAccent
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 22 : 15
                        onTextChanged: PanelState.query = text

                        Keys.onEscapePressed: {
                            if (text !== "" || !Theme.hard)
                                win.stopSearch();
                            else
                                PanelState.open = false;
                        }
                        // Enter abre el primer resultado.
                        Keys.onReturnPressed: {
                            const first = PanelState.rows.find(r => r.kind === "item");
                            if (first) {
                                PanelState.select(first.entry.id);
                                win.stopSearch();
                            }
                        }

                        Text {
                            visible: search.text === ""
                            text: I18n.tr("Buscar")
                            color: Theme.c.textDim
                            font: search.font
                        }
                    }

                    Icon {
                        id: clear
                        visible: search.text !== "" || !Theme.hard
                        anchors.verticalCenter: parent.verticalCenter
                        anchors.right: parent.right
                        anchors.rightMargin: 10
                        name: "close"
                        size: 18
                        color: Theme.c.textDim

                        MouseArea {
                            anchors.fill: parent
                            anchors.margins: -8
                            cursorShape: Qt.PointingHandCursor
                            onClicked: win.stopSearch()
                        }
                    }
                }
            }

            Flickable {
                anchors.top: header.bottom
                anchors.topMargin: 14
                anchors.bottom: parent.bottom
                anchors.bottomMargin: 12
                width: parent.width
                contentHeight: list.implicitHeight
                clip: true
                boundsBehavior: Flickable.StopAtBounds

                Column {
                    id: list
                    width: parent.width

                    Repeater {
                        model: PanelState.rows

                        Item {
                            id: entry

                            required property var modelData
                            readonly property bool separator: modelData.kind === "separator"
                            readonly property bool group: modelData.kind === "group"
                            readonly property bool active: !separator && !group && PanelState.section === modelData.entry.id
                            // Un grupo cerrado se marca si la sección abierta está adentro.
                            readonly property bool holdsActive: group && modelData.entry.children.some(c => c.id === PanelState.section)
                            readonly property bool expanded: group && !!PanelState.expanded[modelData.entry.id]
                            // Los hijos de un grupo cerrado se pliegan.
                            readonly property bool folded: !separator && modelData.group !== "" && !PanelState.expanded[modelData.group]
                            readonly property int indent: separator ? 0 : modelData.depth * 16
                            readonly property color ink: active ? (Theme.hard ? Theme.c.onAccent : Theme.c.onAccentContainer) : Theme.c.text

                            width: nav.width
                            height: folded ? 0 : (separator ? 17 : (Theme.hard ? 40 : 44))
                            opacity: folded ? 0 : 1
                            clip: true

                            Behavior on height {
                                NumberAnimation {
                                    duration: Theme.animMs
                                    easing.type: Easing.OutCubic
                                }
                            }
                            Behavior on opacity {
                                NumberAnimation {
                                    duration: Theme.animMs
                                }
                            }

                            Rectangle {
                                visible: entry.separator
                                anchors.verticalCenter: parent.verticalCenter
                                x: 24
                                width: parent.width - 48
                                height: Theme.hard ? 4 : 1
                                color: Theme.hard ? Theme.c.outline : Theme.c.surfaceHighest
                            }

                            Rectangle {
                                id: plate

                                visible: !entry.separator
                                x: 14 + entry.indent
                                y: 2
                                width: parent.width - 28 - entry.indent
                                height: parent.height - 4
                                radius: Theme.radius(14)
                                color: entry.active ? (Theme.hard ? Theme.c.accent : Theme.c.accentContainer) : (rowArea.containsMouse ? Theme.c.surfaceHigh : "transparent")

                                Behavior on color {
                                    ColorAnimation {
                                        duration: Theme.animMs / 2
                                    }
                                }

                                Icon {
                                    id: rowIcon
                                    anchors.verticalCenter: parent.verticalCenter
                                    x: 12
                                    name: entry.separator ? "" : entry.modelData.entry.icon
                                    size: 20
                                    filled: entry.active || entry.holdsActive
                                    color: entry.active ? entry.ink : (entry.holdsActive ? Theme.c.accent : Theme.c.textDim)
                                }

                                Text {
                                    anchors.verticalCenter: parent.verticalCenter
                                    anchors.left: rowIcon.right
                                    anchors.leftMargin: 12
                                    anchors.right: chevron.left
                                    text: entry.separator ? "" : entry.modelData.entry.label
                                    color: entry.ink
                                    elide: Text.ElideRight
                                    font.family: Theme.fontBody
                                    font.pixelSize: Theme.pixel ? 24 : 15
                                    font.weight: entry.active ? Font.DemiBold : Font.Normal
                                }

                                Icon {
                                    id: chevron
                                    visible: entry.group
                                    anchors.verticalCenter: parent.verticalCenter
                                    anchors.right: parent.right
                                    anchors.rightMargin: 10
                                    width: entry.group ? 20 : 0
                                    name: "expand_more"
                                    size: 20
                                    color: Theme.c.textDim
                                    rotation: entry.expanded ? 180 : 0

                                    Behavior on rotation {
                                        NumberAnimation {
                                            duration: Theme.animMs
                                            easing.type: Easing.OutBack
                                        }
                                    }
                                }

                                MouseArea {
                                    id: rowArea
                                    anchors.fill: parent
                                    hoverEnabled: true
                                    cursorShape: Qt.PointingHandCursor
                                    onClicked: {
                                        if (entry.group) {
                                            PanelState.toggleGroup(entry.modelData.entry.id);
                                        } else {
                                            PanelState.select(entry.modelData.entry.id);
                                            if (PanelState.query !== "")
                                                win.stopSearch();
                                        }
                                    }
                                }
                            }
                        }
                    }

                    Text {
                        visible: PanelState.rows.length === 0
                        x: 24
                        width: nav.width - 48
                        topPadding: 8
                        text: I18n.tr("No hay nada con ese nombre.")
                        color: Theme.c.textDim
                        wrapMode: Text.Wrap
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 20 : 13
                    }
                }
            }
        }

        // La página entra deslizándose desde abajo al cambiar de sección.
        property real pageT: 1

        NumberAnimation {
            id: pageIn
            target: frame
            property: "pageT"
            from: 0
            to: 1
            duration: Theme.enterMs * 0.6
            easing.type: Easing.OutCubic
        }

        Loader {
            id: page

            anchors.top: Theme.hard ? titleBar.bottom : parent.top
            anchors.topMargin: Theme.hard ? 24 : 28
            anchors.bottom: parent.bottom
            anchors.bottomMargin: Theme.hard ? 24 : 28
            anchors.left: nav.right
            anchors.leftMargin: Theme.hard ? 28 : 16
            anchors.right: parent.right
            anchors.rightMargin: Theme.hard ? 28 : 32

            opacity: Theme.hard ? 1 : frame.pageT
            transform: Translate {
                y: (1 - Theme.frames(frame.pageT)) * 16
            }

            // Las páginas se crean al abrirlas: así no consultan nada con el panel cerrado.
            active: reveal.active
            onSourceChanged: pageIn.restart()
            source: {
                switch (PanelState.section) {
                case "sound":
                    return "SoundPage.qml";
                case "network":
                    return "NetworkPage.qml";
                case "bluetooth":
                    return "BluetoothPage.qml";
                case "power":
                    return "PowerPage.qml";
                case "fans":
                    return "FansPage.qml";
                case "rgb":
                    return "RgbPage.qml";
                case "themes":
                case "wallpapers":
                    return "ThemesPage.qml";
                case "dock":
                    return "DockPage.qml";
                case "language":
                    return "LanguagePage.qml";
                case "capture":
                    return "CapturePage.qml";
                case "bar":
                    return "BarPage.qml";
                default:
                    return "DisplayPage.qml";
                }
            }
        }
    }
}
