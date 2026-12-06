pragma Singleton
import QtQml
// Simulación: 4 escritorios, el segundo activo. activate() cambia el activo
// (para probar los efectos al cambiar de escritorio).
QtObject {
    id: wm
    property int active: 1
    function screenProjection(screen) {
        const sets = [];
        for (let i = 0; i < 4; i++) {
            const n = i;
            sets.push({ active: n === wm.active, urgent: false, shouldDisplay: true, canActivate: true, coordinates: [n], activate: function () { wm.active = n; } });
        }
        return { windowsets: sets };
    }
}
