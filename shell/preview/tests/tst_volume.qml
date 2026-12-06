// El panel de sonido del notch: lista las salidas y las entradas, marca la
// que está en uso y al tocar otra la pasa a usar. Lo corre
// shell/preview/test.sh.
import QtQuick
import QtTest
import Quickshell.Services.Pipewire
import qs.notch
import qs.theme

Item {
    id: top
    width: 500
    height: 700

    Rectangle {
        anchors.fill: parent
        color: Theme.notch
    }

    VolumePanel {
        id: panel
        x: 20
        y: 20
        width: 340
    }

    TestCase {
        name: "Volumen"
        when: windowShown

        function init() {
            failOnWarning(/TypeError|ReferenceError/);
            Pipewire.defaultAudioSink = Pipewire.speakers;
            Pipewire.defaultAudioSource = Pipewire.mic;
            wait(50);
        }

        function rows(item, out) {
            out = out ?? [];
            if (item.highlighted !== undefined && item.label !== undefined && item.visible)
                out.push(item);
            for (let k = 0; k < item.children.length; k++)
                rows(item.children[k], out);
            return out;
        }

        function row(label) {
            return rows(panel).find(r => r.label === label) ?? null;
        }

        function test_lists_outputs_and_inputs() {
            const labels = rows(panel).map(r => r.label);
            compare(labels.join(" | "), "Navi 48 HDMI/DP Audio Controller Digital Stereo (HDMI) | Auriculares Bluetooth | Micrófono interno | Yeti Stereo Microphone");
            verify(row("Navi 48 HDMI/DP Audio Controller Digital Stereo (HDMI)").highlighted, "la salida en uso va resaltada");
            verify(row("Micrófono interno").highlighted, "la entrada en uso va resaltada");
            verify(!row("Auriculares Bluetooth").highlighted);
            compare(row("Navi 48 HDMI/DP Audio Controller Digital Stereo (HDMI)").icon, "tv");
            compare(row("Auriculares Bluetooth").icon, "headphones");
        }

        function test_click_switches_output() {
            const r = row("Auriculares Bluetooth");
            mouseClick(r);
            wait(50);
            compare(Pipewire.defaultAudioSink.name, "bluez_output.headset");
            verify(row("Auriculares Bluetooth").highlighted, "ahora la de Bluetooth está en uso");
            verify(!row("Navi 48 HDMI/DP Audio Controller Digital Stereo (HDMI)").highlighted);
        }

        function test_click_switches_input() {
            mouseClick(row("Yeti Stereo Microphone"));
            wait(50);
            compare(Pipewire.defaultAudioSource.name, "alsa_input.usb-Blue_Yeti-00.analog-stereo");
            verify(row("Yeti Stereo Microphone").highlighted);
            verify(!row("Micrófono interno").highlighted);
        }
    }
}
