pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import qs.config
import qs.common

// Un pedido a Tuna desde el launcher, con la respuesta ahí mismo:
// `cactus tuna ask --json <pedido>` escribe una línea JSON por evento
// (tool, answer con undo, error). Mientras tanto, el notch también lo
// muestra (lo avisa el mismo proceso por IPC, TunaState).
Singleton {
    id: root

    property string question: ""
    property string answer: ""
    property string error: ""
    property string tool: ""
    property int undo: 0
    readonly property bool busy: asker.running
    readonly property bool active: root.question !== ""

    function ask(text) {
        text = (text ?? "").trim();
        if (text === "" || root.busy)
            return;
        root.question = text;
        root.answer = "";
        root.error = "";
        root.tool = "";
        root.undo = 0;
        asker.command = [Config.cactus, "tuna", "ask", "--json", text];
        asker.running = true;
    }

    function dismiss() {
        if (!root.busy)
            root.question = "";
    }

    Process {
        id: asker

        stdout: SplitParser {
            onRead: line => {
                let e;
                try {
                    e = JSON.parse(line);
                } catch (err) {
                    return;
                }
                if (e.event === "tool")
                    root.tool = e.text ?? "";
                else if (e.event === "answer") {
                    root.answer = e.text ?? "";
                    root.undo = e.undo ?? 0;
                } else if (e.event === "error")
                    root.error = e.text ?? "";
            }
        }

        onExited: code => {
            root.tool = "";
            if (root.answer === "" && root.error === "")
                root.error = code === 0 ? I18n.tr("Tuna no respondió nada.") : I18n.tr("No se pudo hablar con Tuna (cactus tuna ask salió con %1).").arg(code);
        }
    }
}
