// cactushell: la shell de escritorio de cactus. La genera cactus setup en
// ~/.config/quickshell/cactus; los cambios hechos ahí se pisan.
import QtQuick
import Quickshell
import qs.bar
import qs.capture
import qs.dock
import qs.launcher
import qs.lock
import qs.notifications
import qs.notch
import qs.osd
import qs.panel
import qs.polkit
import qs.power
import qs.tuna

ShellRoot {
    Variants {
        model: Quickshell.screens

        Bar {}
    }

    Variants {
        model: Quickshell.screens

        Dock {}
    }

    // Lo que se despliega desde el notch (notificaciones, calendario…).
    Variants {
        model: Quickshell.screens

        NotchWindow {}
    }

    // El selector de capturas y el borde de lo que se graba.
    Variants {
        model: Quickshell.screens

        CaptureOverlay {}
    }

    Variants {
        model: Quickshell.screens

        CaptureFrame {}
    }

    // Una sola ventana de cada una: el compositor las abre en la pantalla
    // enfocada.
    Launcher {}
    Toasts {}
    Osd {}
    Panel {}
    CaptureToast {}

    // El menú de energía y el pedido de contraseña (agente de polkit). Van
    // directo y no en un LazyLoader con source: Quickshell sirve estos
    // archivos con el esquema qs:, que Qt carga de forma asíncrona, y el
    // LazyLoader intenta crearlo antes de que esté listo: no crea nada.
    PowerMenu {}
    AuthDialog {}

    // Los singletons se crean al usarlos por primera vez: estas referencias
    // los cargan al iniciar, para que respondan al IPC (lock, power, polkit),
    // a la inactividad y para que el agente de polkit se registre aunque
    // todavía no se haya pedido ninguna contraseña.
    readonly property var lock: LockState
    readonly property var power: PowerState
    readonly property var polkit: PolkitState
    readonly property var osd: OsdState
    readonly property var tuna: TunaState
    readonly property var capture: CaptureState
}
