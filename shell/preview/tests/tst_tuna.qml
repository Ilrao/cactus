// Tuna en la shell: la cara en todas sus caras, el notch vivo (qué
// actividad muestra y cuándo) y la respuesta adentro del launcher. Lo corre
// shell/preview/test.sh.
import QtQuick
import QtTest
import qs.launcher
import qs.notch
import qs.tuna
import qs.theme

Item {
    id: top
    width: 1440
    height: 900

    Repeater {
        id: faces
        model: ["idle", "listen", "think", "talk", "happy", "sleep"]

        delegate: TunaFace {
            required property string modelData
            required property int index
            x: index * 60
            width: 48
            mood: modelData
        }
    }

    NotchWindow {
        id: notch
        modelData: ({ name: "DP-1" })
        anchors.fill: parent
    }

    Launcher {
        id: launcher
        anchors.fill: parent
    }

    TestCase {
        name: "Tuna"
        when: windowShown

        function init() {
            failOnWarning(/TypeError|ReferenceError/);
            TunaState.dismiss();
            TunaAsk.dismiss();
            Packages.phase = "";
            Packages.job = "";
            LauncherState.open = false;
            wait(50);
        }

        function find(item, pred) {
            if (pred(item))
                return item;
            for (let k = 0; k < item.children.length; k++) {
                const f = find(item.children[k], pred);
                if (f)
                    return f;
            }
            return null;
        }

        function test_faces() {
            compare(faces.count, 6);
            for (let i = 0; i < faces.count; i++) {
                const f = faces.itemAt(i);
                verify(f.height > f.width, "la tuna es más alta que ancha");
                verify(f.pixels.length > 14, f.mood + " tiene cara");
            }
        }

        function test_notch_follows_tuna() {
            compare(notch.activity, "");
            TunaState.listening();
            compare(notch.activity, "tuna");
            compare(TunaState.mood, "listen");
            TunaState.setPhase("thinking");
            compare(TunaState.mood, "think");
            TunaState.answer("Listo.", 1);
            compare(TunaState.mood, "happy");
            compare(TunaState.undo, 1);
            wait(300);
            verify(find(notch, it => it.text === "Deshacer" && it.visible), "la respuesta trae Deshacer");
            TunaState.dismiss();
            compare(notch.activity, "");
        }

        // Cerrar solo ocupa todo el ancho; con Deshacer se reparten la fila.
        function test_buttons_fill_the_width() {
            TunaState.fail("se cortó la grabación");
            wait(500);
            const close = find(notch, it => it.text === "Cerrar" && it.visible);
            verify(close, "hay Cerrar");
            const row = close.parent;
            fuzzyCompare(close.width, row.width, 1, "Cerrar solo va de punta a punta");
            TunaState.answer("Listo, lo instalé.", 1);
            wait(100);
            const undo = find(notch, it => it.text === "Deshacer" && it.visible);
            verify(undo, "hay Deshacer");
            fuzzyCompare(undo.width, close.width, 1, "los dos miden lo mismo");
            fuzzyCompare(undo.width + close.width + row.spacing, row.width, 1, "y llenan la fila");
        }

        function test_install_shows_in_notch_only_with_launcher_closed() {
            Packages.job = "obs-studio";
            Packages.phase = "running";
            compare(notch.activity, "install");
            LauncherState.open = true;
            compare(notch.activity, "", "con el launcher abierto se ve ahí");
            LauncherState.open = false;
            // Tuna va antes que la instalación.
            TunaState.listening();
            compare(notch.activity, "tuna");
        }

        function test_ask_from_launcher() {
            LauncherState.mode = "tuna";
            LauncherState.query = "instalá obs";
            LauncherState.open = true;
            wait(400);
            keyClick(Qt.Key_Return);
            wait(200);
            verify(LauncherState.open, "el launcher queda abierto con la respuesta");
            compare(TunaAsk.answer, "Listo: instalé obs-studio y lo dejé en el dock.");
            compare(TunaAsk.undo, 1);
            verify(find(launcher, it => it.text === "Seguir conversando" && it.visible), "se puede seguir en la ventana de Tuna");
            // Mientras el launcher la muestra, el notch no repite la respuesta.
            TunaState.answer("Listo.", 1);
            compare(notch.activity, "");
        }
    }
}
