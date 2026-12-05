import QtQuick
import qs.theme

// Entrada y salida animada de una ventana de la shell (panel, launcher,
// notificaciones, dock). open dice si tiene que verse; active sigue en true
// hasta que termina de salir, para no cortar la animación.
//
// Material: aparece con un rebote suave (escala y opacidad). Pixel Art: sin
// transparencias, se desliza por cuadros como un sprite.
QtObject {
    id: root

    property bool open: false
    // Píxeles que recorre al entrar (Pixel Art, y el deslizamiento de Material).
    property int distance: 24

    // 0 escondido, 1 a la vista (con rebote puede pasar apenas de 1).
    property real value: open ? 1 : 0
    readonly property bool active: open || value > 0.001

    readonly property real opacity: Theme.pixel ? 1 : Math.max(0, Math.min(1, value * 1.4))
    readonly property real scale: Theme.pixel ? 1 : 0.94 + 0.06 * value
    readonly property real shift: (1 - Theme.frames(value)) * distance

    Behavior on value {
        NumberAnimation {
            duration: root.open ? Theme.enterMs : Theme.exitMs
            easing.type: Theme.pixel ? Easing.Linear : (root.open ? Easing.OutBack : Easing.InCubic)
            easing.overshoot: 1.2
        }
    }
}
