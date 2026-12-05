import QtQuick
import qs.theme
import qs.config
import qs.common
import qs.bar

// Barra → General: dónde va, cómo se ve y si se esconde.
Page {
    id: root

    title: "Barra"
    subtitle: "Dónde va y cómo se ve"

    SettingsRow {
        icon: "vertical_align_top"
        title: "Posición"
        description: "Arriba o abajo de la pantalla"

        Segmented {
            options: [
                {
                    id: "top",
                    label: "Arriba"
                },
                {
                    id: "bottom",
                    label: "Abajo"
                }
            ]
            current: BarCatalog.position
            onPicked: id => Config.setBar("position", id)
        }
    }

    SettingsRow {
        icon: "rounded_corner"
        title: "Estilo"
        description: BarCatalog.style === "solid" ? "Un fondo de lado a lado, con los módulos encima" : "Cada grupo de módulos en su píldora, sobre el fondo de pantalla"

        Segmented {
            options: [
                {
                    id: "pills",
                    label: "Píldoras"
                },
                {
                    id: "solid",
                    label: "Barra entera"
                }
            ]
            current: BarCatalog.style
            onPicked: id => Config.setBar("style", id)
        }
    }

    SettingsRow {
        icon: "visibility_off"
        title: "Ocultar sola"
        description: "Aparece al llevar el mouse al borde de la pantalla; las ventanas usan todo el alto"

        Switch {
            checked: BarCatalog.autohide
            onToggled: checked => Config.setBar("autohide", checked)
        }
    }

    SettingsRow {
        icon: "widgets"
        title: "Módulos"
        description: "Qué se ve en la barra, en qué orden y con qué opciones"

        Button {
            text: "Elegir módulos"
            icon: "arrow_forward"
            onClicked: PanelState.select("barmodules")
        }
    }
}
