// Launcher: al buscar, la primera opción queda elegida aunque el mouse esté
// quieto encima de la lista (las filas nuevas que aparecen debajo del mouse
// no la cambian). Lo corre shell/preview/test.sh.
import QtQuick
import QtTest
import qs.launcher

Item {
    id: top
    width: 1440
    height: 900

    Launcher {
        id: launcher
        anchors.fill: parent
    }

    TestCase {
        name: "Launcher"
        when: windowShown

        function rows() {
            const out = [];
            function walk(it) {
                if (it.modelData !== undefined && it.current !== undefined && it.index !== undefined)
                    out.push(it);
                for (let k = 0; k < it.children.length; k++)
                    walk(it.children[k]);
            }
            walk(launcher);
            return out.sort((a, b) => a.index - b.index);
        }

        function test_first_stays_selected_while_typing() {
            LauncherState.mode = "apps";
            LauncherState.query = "";
            LauncherState.open = true;
            wait(400);
            const all = rows();
            verify(all.length >= 4, "hay filas: " + all.length);
            // El mouse queda quieto sobre la cuarta fila.
            const p = all[3].mapToItem(top, all[3].width / 2, all[3].height / 2);
            mouseMove(top, p.x, p.y);
            wait(50);
            compare(launcher.selected, 3, "pasar el mouse elige la fila");
            // Se escribe: los resultados cambian debajo del mouse.
            for (const q of ["o", "od", "co", "c"]) {
                LauncherState.query = q;
                wait(80);
                compare(launcher.selected, 0, "con «" + q + "» la primera tiene que quedar elegida");
                const r = rows();
                verify(r.length > 0 && r[0].current, "la primera fila se ve elegida");
            }
        }

        // Mover el mouse sí cambia la elegida.
        function test_mouse_move_selects() {
            LauncherState.mode = "apps";
            LauncherState.query = "";
            LauncherState.open = true;
            wait(300);
            const all = rows();
            const p = all[1].mapToItem(top, all[1].width / 2, all[1].height / 2);
            mouseMove(top, p.x, p.y - 2);
            mouseMove(top, p.x, p.y);
            wait(50);
            compare(launcher.selected, 1);
        }
    }
}
