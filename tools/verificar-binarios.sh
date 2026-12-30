#!/bin/sh
# verificar-binarios.sh — comprueba que los binarios publicados en una release son
# exactamente los que produce el codigo: compila el tag con los mismos flags que el CI
# (Go 1.26.6 + zig 0.13.0 hacia musl estatico, Linux) y compara SHA256 binario por binario. No confia en GitHub ni en nadie.
# Uso: sh tools/verificar-binarios.sh v0.6.1
set -e
V="${1:?uso: verificar-binarios.sh vX.Y.Z}"
AQUI=$(cd "$(dirname "$0")" && pwd)
D=$(mktemp -d); cd "$D"
GO_CI="go1.26.6"
GO_LOCAL=$(go version | awk '{print $3}')
if [ "$GO_LOCAL" != "$GO_CI" ]; then
  echo "ALTO: tienes $GO_LOCAL y el CI compila con $GO_CI. Con otra version los bytes cambian aunque el codigo sea el mismo,"
  echo "      y el resultado no diria nada. Instala $GO_CI (go install golang.org/dl/$GO_CI@latest && $GO_CI download) y corre con el."
  exit 2
fi
echo "== Go: $GO_LOCAL (misma version que el CI)"
# Rupix (29-dic-2026): el compilador de C es zig 0.13.0 (tools/zig-hermetico.sh, sha256 fijo), hacia
# musl estatico. Asi el resultado no depende del gcc/glibc de esta maquina ni de la del CI: "Ubuntu
# 24.04 + gcc 13.x" dejo de ser el sistema declarado cuando la v0.7.2 dio 4/4 DIFIERE porque el seed
# se actualizo solo. Si zig no esta, el script lo baja a ~/.cache/rupix-zig y lo verifica.
# v0.7.3 (29-dic): DIFIERE otra vez: zig graba las rutas de su libc (musl) como informacion de
# depuracion y dependen de donde este instalado. Desde v0.7.4 el enlazador la quita (-Wl,-s); el
# resultado ya no depende de la ruta de zig (probado: dos rutas y dos caches, mismo hash).
ZIG=$(sh "$AQUI/zig-hermetico.sh") || { echo "ALTO: no se pudo preparar zig 0.13.0 (ver mensaje arriba)."; exit 2; }
echo "== C: zig $($ZIG version) -> x86_64-linux-musl (hermetico; mismo tarball que el CI)"
export CC="$ZIG cc -target x86_64-linux-musl" CGO_ENABLED=1 GOOS=linux GOARCH=amd64
curl -sL -o linux.zip "https://github.com/rupixnet/rupixd/releases/download/$V/rupix-$V-linux.zip"
curl -sL -o linux.zip.sha256 "https://github.com/rupixnet/rupixd/releases/download/$V/rupix-$V-linux.zip.sha256"
sed "s/rupix-$V-linux.zip/linux.zip/" linux.zip.sha256 | sha256sum -c
python3 -m zipfile -e linux.zip ci
git clone -q --depth 1 --branch "$V" https://github.com/rupixnet/rupixd src
cd src
go build -trimpath -buildvcs=false -ldflags="-s -w -buildid= -extldflags '-static -Wl,-s'" -tags netgo,osusergo -o ../local/ .
go build -trimpath -buildvcs=false -ldflags="-s -w -buildid= -extldflags '-static -Wl,-s'" -tags netgo,osusergo -o ../local/ ./cmd/rupixctl ./cmd/rupixwallet ./cmd/rupixminer
cd ..
ok=1
# v0.7.4 (29-dic): los bytes eran los del codigo, pero el codigo decia 0.7.3. El numero tambien se verifica.
VB="$(./ci/rupixd --version 2>/dev/null | tr -d '\r')"
case "$VB" in *"version ${V#v}"*) echo "IGUAL    version  $VB" ;; *) echo "DIFIERE  version  binario='$VB' etiqueta=$V"; ok=0 ;; esac
for f in rupixd rupixctl rupixwallet rupixminer; do
  a=$(sha256sum "ci/$f" | cut -d' ' -f1); b=$(sha256sum "local/$f" | cut -d' ' -f1)
  if [ "$a" = "$b" ]; then echo "IGUAL    $f  $a"; else echo "DIFIERE  $f  ci=$a  local=$b"; ok=0; fi
done
[ "$ok" = 1 ] && echo "OK: los binarios de $V son exactamente lo que produce el codigo." || { echo "ALERTA: los binarios publicados NO salen del codigo."; exit 1; }
