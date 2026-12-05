#!/usr/bin/env bash
# Máquina virtual para probar cactus: QEMU con KVM, UEFI y aceleración 3D
# (virgl), que Niri necesita para andar fluido.
#
# Uso: scripts/cactus-vm.sh <comando>
#   iso          Arranca el ISO de Arch para la instalación limpia (lo baja
#                la primera vez y verifica su suma SHA-256)
#   run          Arranca el disco ya instalado
#   key <teclas> Manda teclas a la VM, por ejemplo: key ctrl-alt-f2
#   save <nombre>     Guarda el estado del disco (con la VM apagada)
#   restore <nombre>  Vuelve el disco a un estado guardado
#   saves        Lista los estados guardados
#   reset        Borra el disco y la memoria UEFI para empezar de cero
#
# Variables: CACTUS_VM_DIR (~/.cache/cactus-vm), CACTUS_VM_RAM (6G),
# CACTUS_VM_CPUS (4), CACTUS_VM_DISK (40G), CACTUS_VM_GL (1: con 3D;
# 0: sin 3D, más lento pero anda en más máquinas), CACTUS_VM_AUDIO
# (pa, pipewire o none).
#
# Necesita: qemu (en Arch: qemu-desktop), edk2-ovmf y curl. La VM tiene SSH
# en el puerto 2222 de tu máquina si lo prendés adentro.
set -euo pipefail

dir=${CACTUS_VM_DIR:-$HOME/.cache/cactus-vm}
ram=${CACTUS_VM_RAM:-6G}
cpus=${CACTUS_VM_CPUS:-4}
size=${CACTUS_VM_DISK:-40G}
gl=${CACTUS_VM_GL:-1}
audio=${CACTUS_VM_AUDIO:-pa}
mirror=https://geo.mirror.pkgbuild.com/iso/latest
iso=$dir/archlinux-x86_64.iso
disk=$dir/disk.qcow2
vars=$dir/OVMF_VARS.fd
monitor=$dir/monitor.sock

die() { printf 'cactus-vm: %s\n' "$*" >&2; exit 1; }

# Firmware UEFI: está en lugares distintos según la distro.
find_ovmf() {
  local pairs=(
    /usr/share/edk2/x64/OVMF_CODE.4m.fd:/usr/share/edk2/x64/OVMF_VARS.4m.fd
    /usr/share/OVMF/OVMF_CODE_4M.fd:/usr/share/OVMF/OVMF_VARS_4M.fd
    /usr/share/edk2/ovmf/OVMF_CODE.fd:/usr/share/edk2/ovmf/OVMF_VARS.fd
    /usr/share/OVMF/OVMF_CODE.fd:/usr/share/OVMF/OVMF_VARS.fd
    /usr/share/qemu/edk2-x86_64-code.fd:/usr/share/qemu/edk2-i386-vars.fd
  )
  for p in "${pairs[@]}"; do
    if [[ -r ${p%%:*} && -r ${p#*:} ]]; then
      printf '%s\n' "$p"
      return
    fi
  done
  die "no se encontró el firmware UEFI (en Arch: edk2-ovmf; en Debian/Ubuntu: ovmf)"
}

prepare() {
  command -v qemu-system-x86_64 >/dev/null || die "falta QEMU (en Arch: qemu-desktop; en Debian/Ubuntu: qemu-system-x86)"
  [[ -w /dev/kvm ]] || die "no hay KVM: activá la virtualización en el BIOS y sumá tu usuario al grupo kvm"
  mkdir -p "$dir"
  local ovmf
  ovmf=$(find_ovmf)
  code=${ovmf%%:*}
  [[ -f $vars ]] || cp "${ovmf#*:}" "$vars"
  [[ -f $disk ]] || qemu-img create -f qcow2 "$disk" "$size" >/dev/null
}

download_iso() {
  [[ -f $iso ]] && return
  echo "Bajando el ISO de Arch…"
  curl -fL --progress-bar -o "$iso.part" "$mirror/archlinux-x86_64.iso"
  curl -fsSL -o "$dir/sha256sums.txt" "$mirror/sha256sums.txt"
  local want got
  want=$(awk '$2 == "archlinux-x86_64.iso" {print $1}' "$dir/sha256sums.txt")
  got=$(sha256sum "$iso.part" | awk '{print $1}')
  [[ -n $want && $want == "$got" ]] || { rm -f "$iso.part"; die "la suma SHA-256 del ISO no coincide"; }
  mv "$iso.part" "$iso"
}

start() {
  local args=(
    -name cactus -enable-kvm -machine q35 -cpu host -smp "$cpus" -m "$ram"
    -drive "if=pflash,format=raw,readonly=on,file=$code"
    -drive "if=pflash,format=raw,file=$vars"
    -drive "file=$disk,if=virtio,format=qcow2"
    -nic user,model=virtio-net-pci,hostfwd=tcp:127.0.0.1:2222-:22
    -device qemu-xhci -device usb-tablet
    -monitor "unix:$monitor,server,nowait"
  )
  if [[ $gl == 1 ]]; then
    args+=(-device virtio-vga-gl -display gtk,gl=on)
  else
    args+=(-device virtio-vga -display gtk)
  fi
  if [[ $audio != none ]]; then
    args+=(-audiodev "$audio,id=snd" -device ich9-intel-hda -device hda-duplex,audiodev=snd)
  fi
  exec qemu-system-x86_64 "${args[@]}" "$@"
}

case "${1:-}" in
  iso)
    prepare
    download_iso
    start -drive "file=$iso,media=cdrom,readonly=on" -boot once=d
    ;;
  run)
    prepare
    start
    ;;
  key)
    [[ -S $monitor ]] || die "la VM no está corriendo"
    [[ -n ${2:-} ]] || die "uso: scripts/cactus-vm.sh key ctrl-alt-f2"
    python3 -c 'import socket,sys; s=socket.socket(socket.AF_UNIX); s.connect(sys.argv[1]); s.sendall(("sendkey "+sys.argv[2]+"\n").encode())' "$monitor" "$2"
    ;;
  save | restore)
    [[ -n ${2:-} ]] || die "uso: scripts/cactus-vm.sh $1 <nombre>"
    [[ -f $disk ]] || die "todavía no hay disco"
    [[ ! -S $monitor ]] || ! python3 -c 'import socket,sys; socket.socket(socket.AF_UNIX).connect(sys.argv[1])' "$monitor" 2>/dev/null || die "apagá la VM primero"
    if [[ $1 == save ]]; then
      qemu-img snapshot -c "$2" "$disk" && echo "Guardado: $2"
    else
      qemu-img snapshot -a "$2" "$disk" && echo "Disco como en: $2"
    fi
    ;;
  saves)
    [[ -f $disk ]] || die "todavía no hay disco"
    qemu-img snapshot -l "$disk"
    ;;
  reset)
    rm -f "$disk" "$vars"
    echo "Listo: la próxima vez arranca de cero (el ISO se conserva)."
    ;;
  *)
    sed -n '2,21p' "$0" | sed 's/^# \{0,1\}//'
    exit 2
    ;;
esac
