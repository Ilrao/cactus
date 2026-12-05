// El pedido de contraseña de polkit: Enter manda lo escrito y borra el
// campo; Esc cancela; con la contraseña mal, avisa. Lo corre
// shell/preview/test.sh.
import QtQuick
import QtTest
import Quickshell
import qs.polkit

Item {
    id: top
    width: 1200
    height: 800

    AuthDialog {
        id: dialog
        anchors.fill: parent
    }

    TestCase {
        name: "Polkit"
        when: windowShown

        function find(pred) {
            function walk(it) {
                if (pred(it))
                    return it;
                for (let k = 0; k < it.children.length; k++) {
                    const r = walk(it.children[k]);
                    if (r)
                        return r;
                }
                return null;
            }
            return walk(dialog);
        }

        function init() {
            Quickshell.polkitAnswers = [];
            Quickshell.previewPolkit = "";
            wait(50);
        }

        function test_hidden_without_request() {
            // Lo que quedó de otra prueba termina de salir (animación).
            tryVerify(() => !dialog.visible, 2000, "sin pedido no se ve");
        }

        function test_enter_submits_and_clears() {
            Quickshell.previewPolkit = "ask";
            wait(500);
            verify(dialog.visible);
            const input = find(it => it.echoMode !== undefined && it.passwordCharacter !== undefined);
            verify(input !== null, "hay campo de contraseña");
            compare(input.echoMode, TextInput.Password);
            input.forceActiveFocus();
            keyClick("s");
            keyClick("e");
            keyClick("c");
            keyClick(Qt.Key_Return);
            compare(JSON.stringify(Quickshell.polkitAnswers), '["sec"]');
            compare(input.text, "", "la contraseña no queda en el campo");
        }

        function test_escape_cancels() {
            Quickshell.previewPolkit = "ask";
            wait(300);
            const input = find(it => it.echoMode !== undefined && it.passwordCharacter !== undefined);
            input.forceActiveFocus();
            keyClick(Qt.Key_Escape);
            compare(Quickshell.previewPolkit, "", "Esc cancela el pedido");
        }

        function test_wrong_password_message() {
            Quickshell.previewPolkit = "wrong";
            wait(300);
            verify(find(it => it.text === "Contraseña incorrecta. Probá de nuevo." && it.visible) !== null);
        }
    }
}
