import QtQuick

// Lo que tiene todo módulo de la barra. shown en false lo saca de la vista
// (por ejemplo, la batería en una compu de escritorio); si ningún módulo
// de una píldora se ve, la píldora tampoco.
Item {
    property string moduleId
    property var barWindow
    property var screen
    property bool shown: true
    // true si el módulo pinta su propio fondo y quiere ocupar la píldora
    // casi entera cuando está solo en ella (la carátula de multimedia).
    property bool fillsPill: false
}
