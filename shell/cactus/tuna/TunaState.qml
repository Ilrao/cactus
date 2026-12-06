pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import qs.config
import qs.common

// Qué está haciendo Tuna, para el notch: lo avisan `cactus tuna voice`, el
// servicio de la palabra "Tuna" y los pedidos escritos (tuna.Shell en Go)
// con `qs -c cactus ipc call tuna listening|level|heard|thinking|tool|
// speaking|answer|fail|idle`. La respuesta queda unos segundos (más si el
// mouse está encima) con Deshacer si Tuna cambió algo como root: corre
// `cactus tuna undo`, que vuelve a los snapshots de antes.
Singleton {
    id: root

    // "" (nada), "listening", "thinking", "speaking", "answer" o "error".
    property string phase: ""
    property string heard: ""
    property string tool: ""
    // La respuesta (o el error).
    property string text: ""
    property real level: 0
    // Cuántos cambios como root se pueden deshacer.
    property int undo: 0
    property bool undoing: false
    // El mouse está sobre la respuesta: no se esconde.
    property bool hold: false

    readonly property bool active: root.phase !== ""
    readonly property bool showsAnswer: root.phase === "answer" || root.phase === "error" || root.phase === "speaking"
    readonly property string mood: ({
            listening: "listen",
            thinking: "think",
            speaking: "talk",
            answer: "happy"
        })[root.phase] ?? "idle"

    function setPhase(p) {
        root.phase = p;
        // Si el proceso que avisa se corta, no queda colgado.
        watchdog.restart();
        if (p === "answer" || p === "error")
            hide.restart();
    }

    function listening() {
        root.heard = "";
        root.tool = "";
        root.text = "";
        root.undo = 0;
        root.level = 0;
        root.setPhase("listening");
    }

    function answer(text, undo) {
        root.text = text;
        root.undo = undo;
        root.tool = "";
        root.setPhase("answer");
    }

    function fail(text) {
        root.text = text;
        root.undo = 0;
        root.setPhase("error");
    }

    function dismiss() {
        root.phase = "";
        root.hold = false;
    }

    function revert() {
        if (root.undoing || root.undo <= 0)
            return;
        root.undoing = true;
        undoer.running = true;
    }

    Timer {
        id: hide
        interval: 12000
        running: (root.phase === "answer" || root.phase === "error") && !root.hold && !root.undoing
        onTriggered: root.phase = ""
    }

    Timer {
        id: watchdog
        interval: 90000
        onTriggered: if (root.phase === "listening" || root.phase === "thinking" || root.phase === "speaking")
            root.phase = ""
    }

    // La onda baja sola si dejan de llegar niveles.
    property real levelAt: 0
    onLevelChanged: if (root.level > 0.02)
        root.levelAt = Date.now()
    Timer {
        interval: 120
        repeat: true
        running: root.phase === "listening" && root.level > 0.01
        onTriggered: if (Date.now() - root.levelAt > 400)
            root.level *= 0.6
    }

    Process {
        id: undoer
        command: [Config.cactus, "tuna", "undo"]
        onExited: code => {
            root.undoing = false;
            if (code === 0) {
                root.answer(I18n.tr("Listo: deshice lo que había cambiado."), 0);
            } else {
                root.fail(I18n.tr("No se pudo deshacer (¿se canceló la contraseña?)."));
            }
        }
    }

    IpcHandler {
        target: "tuna"

        function listening(): void {
            root.listening();
        }
        function level(value: real): void {
            if (root.phase === "listening")
                root.level = Math.max(0, Math.min(1, value));
        }
        function heard(text: string): void {
            root.heard = text;
            watchdog.restart();
        }
        function thinking(): void {
            root.tool = "";
            root.setPhase("thinking");
        }
        function tool(text: string): void {
            root.tool = text;
            if (root.phase !== "thinking")
                root.setPhase("thinking");
            watchdog.restart();
        }
        function speaking(text: string): void {
            root.text = text;
            root.setPhase("speaking");
        }
        function answer(text: string, undo: int): void {
            root.answer(text, undo);
        }
        function fail(text: string): void {
            root.fail(text);
        }
        function idle(): void {
            root.dismiss();
        }
        function undo(): void {
            root.revert();
        }
    }
}
