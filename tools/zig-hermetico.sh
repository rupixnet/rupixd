#!/bin/sh
# zig-hermetico.sh (Rupix, 29-dic-2026): el compilador de C FIJO de Rupix para Linux.
#
# Por que: go-secp256k1 y go-muhash son C. Con el gcc/glibc del sistema, el binario cambia cuando
# el sistema se actualiza solo (v0.7.2: 4/4 DIFIERE porque el seed actualizo libc6, gcc-13 y
# binutils entre el 10 y el 16 de diciembre; el runner de GitHub no habia cambiado). "Ubuntu 24.04
# + gcc 13.x" no es un sistema fijo. zig 0.13.0 si lo es: el mismo tarball, verificado por sha256,
# en GitHub y en cualquier maquina, apuntando a musl estatico. Mismo codigo -> mismos bytes.
#
# Uso: ZIG=$(sh tools/zig-hermetico.sh) && CC="$ZIG cc -target x86_64-linux-musl" go build ...
# Se instala en $RUPIX_ZIG_DIR (default ~/.cache/rupix-zig), nunca en el sistema. Imprime la ruta.
set -eu
ZIG_VERSION="0.13.0"
ZIG_TAR="zig-linux-x86_64-${ZIG_VERSION}.tar.xz"
ZIG_URL="https://ziglang.org/download/${ZIG_VERSION}/${ZIG_TAR}"
# sha256 oficial del tarball (fijado el 29-dic-2026 desde la descarga verificada en el seed).
ZIG_SHA256="d45312e61ebcc48032b77bc4cf7fd6915c11fa16e4aad116b66c9468211230ea"
DIR="${RUPIX_ZIG_DIR:-$HOME/.cache/rupix-zig}"
BIN="$DIR/zig-linux-x86_64-${ZIG_VERSION}/zig"
if [ ! -x "$BIN" ]; then
  mkdir -p "$DIR"; cd "$DIR"
  [ -f "$ZIG_TAR" ] || curl -sSL -o "$ZIG_TAR" "$ZIG_URL"
  echo "$ZIG_SHA256  $ZIG_TAR" | sha256sum -c - >&2
  tar xf "$ZIG_TAR"
fi
GOT=$("$BIN" version)
[ "$GOT" = "$ZIG_VERSION" ] || { echo "zig $GOT, esperaba $ZIG_VERSION" >&2; exit 2; }
echo "$BIN"
