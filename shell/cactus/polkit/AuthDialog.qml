import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme
import qs.common

// La ventana que pide la contraseña cuando algo necesita permisos de root:
// una tarjeta en el medio de la pantalla con AuthForm. Un clic afuera no la
// cierra (pedir permisos no se tiene que poder descartar sin querer).
// Diseño de foo-shell (oarpy/foo-shell, MIT).
PanelWindow {
    id: win
    // Si el launcher está instalando un paquete y abierto, la contraseña se
    // pide ahí (PolkitState.inLauncher) y esta ventana no aparece.
    readonly property bool open: PolkitState.pending && !PolkitState.inLauncher

    visible: reveal.active
    anchors {
        top: true
        bottom: true
        left: true
        right: true
    }
    exclusionMode: ExclusionMode.Ignore
    focusable: true
    color: "transparent"
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.keyboardFocus: win.open ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None
    WlrLayershell.namespace: "cactus-polkit"

    Reveal {
        id: reveal
        item: win.contentItem
        open: win.open
        distance: -24
    }

    onVisibleChanged: if (visible)
        form.focusInput()

    // Fondo oscurecido; un clic afuera no cancela.
    Rectangle {
        anchors.fill: parent
        color: Theme.c.shadow
        opacity: (Theme.pixel ? 0.7 : 0.55) * Theme.frames(Math.min(1, reveal.value))

        MouseArea {
            anchors.fill: parent
        }
    }

    Item {
        id: card

        anchors.centerIn: parent
        anchors.verticalCenterOffset: reveal.shift
        width: Math.min(460, parent.width - 40)
        height: form.implicitHeight + 40
        opacity: reveal.opacity
        scale: reveal.scale

        // Pixel Art: sombra dura.
        Rectangle {
            visible: Theme.hard
            x: Theme.shadowOffset
            y: Theme.shadowOffset
            width: parent.width
            height: parent.height
            color: Theme.c.shadow
        }

        Rectangle {
            anchors.fill: parent
            radius: Theme.radius(28)
            color: Theme.c.surface
            border.width: Theme.hard ? Theme.border : 1
            border.color: Theme.hard ? Theme.c.outline : Theme.c.surfaceHighest
        }

        AuthForm {
            id: form

            x: 20
            y: 20
            width: parent.width - 40
        }
    }
}
