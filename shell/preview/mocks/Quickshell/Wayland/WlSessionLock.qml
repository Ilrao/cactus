import QtQml
// Simulación: sin compositor no hay bloqueo; la vista previa dibuja LockScreen directo.
QtObject {
    property bool locked
    property bool secure: locked
    property Component surface
}
