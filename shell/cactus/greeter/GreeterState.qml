pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Services.Greetd
import Quickshell.Services.UPower
import qs.common

// Pantalla de inicio de cactus (greeter de greetd). Tiene lo mismo que
// LockState (input, busy, message, user, submit, power…), así usa el diseño
// del bloqueo: LockScreen con auth: GreeterState. Los usuarios salen de
// /etc/passwd y el último que entró se recuerda en /var/lib/cactus-greeter.
Singleton {
    id: root

    property string input: ""
    property bool busy: false
    property string message: ""
    property bool messageIsError: false
    property string armed: ""

    // [{ name, display }]: los usuarios que pueden entrar.
    property var users: []
    property int userIndex: 0
    readonly property string user: root.users[root.userIndex]?.name ?? ""
    readonly property bool canSwitch: root.users.length > 1
    readonly property string face: root.user ? "file:///var/lib/AccountsService/icons/" + root.user : ""

    // La sesión que se abre al entrar.
    property var session: ["niri-session"]

    readonly property var battery: UPower.displayDevice
    readonly property string batteryText: {
        const b = root.battery;
        if (!b || !b.isLaptopBattery)
            return "";
        const charging = b.state === UPowerDeviceState.Charging;
        return (charging ? I18n.tr("Cargando %1 %") : I18n.tr("Batería %1 %")).arg(Math.round(b.percentage * 100));
    }

    readonly property string stateDir: "/var/lib/cactus-greeter"
    property string lastUser: ""

    // Usuarios de verdad: uid de 1000 a 59999 y una shell con la que se
    // pueda entrar.
    function parsePasswd(text) {
        const out = [];
        for (const line of text.split("\n")) {
            const f = line.split(":");
            if (f.length < 7)
                continue;
            const uid = Number(f[2]);
            if (uid < 1000 || uid >= 60000 || /(nologin|false)$/.test(f[6]))
                continue;
            out.push({
                name: f[0],
                display: (f[4] || "").split(",")[0] || f[0]
            });
        }
        return out;
    }

    function pickLast() {
        const i = root.users.findIndex(u => u.name === root.lastUser);
        root.userIndex = i >= 0 ? i : 0;
    }

    function switchUser(step) {
        if (root.busy || root.users.length === 0)
            return;
        root.userIndex = (root.userIndex + step + root.users.length) % root.users.length;
        root.input = "";
        root.message = "";
    }

    function submit() {
        if (root.busy || root.input === "" || root.user === "")
            return;
        root.busy = true;
        root.message = "";
        Greetd.createSession(root.user);
    }

    function fail(text) {
        root.busy = false;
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

    // Cierra la pantalla de inicio: greet-session cierra su Niri y greetd
    // abre otra (con una conexión nueva). Se puede reemplazar en las pruebas.
    property var quit: () => Qt.quit()
    Timer {
        id: restart
        interval: 1800
        onTriggered: root.quit()
    }

    Timer {
        id: disarm
        interval: 4000
        onTriggered: root.armed = ""
    }

    Connections {
        target: Greetd

        // greetd pregunta (la contraseña): se responde con lo escrito.
        function onAuthMessage(message, error, responseRequired, echoResponse) {
            if (responseRequired) {
                Greetd.respond(root.input);
            } else if (error) {
                root.message = message;
                root.messageIsError = true;
            } else {
                root.message = message;
                root.messageIsError = false;
            }
        }

        function onAuthFailure(message) {
            Greetd.cancelSession();
            root.fail(I18n.tr("Contraseña incorrecta."));
        }

        function onError(error) {
            Greetd.cancelSession();
            // Se cortó la conexión con greetd (por ejemplo, después de matar
            // procesos con kill): esta pantalla ya no puede iniciar sesión.
            // Se cierra y greetd abre una nueva, con una conexión limpia.
            if (!Greetd.available || /unable to send|broken pipe|connection/i.test(error)) {
                root.fail(I18n.tr("Se perdió la conexión con el inicio de sesión. Se reinicia la pantalla…"));
                restart.start();
                return;
            }
            root.fail(I18n.tr("No se pudo iniciar sesión: %1").arg(error));
        }

        // Contraseña correcta: se recuerda el usuario y se abre Niri (la
        // pantalla de inicio se cierra sola).
        function onReadyToLaunch() {
            lastFile.setText(root.user + "\n");
            root.message = I18n.tr("Entrando…");
            root.messageIsError = false;
            Greetd.launch(root.session);
        }
    }

    FileView {
        path: "/etc/passwd"
        onLoaded: {
            root.users = root.parsePasswd(text());
            root.pickLast();
        }
    }

    FileView {
        id: lastFile
        path: root.stateDir + "/last-user"
        onLoaded: {
            root.lastUser = text().trim();
            root.pickLast();
        }
    }
}
