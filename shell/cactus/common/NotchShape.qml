import QtQuick
import qs.theme

// La forma del notch: pegada al borde de arriba, con las esquinas de abajo
// redondeadas y, arriba, dos curvas hacia afuera que la unen con el borde
// de la pantalla (como un recorte). Lo de adentro va entre las curvas: x
// desde `flare` hasta `width - flare`. En Pixel Art es un rectángulo.
// Con flipped (la barra abajo) se da vuelta: pegada al borde de abajo.
Item {
    id: root

    property bool flipped: false
    property color color: Theme.notch

    transform: Scale {
        origin.y: root.height / 2
        yScale: root.flipped ? -1 : 1
    }
    property real radius: Theme.radius(26)
    readonly property real flare: Theme.hard ? 0 : 16

    // El cuerpo: un rectángulo con las esquinas de arriba escondidas.
    Item {
        x: root.flare
        width: root.width - root.flare * 2
        height: root.height
        clip: true

        Rectangle {
            y: -root.radius
            width: parent.width
            height: parent.height + root.radius
            radius: root.radius
            color: root.color
        }
    }

    onColorChanged: {
        left.requestPaint();
        right.requestPaint();
    }

    // Las curvas de arriba (cóncavas).
    Canvas {
        id: left
        visible: root.flare > 0
        width: root.flare
        height: root.flare
        onPaint: {
            const ctx = getContext("2d"), f = width;
            ctx.reset();
            ctx.fillStyle = root.color;
            ctx.beginPath();
            ctx.moveTo(0, 0);
            ctx.lineTo(f, 0);
            ctx.lineTo(f, f);
            ctx.arc(0, f, f, 0, -Math.PI / 2, true);
            ctx.closePath();
            ctx.fill();
        }
    }

    Canvas {
        id: right
        visible: root.flare > 0
        x: root.width - width
        width: root.flare
        height: root.flare
        onPaint: {
            const ctx = getContext("2d"), f = width;
            ctx.reset();
            ctx.fillStyle = root.color;
            ctx.beginPath();
            ctx.moveTo(f, 0);
            ctx.lineTo(0, 0);
            ctx.lineTo(0, f);
            ctx.arc(f, f, f, Math.PI, Math.PI * 1.5, false);
            ctx.closePath();
            ctx.fill();
        }
    }
}
