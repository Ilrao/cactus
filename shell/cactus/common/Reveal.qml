import QtQuick
import qs.theme

// Entrada y salida animada de una ventana de la shell (panel, launcher,
// notificaciones, dock). open dice si tiene que verse; active sigue en true
// hasta que termina de salir, para no cortar la animación.
//
// Material: aparece con un rebote suave (escala y opacidad). Pixel Art: sin
// transparencias, se desliza por cuadros como un sprite.
//
// La entrada espera el primer cuadro de la ventana (item: algo de adentro,
// normalmente su contentItem). Mostrar la ventana crea la superficie y
// carga lo de adentro, y eso tarda: si la animación arrancara antes, ya
// habría terminado cuando la ventana aparece en pantalla, y se vería de
// golpe. Sin item (o si la ventana no avisa), arranca enseguida o a los
// 250 ms.
QtObject {
    id: root

    property bool open: false
    // Píxeles que recorre al entrar (Pixel Art, y el deslizamiento de Material).
    property int distance: 24
    // Algo que esté adentro de la ventana, para saber cuándo dibuja.
    property Item item: null

    // La ventana ya dibujó desde que apareció: la entrada puede arrancar.
    property bool ready: false
    readonly property var window: root.item ? root.item.Window.window : null

    // 0 escondido, 1 a la vista (con rebote puede pasar apenas de 1).
    property real value: open && (ready || !item) ? 1 : 0
    readonly property bool active: open || value > 0.001

    readonly property real opacity: Theme.pixel ? 1 : Math.max(0, Math.min(1, value * 1.4))
    readonly property real scale: Theme.pixel ? 1 : 0.94 + 0.06 * value
    readonly property real shift: (1 - Theme.frames(value)) * distance

    onOpenChanged: {
        if (!open || ready)
            return;
        fallback.restart();
        // Si la ventana ya estaba a la vista (el dock o la barra que se
        // esconden), no cambia nada hasta que arranque: se le pide un cuadro.
        if (root.window && root.window.visible)
            root.window.update();
    }
    // Escondida del todo: la próxima vez vuelve a esperar el primer cuadro.
    onActiveChanged: {
        if (!active) {
            ready = false;
            fallback.stop();
        }
    }

    property Connections frames: Connections {
        target: root.window
        ignoreUnknownSignals: true
        function onFrameSwapped() {
            if (root.open && !root.ready)
                root.ready = true;
        }
    }

    property Timer fallback: Timer {
        interval: 250
        onTriggered: root.ready = true
    }

    Behavior on value {
        NumberAnimation {
            duration: root.open ? Theme.enterMs : Theme.exitMs
            easing.type: Theme.pixel ? Easing.Linear : (root.open ? Easing.OutBack : Easing.InCubic)
            easing.overshoot: 1.2
        }
    }
}
