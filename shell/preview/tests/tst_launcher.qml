// Launcher: al buscar, la primera opción queda elegida aunque el mouse esté
// quieto encima de la lista (las filas nuevas que aparecen debajo del mouse
// no la cambian). Lo corre shell/preview/test.sh.
import QtQuick
import QtTest
import qs.launcher
import qs.theme
import qs.polkit
import Quickshell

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

        // Un error de JS en las filas (como "Cannot read property 'selected'
        // of undefined") hace fallar la prueba.
        function init() {
            failOnWarning(/TypeError|ReferenceError/);
        }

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
                const r = rows().filter(x => x.visible);
                verify(r.length > 0 && r[0].current, "la primera fila se ve elegida");
                compare(r.filter(x => x.current).length, 1, "una sola fila elegida");
                verify(Qt.colorEqual(r[0].color, Theme.c.accent), "la elegida va con el color de acento");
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

        // Las flechas mueven la marca y no se va de la lista.
        function test_keys_move_selection() {
            LauncherState.mode = "apps";
            LauncherState.query = "";
            LauncherState.open = true;
            wait(300);
            launcher.selected = 0;
            keyClick(Qt.Key_Down);
            keyClick(Qt.Key_Down);
            compare(launcher.selected, 2);
            for (let k = 0; k < 5; k++)
                keyClick(Qt.Key_Up);
            compare(launcher.selected, 0);
            const r = rows().filter(x => x.visible);
            verify(r[0].current && !r[1].current);
        }

        function find(pred) {
            function walk(it) {
                if (pred(it))
                    return it;
                for (let k = 0; k < it.children.length; k++) {
                    const r = walk(it.children[k]);
                    if (r)
                        return r;
                }
                return null;
            }
            return walk(launcher);
        }

        // Instalar un paquete: sin terminal, el avance en el launcher y la
        // fila pasa a Instalado.
        function test_install_from_row() {
            Packages.dismiss();
            LauncherState.mode = "packages";
            LauncherState.query = "zen browser";
            LauncherState.open = true;
            Packages.search("zen browser");
            tryVerify(() => Packages.results.length > 0, 3000, "hay paquetes");
            wait(300);
            const button = find(it => it.text === "Instalar" && it.visible);
            verify(button !== null, "hay un botón Instalar");
            mouseClick(button);
            tryCompare(Packages, "phase", "done", 2000);
            wait(450); // la tarjeta crece al aparecer
            verify(find(it => it.text === Packages.job + " instalado" && it.visible) !== null, "el aviso dice que se instaló");
            verify(Packages.results.find(p => p.name === Packages.job).installed, "la fila queda como instalada");
            // El registro queda a la vista: el comando primero y el final.
            compare(Packages.log[0], "$ pkexec pacman -S --needed --noconfirm scrcpy");
            verify(find(it => it.text === Packages.log[0] && it.visible) !== null, "se ve el comando en el registro");
            verify(find(it => it.text === "scrcpy se instaló correctamente" && it.visible) !== null, "y la línea final");
            const listo = find(it => it.text === "Listo" && it.visible);
            verify(listo !== null, "al terminar, Listo");
            mouseClick(listo);
            compare(Packages.phase, "", "Listo cierra el aviso");
        }

        // Mientras instala con el launcher abierto, la contraseña se pide ahí
        // y no en la ventana de polkit.
        function test_password_in_launcher() {
            LauncherState.mode = "packages";
            LauncherState.open = true;
            Packages.job = "scrcpy";
            Packages.percent = 0;
            Packages.phase = "running";
            Quickshell.previewPolkit = "ask";
            wait(300);
            verify(PolkitState.inLauncher, "la pide el launcher");
            const title = find(it => it.text === "Se necesita autorización" && it.visible);
            verify(title !== null, "el formulario está en el launcher");
            verify(find(it => typeof it.text === "string" && it.text.startsWith("Para instalar scrcpy como administrador") && it.visible) !== null, "dice qué instala");
            const close = find(it => it.text === "Cancelar" && it.visible);
            mouseClick(close);
            compare(Quickshell.previewPolkit, "", "Cancelar corta el pedido");
            Packages.phase = "";
            LauncherState.open = false;
            wait(50);
            verify(!PolkitState.inLauncher, "con el launcher cerrado la pide la ventana de polkit");
        }
    }
}
