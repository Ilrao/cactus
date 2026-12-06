// Ajustes → Temas: no hay botón de aplicar; elegir una paleta o tocar una
// opción de "Aplicar también a" corre `cactus theme set` solo. Lo corre
// shell/preview/test.sh.
import QtQuick
import QtTest
import qs.panel

Item {
    id: top
    width: 1100
    height: 1600

    ThemesPage {
        id: page
        anchors.fill: parent
    }

    TestCase {
        name: "Temas"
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

        function test_no_apply_button() {
            tryVerify(() => !page.loading && !!page.current, 2000, "cargó el tema");
            verify(find(page, it => it.text === "Aplicar tema" && it.visible) === null, "no hay botón de aplicar");
        }

        function test_palette_applies_itself() {
            tryVerify(() => !page.loading && !!page.current, 2000);
            page.paletteId = "desierto";
            tryVerify(() => page.message === "Aplicando…" || page.message === "Listo", 1500, "se aplica solo");
        }

        function test_toggle_applies_itself() {
            tryVerify(() => !page.loading && !!page.current, 2000);
            page.message = "";
            page.applyRGB = !page.applyRGB;
            tryVerify(() => page.message === "Aplicando…" || page.message === "Listo", 1500, "tocar una opción también");
        }

        function test_greeter_auth_row() {
            tryVerify(() => page.greeterState === "needs-auth", 2000);
            verify(find(page, it => it.text === "Autorizar" && it.visible) !== null, "ofrece autorizar la pantalla de inicio una vez");
        }
    }
}
