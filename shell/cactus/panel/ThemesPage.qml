import QtQuick
import Quickshell
import Quickshell.Io
import qs.theme
import qs.config
import qs.common

// Temas: estilo, paleta y fondo de pantalla. Elegir un estilo o una paleta
// cambia toda la shell de prueba; "Aplicar tema" lo guarda y lo lleva a
// Niri, la terminal, las apps y las luces.
Page {
    id: root

    title: "Temas"
    subtitle: "Un tema combina un estilo (formas, letras y animaciones) con una paleta de colores."

    property var info: null
    property var walls: null
    property string message: ""
    property bool messageIsError: false

    readonly property var current: info?.current ?? null
    readonly property var palettes: info?.palettes ?? []
    readonly property var fondo: palettes.find(p => p.name === "fondo") ?? null

    // Lo elegido (de prueba hasta aplicarlo).
    property string styleId: ""
    property string paletteId: ""
    property bool applyTerminal: true
    property bool applyApps: true
    property bool applyRGB: true
    // La pantalla de inicio: copiar el tema ahí pide la contraseña (es del
    // sistema), así que se elige cada vez y no se guarda.
    property bool applyGreeter: false

    readonly property var chosenPalette: palettes.find(p => p.name === paletteId) ?? null
    readonly property bool dirty: !!current && (styleId !== current.style || paletteId !== current.palette || applyTerminal !== current.applyTerminal || applyApps !== current.applyApps || applyRGB !== current.applyRGB || applyGreeter)

    Process {
        id: lister
        command: [Config.cactus, "theme", "list", "--json"]
        running: true
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    root.info = JSON.parse(text);
                    const c = root.info.current;
                    root.styleId = c.style;
                    root.paletteId = c.palette;
                    root.applyTerminal = c.applyTerminal;
                    root.applyApps = c.applyApps;
                    root.applyRGB = c.applyRGB;
                } catch (e) {}
            }
        }
    }

    Process {
        id: wallLister
        command: [Config.cactus, "wallpaper", "list", "--json"]
        running: true
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    root.walls = JSON.parse(text);
                } catch (e) {}
                if (PanelState.focusWallpapers) {
                    PanelState.focusWallpapers = false;
                    scrollToWalls.start();
                }
            }
        }
    }

    // "Apariencia" y "Fondos" son la misma página: al pasar de una a otra
    // sube al principio o baja hasta los fondos.
    Connections {
        target: PanelState

        function onSectionChanged() {
            if (PanelState.section === "wallpapers") {
                PanelState.focusWallpapers = false;
                scrollToWalls.start();
            } else if (PanelState.section === "themes") {
                root.contentY = 0;
            }
        }
    }

    Timer {
        id: scrollToWalls
        interval: 50
        onTriggered: root.contentY = Math.max(0, Math.min(wallCard.y + wallCard.parent.y, root.contentHeight - root.height))
    }

    Process {
        id: runner
        stderr: StdioCollector {
            id: runnerErr
        }
        onExited: code => {
            root.messageIsError = code !== 0;
            root.message = code === 0 ? "" : (runnerErr.text.trim().split("\n").pop() || "No se pudo aplicar.");
            if (code === 0)
                Theme.discardPreview();
            if (code === 0 && root.applyGreeter) {
                root.message = "Pasando el tema a la pantalla de inicio…";
                greeterRunner.running = true;
            }
            lister.running = true;
            wallLister.running = true;
        }
    }

    // cactus greeter update: copia el tema a la pantalla de inicio (pide la
    // contraseña con el diálogo de polkit).
    Process {
        id: greeterRunner
        command: [Config.cactus, "greeter", "update"]
        stderr: StdioCollector {
            id: greeterErr
        }
        onExited: code => {
            root.applyGreeter = false;
            root.messageIsError = code !== 0;
            root.message = code === 0 ? "" : "La pantalla de inicio no cambió: " + (greeterErr.text.trim().split("\n").pop() || "se canceló.");
        }
    }

    // Probar el tema elegido en toda la shell.
    function tryIt() {
        const p = root.palettes.find(x => x.name === root.paletteId);
        if (!root.current || !p)
            return;
        if (root.styleId === root.current.style && root.paletteId === root.current.palette)
            Theme.discardPreview();
        else
            Theme.preview(root.styleId, p.shell, p.light);
    }
    onStyleIdChanged: tryIt()
    onPaletteIdChanged: tryIt()

    function apply() {
        const onOff = b => b ? "on" : "off";
        root.message = "Aplicando…";
        root.messageIsError = false;
        runner.command = [Config.cactus, "theme", "set", "--style", root.styleId, "--palette", root.paletteId, "--terminal", onOff(root.applyTerminal), "--apps", onOff(root.applyApps), "--rgb", onOff(root.applyRGB)];
        runner.running = true;
    }

    function discard() {
        const c = root.current;
        root.styleId = c.style;
        root.paletteId = c.palette;
        root.applyTerminal = c.applyTerminal;
        root.applyApps = c.applyApps;
        root.applyRGB = c.applyRGB;
        root.applyGreeter = false;
        Theme.discardPreview();
    }

    function setWallpaper(path) {
        root.message = "";
        runner.command = [Config.cactus, "wallpaper", "set", path];
        runner.running = true;
    }

    // ---- Estilo -------------------------------------------------------

    Card {
        width: parent.width
        title: "Estilo"
        icon: "shapes"

        // Dos por fila.
        Flow {
            width: parent.width
            spacing: 20

            Repeater {
                model: root.info?.styles ?? []

                Item {
                    id: styleCard

                    required property var modelData
                    readonly property bool active: root.styleId === modelData.id
                    readonly property bool isPixel: modelData.id === "pixel-art"
                    readonly property string kind: ({
                            "pixel-art": "pixel",
                            "bento": "bento",
                            "neo-brutalism": "brutal"
                        })[modelData.id] ?? "m3"

                    width: (parent.width - 20) / 2
                    height: mock.height + texts.implicitHeight + 44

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
                        radius: Theme.radius(32)
                        color: Theme.hard ? Theme.c.surface : Theme.c.surfaceHighest
                        border.width: styleCard.active ? (Theme.hard ? Theme.border : 3) : Theme.border
                        border.color: styleCard.active ? Theme.c.accent : Theme.c.outline
                    }

                    StyleMock {
                        id: mock
                        x: 16
                        y: 16
                        width: parent.width - 32
                        height: 150
                        kind: styleCard.kind
                        r: root.chosenPalette?.shell ?? Theme.c
                    }

                    Column {
                        id: texts
                        anchors.top: mock.bottom
                        anchors.topMargin: 12
                        x: 16
                        width: parent.width - 32 - check.width
                        spacing: 2

                        Text {
                            text: styleCard.modelData.label
                            color: Theme.c.text
                            // Cada estilo con su letra.
                            font.family: ({
                                    pixel: "Press Start 2P",
                                    bento: "Space Grotesk",
                                    brutal: "Archivo Black"
                                })[styleCard.kind] ?? "Roboto Flex"
                            font.pixelSize: styleCard.isPixel ? 12 : 17
                            font.weight: Font.DemiBold
                        }

                        Text {
                            width: parent.width
                            text: styleCard.modelData.desc
                            color: Theme.c.textDim
                            font.family: Theme.fontBody
                            font.pixelSize: Theme.pixel ? 19 : 13
                            wrapMode: Text.Wrap
                        }
                    }

                    Rectangle {
                        id: check
                        visible: styleCard.active
                        anchors.right: parent.right
                        anchors.rightMargin: 16
                        anchors.verticalCenter: texts.verticalCenter
                        width: 26
                        height: 26
                        radius: Theme.radius(13)
                        color: Theme.c.accent

                        Icon {
                            anchors.centerIn: parent
                            name: "check"
                            size: 18
                            color: Theme.c.onAccent
                        }
                    }

                    MouseArea {
                        anchors.fill: parent
                        cursorShape: Qt.PointingHandCursor
                        onClicked: root.styleId = styleCard.modelData.id
                    }
                }
            }
        }
    }

    // ---- Paleta -------------------------------------------------------

    Card {
        width: parent.width
        title: "Paleta"
        icon: "palette"
        subtitle: "Se ve en la shell, Niri, la terminal y las apps"

        Flow {
            width: parent.width
            spacing: 18

            Repeater {
                model: root.palettes

                Item {
                    id: swatch

                    required property var modelData
                    readonly property bool active: root.paletteId === modelData.name

                    width: 96
                    height: 120

                    // Cuatro cuartos: acento, segundo acento, contenedor y superficie.
                    Grid {
                        id: quarters
                        anchors.horizontalCenter: parent.horizontalCenter
                        y: 7
                        columns: 2
                        width: 64
                        height: 64

                        Repeater {
                            model: [swatch.modelData.shell.accent, swatch.modelData.shell.accent2, swatch.modelData.shell.accentContainer, swatch.modelData.shell.surface]

                            Rectangle {
                                required property string modelData
                                required property int index
                                width: 32
                                height: 32
                                color: modelData
                            }
                        }
                    }

                    // Material: los cuartos forman un círculo (máscara con el fondo de la tarjeta).
                    Rectangle {
                        visible: !Theme.hard
                        anchors.centerIn: quarters
                        width: 64 + 40
                        height: 64 + 40
                        radius: width / 2
                        color: "transparent"
                        border.width: 20
                        border.color: Theme.c.surfaceHigh
                    }

                    Rectangle {
                        visible: Theme.hard
                        anchors.centerIn: quarters
                        width: 64
                        height: 64
                        color: "transparent"
                        border.width: Theme.border
                        border.color: Theme.c.outline
                    }

                    // Anillo del elegido.
                    Rectangle {
                        visible: swatch.active
                        anchors.horizontalCenter: parent.horizontalCenter
                        width: 78
                        height: 78
                        radius: Theme.radius(39)
                        color: "transparent"
                        border.width: Theme.hard ? Theme.border : 3
                        border.color: Theme.c.accent
                    }

                    Text {
                        anchors.horizontalCenter: parent.horizontalCenter
                        anchors.bottom: parent.bottom
                        width: parent.width
                        horizontalAlignment: Text.AlignHCenter
                        text: swatch.modelData.label
                        color: swatch.active ? Theme.c.text : Theme.c.textDim
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 19 : 13
                        font.weight: swatch.active ? Font.DemiBold : Font.Normal
                        elide: Text.ElideRight
                    }

                    MouseArea {
                        anchors.fill: parent
                        cursorShape: Qt.PointingHandCursor
                        onClicked: root.paletteId = swatch.modelData.name
                    }
                }
            }
        }
    }

    // ---- Fondo --------------------------------------------------------

    Card {
        id: wallCard

        width: parent.width
        title: "Fondo de pantalla"
        icon: "wallpaper"
        subtitle: "Mod+W"

        Row {
            width: parent.width
            spacing: 12

            Text {
                anchors.verticalCenter: parent.verticalCenter
                width: parent.width - colorsFromWall.width - 12
                text: "Tomar los colores del fondo"
                color: Theme.c.text
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 22 : 15
            }

            Switch {
                id: colorsFromWall
                anchors.verticalCenter: parent.verticalCenter
                checked: root.paletteId === "fondo"
                enabled: !!root.fondo
                opacity: enabled ? 1 : 0.4
                onToggled: on => root.paletteId = on ? "fondo" : (root.current.palette !== "fondo" ? root.current.palette : (root.styleId === "pixel-art" ? "cactus-pixel" : (root.styleId === "neo-brutalism" ? "papel" : "cactus-noche")))
            }
        }

        Flow {
            width: parent.width
            spacing: 14

            Repeater {
                model: root.walls?.items ?? []

                Item {
                    id: wall

                    required property var modelData

                    width: 192
                    height: 108 + 30

                    Rectangle {
                        visible: Theme.hard
                        x: 5
                        y: 5
                        width: 192
                        height: 108
                        color: Theme.c.shadow
                    }

                    Rectangle {
                        id: frame
                        width: 192
                        height: 108
                        radius: Theme.radius(18)
                        color: Theme.c.surfaceHighest
                        border.width: wall.modelData.current ? (Theme.hard ? Theme.border : 3) : (Theme.hard ? Theme.border : 0)
                        border.color: wall.modelData.current ? Theme.c.accent : Theme.c.outline
                        clip: true

                        Image {
                            anchors.fill: parent
                            anchors.margins: wall.modelData.current ? 5 : (Theme.hard ? Theme.border : 0)
                            source: "file://" + wall.modelData.path
                            sourceSize: Qt.size(384, 216)
                            fillMode: Image.PreserveAspectCrop
                            asynchronous: true
                            smooth: !Theme.pixel
                        }

                        Rectangle {
                            visible: wall.modelData.current
                            anchors.right: parent.right
                            anchors.top: parent.top
                            anchors.margins: 10
                            width: 26
                            height: 26
                            radius: Theme.radius(13)
                            color: Theme.c.accent

                            Icon {
                                anchors.centerIn: parent
                                name: "check"
                                size: 18
                                color: Theme.c.onAccent
                            }
                        }
                    }

                    Text {
                        anchors.bottom: parent.bottom
                        width: parent.width
                        text: wall.modelData.name + (wall.modelData.builtin ? " · cactus" : "")
                        color: wall.modelData.current ? Theme.c.text : Theme.c.textDim
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 19 : 13
                        elide: Text.ElideRight
                    }

                    MouseArea {
                        anchors.fill: parent
                        cursorShape: Qt.PointingHandCursor
                        onClicked: root.setWallpaper(wall.modelData.path)
                    }
                }
            }
        }

        Row {
            spacing: 14

            Button {
                text: "Abrir la carpeta"
                icon: "folder_open"
                onClicked: Quickshell.execDetached(["xdg-open", root.walls?.dir ?? ""])
            }

            Text {
                anchors.verticalCenter: parent.verticalCenter
                width: parent.parent.width - 200
                wrapMode: Text.Wrap
                text: "Las imágenes de " + (root.walls?.dir ?? "~/Pictures/Wallpapers").replace(Quickshell.env("HOME"), "~") + " aparecen acá. Los fondos de cactus cambian de color con la paleta."
                color: Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 19 : 13
            }
        }
    }

    // ---- Aplicar ------------------------------------------------------

    Card {
        width: parent.width
        title: "Aplicar también a"
        icon: "checklist"

        Row {
            spacing: Theme.pixel ? 12 : 8

            Repeater {
                model: [
                    {
                        id: "terminal",
                        label: "Terminal y tmux"
                    },
                    {
                        id: "apps",
                        label: "Apps y navegador"
                    },
                    {
                        id: "rgb",
                        label: "Luces RGB"
                    },
                    {
                        id: "greeter",
                        label: "Pantalla de inicio"
                    }
                ]

                Item {
                    id: target

                    required property var modelData
                    readonly property bool on: ({
                            terminal: root.applyTerminal,
                            apps: root.applyApps,
                            rgb: root.applyRGB,
                            greeter: root.applyGreeter
                        })[modelData.id]

                    width: targetLabel.implicitWidth + 36
                    height: 36

                    Rectangle {
                        visible: Theme.hard
                        x: 4
                        y: 4
                        width: parent.width
                        height: parent.height
                        color: Theme.c.shadow
                    }

                    Rectangle {
                        anchors.fill: parent
                        radius: Theme.radius(12)
                        color: target.on ? Theme.c.accentContainer : (Theme.hard ? Theme.c.surfaceHighest : "transparent")
                        border.width: Theme.hard ? Theme.border : (target.on ? 0 : 1)
                        border.color: Theme.c.outline
                    }

                    Text {
                        id: targetLabel
                        anchors.centerIn: parent
                        text: (target.on ? "✓ " : "") + target.modelData.label
                        color: target.on ? Theme.c.onAccentContainer : Theme.c.text
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 21 : 14
                    }

                    MouseArea {
                        anchors.fill: parent
                        cursorShape: Qt.PointingHandCursor
                        onClicked: {
                            if (target.modelData.id === "terminal")
                                root.applyTerminal = !root.applyTerminal;
                            else if (target.modelData.id === "apps")
                                root.applyApps = !root.applyApps;
                            else if (target.modelData.id === "rgb")
                                root.applyRGB = !root.applyRGB;
                            else
                                root.applyGreeter = !root.applyGreeter;
                        }
                    }
                }
            }
        }

        Text {
            width: parent.width
            text: "La shell y Niri cambian siempre. Con Terminal y tmux marcado, también cambian en el momento las terminales que ya están abiertas. Pantalla de inicio pide tu contraseña."
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 19 : 13
            wrapMode: Text.Wrap
        }

        Row {
            spacing: 12

            Button {
                text: "Aplicar tema"
                icon: "check"
                filled: true
                enabled: root.dirty && !runner.running
                onClicked: root.apply()
            }

            Button {
                visible: root.dirty
                text: "Descartar"
                icon: "close"
                onClicked: root.discard()
            }

            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: root.message !== "" ? root.message : (Theme.previewing ? "Probando el tema: así se ve la shell." : "")
                color: root.messageIsError ? Theme.c.accent2 : Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 20 : 14
            }
        }
    }
}
