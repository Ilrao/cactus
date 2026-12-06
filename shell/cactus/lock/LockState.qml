pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Wayland
import Quickshell.Services.Pam
import Quickshell.Services.UPower
import qs.theme
import qs.config
import qs.common

// Pantalla de bloqueo de cactushell. Usa ext-session-lock (el mismo
// protocolo que swaylock): mientras está bloqueada, el compositor solo
// muestra estas superficies y, si la shell se cierra, la sesión sigue
// bloqueada. La contraseña se verifica con PAM (pam/password.conf).
Singleton {
    id: root

    property bool locked: false
    // Lo que se lleva escrito; es el mismo en todas las pantallas.
    property string input: ""
    property bool busy: false
    property string message: ""
    property bool messageIsError: false
    // Botón de energía que espera la confirmación ("reboot" o "poweroff").
    property string armed: ""

    readonly property string user: Quickshell.env("USER") || I18n.tr("usuario")
    readonly property string face: "file://" + Quickshell.env("HOME") + "/.face"

    readonly property var battery: UPower.displayDevice
    readonly property string batteryText: {
        const b = root.battery;
        if (!b || !b.isLaptopBattery)
            return "";
        const charging = b.state === UPowerDeviceState.Charging;
        return (charging ? I18n.tr("Cargando %1 %") : I18n.tr("Batería %1 %")).arg(Math.round(b.percentage * 100));
    }

    property string pending: ""
    // Suspender en cuanto el compositor confirme que todo quedó tapado.
    property bool suspendWhenSecure: false

    function suspend() {
        root.lock();
        if (sessionLock.secure) {
            Quickshell.execDetached(["systemctl", "suspend"]);
        } else {
            root.suspendWhenSecure = true;
            suspendFallback.restart();
        }
    }

    function lock() {
        root.input = "";
        root.message = "";
        root.armed = "";
        root.locked = true;
    }

    function submit() {
        if (root.busy || root.input === "")
            return;
        root.pending = root.input;
        root.busy = true;
        root.message = "";
        if (!pam.start()) {
            root.busy = false;
            root.pending = "";
            root.fail(I18n.tr("No se pudo verificar la contraseña."));
        }
    }

    function fail(text) {
        root.input = "";
        root.message = text;
        root.messageIsError = true;
    }

    // Reiniciar y apagar piden un segundo clic; suspender no.
    function power(action) {
        if (action !== "suspend" && root.armed !== action) {
            root.armed = action;
            disarm.restart();
            return;
        }
        root.armed = "";
        root.input = "";
        Quickshell.execDetached(["systemctl", action]);
    }

    // Si el compositor no confirma, se suspende igual (ya pidió bloquear).
    Timer {
        id: suspendFallback
        interval: 3000
        onTriggered: if (root.suspendWhenSecure) {
            root.suspendWhenSecure = false;
            Quickshell.execDetached(["systemctl", "suspend"]);
        }
    }

    Timer {
        id: disarm
        interval: 4000
        onTriggered: root.armed = ""
    }

    PamContext {
        id: pam

        configDirectory: "pam"
        config: "password.conf"

        onPamMessage: {
            if (responseRequired) {
                respond(root.pending);
                root.pending = "";
            } else if (message !== "") {
                root.message = message;
                root.messageIsError = messageIsError;
            }
        }

        onCompleted: result => {
            root.busy = false;
            root.pending = "";
            if (result === PamResult.Success) {
                root.input = "";
                root.message = "";
                root.armed = "";
                root.locked = false;
            } else {
                root.fail(result === PamResult.Failed ? I18n.tr("Contraseña incorrecta.") : I18n.tr("No se pudo verificar la contraseña."));
            }
        }
    }

    WlSessionLock {
        id: sessionLock

        locked: root.locked

        onSecureChanged: if (secure && root.suspendWhenSecure) {
            root.suspendWhenSecure = false;
            Quickshell.execDetached(["systemctl", "suspend"]);
        }

        surface: Component {
            WlSessionLockSurface {
                color: Theme.c.bg

                LockScreen {
                    anchors.fill: parent
                }
            }
        }
    }

    // Bloqueo automático tras un rato sin usar la compu. No corre si hay
    // algo que lo impide (un video a pantalla completa, por ejemplo).
    IdleMonitor {
        enabled: !root.locked && Config.lockAfterMinutes > 0
        timeout: Config.lockAfterMinutes * 60
        respectInhibitors: true
        onIsIdleChanged: if (isIdle)
            root.lock()
    }

    // `qs -c cactus ipc call lock lock` bloquea, `... lock suspend` bloquea y
    // suspende, y `... lock isLocked` responde true o false. Desbloquear solo
    // se puede con la contraseña.
    IpcHandler {
        target: "lock"

        function lock(): void {
            root.lock();
        }

        function suspend(): void {
            root.suspend();
        }

        function isLocked(): bool {
            return root.locked;
        }
    }
}
