pragma Singleton
import QtQml
QtObject {
    property bool onBattery: true
    property var displayDevice: ({ isLaptopBattery: true, percentage: 0.82, state: 2, timeToEmpty: 15720, timeToFull: 0, healthSupported: true, healthPercentage: 91 })
}
