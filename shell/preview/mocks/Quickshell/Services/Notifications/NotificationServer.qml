import QtQml
import Quickshell

// Simulación: si la escena lo pide (CACTUS_PREVIEW_NOTIFS=1), llegan cuatro
// notificaciones de ejemplo.
QtObject {
    property bool actionsSupported
    property bool imageSupported
    property bool persistenceSupported
    property bool keepOnReload
    property var trackedNotifications: ({ values: [] })
    signal notification(var notification)

    function make(id, app, icon, summary, body, urgency, actions) {
        return {
            id: id, appName: app, appIcon: icon, image: "", summary: summary, body: body,
            urgency: urgency, expireTimeout: -1, tracked: false, dismiss: function () {},
            actions: actions.map(a => ({ identifier: a[0], text: a[1], invoke: function () {} }))
        };
    }

    Component.onCompleted: {
        if (Quickshell.env("CACTUS_PREVIEW_NOTIFS") !== "1")
            return;
        const list = [
            make(1, "Spotify", "spotify", "Ahora suena", "Soda Stereo, De música ligera", 0, []),
            make(2, "Firefox", "zen", "Descarga completa", "informe-anual.pdf (2,4 MB)", 1, [["open", "Abrir"], ["folder", "Ver carpeta"]]),
            make(3, "Tuna", "", "Listo", "Ya te abrí Android Studio y te dejé el proyecto en el escritorio 2.", 1, [["default", ""]]),
            make(4, "Energía", "", "Batería baja", "Queda 8 %. Enchufá el cargador.", 2, [])
        ];
        trackedNotifications = { values: list };
        for (const n of list)
            notification(n);
    }
}
