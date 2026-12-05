pragma Singleton
import QtQml
// Simulación: 4 escritorios, el segundo activo.
QtObject {
    function screenProjection(screen) {
        const sets = [];
        for (let i = 0; i < 4; i++)
            sets.push({ active: i === 1, urgent: false, shouldDisplay: true, canActivate: true, coordinates: [i], activate: function () {} });
        return { windowsets: sets };
    }
}
