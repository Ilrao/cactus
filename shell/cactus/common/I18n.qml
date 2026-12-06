pragma Singleton

import QtQuick
import Quickshell
import qs.config
import "i18n/en.js" as En
import "i18n/pt.js" as Pt
import "i18n/ja.js" as Ja

// Las traducciones de la shell. Los textos se escriben en español y pasan
// por I18n.tr("…"), que devuelve el del idioma elegido (o el mismo texto si
// no hay traducción). Como tr lee `table`, los bindings que la usan se
// vuelven a evaluar solos al cambiar de idioma: no hace falta reiniciar.
// Las traducciones están en i18n/<idioma>.js, con el texto en español como
// clave (TestI18n revisa que estén todas).
Singleton {
    id: root

    // Los idiomas que ofrece Ajustes → Idioma, con su nombre en ese idioma.
    readonly property var languages: [
        {
            id: "es",
            name: "Español",
            locale: "es_AR"
        },
        {
            id: "en",
            name: "English",
            locale: "en_US"
        },
        {
            id: "pt",
            name: "Português",
            locale: "pt_BR"
        },
        {
            id: "ja",
            name: "日本語",
            locale: "ja_JP"
        }
    ]

    // Textos que llegan de afuera (de cactus en Go) y se muestran con
    // I18n.tr(valor): están acá para que TestI18n pida su traducción.
    // Días del pronóstico (internal/weather).
    // Estilos y sus descripciones (catálogo style), paletas (internal/theme)
    // y fondos propios (internal/desktop), de cactus theme list --json y
    // cactus wallpaper list --json.
    readonly property var dynamic: ["Hoy", "dom", "lun", "mar", "mié", "jue", "vie", "sáb", "Material 3 Expressive", "Pixel Art", "Bento", "Neobrutalismo", "Formas redondeadas, colores del fondo y animaciones elásticas", "Bordes duros, íconos pixelados y animaciones por cuadros", "Todo en tiles de distintos tamaños, como un tablero", "Bordes negros, colores planos y sombras duras", "Cactus noche", "Desierto", "Flor de tuna", "Oasis", "Cactus pixel", "Cactus día", "Papel", "Del fondo", "Formas", "Desierto pixel"]

    // El de shell.json; si no hay, el de LANG; si no es uno de los cuatro,
    // español.
    readonly property string language: {
        const ids = root.languages.map(l => l.id);
        if (ids.includes(Config.language))
            return Config.language;
        const env = (Quickshell.env("LANG") || "").slice(0, 2).toLowerCase();
        return ids.includes(env) ? env : "es";
    }

    readonly property var table: {
        switch (root.language) {
        case "en":
            return En.strings;
        case "pt":
            return Pt.strings;
        case "ja":
            return Ja.strings;
        default:
            return ({});
        }
    }

    // Para fechas y números (nombres de días y meses, separadores).
    readonly property var locale: Qt.locale(root.languages.find(l => l.id === root.language).locale)

    // El texto en el idioma elegido. Los que llevan datos usan %1, %2…:
    // I18n.tr("%1 notificaciones").arg(n).
    function tr(text) {
        const t = root.table[text];
        return t === undefined || t === "" ? text : t;
    }

    // Cantidades: one es el texto para 1 y many para el resto, los dos con
    // %1 en lugar del número.
    function n(count, one, many) {
        return root.tr(count === 1 ? one : many).arg(count);
    }
}
