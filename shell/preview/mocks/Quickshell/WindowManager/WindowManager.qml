pragma Singleton
import QtQml
// Simulación: 4 escritorios, el segundo activo. activate() cambia el activo
// (para probar los efectos al cambiar de escritorio). Como Niri: las
// coordenadas son [0, n] y la lista llega desordenada.
QtObject {
    id: wm
    property int active: 1
    function screenProjection(screen) {
        const sets = [];
        for (const i of [2, 3, 0, 1]) {
            const n = i;
            sets.push({ name: String(n + 1), active: n === wm.active, urgent: false, shouldDisplay: true, canActivate: true, coordinates: [0, n], activate: function () { wm.active = n; } });
        }
        return { windowsets: sets };
    }
}
