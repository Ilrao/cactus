pragma Singleton
import QtQuick
import Quickshell
import Quickshell.Io
import qs.config
import qs.common
import qs.theme

// Capturas y grabación de pantalla. El selector (CaptureOverlay, uno por
// pantalla) elige qué capturar; este estado arma el comando de
// `cactus capture shot|record start` (grim y wf-recorder en Go), espera a
// que el selector se haya ido de la pantalla, cuenta el temporizador en el
// notch y muestra el resultado (CaptureToast).
// IPC: qs -c cactus ipc call capture show photo|video | toggle | hide |
// stop | result <json> (lo manda `cactus capture screen|window` desde los
// atajos, para que la tarjeta lo muestre).
Singleton {
    id: root

    property bool open: false
    // "photo" o "video".
    property string kind: "photo"
    // "region", "window" o "screen".
    property string area: "region"
    // "file", "clipboard" o "both".
    property string action: "both"
    // Segundos de espera antes de capturar: 0, 3, 5 o 10.
    property int delay: 0
    property bool cursor: false
    // Audio de la grabación: "none", "mic" o "system".
    property string audio: "mic"

    // capture.toml (cactus capture settings --json).
    property var settings: ({
            action: "both",
            imageDir: "",
            imageFormat: "png",
            editor: false,
            videoDir: "",
            videoFormat: "mp4",
            fps: 60,
            audio: "mic"
        })

    // La pantalla donde está el mouse (o la enfocada al abrir): ahí va la
    // barra de opciones.
    property string screenName: ""
    // Región elegida, en coordenadas de su pantalla.
    property string selScreen: ""
    property rect selection: Qt.rect(0, 0, 0, 0)
    readonly property bool hasSelection: root.selScreen !== "" && root.selection.width >= 4 && root.selection.height >= 4
    // Ventanas visibles (cactus capture windows --json, coordenadas globales).
    property var windows: []
    // La ventana o la pantalla bajo el mouse.
    property var hoverWindow: null
    property var hoverScreen: null

    // Cuenta regresiva antes de capturar o grabar (en el notch).
    property int countdown: 0
    // Grabando: desde cuándo y qué.
    property bool recording: false
    property bool starting: false
    property real startedAt: 0
    property real now: Date.now()
    readonly property string elapsed: {
        const s = Math.max(0, Math.floor((root.now - root.startedAt) / 1000));
        return String(Math.floor(s / 60)).padStart(2, "0") + ":" + String(s % 60).padStart(2, "0");
    }
    // Región que se graba (global), para el borde; null con la pantalla
    // entera (ahí el notch no muestra la grabación: saldría en el video).
    property var recordRect: null
    property string recordLabel: ""
    // Lo último que salió (Result de Go) y si la tarjeta se ve.
    property var result: null
    property bool showResult: false
    property string error: ""

    readonly property var areas: [{
            id: "region",
            label: I18n.tr("Región"),
            icon: "crop_free"
        }, {
            id: "window",
            label: I18n.tr("Ventana"),
            icon: "web_asset"
        }, {
            id: "screen",
            label: I18n.tr("Pantalla"),
            icon: "desktop_windows"
        }]
    readonly property var actions: [{
            id: "file",
            label: I18n.tr("Archivo"),
            icon: "save"
        }, {
            id: "clipboard",
            label: I18n.tr("Portapapeles"),
            icon: "content_paste"
        }, {
            id: "both",
            label: I18n.tr("Ambos"),
            icon: "library_add_check"
        }]
    // Audio de la grabación: el botón de la barra pasa de uno al otro.
    readonly property var audioModes: [
        {
            id: "none",
            label: I18n.tr("Sin audio"),
            icon: "volume_off"
        },
        {
            id: "mic",
            label: I18n.tr("Micrófono"),
            icon: "mic"
        },
        {
            id: "system",
            label: I18n.tr("Audio del sistema"),
            icon: "volume_up"
        }
    ]
    readonly property var audioMode: root.audioModes.find(m => m.id === root.audio) ?? root.audioModes[1]

    function show(kind) {
        if (root.recording) {
            root.stop();
            return;
        }
        root.kind = kind === "video" ? "video" : "photo";
        root.action = root.settings.action ?? "both";
        root.audio = root.settings.audio ?? "mic";
        root.selScreen = "";
        root.selection = Qt.rect(0, 0, 0, 0);
        root.hoverWindow = null;
        root.hoverScreen = null;
        root.error = "";
        root.showResult = false;
        root.open = true;
        focused.running = true;
        windowList.running = true;
        settingsProc.running = true;
    }

    function hide() {
        root.open = false;
    }

    function cycleDelay() {
        root.delay = ({
                0: 3,
                3: 5,
                5: 10
            })[root.delay] ?? 0;
    }

    function cycleAudio() {
        root.audio = ({
                none: "mic",
                mic: "system"
            })[root.audio] ?? "none";
    }

    function select(screenName, r) {
        root.selScreen = screenName;
        root.selection = r;
    }

    // Lo que se va a capturar, o null si todavía no hay nada elegido.
    readonly property var target: {
        if (root.area === "screen") {
            const s = root.hoverScreen ?? Quickshell.screens.find(x => x.name === root.screenName) ?? Quickshell.screens[0];
            return s ? {
                output: s.name,
                rect: Qt.rect(s.x, s.y, s.width, s.height),
                label: s.name + " · " + s.width + " × " + s.height
            } : null;
        }
        if (root.area === "window") {
            const w = root.hoverWindow ?? root.windows.find(x => x.focused) ?? null;
            return w ? {
                geometry: w.x + "," + w.y + " " + w.width + "x" + w.height,
                rect: Qt.rect(w.x, w.y, w.width, w.height),
                screen: w.output,
                label: w.title || w.appId
            } : null;
        }
        if (!root.hasSelection)
            return null;
        const s = Quickshell.screens.find(x => x.name === root.selScreen);
        if (!s)
            return null;
        const r = root.selection;
        const x = Math.round(s.x + r.x), y = Math.round(s.y + r.y);
        const w = Math.round(r.width), h = Math.round(r.height);
        return {
            geometry: x + "," + y + " " + w + "x" + h,
            rect: Qt.rect(x, y, w, h),
            label: w + " × " + h
        };
    }

    // Captura o graba lo elegido: primero se va el selector (que no salga
    // en la imagen), después la cuenta regresiva y recién ahí el comando.
    function fire(action) {
        const t = root.target;
        if (!t)
            return;
        if (action)
            root.action = action;
        const where = t.output ? ["--output", t.output] : ["--geometry", t.geometry];
        if (root.kind === "video") {
            root.pending = [Config.cactus, "capture", "record", "start", "--json", "--action", root.action === "clipboard" ? "both" : root.action, "--audio", root.audio].concat(where);
            root.recordRect = t.output ? null : t.rect;
            root.recordLabel = t.label;
        } else {
            root.pending = [Config.cactus, "capture", "shot", "--json", "--action", root.action].concat(where).concat(root.cursor ? ["--cursor"] : []);
        }
        root.open = false;
        root.countdown = root.delay;
        leave.restart();
    }

    property var pending: []

    // Espera a que termine la animación de salida del selector.
    Timer {
        id: leave
        interval: Theme.exitMs + 150
        onTriggered: {
            if (root.countdown > 0)
                tick.start();
            else
                root.launch();
        }
    }

    Timer {
        id: tick
        interval: 1000
        repeat: true
        onTriggered: {
            root.countdown -= 1;
            // En 0 la cuenta se va del notch: se espera que salga antes de
            // capturar, para que no aparezca en la imagen.
            if (root.countdown <= 0) {
                tick.stop();
                leave.restart();
            }
        }
    }

    function cancelCountdown() {
        tick.stop();
        leave.stop();
        root.countdown = 0;
        root.recordRect = null;
    }

    function launch() {
        if (root.kind === "video") {
            root.starting = true;
            recorder.command = root.pending;
            recorder.running = true;
        } else {
            shot.command = root.pending;
            shot.running = true;
        }
    }

    function stop() {
        if (root.countdown > 0) {
            root.cancelCountdown();
            return;
        }
        Quickshell.execDetached([Config.cactus, "capture", "stop"]);
    }

    function handle(e) {
        if (e.event === "started") {
            root.starting = false;
            root.recording = true;
            root.startedAt = Date.now();
            root.now = root.startedAt;
        } else if (e.event === "done") {
            root.finish();
            root.setResult(e);
        } else if (e.event === "error") {
            root.finish();
            root.error = e.message ?? I18n.tr("No se pudo capturar.");
            root.result = null;
            root.showResult = true;
        }
    }

    function finish() {
        root.starting = false;
        root.recording = false;
        root.recordRect = null;
    }

    function setResult(r) {
        root.error = "";
        root.result = r;
        root.showResult = true;
        if (r.kind === "photo" && root.settings.editor && !r.editing)
            root.edit();
    }

    // Lo que ofrece la tarjeta.
    function copy() {
        if (root.result)
            Quickshell.execDetached([Config.cactus, "capture", "copy", root.result.file]);
        if (root.result)
            root.result = Object.assign({}, root.result, {
                    copied: true
                });
    }

    function edit() {
        if (root.result)
            Quickshell.execDetached([Config.cactus, "capture", "edit", root.result.file]);
        root.showResult = false;
    }

    function keep() {
        if (!root.result)
            return;
        keeper.command = [Config.cactus, "capture", "keep", root.result.file];
        keeper.running = true;
    }

    function openFile() {
        if (root.result)
            Quickshell.execDetached(["xdg-open", root.result.file]);
        root.showResult = false;
    }

    function openFolder() {
        if (root.result)
            Quickshell.execDetached(["xdg-open", root.result.file.replace(/\/[^/]*$/, "")]);
        root.showResult = false;
    }

    function gif() {
        if (!root.result)
            return;
        gifProc.command = [Config.cactus, "capture", "gif", root.result.file];
        gifProc.running = true;
    }

    function remove() {
        if (root.result && root.result.saved)
            Quickshell.execDetached(["rm", "-f", "--", root.result.file]);
        root.showResult = false;
        root.result = null;
    }

    // Ajustes → Capturas.
    function set(key, value) {
        const s = Object.assign({}, root.settings);
        const map = {
            action: "action",
            image_format: "imageFormat",
            editor: "editor",
            video_format: "videoFormat",
            fps: "fps",
            audio: "audio",
            image_dir: "imageDir",
            video_dir: "videoDir"
        };
        s[map[key]] = value;
        root.settings = s;
        Quickshell.execDetached([Config.cactus, "capture", "set", key, String(value)]);
    }

    function reload() {
        settingsProc.running = true;
    }

    Timer {
        running: root.recording
        interval: 500
        repeat: true
        onTriggered: root.now = Date.now()
    }

    Process {
        id: settingsProc
        command: [Config.cactus, "capture", "settings", "--json"]
        running: Config.loaded
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    root.settings = JSON.parse(text);
                } catch (e) {
                }
            }
        }
    }

    Process {
        id: focused
        command: ["niri", "msg", "--json", "focused-output"]
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    root.screenName = JSON.parse(text).name ?? root.screenName;
                } catch (e) {
                }
            }
        }
    }

    Process {
        id: windowList
        command: [Config.cactus, "capture", "windows", "--json"]
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    const list = JSON.parse(text);
                    root.windows = Array.isArray(list) ? list : [];
                } catch (e) {
                    root.windows = [];
                }
            }
        }
    }

    Process {
        id: shot
        stdout: SplitParser {
            onRead: line => {
                try {
                    root.handle(JSON.parse(line));
                } catch (e) {
                }
            }
        }
    }

    Process {
        id: recorder
        stdout: SplitParser {
            onRead: line => {
                try {
                    root.handle(JSON.parse(line));
                } catch (e) {
                }
            }
        }
        onExited: code => {
            if (root.recording || root.starting) {
                root.finish();
                if (code !== 0) {
                    root.error = I18n.tr("La grabación se cortó.");
                    root.showResult = true;
                }
            }
        }
    }

    Process {
        id: keeper
        stdout: StdioCollector {
            onStreamFinished: {
                const file = text.trim();
                if (file !== "" && root.result)
                    root.result = Object.assign({}, root.result, {
                            file: file,
                            saved: true
                        });
            }
        }
    }

    Process {
        id: gifProc
        stdout: StdioCollector {
            onStreamFinished: {
                const file = text.trim();
                if (file !== "" && root.result)
                    root.result = Object.assign({}, root.result, {
                            gif: file
                        });
            }
        }
    }

    IpcHandler {
        target: "capture"

        function show(kind: string): void {
            root.show(kind);
        }

        function toggle(): void {
            if (root.open)
                root.hide();
            else
                root.show("photo");
        }

        function hide(): void {
            root.hide();
        }

        function stop(): void {
            root.stop();
        }

        function isRecording(): bool {
            return root.recording;
        }

        function result(json: string): void {
            try {
                root.setResult(JSON.parse(json));
            } catch (e) {
            }
        }
    }
}
