// El centro de control (panel "control" del notch): se arma sin errores y
// sus tiles responden (No molestar, los escritorios). Lo corre
// shell/preview/test.sh.
import QtQuick
import QtTest
import Quickshell.WindowManager
import qs.notch
import qs.notifications

Item {
    id: top
    width: 1000
    height: 700

    NotchSlider {
        id: slider
        y: 600
        width: 300
        label: "Salida · Navi 48 HDMI/DP Audio Controller Digital Stereo (HDMI)"
        value: 0.4
    }

    ControlPanel {
        id: panel
        width: implicitWidth
        height: implicitHeight
    }

    TestCase {
        name: "Control"
        when: windowShown

        function init() {
            failOnWarning(/TypeError|ReferenceError/);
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

        function test_grid_fits() {
            verify(panel.implicitHeight < 560, "entra en la pantalla: " + panel.implicitHeight);
            const tiles = [];
            (function walk(it) {
                if (it.colSpan !== undefined)
                    tiles.push(it);
                for (let k = 0; k < it.children.length; k++)
                    walk(it.children[k]);
            })(panel);
            verify(tiles.length >= 11, "tiles: " + tiles.length);
            for (const t of tiles)
                verify(t.x + t.width <= panel.width + 1 && t.y + t.height <= panel.height, "un tile se sale de la grilla");
        }

        function test_dnd_toggle() {
            Notifs.dnd = false;
            const tile = find(panel, it => it.label === "No molestar" && it.flipped !== undefined);
            verify(tile, "está el tile de No molestar");
            mouseClick(tile);
            verify(Notifs.dnd, "lo prende");
            compare(tile.status, "Los avisos esperan");
            mouseClick(tile);
            verify(!Notifs.dnd, "y lo apaga");
        }

        // Un nombre largo no pisa el porcentaje: se corta con "…".
        function test_long_slider_label() {
            const label = find(slider, it => it.text === slider.label);
            const value = find(slider, it => it.text === "40%");
            verify(label && value, "están el nombre y el valor");
            verify(label.truncated, "el nombre se corta");
            verify(label.x + label.width < value.x, "y termina antes del valor");
        }

        function test_workspaces() {
            WindowManager.active = 1;
            const third = find(panel, it => it.set !== undefined && it.index === 2);
            verify(third, "están los escritorios");
            mouseClick(third);
            compare(WindowManager.active, 2);
        }
    }
}
