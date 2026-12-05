// Ajustes → Barra: arrastrar y soltar con el mouse simulado, los botones
// para mover el elegido y los diseños de cada módulo.
// Lo corre shell/preview/test.sh (y TestShellUI desde go test).
import QtQuick
import QtTest
import qs.panel
import qs.bar
import qs.config

Item {
    id: top
    width: 1100
    height: 1800

    BarPage {
        id: page
        anchors.fill: parent
    }

    TestCase {
        name: "Arrastrar"
        when: windowShown

        // Busca el chip de un módulo en el diseño.
        function chip(id) {
            function walk(it) {
                if (it.moduleId === id && it.chipIndex !== undefined)
                    return it;
                for (let k = 0; k < it.children.length; k++) { const c = it.children[k];
                    const r = walk(c);
                    if (r) return r;
                }
                return null;
            }
            return walk(page.contentItem);
        }
        function zone(name) {
            function walk(it) {
                if (it.modelData === name && it.groups !== undefined)
                    return it;
                for (let k = 0; k < it.children.length; k++) { const c = it.children[k];
                    const r = walk(c);
                    if (r) return r;
                }
                return null;
            }
            return walk(page.contentItem);
        }
        function drag(from, to, tx, ty) {
            const a = from.mapToItem(top, from.width / 2, from.height / 2);
            const b = to.mapToItem(top, tx, ty);
            mousePress(top, a.x, a.y);
            const steps = 12;
            for (let i = 1; i <= steps; i++) {
                mouseMove(top, a.x + (b.x - a.x) * i / steps, a.y + (b.y - a.y) * i / steps);
                wait(10);
            }
            mouseRelease(top, b.x, b.y);
            wait(50);
        }
        // La fila de un módulo en "Agregar".
        function availableRow(id) {
            function walk(it) {
                if (it.extraChip && it.modelData && it.modelData.id === id)
                    return it;
                for (let k = 0; k < it.children.length; k++) {
                    const r = walk(it.children[k]);
                    if (r) return r;
                }
                return null;
            }
            return walk(page.contentItem);
        }
        function layout() {
            return JSON.stringify(BarCatalog.layout);
        }

        function init() {
            Config.bar = {
                layout: {
                    left: [["workspaces"]],
                    center: [["clock"]],
                    right: [["tray"], ["network", "volume", "battery"], ["notifications"], ["tuna"]]
                }
            };
            page.selected = "";
            page.contentY = 0;
            wait(50);
        }

        function button(text) {
            function walk(it) {
                if (it.text === text && it.clicked !== undefined && it.visible)
                    return it;
                for (let k = 0; k < it.children.length; k++) {
                    const r = walk(it.children[k]);
                    if (r)
                        return r;
                }
                return null;
            }
            return walk(page.contentItem);
        }

        // Volumen sobre la mitad izquierda de Red: queda antes de Red.
        function test_reorder_in_pill() {
            const net = chip("network");
            drag(chip("volume"), net, net.width * 0.2, net.height / 2);
            compare(JSON.stringify(BarCatalog.layout.right), '[["tray"],["volume","network","battery"],["notifications"],["tuna"]]');
        }

        // Tuna sobre la píldora de Escritorios: se suma a esa píldora.
        function test_into_other_zone_pill() {
            const ws = chip("workspaces");
            drag(chip("tuna"), ws, ws.width * 0.9, ws.height / 2);
            compare(JSON.stringify(BarCatalog.layout.left), '[["workspaces","tuna"]]');
            compare(JSON.stringify(BarCatalog.layout.right), '[["tray"],["network","volume","battery"],["notifications"]]');
        }

        // Batería al espacio vacío de la zona del centro: píldora nueva al final.
        function test_new_pill() {
            const c = zone("center");
            drag(chip("battery"), c, c.width / 2, c.height - 10);
            compare(JSON.stringify(BarCatalog.layout.center), '[["clock"],["battery"]]');
        }

        // Notificaciones soltado sobre "Agregar": sale de la barra.
        function test_drop_on_add_removes() {
            const add = availableRow("media");
            page.contentY = 0;
            drag(chip("notifications"), add, add.width / 2, add.height / 2);
            compare(JSON.stringify(BarCatalog.layout.right), '[["tray"],["network","volume","battery"],["tuna"]]');
        }

        // Multimedia arrastrado desde "Agregar" a la zona izquierda: píldora nueva.
        function test_drag_from_available() {
            const l = zone("left");
            drag(availableRow("media"), l, l.width / 2, l.height - 10);
            compare(JSON.stringify(BarCatalog.layout.left), '[["workspaces"],["media"]]');
        }

        // Un clic sin mover elige el módulo (no lo mueve).
        function test_click_selects() {
            const n = chip("network");
            const p = n.mapToItem(top, n.width / 2, n.height / 2);
            mouseClick(top, p.x, p.y);
            compare(page.current, "network");
            compare(JSON.stringify(BarCatalog.layout.right), '[["tray"],["network","volume","battery"],["notifications"],["tuna"]]');
        }

        // Los botones mueven el elegido: a la zona de al lado y antes.
        function test_tools_move_selected() {
            page.selected = "network";
            wait(50);
            const left = button("◀ Izquierda");
            verify(left !== null, "hay botón Izquierda");
            mouseClick(left);
            compare(JSON.stringify(BarCatalog.layout.center), '[["clock"],["network"]]');
            mouseClick(button("▲ Antes"));
            compare(JSON.stringify(BarCatalog.layout.center), '[["network"],["clock"]]');
        }

        // Un diseño de "Diseño de cada módulo" se elige con un clic.
        function test_pick_style() {
            page.styleTab = "workspaces";
            wait(100);
            const card = button("Números");
            verify(card === null, "el nombre del diseño no es un botón");
            function walk(it) {
                if (it.modelData && it.modelData.id === "numbers" && it.active !== undefined)
                    return it;
                for (let k = 0; k < it.children.length; k++) {
                    const r = walk(it.children[k]);
                    if (r)
                        return r;
                }
                return null;
            }
            const numbers = walk(page.contentItem);
            verify(numbers !== null, "hay tarjeta de Números");
            page.contentY = Math.max(0, numbers.mapToItem(page.contentItem, 0, 0).y - 100);
            wait(50);
            mouseClick(numbers);
            compare(BarCatalog.moduleStyle("workspaces"), "numbers");
        }
    }
}
