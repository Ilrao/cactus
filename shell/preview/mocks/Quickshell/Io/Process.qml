import QtQml
// Simulación: en vez de ejecutar el comando, devuelve una respuesta guardada
// (shell/preview/data/packages.json, una búsqueda real en AUR).
QtObject {
    property var command
    property bool running
    property QtObject stdout
    onRunningChanged: if (running) {
        const x = new XMLHttpRequest();
        x.open("GET", "file://@DATA@/packages.json", false);
        x.send();
        stdout.text = x.responseText;
        stdout.streamFinished();
        running = false;
    }
}
