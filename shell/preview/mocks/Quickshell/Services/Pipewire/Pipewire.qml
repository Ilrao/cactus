pragma Singleton
import QtQml
// Simulación: parlantes de la notebook (en uso), auriculares por Bluetooth,
// el micrófono interno (en uso), uno USB y el monitor de la salida (que no
// es un micrófono). Elegir uno lo pasa a usar, como en PipeWire.
QtObject {
    id: root
    readonly property var speakers: ({ name: "alsa_output.pci.analog-stereo", description: "Navi 48 HDMI/DP Audio Controller Digital Stereo (HDMI)", nickname: "", isSink: true, isStream: false, audio: { volume: 0.42, muted: false } })
    readonly property var headphones: ({ name: "bluez_output.headset", description: "Auriculares Bluetooth", nickname: "", isSink: true, isStream: false, audio: { volume: 0.6, muted: false } })
    readonly property var mic: ({ name: "alsa_input.pci.analog-stereo", description: "Micrófono interno", nickname: "", isSink: false, isStream: false, audio: { volume: 0.75, muted: false } })
    readonly property var usbMic: ({ name: "alsa_input.usb-Blue_Yeti-00.analog-stereo", description: "Yeti Stereo Microphone", nickname: "", isSink: false, isStream: false, audio: { volume: 0.5, muted: false } })
    readonly property var monitor: ({ name: "alsa_output.pci.analog-stereo.monitor", description: "Monitor of Navi 48", nickname: "", isSink: false, isStream: false, audio: { volume: 1, muted: false } })
    property var defaultAudioSink: speakers
    property var defaultAudioSource: mic
    property var preferredDefaultAudioSink
    property var preferredDefaultAudioSource
    onPreferredDefaultAudioSinkChanged: if (preferredDefaultAudioSink) defaultAudioSink = preferredDefaultAudioSink
    onPreferredDefaultAudioSourceChanged: if (preferredDefaultAudioSource) defaultAudioSource = preferredDefaultAudioSource
    property var nodes: ({ values: [speakers, headphones, mic, usbMic, monitor] })
}
