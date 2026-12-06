// Idioma de la interfaz: cambiar Config.language cambia los textos en el
// momento (sin reiniciar), con las fechas en el idioma elegido, y un idioma
// que no existe vuelve al español. Lo corre shell/preview/test.sh.
import QtQuick
import QtTest
import qs.common
import qs.config
import qs.panel

Item {
    id: top
    width: 1440
    height: 900

    Text {
        id: probe
        text: I18n.tr("Ajustes")
    }

    TestCase {
        name: "I18n"
        when: windowShown

        function cleanup() {
            Config.language = "";
        }

        function test_switch() {
            failOnWarning(/TypeError|ReferenceError/);
            Config.language = "es";
            compare(probe.text, "Ajustes");
            compare(PanelState.nav[0].label, "Barra");
            for (const l of ["en", "pt", "ja"]) {
                Config.language = l;
                compare(I18n.language, l);
                verify(probe.text !== "Ajustes" && probe.text !== "", l + ": " + probe.text);
                compare(PanelState.nav[0].label, I18n.table["Barra"]);
                compare(PanelState.nav.find(x => x.id === "language").label, I18n.table["Idioma"]);
                compare(I18n.locale.name, I18n.languages.find(x => x.id === l).locale);
            }
            Config.language = "es";
            compare(probe.text, "Ajustes");
        }

        function test_unknown() {
            Config.language = "klingon";
            // LANG de las pruebas es es_AR.
            compare(I18n.language, "es");
            compare(I18n.tr("un texto sin traducir"), "un texto sin traducir");
        }

        function test_plural() {
            Config.language = "es";
            compare(I18n.n(1, "%1 red", "%1 redes"), "1 red");
            compare(I18n.n(3, "%1 red", "%1 redes"), "3 redes");
        }
    }
}
