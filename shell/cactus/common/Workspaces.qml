pragma Singleton

import QtQuick
import Quickshell
import Quickshell.WindowManager

// Los escritorios de una pantalla, en orden. Ordena por todas las
// coordenadas: Niri las manda como [0, n] (el primer número es igual para
// todos y el orden está en el segundo) y la lista llega desordenada.
Singleton {
    function of(screen) {
        const projection = WindowManager.screenProjection(screen);
        if (!projection)
            return [];
        return projection.windowsets.filter(w => w.shouldDisplay).sort(order);
    }

    function order(a, b) {
        const ca = a.coordinates ?? [], cb = b.coordinates ?? [];
        for (let i = 0; i < Math.max(ca.length, cb.length); i++) {
            const d = (ca[i] ?? 0) - (cb[i] ?? 0);
            if (d !== 0)
                return d;
        }
        return String(a.name ?? "").localeCompare(String(b.name ?? ""), undefined, {
            numeric: true
        });
    }
}
