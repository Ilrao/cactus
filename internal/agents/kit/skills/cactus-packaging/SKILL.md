---
name: cactus-packaging
description: Escribir, revisar o actualizar PKGBUILD y paquetes de AUR en cactus, compilar con makepkg sin root y agregar paquetes propios al catálogo de cactus. Usala para empaquetar software o investigar un paquete de AUR antes de instalarlo.
---

# Paquetes en Arch y cactus

## Antes de instalar algo de AUR

1. Leé el PKGBUILD (`paru -G <paquete>` o la página de AUR): de dónde baja el
   código, si verifica sumas (`sha256sums` y no `SKIP` en archivos fijos), qué
   corre en `prepare/build/package` y si toca algo fuera de `$pkgdir`.
2. Fijate si depende de X11 (`libx11`, `xorg-*`, `xwayland`): en cactus no va.
3. Preferí el paquete de los repos oficiales si existe.

## Compilar

- Siempre como usuario: `makepkg -si` pide root solo para instalar; en cactus,
  `makepkg -s --noconfirm` y después `pkexec pacman -U --noconfirm *.pkg.tar.zst`.
- Con paru/yay: `--sudo pkexec`.
- `base-devel` ya está instalado.

## PKGBUILD propio de cactus

- Van en `packaging/<nombre>/PKGBUILD` del repo y se embeben en el binario.
- En el catálogo (`internal/catalog`) con `local("<nombre>")`. Si reemplaza a
  otro paquete, `Package{…, Replaces: []string{"viejo"}}`.
- Binarios oficiales con `sha256sums` reales; dependencias solo de Wayland.
- Revisá con `namcap PKGBUILD` y `namcap *.pkg.tar.zst` si está instalado.
