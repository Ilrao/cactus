// Pantalla de inicio: con la contraseña correcta abre niri-session; con una
// incorrecta avisa y limpia el campo. Usa el simulador de greetd (la
// contraseña buena es "cactus"). Lo corre shell/preview/test.sh.
import QtQuick
import QtTest
import Quickshell.Services.Greetd
import qs.lock
import qs.greeter

Item {
    id: top
    width: 1440
    height: 900

    LockScreen {
        id: screen
        anchors.fill: parent
        auth: GreeterState
        greeter: true
    }

    TestCase {
        name: "Greeter"
        when: windowShown

        function init() {
            GreeterState.users = [{ name: "ana", display: "Ana" }, { name: "rao", display: "Rao" }];
            GreeterState.userIndex = 0;
            GreeterState.input = "";
            GreeterState.message = "";
            GreeterState.busy = false;
            Greetd.lastLaunch = [];
        }

        function type(text) {
            for (const ch of text)
                keyClick(ch);
        }

        function test_passwd_parsing() {
            const users = GreeterState.parsePasswd("root:x:0:0::/root:/bin/bash\nana:x:1000:1000:Ana Pérez,,,:/home/ana:/bin/zsh\nnobody:x:65534:65534::/:/usr/bin/nologin\nsvc:x:1001:1001::/:/usr/bin/nologin\nrao:x:1002:1002::/home/rao:/bin/bash\n");
            compare(JSON.stringify(users), '[{"name":"ana","display":"Ana Pérez"},{"name":"rao","display":"rao"}]');
        }

        function test_wrong_password() {
            type("mal");
            keyClick(Qt.Key_Return);
            compare(GreeterState.message, "Contraseña incorrecta.");
            compare(GreeterState.input, "");
            compare(GreeterState.busy, false);
            compare(JSON.stringify(Greetd.lastLaunch), "[]");
        }

        // Si se corta la conexión con greetd, la pantalla se cierra sola para
        // que greetd abra otra; un error común solo se muestra.
        function test_broken_connection_restarts() {
            let quits = 0;
            GreeterState.quit = () => quits++;
            Greetd.error("unable to send message: Broken pipe (os error 32)");
            verify(GreeterState.message.startsWith("Se perdió la conexión"), GreeterState.message);
            tryCompare(GreeterState, "busy", false);
            wait(2000);
            compare(quits, 1, "se reinicia la pantalla");
            Greetd.error("pam_authenticate: error raro");
            wait(2000);
            compare(quits, 1, "otro error no la reinicia");
            verify(GreeterState.message.startsWith("No se pudo iniciar sesión"));
        }

        function test_right_password_launches_niri() {
            type("cactus");
            keyClick(Qt.Key_Return);
            compare(Greetd.user, "ana");
            compare(JSON.stringify(Greetd.lastLaunch), '["niri-session"]');
        }

        function test_switch_user_with_arrows() {
            keyClick(Qt.Key_Down);
            compare(GreeterState.user, "rao");
            type("cactus");
            keyClick(Qt.Key_Return);
            compare(Greetd.user, "rao");
        }
    }
}
