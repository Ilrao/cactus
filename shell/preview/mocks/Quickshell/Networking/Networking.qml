pragma Singleton
import QtQml
// Simulación: Wi-Fi conectado a "Casa" y un cable sin enchufar.
QtObject {
    property bool wifiEnabled: true
    property int connectivity: 4
    property int backend: 1
    property Dev wifi: Dev {
        type: 1
        name: "wlan0"
        connected: true
        networks: ({ values: [casa, casa5, cafe, depto] })
    }
    property Dev cable: Dev { type: 2; name: "enp3s0" }
    property Net casa: Net { name: "Casa"; signalStrength: 0.82; security: 5; connected: true; known: true }
    property Net casa5: Net { name: "Casa-5G"; signalStrength: 0.64; security: 5; known: true }
    property Net cafe: Net { name: "Café Libre"; signalStrength: 0.48; security: 10 }
    property Net depto: Net { name: "Departamento 4B"; signalStrength: 0.3; security: 5 }
    property var devices: ({ values: [wifi, cable] })
}
