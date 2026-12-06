// Los efectos del módulo de workspaces al cambiar de escritorio: cada uno
// arranca, mueve lo que tiene que mover y vuelve a quedar quieto. Lo corre
// shell/preview/test.sh.
import QtQuick
import QtTest
import Quickshell.WindowManager
import qs.bar
import qs.config

Item {
    id: top
    width: 400
    height: 120

    WorkspacesModule {
        id: ws
        x: 100
        y: 40
        moduleId: "workspaces"
    }

    TestCase {
        name: "Workspaces"
        when: windowShown

        function init() {
            failOnWarning(/TypeError|ReferenceError/);
            WindowManager.active = 1;
            wait(50);
        }

        function slot(i) {
            for (let k = 0; k < ws.children.length; k++) {
                const row = ws.children[k];
                for (let j = 0; j < row.children.length; j++)
                    if (row.children[j].index === i && row.children[j].popScale !== undefined)
                        return row.children[j];
            }
            return null;
        }

        function child(pred) {
            for (let k = 0; k < ws.children.length; k++)
                if (pred(ws.children[k]))
                    return ws.children[k];
            return null;
        }

        // Niri manda las coordenadas como [0, n] y la lista desordenada: el
        // orden sale del segundo número, y el activo queda en su lugar.
        function test_order() {
            compare(ws.sets.map(w => w.name).join(","), "1,2,3,4");
            compare(ws.activeIndex, 1);
            WindowManager.active = 3;
            wait(50);
            compare(ws.activeIndex, 3);
        }

        function test_explode() {
            BarCatalog.setOption("workspaces", "effect", "explode");
            compare(ws.effect, "explode");
            WindowManager.active = 3;
            wait(60);
            const burst = child(c => c.mode !== undefined && c.fire !== undefined);
            verify(burst.visible, "salen las chispas");
            compare(burst.mode, "out");
            verify(slot(3).popScale > 1.05, "el nuevo se infla: " + slot(3).popScale);
            wait(800);
            verify(!burst.visible, "las chispas se van");
            compare(slot(3).popScale, 1);
        }

        function test_bounce() {
            BarCatalog.setOption("workspaces", "effect", "bounce");
            WindowManager.active = 0;
            wait(200);
            verify(slot(0).jumpY < -2, "salta: " + slot(0).jumpY);
            wait(1100);
            compare(slot(0).jumpY, 0);
            compare(slot(0).squash, 1);
        }

        function test_portal() {
            BarCatalog.setOption("workspaces", "effect", "portal");
            WindowManager.active = 2;
            wait(200);
            verify(slot(1).popScale < 0.9, "el viejo se achica girando");
            verify(slot(1).spin !== 0, "y gira");
            wait(900);
            compare(slot(1).popScale, 1);
            compare(slot(2).popScale, 1);
            compare(slot(2).spin, 0);
        }

        function test_jelly() {
            BarCatalog.setOption("workspaces", "effect", "jelly");
            const blob = child(c => c.stretch !== undefined);
            verify(blob.visible, "la gota marca el activo");
            const start = blob.x;
            WindowManager.active = 3;
            // Se mira el máximo: los cuadros dependen de la máquina.
            let most = 0;
            for (let i = 0; i < 50; i++) {
                wait(10);
                most = Math.max(most, blob.stretch);
            }
            verify(most > 4, "se estira hacia el nuevo: " + most);
            wait(1500);
            verify(blob.x > start, "termina en el nuevo");
            verify(blob.stretch < 1, "y vuelve a su forma: " + blob.stretch);
        }

        function test_none() {
            BarCatalog.setOption("workspaces", "effect", "none");
            WindowManager.active = 0;
            wait(60);
            compare(slot(0).popScale, 1);
            compare(slot(0).jumpY, 0);
        }
    }
}
