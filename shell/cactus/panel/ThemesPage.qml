import QtQuick
import Quickshell
import Quickshell.Io
import qs.theme
import qs.config
import qs.common

// Temas: estilo, paleta y fondo de pantalla. Todo se aplica al tocarlo,
// sin botón: el estilo o la paleta se ven en el momento en la shell
// (Theme.preview) y `cactus theme set` los guarda y los lleva a Niri, la
// terminal, las apps, las luces y la pantalla de inicio según lo marcado en
// "Aplicar también a".
Page {
    id: root

    title: I18n.tr("Temas")
    subtitle: I18n.tr("Un tema combina un estilo (formas, letras y animaciones) con una paleta de colores. Los cambios se aplican al instante.")

    property var info: null
    property var walls: null
    property string message: ""
    property bool messageIsError: false

    readonly property var current: info?.current ?? null
    readonly property var palettes: info?.palettes ?? []
    readonly property var fondo: palettes.find(p => p.name === "fondo") ?? null
    // none (sin la pantalla de inicio de cactus), ok o needs-auth (hay que
    // autorizarla una vez para que después siga al tema sola).
    readonly property string greeterState: info?.greeter ?? "none"

    // Lo elegido: se aplica solo.
    property string styleId: ""
    property string paletteId: ""
    property bool applyTerminal: true
    property bool applyApps: true
    property bool applyRGB: true
    property bool applyGreeter: true
    // Mientras se cargan los valores guardados no se aplica nada.
    property bool loading: true
    // Un cambio mientras se aplicaba el anterior: se aplica al terminar.
    property bool pending: false

    readonly property var chosenPalette: palettes.find(p => p.name === paletteId) ?? null

    Process {
        id: lister
        command: [Config.cactus, "theme", "list", "--json"]
        running: true
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    root.loading = true;
                    root.info = JSON.parse(text);
                    const c = root.info.current;
                    // Si hay un cambio esperando, lo elegido manda.
                    if (!root.pending && !applyTimer.running && !runner.running) {
                        root.styleId = c.style;
                        root.paletteId = c.palette;
                        root.applyTerminal = c.applyTerminal;
                        root.applyApps = c.applyApps;
                        root.applyRGB = c.applyRGB;
                        root.applyGreeter = c.applyGreeter ?? true;
                    }
                } catch (e) {}
                root.loading = false;
                // Ya guardado: la shell lo toma de los archivos.
                if (root.current && root.styleId === root.current.style && root.paletteId === root.current.palette)
                    Theme.discardPreview();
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
            root.message = code === 0 ? I18n.tr("Listo") : (runnerErr.text.trim().split("\n").pop() || I18n.tr("No se pudo aplicar."));
            if (code === 0)
                clearMessage.restart();
            if (root.pending) {
                root.pending = false;
                root.apply();
                return;
            }
            lister.running = true;
            wallLister.running = true;
        }
    }

    Timer {
        id: clearMessage
        interval: 1800
        onTriggered: if (!root.messageIsError)
            root.message = ""
    }

    // Se espera un momento: tocar varias paletas seguidas aplica la última.
    Timer {
        id: applyTimer
        interval: 250
        onTriggered: root.apply()
    }

    function schedule() {
        if (!root.loading && root.current)
            applyTimer.restart();
    }

    // cactus greeter update: la primera vez (o para reinstalarla) copia la
    // pantalla de inicio con el tema y le da al usuario sus archivos de tema,
    // así después lo sigue sola. Pide la contraseña con el diálogo de polkit.
    Process {
        id: greeterRunner
        command: [Config.cactus, "greeter", "update"]
        stderr: StdioCollector {
            id: greeterErr
        }
        onExited: code => {
            root.messageIsError = code !== 0;
            root.message = code === 0 ? I18n.tr("La pantalla de inicio ya sigue al tema.") : I18n.tr("La pantalla de inicio no cambió: %1").arg(greeterErr.text.trim().split("\n").pop() || I18n.tr("se canceló."));
            if (code === 0)
                clearMessage.restart();
            lister.running = true;
        }
    }

    // Se ve en el momento en toda la shell, mientras se guarda.
    function tryIt() {
        const p = root.palettes.find(x => x.name === root.paletteId);
        if (!root.current || !p)
            return;
        if (root.styleId === root.current.style && root.paletteId === root.current.palette)
            Theme.discardPreview();
        else
            Theme.preview(root.styleId, p.shell, p.light);
    }
    onStyleIdChanged: {
        tryIt();
        schedule();
    }
    onPaletteIdChanged: {
        tryIt();
        schedule();
    }
    onApplyTerminalChanged: schedule()
    onApplyAppsChanged: schedule()
    onApplyRGBChanged: schedule()
    onApplyGreeterChanged: schedule()

    function apply() {
        if (runner.running) {
            root.pending = true;
            return;
        }
        const onOff = b => b ? "on" : "off";
        root.message = I18n.tr("Aplicando…");
        root.messageIsError = false;
        runner.command = [Config.cactus, "theme", "set", "--style", root.styleId, "--palette", root.paletteId, "--terminal", onOff(root.applyTerminal), "--apps", onOff(root.applyApps), "--rgb", onOff(root.applyRGB), "--greeter", onOff(root.applyGreeter)];
        runner.running = true;
    }

    // Lo que quedó sin guardar se descarta al cerrar el panel (Panel.qml).
    function discard() {
        Theme.discardPreview();
    }

    Process {
        id: wallRunner
        stderr: StdioCollector {
            id: wallErr
        }
        onExited: code => {
            root.messageIsError = code !== 0;
            root.message = code === 0 ? "" : (wallErr.text.trim().split("\n").pop() || I18n.tr("No se pudo cambiar el fondo."));
            lister.running = true;
            wallLister.running = true;
        }
    }

    function setWallpaper(path) {
        root.message = "";
        wallRunner.command = [Config.cactus, "wallpaper", "set", path];
        wallRunner.running = true;
    }

    // ---- Estilo -------------------------------------------------------

    Card {
        width: parent.width
        title: I18n.tr("Estilo")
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
                            text: I18n.tr(styleCard.modelData.label)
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
                            text: I18n.tr(styleCard.modelData.desc)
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

    // ---- Animaciones ---------------------------------------------------

    // Para toda la shell, no solo un panel: apagadas, todo aparece de golpe.
    SettingsRow {
        icon: "animation"
        title: I18n.tr("Animaciones")
        description: Theme.pixel ? I18n.tr("Transiciones por cuadros al abrir el launcher, el notch, Ajustes, las notificaciones y el dock, y los efectos al cambiar de escritorio") : I18n.tr("Transiciones con rebote al abrir el launcher, el notch, Ajustes, las notificaciones y el dock, y los efectos al cambiar de escritorio")

        Switch {
            checked: Config.animations
            onToggled: checked => Config.setAnimations(checked)
        }
    }

    // ---- Paleta -------------------------------------------------------

    Card {
        width: parent.width
        title: I18n.tr("Paleta")
        icon: "palette"
        subtitle: I18n.tr("Se ve en la shell, Niri, la terminal y las apps")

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
                        text: I18n.tr(swatch.modelData.label)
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
        title: I18n.tr("Fondo de pantalla")
        icon: "wallpaper"
        subtitle: "Mod+W"

        Row {
            width: parent.width
            spacing: 12

            Text {
                anchors.verticalCenter: parent.verticalCenter
                width: parent.width - colorsFromWall.width - 12
                text: I18n.tr("Tomar los colores del fondo")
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
                        text: wall.modelData.builtin ? I18n.tr(wall.modelData.name) + " · cactus" : wall.modelData.name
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
                text: I18n.tr("Abrir la carpeta")
                icon: "folder_open"
                onClicked: Quickshell.execDetached(["xdg-open", root.walls?.dir ?? ""])
            }

            Text {
                anchors.verticalCenter: parent.verticalCenter
                width: parent.parent.width - 200
                wrapMode: Text.Wrap
                text: I18n.tr("Las imágenes de %1 aparecen acá. Los fondos de cactus cambian de color con la paleta.").arg((root.walls?.dir ?? "~/Pictures/Wallpapers").replace(Quickshell.env("HOME"), "~"))
                color: Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 19 : 13
            }
        }
    }

    // ---- Aplicar ------------------------------------------------------

    Card {
        width: parent.width
        title: I18n.tr("Aplicar también a")
        icon: "checklist"

        Row {
            spacing: Theme.pixel ? 12 : 8

            Repeater {
                model: [
                    {
                        id: "terminal",
                        label: I18n.tr("Terminal y tmux")
                    },
                    {
                        id: "apps",
                        label: I18n.tr("Apps y navegador")
                    },
                    {
                        id: "rgb",
                        label: I18n.tr("Luces RGB")
                    },
                    {
                        id: "greeter",
                        label: I18n.tr("Pantalla de inicio")
                    }
                ]

                Item {
                    id: target

                    required property var modelData
                    visible: modelData.id !== "greeter" || root.greeterState !== "none"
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
            text: I18n.tr("La shell y Niri cambian siempre, al instante. Con Terminal y tmux marcado, también cambian en el momento las terminales que ya están abiertas. Con Pantalla de inicio, la de cactus sigue al tema.")
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 19 : 13
            wrapMode: Text.Wrap
        }

        // La pantalla de inicio necesita autorizarse una vez (es del sistema).
        Row {
            visible: root.applyGreeter && root.greeterState === "needs-auth"
            width: parent.width
            spacing: 12

            Text {
                anchors.verticalCenter: parent.verticalCenter
                width: parent.width - authButton.width - 12
                text: I18n.tr("Para que la pantalla de inicio siga al tema hay que autorizarla una vez; después cambia sola, sin contraseña.")
                color: Theme.c.text
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 19 : 13
                wrapMode: Text.Wrap
            }

            Button {
                id: authButton
                text: greeterRunner.running ? I18n.tr("Autorizando…") : I18n.tr("Autorizar")
                icon: "lock_open"
                filled: true
                enabled: !greeterRunner.running
                onClicked: greeterRunner.running = true
            }
        }

        Text {
            visible: text !== ""
            text: root.message
            color: root.messageIsError ? Theme.c.accent2 : Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 14
        }
    }
}
