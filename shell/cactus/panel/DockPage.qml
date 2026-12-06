import QtQuick
import qs.theme
import qs.config
import qs.common

// Dock y animaciones: cómo se muestra el dock y las transiciones de la shell.
Page {
    id: root

    title: I18n.tr("Dock y animaciones")
    subtitle: I18n.tr("Cómo se muestra el dock y las transiciones de la shell")

    SettingsRow {
        icon: "dock_to_bottom"
        title: I18n.tr("Mostrar el dock")
        description: {
            switch (Config.dockMode) {
            case "auto":
                return I18n.tr("Aparece al llevar el mouse al borde de abajo y se va solo. Las ventanas usan todo el alto.");
            case "hidden":
                return I18n.tr("No se muestra. Las apps se abren con el launcher (Mod+Espacio).");
            default:
                return I18n.tr("Siempre a la vista, con su lugar reservado abajo.");
            }
        }

        Segmented {
            options: [
                {
                    id: "always",
                    label: I18n.tr("Siempre")
                },
                {
                    id: "auto",
                    label: I18n.tr("Automático")
                },
                {
                    id: "hidden",
                    label: I18n.tr("Oculto")
                }
            ]
            current: Config.dockMode
            onPicked: id => Config.setDockMode(id)
        }
    }

    SettingsRow {
        opacity: Config.dockMode === "hidden" ? 0.5 : 1
        icon: "apps"
        title: I18n.tr("Tamaño de los íconos")
        description: I18n.tr("Qué tan grandes se ven las apps en el dock")

        Segmented {
            enabled: Config.dockMode !== "hidden"
            options: [
                {
                    id: "small",
                    label: I18n.tr("Chico")
                },
                {
                    id: "medium",
                    label: I18n.tr("Mediano")
                },
                {
                    id: "large",
                    label: I18n.tr("Grande")
                }
            ]
            current: Config.dockSize
            onPicked: id => Config.setDockSize(id)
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
            text: I18n.tr("Mod+D muestra u oculta el dock en cualquier momento.")
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 20 : 13
        }
    }
}
