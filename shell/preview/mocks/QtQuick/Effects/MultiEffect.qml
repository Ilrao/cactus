import QtQuick
// Simulación: la vista previa usa el renderizado por software de Qt, que no
// corre los shaders de MultiEffect. Muestra la imagen (source tiene que ser
// un Image) tal cual, sin desenfoque ni máscara: en la vista previa las
// esquinas quedan rectas.
Item {
    property Item source
    property bool autoPaddingEnabled: true
    property bool blurEnabled: false
    property real blur: 0
    property int blurMax: 32
    property bool maskEnabled: false
    property Item maskSource
    property real maskThresholdMin: 0
    property real maskSpreadAtMin: 0

    // El renderizado por software tampoco copia una imagen escondida
    // (ShaderEffectSource sale negro): se vuelve a cargar la misma imagen.
    Image {
        anchors.fill: parent
        source: parent.source?.source ?? ""
        fillMode: parent.source?.fillMode ?? Image.Stretch
        sourceSize: parent.source?.sourceSize ?? Qt.size(0, 0)
        smooth: parent.source?.smooth ?? true
    }
}
