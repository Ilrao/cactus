pragma Singleton
import QtQml
// Simulación: parlantes de la notebook (en uso), auriculares por Bluetooth
// y el micrófono interno.
QtObject {
    id: root
    readonly property var speakers: ({ name: "alsa_output.pci.analog-stereo", description: "Navi 48 HDMI/DP Audio Controller Digital Stereo (HDMI)", nickname: "", isSink: true, isStream: false, audio: { volume: 0.42, muted: false } })
    readonly property var headphones: ({ name: "bluez_output.headset", description: "Auriculares Bluetooth", nickname: "", isSink: true, isStream: false, audio: { volume: 0.6, muted: false } })
    readonly property var mic: ({ name: "alsa_input.pci.analog-stereo", description: "Micrófono interno", nickname: "", isSink: false, isStream: false, audio: { volume: 0.75, muted: false } })
    property var defaultAudioSink: speakers
    property var defaultAudioSource: mic
    property var preferredDefaultAudioSink
    property var preferredDefaultAudioSource
    property var nodes: ({ values: [speakers, headphones, mic] })
}
