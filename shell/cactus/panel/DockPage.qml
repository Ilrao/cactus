import QtQuick
import qs.theme
import qs.config
import qs.common

// Dock y animaciones: cómo se muestra el dock y las transiciones de la shell.
Page {
    id: root

    title: "Dock y animaciones"
    subtitle: "Cómo se muestra el dock y las transiciones de la shell"

    SettingsRow {
        icon: "dock_to_bottom"
        title: "Mostrar el dock"
        description: {
            switch (Config.dockMode) {
            case "auto":
                return "Aparece al llevar el mouse al borde de abajo y se va solo. Las ventanas usan todo el alto.";
            case "hidden":
                return "No se muestra. Las apps se abren con el launcher (Mod+Espacio).";
            default:
                return "Siempre a la vista, con su lugar reservado abajo.";
            }
        }

        Segmented {
            options: [
                {
                    id: "always",
                    label: "Siempre"
                },
                {
                    id: "auto",
                    label: "Automático"
                },
                {
                    id: "hidden",
                    label: "Oculto"
                }
            ]
            current: Config.dockMode
            onPicked: id => Config.setDockMode(id)
        }
    }

    SettingsRow {
        opacity: Config.dockMode === "hidden" ? 0.5 : 1
        icon: "apps"
        title: "Tamaño de los íconos"
        description: "Qué tan grandes se ven las apps en el dock"

        Segmented {
            enabled: Config.dockMode !== "hidden"
            options: [
                {
                    id: "small",
                    label: "Chico"
                },
                {
                    id: "medium",
                    label: "Mediano"
                },
                {
                    id: "large",
                    label: "Grande"
                }
            ]
            current: Config.dockSize
            onPicked: id => Config.setDockSize(id)
        }
    }

    SettingsRow {
        icon: "animation"
        title: "Animaciones"
        description: Theme.pixel ? "Transiciones por cuadros al abrir y cerrar Ajustes, el launcher, las notificaciones y el dock" : "Transiciones con rebote al abrir y cerrar Ajustes, el launcher, las notificaciones y el dock"

        Switch {
            checked: Config.animations
            onToggled: checked => Config.setAnimations(checked)
        }
    }

    Row {
        spacing: 8

        Icon {
            anchors.verticalCenter: parent.verticalCenter
            name: "keyboard"
            size: 18
            color: Theme.c.textDim
        }

        Text {
            anchors.verticalCenter: parent.verticalCenter
            text: "Mod+D muestra u oculta el dock en cualquier momento."
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 13
        }
    }
}
