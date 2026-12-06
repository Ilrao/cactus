import QtQuick
import qs.theme
import qs.config

// La cara de Tuna: una tuna (el fruto del cactus) en pixel art de 12×13
// cuadros. El fruto toma accent2 de la paleta y el brote, accent; los ojos,
// el brillo y los cachetes salen de esos colores. Caras (mood): "idle",
// "listen" (el brote salta con la voz, level), "think" (mira para arriba),
// "talk" (mueve la boca), "happy" (^ ^) y "sleep" (ojos cerrados).
// Parpadea cada tanto, salvo con las animaciones apagadas.
Item {
    id: face

    property string mood: "idle"
    // Volumen de la voz (0 a 1) mientras escucha.
    property real level: 0

    readonly property real u: width / 12
    readonly property color body: Theme.c.accent2
    readonly property color dark: Qt.darker(face.body, 4.2)
    readonly property color shine: Qt.lighter(face.body, 1.28)
    readonly property color spark: Qt.lighter(face.body, 1.7)
    readonly property color cheek: Qt.darker(face.body, 1.25)
    readonly property color leaf: Theme.c.accent

    property bool blink: false

    implicitWidth: 48
    implicitHeight: Math.round(width * 13 / 12)

    // Un cuadro de la grilla.
    component Px: Rectangle {
        property real gx
        property real gy
        property real gw: 1
        property real gh: 1
        x: gx * face.u
        y: gy * face.u
        width: gw * face.u
        height: gh * face.u
        antialiasing: false
    }

    // [x, y, ancho, alto, color] de todo lo que no se mueve.
    readonly property var pixels: {
        const b = face.body, d = face.dark;
        let p = [[4, 1, 4, 1, b], [2, 2, 8, 1, b], [1, 3, 10, 1, b], [0, 4, 12, 6, b], [1, 10, 10, 1, b], [2, 11, 8, 1, b], [4, 12, 4, 1, b], [2, 4, 2, 1, face.shine], [2, 5, 1, 1, face.shine], [6, 3, 1, 1, face.shine], [10, 5, 1, 1, face.shine], [1, 9, 1, 1, face.shine], [1, 8, 2, 1, face.cheek], [9, 8, 2, 1, face.cheek]];
        const closed = face.mood === "sleep" || (face.blink && face.mood !== "happy");
        if (face.mood === "happy")
            p = p.concat([[2, 7, 1, 1, d], [3, 6, 1, 1, d], [4, 7, 1, 1, d], [7, 7, 1, 1, d], [8, 6, 1, 1, d], [9, 7, 1, 1, d]]);
        else if (closed)
            p = p.concat([[3, 7, 2, 1, d], [7, 7, 2, 1, d]]);
        else {
            const up = face.mood === "think";
            p = p.concat([[3, up ? 5 : 6, 2, 2, d], [7, up ? 5 : 6, 2, 2, d], [up ? 4 : 3, up ? 5 : 6, 1, 1, face.spark], [up ? 8 : 7, up ? 5 : 6, 1, 1, face.spark]]);
        }
        return p;
    }

    // El brote: con la voz, salta.
    Px {
        gx: 5
        gy: -Math.min(1, face.level * 1.6)
        gh: 2
        color: face.leaf
    }
    Px {
        gx: 6
        gy: -Math.min(1, face.level * 1.6)
        gw: 2
        color: face.leaf
    }

    Repeater {
        model: face.pixels

        delegate: Px {
            required property var modelData
            gx: modelData[0]
            gy: modelData[1]
            gw: modelData[2]
            gh: modelData[3]
            color: modelData[4]
        }
    }

    // La boca.
    Px {
        id: mouth
        gx: face.mood === "happy" ? 4 : (face.mood === "think" ? 6 : 5)
        gy: 9
        gw: face.mood === "happy" ? 4 : (face.mood === "think" || face.mood === "sleep" ? 1 : 2)
        color: face.dark

        SequentialAnimation {
            running: face.mood === "talk" && Config.animations && face.visible
            loops: Animation.Infinite
            onStopped: mouth.gh = 1
            PropertyAction {
                target: mouth
                property: "gh"
                value: 2
            }
            PauseAnimation {
                duration: 150
            }
            PropertyAction {
                target: mouth
                property: "gh"
                value: 1
            }
            PauseAnimation {
                duration: 130
            }
        }
    }

    Timer {
        interval: 3900
        repeat: true
        running: (face.mood === "idle" || face.mood === "listen") && Config.animations && face.visible
        onTriggered: {
            face.blink = true;
            unblink.restart();
        }
    }

    Timer {
        id: unblink
        interval: 140
        onTriggered: face.blink = false
    }
}
