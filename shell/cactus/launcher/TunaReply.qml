import QtQuick
import Quickshell
import qs.theme
import qs.config
import qs.common
import qs.tuna

// La respuesta de Tuna adentro del launcher: la cara (pensando, contenta o
// sin poder), qué se le pidió, qué está haciendo y la respuesta, con
// Deshacer si cambió algo como root y la opción de seguir conversando en
// la ventana de Tuna.
Rectangle {
    id: reply

    readonly property bool active: TunaAsk.active
    readonly property bool failed: TunaAsk.error !== ""

    visible: active
    height: active ? column.implicitHeight + 28 : 0
    radius: Theme.radius(24)
    color: Theme.hard ? Theme.c.bg : Theme.c.surfaceHigh
    border.width: Theme.hard ? Theme.border : 0
    border.color: Theme.c.outline

    Row {
        id: column

        x: 14
        y: 14
        width: parent.width - 28
        spacing: 14

        TunaFace {
            id: face
            width: 40
            mood: TunaAsk.busy ? "think" : (reply.failed ? "idle" : "happy")
        }

        Column {
            width: parent.width - face.width - 14
            spacing: 8

            Text {
                width: parent.width
                text: I18n.tr("Preguntarle a Tuna · «%1»").arg(TunaAsk.question)
                color: Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 18 : 12
                elide: Text.ElideRight
            }

            Text {
                width: parent.width
                text: TunaAsk.busy ? (TunaAsk.tool !== "" ? TunaAsk.tool + "…" : I18n.tr("Pensando…")) : (reply.failed ? TunaAsk.error : TunaAsk.answer)
                color: reply.failed ? Theme.c.accent2 : (TunaAsk.busy ? Theme.c.textDim : Theme.c.text)
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 21 : 15
                lineHeight: Theme.pixel ? 0.95 : 1.2
                wrapMode: Text.Wrap
                maximumLineCount: 8
                elide: Text.ElideRight
            }

            Row {
                visible: !TunaAsk.busy
                spacing: 8

                Button {
                    visible: TunaAsk.undo > 0 && !reply.failed
                    text: TunaState.undoing ? I18n.tr("Deshaciendo…") : I18n.tr("Deshacer")
                    icon: "undo"
                    filled: true
                    enabled: !TunaState.undoing
                    onClicked: {
                        TunaState.revert();
                        TunaAsk.undo = 0;
                    }
                }

                Button {
                    text: I18n.tr("Seguir conversando")
                    icon: "forum"
                    onClicked: {
                        LauncherState.hide();
                        Quickshell.execDetached(Config.tunaChat);
                    }
                }

                Button {
                    text: I18n.tr("Cerrar")
                    onClicked: TunaAsk.dismiss()
                }
            }
        }
    }
}
