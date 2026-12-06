// Capturas: el selector elige una región arrastrando, una ventana o la
// pantalla, arma el comando de cactus capture, cuenta y graba; la tarjeta
// muestra el resultado y el botón de la barra el tiempo. Lo corre
// shell/preview/test.sh.
import QtQuick
import QtTest
import qs.capture
import qs.bar
import qs.notch
import qs.panel

Item {
    id: top
    width: 1440
    height: 900

    CaptureOverlay {
        id: overlay
        modelData: ({
                name: "DP-1",
                x: 0,
                y: 0,
                width: 1440,
                height: 900
            })
        width: 1440
        height: 900
    }

    CaptureToast {
        id: toast
        x: 900
        y: 600
        width: implicitWidth
        height: implicitHeight
    }

    CaptureModule {
        id: module
        x: 20
        y: 20
        moduleId: "capture"
        round: true
    }

    CaptureActivity {
        id: activity
        y: 80
        width: 420
    }

    TestCase {
        name: "Capture"
        when: windowShown

        function init() {
            failOnWarning(/TypeError|ReferenceError/);
            CaptureState.cancelCountdown();
            CaptureState.finish();
            CaptureState.delay = 0;
            CaptureState.area = "region";
            CaptureState.show("photo");
            CaptureState.screenName = "DP-1";
        }

        function cleanup() {
            CaptureState.hide();
            CaptureState.showResult = false;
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

        function chip(label) {
            return find(overlay.contentItem, it => it.label === label && it.clicked !== undefined && it.visible);
        }

        function test_settings_and_windows_load() {
            tryCompare(CaptureState.settings, "imageFormat", "png");
            tryVerify(() => CaptureState.windows.length === 2);
            compare(CaptureState.action, "both");
        }

        function test_drag_region() {
            verify(CaptureState.target === null, "sin región todavía");
            mouseDrag(overlay.contentItem, 200, 150, 400, 300);
            const t = CaptureState.target;
            verify(t !== null, "hay región");
            compare(t.geometry, "200,150 400x300");
            compare(t.label, "400 × 300");
            // Arrastrar desde adentro la mueve.
            mouseDrag(overlay.contentItem, 300, 200, 50, 20);
            compare(CaptureState.target.geometry, "250,170 400x300");
        }

        function test_window_and_screen() {
            tryVerify(() => CaptureState.windows.length === 2);
            mouseClick(chip("Ventana"));
            compare(CaptureState.area, "window");
            // Sin mover el mouse: la enfocada.
            compare(CaptureState.target.geometry, "260,150 640x420");
            // La flotante va arriba.
            mouseMove(overlay.contentItem, 1100, 298);
            mouseMove(overlay.contentItem, 1100, 300);
            wait(50);
            compare(CaptureState.target.label, "Calculadora");
            mouseClick(chip("Pantalla"));
            compare(CaptureState.target.output, "DP-1");
            compare(CaptureState.target.label, "DP-1 · 1440 × 900");
        }

        function test_keys() {
            keyClick(Qt.Key_Tab);
            compare(CaptureState.area, "window");
            keyClick(Qt.Key_Tab);
            compare(CaptureState.area, "screen");
            keyClick(Qt.Key_Escape);
            verify(!CaptureState.open);
        }

        function test_fire_photo_to_clipboard() {
            mouseDrag(overlay.contentItem, 100, 100, 300, 200);
            mouseClick(chip("Portapapeles"));
            compare(CaptureState.action, "clipboard");
            CaptureState.fire("");
            verify(!CaptureState.open, "el selector se va antes de capturar");
            compare(CaptureState.pending.slice(1), ["capture", "shot", "--json", "--action", "clipboard", "--geometry", "100,100 300x200"]);
            tryVerify(() => CaptureState.showResult, 2000);
            compare(CaptureState.result.width, 680);
            tryVerify(() => toast.visible);
        }

        function test_record_with_countdown() {
            mouseClick(chip("Grabar"));
            compare(CaptureState.kind, "video");
            // Grabar no ofrece "solo portapapeles".
            verify(chip("Portapapeles") === null);
            mouseDrag(overlay.contentItem, 240, 130, 680, 460);
            CaptureState.delay = 3;
            CaptureState.fire("");
            compare(CaptureState.pending.slice(1), ["capture", "record", "start", "--json", "--action", "both", "--audio", "mic", "--geometry", "240,130 680x460"]);
            compare(CaptureState.countdown, 3);
            verify(activity.implicitHeight > 0);
            tryVerify(() => CaptureState.recording, 6000);
            compare(CaptureState.countdown, 0);
            verify(CaptureState.recordRect !== null);
            tryVerify(() => module.implicitWidth > module.implicitHeight * 1.5, 2000, "la barra muestra el tiempo");
        }

        function test_cancel_countdown() {
            mouseDrag(overlay.contentItem, 100, 100, 300, 200);
            CaptureState.delay = 5;
            CaptureState.fire("");
            compare(CaptureState.countdown, 5);
            CaptureState.stop();
            compare(CaptureState.countdown, 0);
            wait(1200);
            verify(!CaptureState.showResult, "cancelado no captura");
        }

        function test_toast_clipboard_only() {
            CaptureState.setResult({
                    kind: "photo",
                    file: "/run/user/1000/cactus-capture.png",
                    saved: false,
                    copied: true,
                    width: 10,
                    height: 10,
                    bytes: 2000
                });
            tryVerify(() => toast.visible);
            verify(find(toast.contentItem, it => it.text === "Guardar" && it.visible) !== null, "solo copiada: ofrece Guardar");
            verify(find(toast.contentItem, it => it.text === "Captura copiada") !== null);
        }
    }
}
