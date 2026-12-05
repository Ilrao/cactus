pragma Singleton
import QtQml
// Simulación: auriculares conectados, un teclado vinculado y un parlante cerca.
QtObject {
    property Dev auris: Dev { name: "Auriculares inalámbricos"; icon: "audio-headset"; paired: true; connected: true; battery: 0.7 }
    property Dev teclado: Dev { name: "Teclado mecánico"; icon: "input-keyboard"; paired: true }
    property Dev parlante: Dev { name: "Parlante portátil"; icon: "audio-card"; address: "F0:13:C3:5B:22:91" }
    property var defaultAdapter: ({ enabled: true, discovering: true, devices: { values: [auris, teclado, parlante] } })
}
