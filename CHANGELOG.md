# Changelog — Rupix

Historial honesto de cambios. Todo verificable contra los commits del repositorio.

Formato: [versión] - fecha - descripción técnica

---

## [v0.7.5] — 30-dic-2026 (UTC) — El número correcto, y el CI que no publica un binario que miente su versión

**Sin cambio de consenso.** Mismo código que v0.7.4 salvo el número de versión y dos candados.

- **Qué pasó con v0.7.4**: sus binarios son reproducibles (4/4 IGUAL, el primer Linux hermético de Rupix) y el seed los corre, pero el código decía `0.7.3`: al preparar la versión se cambió todo menos `version/version.go`. El nodo se anunciaba como 0.7.3 y `rupixwallet verificar` daba FALLO al comparar contra la release 0.7.3. No es un problema de seguridad; es un número equivocado, y una etiqueta publicada no se reescribe.
- **Candado 1 (CI)**: antes de subir los zips, el CI ejecuta `rupixd --version` y exige que diga la versión de la etiqueta; si no, no publica nada (en Linux, Windows y Mac).
- **Candado 2 (verificador)**: `tools/verificar-binarios.sh` compara también el número de versión del binario publicado con la etiqueta (quinta línea `IGUAL`/`DIFIERE`).

## [v0.7.4] — 30-dic-2026 (UTC) — Binarios sin rutas de nadie (el binario dice 0.7.3: usa v0.7.5)

**Sin cambio de consenso.** Binarios reproducibles (4/4 IGUAL) y correctos, pero reportan `0.7.3` (ver v0.7.5). Es la primera versión cuyo binario de Linux ni depende del sistema de nadie ni lleva dentro la ruta de nadie.

- **Lo que faltaba tras el zig**: la v0.7.3 volvió a dar 4/4 DIFIERE. Diagnóstico con `cmp` y `strings`: el código era idéntico; lo distinto eran 1.6 MB de **información de depuración** en la que zig graba las rutas de los fuentes de su propia libc (`.cache/rupix-zig/…/musl/src/env/getenv.c`…), que cambian según dónde esté instalado zig (`/home/runner` en el CI, `/root` en el seed). `-s -w` de Go solo quita lo de Go. Desde esta versión el enlazador quita también lo de C (`-extldflags '-static -Wl,-s'`), en el CI y en `tools/verificar-binarios.sh`. Prueba antes de publicar (seed, 29-dic): dos compilaciones con zig en **dos rutas y dos cachés distintas**, mismo hash en `rupixd` y `rupixctl`; binario `statically linked, stripped`; 0 rutas de musl dentro.
- Trae todo lo de v0.7.2 y v0.7.3 (checkpoint #5, aviso de caducidad en arranque, zig hermético, paso 1 post-cuántico, guardia del nombre de ejemplo).

## [v0.7.3] — 29-dic-2026 (UTC) — «NO USAR»: Compilación hermética (zig)

**Sin cambio de consenso.** Etiqueta marcada «no usar»: sus binarios dieron **4/4 DIFIERE** (causa y arreglo en v0.7.4: rutas de la libc de zig grabadas como depuración). El CI con zig funcionó (6 archivos); la cadena se detuvo antes de tocar el seed. Lo que esta entrada describe salió instalable en v0.7.4.

- **Compilación hermética para Linux**: el compilador de C deja de ser el gcc/glibc del sistema y pasa a ser **zig 0.13.0** (`tools/zig-hermetico.sh`, tarball verificado por sha256 fijo) apuntando a musl estático. El mismo código da los mismos bytes en GitHub, en el seed y en cualquier máquina, hoy y dentro de un año. `tools/verificar-binarios.sh` usa el mismo zig; ya no exige gcc 13.x. Probado en el seed el 29-dic: dos compilaciones seguidas, hashes idénticos, binario estático que arranca y habla con el nodo.
- Trae todo lo de v0.7.2 (checkpoint #5, aviso de caducidad en arranque, paso 1 post-cuántico, guardia del nombre de ejemplo).

## [v0.7.2] — 23-dic-2026 (UTC) — «NO USAR»: Checkpoint #5, tras el segundo hueco

**Sin cambio de consenso.** Etiqueta marcada «no usar»: sus binarios dieron **4/4 DIFIERE** en la verificación de reproducibilidad. Causa (MEMORIA 9): el seed se había actualizado solo (libc6 10-dic, gcc-13 13-dic, binutils 16-dic) después de compilar la 0.7.1; el runner no cambió. «Ubuntu 24.04 + gcc 13.x» no era un sistema fijo. La cadena de release se detuvo antes de tocar el seed. Lo que esta entrada describe salió instalable en v0.7.3.

- **Checkpoint #5**: blue score 7,344,000 (DAA 7,345,747), `710dcd07…`, punto de poda del seed al DAA 7,609,884. La lista caduca ahora en el DAA **11,000,000**; la testnet #5 (enero) la reemplaza. Confirmación: solo el seed al publicar; externa pendiente (tabla en CHECKPOINTS.md).
- **El segundo hueco, contado tal cual** (CHECKPOINTS.md): la lista anterior caducó ~29-nov y el #5 salió el 23-dic. El aviso funcionó (log del nodo cada 6 h, vigilancia diaria); faltó actuar. El aviso del nodo se ve ahora en los primeros 15 s de cada arranque.
- Incluye el paso 1 del post-cuántico (paquete `pq`, inactivo en consenso) y la guardia del nombre de ejemplo, ya en `main`.

## [Sin publicar] — hacia v0.8.0 (testnet #5, post-cuántico, Día 0)

- **Post-cuántico, paso 1** (17-dic): paquete `domain/consensus/utils/pq` con SLH-DSA-SHA2-128s (NIST FIPS 205) vía CIRCL: `DeriveKey` determinista desde semilla de 64 bytes, `GenerateKey`, `Sign`, `Verify` (nunca panic ante entradas mal formadas); los tamaños exactos (clave 32 B, firma 7,856 B) se comprueban al arrancar. `TestSLHDSA`. Decisión en `CUANTICO.md` (ER, 12-dic). Siguientes pasos: versiones de script 16–20, direcciones `rupixq:`, wallet, especificación.
- **El ejemplo de la guía no es un nombre** (17-dic): `--uacomment=TuNombre` / `YourName` se descarta con aviso y el nodo sale sin nombre (el nodo #5 arrancó así el 30-nov y el mapa lo renombró). `QuitarNombresDeEjemplo` + test.

## [v0.7.1] — 8-dic-2026 (UTC) — El muro de nodos, el instalador que recuerda tu nombre

- **La IP del seed 1 como respaldo del DNS** en `TestnetParams.DNSSeeds` (23-nov): si `rupix.network` cayera, un nodo nuevo igual encuentra la red. El texto de la skill `rupix-reglas` queda en `tools/rupix-reglas.SKILL.md` para que cualquiera la copie.
- **«Cómo cambia Rupix»** (23-nov): `MAINNET.md` §3b, la regla para cambiar las reglas: un cambio de consenso solo entra por propuesta pública con el problema que resuelve + test + dos meses de aviso + confirmación de ≥ 2 nodos ajenos + versión reproducible; ninguna persona es excepción, con llaves o sin ellas.
- **Regla 12 bajada** (23-nov, ER): de «revisor con nombre obligatorio» a «revisión abierta: cada hallazgo publicado con su respuesta». Las 17 reglas quedan en una sola lista en `MAINNET.md` §0.

- **Muro de nodos** (15-nov; idea de JC, nodo #2): un chat donde solo hablan los nodos y que se borra solo. El nodo gana `--mensaje="texto"`: hasta 15 caracteres, solo letras (con acentos), números y espacios (sin enlaces ni símbolos; el nodo lo rechaza antes de salir); viaja en el saludo de la red como comentario `~texto`, igual que el nombre. El explorador lo publica en `/api/muro` y en un panel del mapa con estas reglas: solo nodos con ≥ 24 h de historia en el libro, un texto nuevo por hora, cada mensaje vive 24 h desde que se vio y desaparece (repetirlo no lo revive), sin moderador y sin archivo (solo memoria; nunca en `libro.json`). `TestValidarMensaje`, `TestMuro`, casos nuevos en `TestPartirUserAgent`.
- **El instalador recuerda el nombre** (15-nov): si ya había un servicio (Linux) o una tarea (Windows) con `--uacomment`, propone ese nombre por defecto; Enter lo conserva. Evita aparecer como nodo nuevo al reinstalar (le pasó al nodo #2 el 4-nov). `tools/instalar-nodo_test.sh`.

## [v0.7.0] — 14-nov-2026 (UTC) — Checkpoint #4, el nodo vigila sus plazos, wallet humana
- **Seguridad para el usuario en la wallet**: (1) `send` pide escribir los **últimos 4 caracteres de la dirección destino** leyéndolos del papel o del mensaje, no de la pantalla (defensa contra el malware que cambia el portapapeles); si no coinciden, no se envía nada y lo explica. `--yes` la salta bajo responsabilidad de quien lo pone. (2) **Aviso de respaldo** al crear la wallet (archivo + contraseña + frase en papel = tu dinero, con la ruta del archivo) y sección «Tu respaldo» en `verificar`. `TestCoincideFinal`. El QR de la dirección va en Rupix World (navegador), no en terminal.
- **Errores de la wallet en lenguaje llano**: una última capa (`humanizarError`) reconoce lo que una persona nueva ve de verdad (daemon apagado, wallet sincronizando, saldo insuficiente, dirección mal escrita o de otra red, contraseña equivocada, wallet sin crear, archivo ocupado por otro comando) y dice qué hacer, con el comando a copiar, ES/EN, dejando el error original debajo. Lo desconocido pasa tal cual: nunca inventa una causa. `TestHumanizarError`.
- Guías ES/EN: «Tu nombre en el mapa» al principio y la sección de `historial` (con lo que no puede mostrar).
- **El nodo ya no intenta conectarse a sí mismo.** El libro de direcciones descarta la dirección propia (`--externalip` o las escuchadas) aunque venga de una semilla DNS o de un peer; el seed 1, que es a la vez el seed DNS, llenaba el log con «connected to self» cada 30 s. `TestNoGuardaSuPropiaDireccion`.
- `DefaultUserAgent` dice `rupixd:` en vez del `kaspad:` heredado; el saludo pasa de `/kaspad:X/rupixd:X(Nombre)/` a `/rupixd:X/rupixd:X(Nombre)/`. Sin efecto en consenso; el explorador lee ambos.
- **`GetBlock` ya no dice «is invalid» de lo que no ha validado** (14-nov, heredado de kaspad): un encabezado conocido sin estado guardado (los puntos de poda históricos durante la IBD) caía en el valor por defecto de `BlockStatus`, que es `StatusInvalid`, y el RPC lo llamaba inválido. Visto en vivo al confirmar el checkpoint #4 desde una laptop Windows a medio sincronizar. Ahora: «header known but not validated yet (node still syncing)». `TestGetBlockEncabezadoSinEstado` (encabezado en la tienda sin estado → mensaje explicativo, nunca «invalid»). Cuarto heredado.
- **Checkpoint #4** (10-nov): blue score 3,628,800 (DAA 3,629,539), `86e75db9…`, punto de poda del seed al DAA virtual 3,898,050; la lista entera caduca ahora en el DAA **5,600,000** (el #5 antes del 5,300,000; el nodo avisa desde 5,150,000). Publicado después del hueco del 3,900,000, contado tal cual en CHECKPOINTS.md. Confirmación: segundo nodo de ER (laptop Windows desde cero) tiene el hash en su cadena de puntos de poda; tercero pendiente (tabla en CHECKPOINTS.md).
- **El nodo vigila la caducidad de sus checkpoints** (10-nov): `dagconfig.EstadoCheckpoints` + `TestEstadoCheckpoints`; con menos de 450,000 DAA de margen el nodo avisa en el log cada 6 h, y caducada lo dice sin rodeos (ES/EN); `rupixwallet verificar` muestra «vigente hasta», «caduca pronto» o «caducada» como AVISO (nunca FALLO: el nodo está bien, falta la versión). Nace del hueco real del 10-nov-2026 (CHECKPOINTS.md lo cuenta tal cual).
- **Aviso de versión nueva, sin red nueva** (4-nov): el nodo mira cada 10 min la versión que anuncian sus pares en el saludo; si la **mayoría** trae una mayor que la suya, lo escribe en el log (ES/EN) como mucho una vez cada 24 h, con el enlace a la guía. `rupixwallet verificar` lo marca como AVISO. No se envía nada, no se consulta ningún servidor, no se expone IP; un solo par no basta y lo peor que puede «decir» es un número de versión. `version.MasNueva` + `TestMasNueva` (mayoría estricta, mínimo 2 pares legibles, comparación numérica, la más alta). No es un canal de mensajes y no lo será.
- **Bug heredado de kaspad en `protowire`** (4-nov): al decodificar `GetConnectedPeerInfo`, `TimeConnected` se copiaba desde `TimeOffset`; todo cliente RPC (explorador, `rupixctl`) veía el desfase de reloj (≈0) en vez del tiempo conectado. Sin impacto de seguridad; el mapa mostraba «20761 d» y luego «0 s». `TestTimeConnectedSobreviveIdaYVuelta` (ida y vuelta de todos los campos). Tercer heredado documentado en ESPECIFICACION §6.
- **Mapa: dos arreglos vistos el 3-nov.** (1) «Conectado hace 20761 d»: el nodo reporta `TimeConnected` como *duración* en milisegundos y el explorador lo restaba de «ahora» como si fuera un instante; ahora se usa tal cual (`TestNodosDesdePeers` corregido: antes el propio test suponía un timestamp). (2) El seed salía con la versión vieja («v0.6.6» estando en 0.6.9): la versión propia se leía una sola vez al arrancar y, si el nodo no contestaba en ese momento, quedaba la anterior; ahora se refresca en cada pasada (30 s), sin carreras con los handlers.
- `tools/mineros-distintos.py`: cuántos mineros distintos hicieron los últimos N bloques, leyendo el script del minero en el payload de la coinbase (funciona aunque el premio sea 0 y el bloque no tenga salidas). Solo conteos y 12 caracteres de cada script: nunca direcciones completas ni IPs. El 3-nov, últimos 300 bloques: 1 minero (`rupixminer-0.6.9`, el seed).
- **`rupixwallet balance` es una tarjeta** con los colores de rupix.network: Gold en dorado, las cuatro gemas con su color (antes había que pedirlas con `gems`), lo que está llegando sin confirmar, y el estado del nodo («Nodo al día · DAA …» en verde; «poniéndose al día: el saldo puede estar atrasado» en amarillo; «no se pudo comprobar» si el nodo no contesta en 5 s, nunca «al día» por defecto). Color solo en terminal real; se apaga con `--sin-color`, con `NO_COLOR` o al redirigir la salida (los scripts reciben texto plano). Sin borde derecho a propósito: los emojis miden distinto en cada terminal. `-v` sigue mostrando la tabla por dirección. `TestTarjetaSaldo`.
- **`rupixwallet historial`**: lo que la wallet tiene hoy y cuándo llegó, en lenguaje llano y bilingüe: minado agrupado por día (bloques y RUPIX), recibidos y gemas uno por uno con bloque (DAA) y fecha estimada (≈, a un bloque por segundo), totales, y filtros `--desde`, `--hasta`, `--buscar`, `--todo`, `--sin-agrupar`. Dice lo que no puede saber: lo ya gastado no aparece (no hay índice de transacciones y la cadena se poda). Lee las direcciones con saldo del daemon y los UTXOs del nodo. `TestHistorial`. Corregido el 2-nov en la prueba en vivo del seed (~24,000 UTXOs minados): el pedido al nodo pasaba de los 30 s y fallaba con «timeout expired»; ahora espera hasta 5 min y avisa que puede tardar.
- **Explorador en lenguaje humano.** El detalle de un bloque ya no es JSON crudo: fecha y hora completas (hora del navegador) con «hace X», blue score, DAA, si está en la cadena seleccionada, hash y padre; y cada transacción dicha como es: recompensa del minero, transferencia, forja de gema (con la quema marcada «🔥 quemado para siempre») o transferencia de gema, con montos en RUPIX y direcciones. El JSON queda plegado abajo para quien lo quiera. La tabla de bloques en vivo muestra «hace X s · fecha». Bilingüe.
- **Ponle nombre a tu nodo, dicho en la pantalla.** `rupixd` al arrancar sin `--uacomment` avisa que en el mapa saldrá como «nodo» y cómo ponerle nombre (con nombre, lo confirma); `rupixwallet verificar` lo recuerda en la sección del nodo. Motivo: el 24-oct llegó el nodo #3 (alguien desconocido con la v0.6.9, 12 minutos, sin nombre).

## [v0.6.9] — 22-oct-2026 (UTC) — Reproducibilidad contra un sistema declarado
**Sin cambio de consenso.** Mismo código de consenso que v0.6.7/v0.6.8.
- **v0.6.8 no compiló en el CI**: `CGO_ENABLED=0` era imposible; `go-secp256k1` (firmas) y `go-muhash` son código C. Error nuestro al afirmar "Go puro" sin comprobar las dependencias. v0.6.8 marcada «no usar».
- Arreglo real: el gcc/glibc **sí** entra al binario, así que la reproducibilidad se declara contra un sistema concreto y se fija: `deploy.yaml` compila en `ubuntu-24.04`, `windows-2022` y `macos-14` (nunca `latest`), y `tools/verificar-binarios.sh` exige Go 1.26.6 **y** gcc 13.x (Ubuntu 24.04) antes de comparar; desde otro sistema se detiene con ALTO en vez de dar un DIFIERE que no significa nada. Pendiente para v0.7: compilar dentro de un contenedor con imagen fijada por digest, para no depender de las imágenes de GitHub.
- Procedimiento de release endurecido en OPERACIONES: suite y publicación en **una sola cadena** (si la suite no da exit 0, el push y el tag no se ejecutan).

## [v0.6.8] — 22-oct-2026 (UTC) — Binarios reproducibles de verdad (Go puro) · **no compiló: no usar (ver v0.6.9)**
**Sin cambio de consenso.** Mismo código que v0.6.7; cambia cómo se compila.
- **v0.6.7 no pasó la verificación de reproducibilidad: 4/4 DIFIERE.** Causa, confirmada con `go version -m` y `strings`: con `CGO_ENABLED=1` y `-extldflags=-static` el enlace final lo hace el gcc/glibc de la máquina; el runner de GitHub pasó a GCC 15.2 y el seed tiene 13.3, y 8 KB cambiaron sin que cambiara una línea de Go. La promesa C4 dependía del sistema del runner sin que lo supiéramos.
- Arreglo: `CGO_ENABLED=0` en `deploy.yaml` (los tres sistemas) y en `tools/verificar-binarios.sh`; fuera `-extldflags=-static`. Binario = código + versión de Go, y nada más. **v0.6.7 queda marcada como no reproducible: no usarla**; v0.6.8 es la que se instala.
- Lección en MEMORIA; criterio C4 de MAINNET.md precisado.

## [v0.6.7] — 22-oct-2026 (UTC) — Checkpoint #3, compartido desde el nacimiento · **binarios NO reproducibles (ver v0.6.8); no usar**
**Sin cambio de consenso.** Solo la lista de checkpoints, su caducidad, y herramientas.
- **Checkpoint #3**: blue score 1,987,200 (DAA 1,987,552), `64305497e2210ec865b84eb98b5dfe5565d2f6a6af69498e0b6d8d465936356e`. El seed y el nodo #2 de la comunidad (JC) reportaron el mismo punto de poda a la vez y `GetBlock` desde los dos dio el mismo bloque: es el primer checkpoint confirmado por un nodo ajeno **antes** de publicarse. `CheckpointsExpireDAAScore` pasa de 2,600,000 a 3,900,000 (el #4 antes del DAA 3,600,000). `TestCheckpointsPublicados` con la fila nueva.
- **Checkpoint #2, confirmación externa cerrada** (pendiente desde el 7-oct): el nodo de JC importó la lista de puntos de poda que lo contiene y está en la misma cadena. CHECKPOINTS.md ES/EN.
- **`rupixwallet verificar` asustaba a un nodo correcto.** Un checkpoint anterior al punto de poda ya no se puede releer por RPC (ni en un nodo que sincronizó desde cero ni en uno que podó); la herramienta decía FALLO «el nodo NO lo tiene». Ahora dice AVISO y explica: el nodo lo exigió al sincronizar. Visto el 21-oct con el nodo de JC.
- Lo publicado desde v0.6.6 en el explorador y la web (ya en vivo; detalle abajo en las entradas del 17 y 20-oct).
- Explorador: botón «🏠 Inicio» a rupix.network en la portada y en el mapa, y «◆ Explorador» desde el mapa (pedido de JC, 20-oct). En la web: menú arriba con las tres guías y el explorador, y descargas directas por sistema en la guía.
- **Explorador: el nombre del nodo se leía mal y un cambio de nombre abría un nodo nuevo** (visto el 20-oct con el nodo de JC). (1) `partirUserAgent` ahora lee el saludo real `/kaspad:0.6.6/rupixd:0.6.6(Nombre)/` (BIP 14, con paréntesis); antes esperaba un formato que nunca existió y el nombre salía como `rupixd:0.6.6(Nombre)`. (2) El libro guarda, solo en su archivo, la huella privada con la que se vio cada nodo por última vez; si llega un nombre nuevo desde una máquina que ya tiene número (anónima o con otro nombre y no conectada con él), conserva el número y anota el hito «Nodo #N cambió de nombre». Limitación conocida: dos máquinas con el mismo nombre a la vez siguen contando como una (el primero en llegar se queda con el número). `TestPartirUserAgent` con los saludos reales, `TestLibroCambioDeNombre`.
- Pendiente anotado: `DefaultUserAgent` sigue diciendo `kaspad:` (heredado); cambiarlo a `rupixd:` en v0.7, sin efecto en consenso.
- **Explorador bilingüe.** La portada del explorador (`index.html`) ahora tiene ES/EN como el mapa: botón de idioma, textos fijos con `.es/.en` y los que arma el JS con `T()`; recuerda la elección y arranca en el idioma del navegador. Probado con API simulada en los dos idiomas.
- **Explorador: `/api/estado`.** Un solo JSON para la portada de rupix.network: versión del nodo, sincronizado, DAA, bloques, hora del último bloque (el tip más reciente), días desde el relanzamiento de la testnet #4 (25-sep-2026; el génesis del 4-mar es simbólico), nodos encendidos/historia/países del libro y gemas creadas por nivel. Caché de 10 s. Si el nodo no contesta, el JSON lleva `error` y la web lo dice. `TestEstadoDeLaRed`.
- Mapa: ubicación del seed 1 corregida a Núremberg (DE); `ops/systemd/rupix-explorer.service` al día; `registrarPropio` toma el nombre de la bandera `--nodo-propio` también después del alta.
- **Mapa:** el botón "Ver cómo creció" tiene fila propia, dorado, con latido y corona (👑: quien más tiempo sostenga la red); al correr, los contadores cuentan desde cero y bajo el mapa sale cada nodo con número, nombre, ciudad y fecha (el #1: "aquí empezó"). Botón deshabilitado mientras corre.
- **Corrección de una afirmación falsa:** ESPECIFICACION #6 ES/EN decía que uno de los dos hallazgos heredados se había avisado a los mantenedores de kaspad. No se había enviado (quedó como pendiente el 4-oct). Ahora dice la verdad: ninguno avisado todavía; kaspad en Go está deprecado (issues cerrados sin tratar), el aviso va por el formulario privado de vulnerabilidades de rusty-kaspa y la fecha se anotará cuando se envíe.
- **El libro de nodos** (17-oct, `cmd/rupixexplorer/libro.go`): a cada nodo que el seed ve por primera vez se le da el siguiente numero, para siempre (#1 el seed). Guarda por nodo: nombre, pais/ciudad, primera y ultima vez, segundos acumulados vistos por el seed, racha y mejor racha; por dia: distintos acumulados y pico de conectados; e hitos verificables (nodo #N, primer nodo en un pais, 10/25/50/100… nodos, primer dia con 5/10/20/50… encendidos). Identidad: el nombre anunciado (`--uacomment`; el primero en llegar con un nombre se queda con el numero) o, sin nombre, una huella privada sha256(sal+IP) que nunca se publica ni permite recuperar la IP; cuando el nodo guarde identidad fija (v0.7) la heredara. JSON con escritura atomica (`--libro`), pasada cada 30 s, `/api/libro`. **Historia, no consenso.** En el mapa: contador (han sostenido · encendidos ahora · paises), **"Ver como crecio"** (replay en orden real de llegada con fechas), la curva (acumulados y pico por dia), la historia de la red, cuadro de honor (veteranos, constantes, racha) y puntos apagados para los nodos del libro que hoy no estan. Tests `TestLibroDeNodos` (numeros, horas, rachas, hitos, persistencia, ni una IP publicada ni en disco), `TestLibroPicoHito`. `ops/systemd/rupix-explorer.service` al dia con `--geodb`, `--nodo-propio`, `--libro`. Regla escrita en la pagina: el unico reconocimiento es publico y verificable; nada se regala ni se paga.
- **Instalador para Windows, en prueba** (17-oct): `tools/instalar-nodo.ps1` (`irm https://rupix.network/instalar.ps1 | iex` cuando se publique). Mismas reglas que el de Linux/Mac: plan y "si", sha256 de cada programa contra `SHA256SUMS-win64.txt` (si uno falla no instala nada), se niega si ya hay un nodo (tarea, datos o proceso) salvo `RUPIX_ACTUALIZAR=1`, nombre para el mapa. Instala en `%LOCALAPPDATA%\\Rupix\\bin` sin administrador, agrega al PATH de usuario, y deja una **tarea programada** "Rupix testnet" (arranca al iniciar sesion, oculta, se reinicia si se cae). **No va a la guia ni a la web hasta que ER lo pruebe en su laptop.** Hallazgo de paso: el servicio de Windows heredado se llama "Kaspad Service" (`app/app.go`); renombrar.
- **Instalador de un comando** (16-oct): `tools/instalar-nodo.sh`, publicado en la web como `rupix.network/instalar.sh` (`curl -sSL … | sh`). Linux x86_64 y macOS: detecta el sistema, resuelve la ultima release (redireccion de GitHub; si no, `ULTIMA_CONOCIDA` dentro del script), baja el zip y `SHA256SUMS-<os>.txt`, **verifica cada binario y no instala nada si uno no coincide**, instala en `/usr/local/bin` (o `~/.local/bin` sin permisos), pregunta el nombre para el mapa, y en Linux con systemd crea `rupixd-testnet.service` con usuario de sistema `rupix` y `--appdir=/var/lib/rupix/testnet`; en Mac deja el comando. `--seed=IP` levanta un seed (puerto abierto, sin utxoindex). Guias ES/EN paso 0 con el sha256 del script. Pendiente: `.ps1` para Windows, imagen Docker.
- **Instalador endurecido tras incidente** (16-oct, 23:30): la primera version se corrio por error en el **seed 1** y reemplazo su `rupixd-testnet.service` por un nodo nuevo desde cero (10 min con el seed en DAA 0; restaurado desde `ops/systemd/`, sin perdida: los datos en `/root/rupix-testnet` no se tocaron). Ahora el script **muestra el plan y pide "si"** (`--si` para scripts), **se niega si ya hay un nodo** (servicio, datos o proceso) salvo `--actualizar` (solo binarios; servicio y datos intactos), y `--seed` exige IPv4. Probado: sin terminal cancela; nodo existente rechaza; `--actualizar` conserva; IPv6 rechaza.
- **"La red encendida"** (16-oct): nombre del mapa de nodos (EN: "The network, lit"; la lista se llama "Quien sostiene Rupix"). Boton grande en la portada del explorador con el mundo y el resumen (luces, paises). Al abrir el mapa las luces se encienden **en el orden real de llegada** (antiguedad de cada peer segun el nodo) y cada linea se traza hacia quien la ve; nada inventado: cuando exista el rastreador de peers de peers, las lineas entre nodos seran las reales. `propio.version` sale de `GetInfo`.
- **Pendiente serio (15-oct, 00:20): el daemon de la wallet del seed usaba 2.97 GB de RAM** (el nodo, 3.2 GB; `available` 512 MB de 7,745). Causa: el minero paga cada bloque a esa wallet y la testnet lleva 1.6 M bloques → mas de un millon de UTXOs de 762 rupias, todos en memoria del daemon, creciendo uno por segundo. Medida inmediata: `systemctl stop rupixwallet-testnet` (solo hace falta al forjar); `available` volvio a 3,966 MB. Arreglo para v0.7: (1) minar a una direccion aparte, sin daemon; (2) `rupixwallet compactar` (juntar UTXOs chicos mandandose a si mismo por tandas, como hacen las wallets de Kaspa); (3) entradas compactas en el daemon. En mainnet un minero solo tendria el mismo problema: va tambien a ESPECIFICACION/OPERACIONES como nota operativa.
- **Mapa de nodos en el explorador** (14-oct, noche): `/api/peers` y `/mapa.html` (`/mapa`, `/map`). Por nodo se publica solo lo que el propio nodo anuncia (nombre elegido con `rupixd --uacomment=Nombre`, version), desde cuando esta conectado y una ubicacion aproximada por pais/ciudad (coordenadas a un decimal) sacada de una base local libre (DB-IP lite, CSV de ciudad, `--geodb`); **la IP no se publica ni se guarda**. El seed se declara con `--nodo-propio="lat,lon,PAIS,Ciudad,Nombre"`. Luces que se encienden al aparecer, linea hacia quien reporta (hoy, el seed), lista lateral, ES/EN. La pagina **no carga nada de terceros**: d3, topojson-client y el contorno de Natural Earth van en `web/vendor/` (ISC, ver su README). Tests `TestMapaDeNodosNoFiltraIPs`, `TestPartirUserAgent`. Pendiente: rastreador P2P para ver mas alla de los peers del seed.
- Pendiente: contador exacto de Gold emitido/quemado (va con `historial`, v0.7); tarjeta de gemas en la web.

## [v0.6.6] - 2026-10-14 — Gemas vivas exactas, `forge --count`, el explorador con la escalera completa
**Sin cambio de consenso.** Mismas claves, mismos datos; solo cambia el binario. Cierra lo que dejo ver la noche del 7-oct forjando a mano: el conteo de gemas vivas iba con una cache de 30 s y durante esa ventana la resta "quemados" mentia; y forjar muchas gemas era una clave por gema. Suite 65 ok en el seed (Go 1.26.6); fuzz #6 de 7 objetivos con 0 fallos.
- **Conteo de gemas vivas exacto** (14-oct): `GetGemCounts` ya no es una cache de 30 s; recorre el indice una vez y desde ahi cada `Update` suma lo que entra y resta lo que sale (`ajustarGemCounts`), asi que `GetGemsInfo`, `verificar` y el explorador dan nacidas y vivas del mismo instante. Motivo: el 7-oct el explorador mostro "creados 23 · vivos 2 · quemados 21" durante unos segundos tras forjar. Test `TestGemCountsSiguenAlIndice`.
- **`rupixwallet forge --count N`** (14-oct): N gemas seguidas con una sola clave; entre forjas espera a ver la gema nueva (`esperarGema`, hasta 4 min) y si algo falla dice cuantas salieron. El daemon ya no vuelve a elegir gemas recien mandadas a quemar (`usedOutpoints`, como el Gold). Test `TestEsperarGema`. Guias ES/EN.
- **`rupixwallet gems`** empieza con la linea de Gold (disponible + llegando), como pidio ER.
- Decidido: el contador exacto de Gold emitido/quemado va con `historial` (v0.7): el indice de UTXOs ve las coinbase con recompensa **mas comisiones** y no puede separarlas sin leer la transaccion; `historial` si.
- Explorador (7-oct): `/api/gems` (proxy de `GetGemsInfo`) y la escalera en vivo en la pagina: por nivel, nacidas (conteo sellado) · vivas (UTXO set) · tope; si Kings nacidos != vivos lo dice en pantalla. Los candados por halving siguen igual.
- Explorador (7-oct, noche): la escalera con la redaccion de ER, por nivel: `creados N / tope` (el conteo sellado; el tope cuenta creados, no vivos) · `por crear` (tope − creados) · `quemados` (creados − vivos: los que subieron de nivel; Kings lleva raya porque nunca se queman) · `vivos` (UTXO set, lo que hay en wallets). Solo pagina, sin recompilar.
- `tools/escalera-hasta-king.sh` (7-oct): forja gema a gema hasta 1 King en red viva (prueba de la escalera completa); la clave nunca se escribe. Pendientes de wallet v0.7 que deja: `forge --count N`, `gems` con la linea de Gold.

## [v0.6.5] - 2026-10-07 — La red se cierra por tipo de conexion, la escalera por RPC y `rupixwallet verificar`
**Sin cambio de consenso.** Mismas claves, mismos datos; solo cambia el binario. Trae lo que pidio el auditor tras v0.6.4 y dos herramientas para el usuario. Desde esta release los assets incluyen `SHA256SUMS-<os>.txt` con el sha256 de cada binario, que `rupixwallet verificar` compara solo.
- **`rupixwallet verificar`** (7-oct): una pantalla, sin contrasena: sha256 de este binario contra la lista `SHA256SUMS-<os>.txt` que la release publica desde v0.6.5 (deploy.yaml la genera por binario), nodo (version, red, DAA, sincronizado, peers, punto de poda, --utxoindex), checkpoints compilados contra el nodo (`GetBlock` por hash, vigencia), escalera (`GetGemsInfo`, Kings nacidos == vivos). OK/AVISO/FALLO por linea; nada se inventa: lo que no se pudo comprobar se dice. Tests `TestHashDeLista`, `TestSha256DeArchivo`. Guias ES/EN paso 3.
- **Lista blanca por tipo de conexion** (auditor, 7-oct): una conexion P2P rechaza payloads RPC y viceversa, antes de convertir (`protowire/carga.go`, `cargaPermitida` en el bucle de recepcion; `TestListaBlancaPorTipoDeConexion`). `FuzzKaspadMessage`, septimo objetivo del fuzz nocturno. ESPECIFICACION: la fila del Diamante decia "ademas de la quema por tx" y el codigo exige exactamente 10 RUPIX que ya cubre esa quema: corregida la fila, `TestQuemaDeDiamanteEsExacta` lo fija; seccion 7 con cuatro filas mas de lo que un 51 % si puede (dejar sin recompensa, acelerar emision acotadamente, elegir quien forja la ultima gema, ventana entre checkpoints para nodos nuevos); hueco #9 cerrado; #8 con la hipotesis del auditor. Comentario de `topes.go` sobre Kings corregido.
- **RPC `GetGemsInfo`** (7-oct, rama `rpc-gemas`): el estado de la escalera por RPC: nacidas en toda la historia (el conteo sellado del virtual, `GetVirtualGemsHistory` nuevo en la interfaz de consenso), vivas ahora (recorrido del indice de UTXOs, con cache de 30 s) y topes; `rupixctl --testnet GetGemsInfo`. Dos fuentes a proposito. Requiere `--utxoindex`. Protos regenerados con protoc 3.21.12 / protoc-gen-go 1.28.1 (mismas versiones que los .pb.go existentes). Test de ida y vuelta y de nil (`TestGetGemsInfoIdaYVuelta`). Falta: tarjeta en explorador y web.
- ESPECIFICACION hueco #8 (7-oct): `TestMaxSompi` (libreria de la wallet, heredado) esta saltado con nota "antes de mainnet"; ahora rastreado. Los otros dos skips del repo estan justificados.
- Tests (7-oct): `TestHijoDeSelloFalsoHeredaDescalificacion` (seccion 4: el hijo fabricado a mano sobre un sello falso hereda la descalificacion) y `TestVenenoQueLlegaSinSerPunta` (seccion 3: la forja sobre el tope que llega sin ser punta del virtual y se mergea tarde). Eran los dos "pendientes" escritos en ESPECIFICACION; ya no hay ninguno.
- OPERACIONES.md (7-oct): seccion "Levantar un seed desde cero" (maquina, firewall, binarios verificados, el .service del nodo tal cual, sincronizacion, opcionales, alarma, como anunciarlo, mantenimiento). Es la receta del segundo seed.
- `ESPECIFICACION.en.md` (7-oct): la especificacion completa en ingles, al paso de la española (misma estructura, mismos nombres de test; manda la española). ESPECIFICACION #6 reescrito limpio (una frase habia quedado cortada al anotar horas) con las horas tras el fuzz #5.

## [v0.6.4] - 2026-10-07 — Checkpoint #2 de la testnet
**Sin cambio de consenso mas alla de la lista de checkpoints.** Actualiza antes del DAA 1,700,000 (~15-oct): el checkpoint #1 caducaba en DAA 2,000,000 y la regla de CHECKPOINTS.md es que nunca haya hueco. Misma wallet, mismas claves, mismos datos.
- **Checkpoint #2** (testnet #4): blue score 691,200, hash `ef79c0b3…`, el punto de poda del seed el 7-oct con 269,575 bloques encima. `CheckpointsExpireDAAScore` pasa de 2,000,000 a **2,600,000** para toda la lista (el #1 sigue vigente hasta entonces; esta en el pasado del #2). El #3 se publica antes del DAA 2,300,000 (~22-oct). **Confirmacion externa: pendiente** — el dia de publicarlo no habia ningun nodo ajeno encendido; CHECKPOINTS.md lo dice y se anota cuando JC o JP reporten el mismo `pruningPointHash`.
- `TestCheckpointsPublicados` con los dos checkpoints; `TestNodoNuevoContraPeerHostil` y `TestCheckpointDAG` sin cambios (usan sus propias listas).
- Fuzzing noche #4 (5→6-oct): 5 objetivos × 2 h sin fallo; horas acumuladas en ESPECIFICACION #6.
- README ES/EN (6-oct): seccion "Como se construye Rupix: con inteligencia artificial, y lo decimos nosotros" (decision de ER: se dice en todos lados). `SUCESION.md` nuevo: que depende hoy de una sola persona, el plan si el fundador no esta, y lo que falta para que el documento sobre; enlazado desde Filosofia.
- `tools/checkpoint-propuesto.sh` (6-oct): propone el siguiente checkpoint desde el punto de poda del nodo, coteja con un nodo externo e imprime las lineas exactas; `TestCheckpointsPublicados` ahora es una tabla (agregar el #2 es una linea en el codigo, una en el test y una en CHECKPOINTS.md). CHECKPOINTS ES/EN: procedimiento y caducidad unica para la lista.
- ESPECIFICACION.md seccion 7 (5-oct): el ataque del 51 %, lo que puede (reorganizar la ultima hora, censurar) y lo que no (crear monedas, forjar sin quemar, pasar el merge depth de 3,600 bloques, mover a un nodo sincronizado fuera de su punto de finalidad, reescribir antes de un checkpoint), con los tests heredados `TestBoundedMergeDepth`, `TestFinality`, `TestFinalityResolveVirtual`.
- `FuzzCheckLevelRules` (5-oct): sexto objetivo de fuzzing, la escalera entera contra un oraculo independiente (`oraculoEscalera`); `tools/fuzz-noche.sh` lo corre al final. Cierra la lista de objetivos del hueco #6; faltan las horas (criterio C2).

## [v0.6.3] - 2026-10-04 — Release de seguridad: un paquete de 9 bytes podia apagar un nodo
**Sin cambio de consenso.** Actualiza en cuanto puedas: hasta v0.6.2 cualquier peer podia apagar tu nodo con un mensaje de red malformado de 9 bytes (hallado por nuestro propio fuzzing la primera noche que corrio). Misma wallet, mismas claves, mismos datos; solo cambia el binario. Ramas `fuzzing` y `wallet-v063`.
- **SEGURIDAD (hallado por el fuzzing, 3-oct-2026; para v0.6.3):** un mensaje de red de 9 bytes (una `GetFeeEstimateResponse` sin `PriorityBucket`, codigo heredado de kaspad) hacia panico en `RpcFeeEstimate.toAppMessage`; como el bucle de recepcion convierte cualquier mensaje antes de saber que es y el unico `recover` del nodo apaga el proceso, **cualquier peer podia apagar un nodo con ese paquete**. Arreglo en dos capas: la raiz (nil-check de `PriorityBucket` y de cada cubeta → error limpio) y una red de seguridad en el bucle de recepcion (`toAppMessageSinCaer`: un conversor en panico cierra esa conexion y avisa en el log; el nodo sigue). Tests: `TestMensajeDe9BytesNoTiraElNodo` (con los 9 bytes exactos), `TestConversionDeRedNoTiraElNodo`; el caso queda en `testdata/fuzz/FuzzMsgPruningPoints/80ec04c90cc2259b`. Se avisara a los mantenedores de kaspad en privado.
- Fuzzing (hueco #6 de ESPECIFICACION.md): cinco objetivos con `go test -fuzz` nativo (`FuzzCabe`, `FuzzCalculateGemsCommitment`, `FuzzGenerateMatrix`, `FuzzComputeRank`, `FuzzMsgPruningPoints`), cada uno con sus invariantes escritas; `tools/fuzz-noche.sh` los corre en serie con registro. Corren tambien como tests normales con su semilla.
- Wallet (para v0.6.3, sin cambio de consenso): **ya no existe `--password`** en ningun comando (`create`, `send`, `sign`, `forge`, `transfer-gem`, `start-daemon`, `dump-unencrypted-data`, `bump-fee`): la clave se pide siempre en pantalla, sin eco. `dump-unencrypted-data` (muestra la frase semilla) **ya no acepta `--yes`**: aviso, confirmacion explicita y recordatorio de limpiar la pantalla, en espanol o ingles (mismo criterio del auditor que en `create`). La pista "verificalo desde cualquier nodo" incluye la red (`rupixctl --testnet ...`). Textos de ayuda: `--send-all` (decia `--all`), tarifas en rupias (decia Sompi), ruta real del archivo de claves (`<carpeta>/<red>/keys.json`).
- CI: `govulncheck ./...` en cada push (antes solo una corrida manual del 27-sep).
- Heredado de Kaspa apartado a `retirados/` (no borrado): Dockerfiles que compilaban `kaspad`, `build_and_test.sh`, y los README de kaspactl/kaspaminer que vivian en `cmd/rupixctl` y `cmd/rupixminer`.
- Comentarios de `ErrGemsCapExceeded`/`ErrKingsCapExceeded` al dia con la regla de v0.6.2.

## [v0.6.2] - 2026-09-30 — El tope no mata bloques, el nodo nuevo valida sus puntos de poda, wallet para principiantes
**Cambio de consenso** (el primero desde que hay checkpoints). Cuatro ramas revisadas por el auditor externo (`tope-no-acepta` con visto bueno explicito el 30-sep; `wallet-principiantes` y `test-sello-falso` con sus rondas 2 y 3; `ibd-checkpoint` cierra lo prometido en v0.6.1), mergeadas sobre `55ff16ee`. En la testnet ningun tope es alcanzable, asi que nodos v0.6.1 y v0.6.2 siguen de acuerdo en la practica; aun asi, actualiza: el candado para nodos nuevos solo existe en v0.6.2.
- **CONSENSO — el tope de gemas se aplica al aceptar la transaccion, no al insertar el bloque (hueco #7, hallazgo del auditor).** Antes, un bloque con una forja sobre el tope se rechazaba entero y un atacante podia "envenenar" la punta: los honestos que lo mergearan caian con el. Ahora el bloque entra y la forja que excede el tope no se acepta (`applyMergeSetBlocks` → `maybeAcceptTransaction`, conteo del selected parent en orden GHOSTDAG, `utils/topes`), sin efectos colaterales: el Gold sigue vivo, el sello no cambia, los hermanos honestos son UTXOValid. El mempool aplica el mismo conteo en la puerta (`ErrGemsCapExceeded`). Las murallas viejas (`calculateGemsHistory`, `calculateKingsCount`) quedan como invariantes que gritan en `Error` si alguna vez saltan (bug, no ataque). Tests en rojo antes y en verde despues: `TestVenenoDeTopeNoMataAlHonesto`, `TestDosHermanosUltimaGema` (dos consensos coinciden), `TestForjaSobreTopeEnMempool`; `TestKingsEndToEnd` compara los Kings vivos del UTXO set con el conteo sellado; `TestTopeDeDiamantesEnBloqueReal` pasa a afirmar la regla nueva.
- **Nodo nuevo contra peer hostil (hueco #2, lo prometido en v0.6.1):** antes de importar el pruning point (`validateAndInsertImportedPruningPoint`, despues de `ArePruningPointsInValidChain`), cada checkpoint activo por debajo de el tiene que estar en la lista de pruning points recibida o ser ancestro conocido; si no, `ErrCheckpointMismatch` y no se importa. `TestNodoNuevoContraPeerHostil` (rojo antes, verde despues; cinco casos sobre la sincronizacion real, cuatro redes).
- (Registro previo al merge, rama `tope-no-acepta` `826be325` + ajustes del auditor `fb123dfe`:) el tope histórico de gemas se aplica al aceptar la transacción, no al insertar el bloque. Antes, un bloque con una forja sobre el tope se rechazaba entero, y un atacante podía "envenenar" la punta: los bloques honestos que lo mergearan caían con él (hallazgo del auditor, 30-sep). Ahora el bloque entra y la forja que excede el tope no se acepta (`applyMergeSetBlocks` → `maybeAcceptTransaction`, conteo del selected parent en orden GHOSTDAG, `utils/topes`), sin efectos colaterales: el Gold sigue vivo, el sello no cambia, los hermanos honestos son UTXOValid. El mempool aplica el mismo conteo en la puerta (`ErrGemsCapExceeded`). Tests en rojo antes y en verde después: `TestVenenoDeTopeNoMataAlHonesto`, `TestDosHermanosUltimaGema` (dos consensos coinciden), `TestForjaSobreTopeEnMempool`; suite `./domain/...` en verde (35 paquetes).
- Wallet (rama `wallet-principiantes`, 3/3): `create` pide dos palabras al azar de la frase semilla para comprobar que quedo en papel (ninguna bandera la salta; `--yes` solo sobrescribe el archivo); si el daemon no esta corriendo, cualquier comando lo dice en palabras y da el comando exacto para arrancarlo con la misma red. `LICENSE`: se agrega la linea de copyright de Rupix (2026) conservando las de Kaspa, btcsuite, Decred y Conformal.
- Wallet en espanol o ingles (rama `wallet-principiantes`, para v0.6.2): `idioma.go` con tabla clave -> {es, en}; `--lang`, `RUPIX_LANG`, comando `language es|en` (guarda la preferencia junto a las llaves), idioma del sistema, y espanol por defecto. Traducido lo que ve un principiante: crear (frase semilla), saldo, gemas, forjar, enviar, transferir gema, direccion nueva, confirmaciones, contrasena y errores explicados. Test: cada clave con las dos versiones y los mismos %s/%d. `balance` dice "Tienes X RUPIX (+ Y llegando)". Guias de forja ES/EN con la seccion "Que cambio y por que".
- Wallet para principiantes (rama `wallet-principiantes`, para v0.6.2): `forge` revisa antes de mandar (gemas y Gold contra lo que pide la escalera, y si el nivel esta abierto preguntando al nodo), resume lo que va a pasar y pide confirmacion; `send` y `transfer-gem` confirman antes de pedir la clave; `--gem-address` opcional (primera direccion); rechazos conocidos del nodo explicados en palabras sin esconder el original; `--yes` para scripts. Probado en vivo contra el daemon del seed sin mover nada.
- `TestTopeDeDiamantesEnBloqueReal` (escrito en la rama `test-sello-falso` con la regla de v0.6.1; en v0.6.2 afirma la regla nueva): el 2,100,000 entra; un bloque fabricado a mano con el 2,100,001 **entra y su forja no se acepta**, el conteo se queda en el tope y el honesto que lo mergea es UTXOValid. (Texto original de la rama, superado: "se rechaza al insertarlo y no queda guardado".)
- `TestQuemaNoSeGasta`: una salida de quema (OpReturn) no existe en el UTXO set; el mempool y el consenso rechazan gastarla (el cambio de la misma tx si se gasta). Cierra el hueco #5.
- `TestExcesoEnFronteraDeHalving`: dos hermanos en el ultimo DAA de una era cobran la recompensa vieja aunque los mergee un bloque de la era siguiente; el exceso es exactamente la caida de recompensa. Cierra el hueco #4 y deja medido lo que se documento del halving 2.
- `TestPOW` vuelve a correr (simnet y devnet): PoW invalido, target sobre PowMax y target negativo se rechazan; un bloque bien minado entra. Estaba en `t.Skip` desde antes de v0.6.0. Cierra el hueco #0 de ESPECIFICACION.md.
- `TestSelloFalsoRechazado`: un bloque con el sello de gemas falso queda descalificado de la cadena y el builder honesto no construye sobre el; el mismo bloque con el sello correcto es UTXOValid. Cierra el hueco #1 de ESPECIFICACION.md.
- `tools/verificar-binarios.sh`: recompila un tag con los flags del CI y compara SHA256 con la release. v0.6.1: 4 de 4 identicos (compilacion reproducible verificada).
- CI: `race.yaml` heredado (corria sobre `master` y ramas `v*-dev` inexistentes) retirado; el nuevo corre `go test -race ./...` sobre `main` cada noche. Badge del CI en los README.
- CI: el workflow `Tests` heredado (rojo en cada push por piezas de Kaspa) se retira a `.github/workflows-retirados/` y se reemplaza por gofmt + go vet + staticcheck + build + `go test ./...` en Linux y macOS.
- Wallet: el output de quema entra al mock de `estimateFee` antes de armarlo (antes se agregaba despues y no contaba; lo tapaba el colchon de 100 rupias). Encontrado por staticcheck SA4006.
- Test del King: `disp` sin uso (staticcheck SA4006).
- (El pendiente "validar `MsgPruningPoints` contra los checkpoints" anotado en v0.6.1 es el hueco #2 de arriba.)

## [v0.6.1] - 2026-09-29 — Checkpoints para DAG, wallet usable, primer checkpoint publicado
Cuatro ramas revisadas y aprobadas por el auditor externo el 29-sep, mergeadas sin conflictos sobre `1e38bace`. Sin cambios de consenso salvo la regla de checkpoints (que hasta hoy no tenia efecto: la lista estaba vacia) y el primer checkpoint de la testnet.
- **Primer checkpoint publicado (testnet #4):** blue score 86,400, hash `7e2ece393c7d991c86e7ba915276cd85b5fc19e8647d5d197fa26bf116604fad` (DAA 86,399), caduca en DAA 2,000,000. Es el punto de poda que el seed y el nodo de JC ya compartian. `TestCheckpointsPublicados` obliga a que el codigo y CHECKPOINTS.md digan lo mismo.
- Emision: `TestTotalSupply` afirma la emision por calendario (41,999,994.96) y documenta el exceso acotado en cada frontera de halving (medido: 0.5 RUPIX en el halving 2). `MaxRupia` es tope por transaccion, no de emision. Ver MEMORIA.
- Guias ES/EN: la forja ya no lleva `--password` en la linea; la frase semilla se anota en papel al crear la wallet.
- Envio grande probado en la red publica (29-sep, wallet de la rama `wallet-envios-grandes`, daemon de prueba): 1,000 RUPIX en 24 transacciones / 8.6 s; 10,000 RUPIX en 232 transacciones / 46.1 s, desde una wallet de minero de ~78k pedazos. Antes 1,000 se cortaba a los 120 s.
- Arreglo del envio grande (rama `wallet-envios-grandes`, para v0.6.1): la seleccion de pedazos estima la comision en tiempo lineal y la exacta se calcula una sola vez al final. Medido en el seed, misma wallet de 78k pedazos: 100 RUPIX 1.6s -> 0.10s; 300: 16s -> 0.24s; 600: 65s -> 0.47s; 1,000: cortado a 120s -> 0.82s.
- Checkpoints para DAG (rama `checkpoint-dag`, para v0.6.1): la regla pasa a "todo bloque con blue score >= X + MergeDepth debe tener al bloque canonico H en su pasado". Un hermano tardio de H ya no rompe nada; una historia alterna sin H se rechaza. `TestCheckpointDAG` lo prueba, y se verifico que la prueba FALLA si la regla se apaga.
- Mempool (rama `mempool-niveles`, para v0.6.1): prueba automatica de que una forja de un nivel cerrado se rechaza al entrar al mempool y la misma transaccion entra pasado su halving (H-1 nivel A).
- `.gitignore`: los binarios quedan anclados a la raiz; la linea `rupixwallet` tapaba la carpeta `cmd/rupixwallet` y hacia fallar `git add` ahi.
- `tools/verificar-emision.py`: compara el Gold que existe en tu nodo con la regla de emision (enteros exactos) y alerta si alguna vez hay mas del permitido.
- Wallet (encontrado el 28-sep, se arregla en v0.6.1): enviar mucho Gold desde una wallet de minero se corta a los 2 minutos porque la seleccion de pedazos recalcula la comision rearmando toda la transaccion (costo al cuadrado; medido en el seed). `parse` imprime "KAS".
- Web: pagina `matematica.html` (emision, escalera, costo de mover, calculadora) en espanol e ingles.
- `gofmt` en todo el repo (251 archivos): solo formato. Los unicos cambios que no son espacios son imports reordenados (el renombre kaspa->rupix cambio su orden alfabetico). Compila igual.
- Explorer: la copia de la pagina en el repo estaba vieja (halving de testnet en 10,000; el real es 100,000). Sincronizada con la viva, y el tiempo al proximo halving ahora se muestra en minutos, horas o dias.
- `govulncheck` (27-sep): 0 vulnerabilidades que afecten al codigo; 3 en modulos requeridos que el codigo no llama.
- `SECURITY.md`: como reportar una vulnerabilidad en privado (pestana Security de GitHub), con tiempos de respuesta.
- Builds de release con `-trimpath -buildvcs=false -buildid=`: primer paso hacia builds reproducibles. Falta comprobar que dos builds den el mismo hash.
- `params.go`: el comentario del halving de mainnet decia "~decadas"; son ~16 meses (42M bloques a 1/seg). Hallazgo del auditor. Al revisarlo aparecio `constants.BlocksPerHalving = 150`, una constante sin uso cuyo comentario decia que definia la emision: eliminada. El consenso usa el valor de cada red.
- Alarma v2.1: sigue la rotacion del log del nodo (guarda inode + posicion; si el archivo viejo no aparece, ERROR). Pedido del auditor al revisar la v2.
- `go.mod`: minimo de Go de 1.26.6 a 1.25.0 (la minima real del arbol de dependencias). Un revisor con Go 1.25 ya puede compilar y correr la suite. Los binarios de release se siguen compilando con 1.26.6.
- Residuos del fork: el daemon de rupixwallet escribe su log en `~/.rupixwallet` (antes `~/.kaspawallet`); el minero dice "Rupixd is not synced" (antes "Kaspad").
- Alarma de bloques descalificados **corregida**. La v1 (25-sep, pedida por el auditor el 23-sep) caminaba hacia atras por la cadena seleccionada y, por construccion, nunca podia ver un bloque descalificado: dijo "OK" 134 veces sin poder sonar. La v2 lee la decision del propio nodo en su log (solo lo nuevo desde la revision anterior) y dice ERROR si el log no crece. Probada con un log falso: suena. Falta probarla provocando un bloque descalificado en devnet.
- Nodo: `resolve_block_status.go` registra cada bloque descalificado en nivel Warn (`BLOQUE DESCALIFICADO <hash>: <motivo>`); antes era Debug y no se veia. Cambio de log, no de consenso: no requiere relanzamiento.
- README (es/en): seccion "Como minar Rupix".
- `changelog.txt` renombrado a `CHANGELOG-kaspad-upstream.txt` para no confundirlo con este archivo.

## [v0.6.0] - 2026-09-26 — Tres cambios de consenso + testnet #4
- Dominio keccak propio: `heavyHashDomain` pasa de "HeavyHash" a "RupixHeavyHash". El hash de Rupix es distinto al de Kaspa desde el primer bit.
- `computeRank` con aritmetica entera (mod 2^61-1) en lugar de float64 con tolerancia: el resultado es identico en cualquier CPU y sistema operativo. Era el riesgo silencioso mas grave segun el auditor; el lo verifico por su cuenta.
- Fix del bug del King: `newBlockGemsCommitment` sumaba las forjas del propio bloque ademas de las del mergeset, asi que el minero sellaba un conteo distinto al que calcula el validador. El primer King real habria sido rechazado. Lo cazo `TestKingsEndToEnd`, que falla si se revierte el fix.
- Coinbase con `Version: 0` en lugar de `MaxScriptPublicKeyVersion`.
- Testnet relanzada (#4) con los tres cambios. Vectores de `pruning_test` regenerados.

## [v0.5.2] - 2026-09-20 — Suite de tests en verde
- `go test ./...` de 18 paquetes rojos a 0, sin tocar consenso. Causa raíz (predicha por el auditor como H-5): tests heredados creaban outputs con `Version = MaxScriptPublicKeyVersion` (= 4 = Kings en Rupix) y la escalera los rechazaba. Corregido en el framework de test, vectores bip32/txscript/ventana/poda regenerados desde el código. `DisasmString` aceptaba solo la versión máxima; ahora 0..4. `go vet` limpio en producción.
- README en inglés + aclaración: fork de kaspad, cadena independiente, no usa KAS.

## [v0.5.1] - 2026-09-18 — Checkpoints temporales
- Defensa contra el 51% mientras el hashrate es bajo: bloque en el DAA score de un checkpoint debe tener el hash canónico o `ErrCheckpointMismatch`. Caducidad dentro del consenso. Probado en devnet (correcto acepta, falso rechaza). Lista vacía: compatible con v0.5.0, sin relanzamiento. Política en CHECKPOINTS.md.
- Primer Diamante con RupixHeavyHash en la red pública (commitment `780e9027…`). README bilingüe.

## [v0.5.0] - 2026-09-16 — RupixHeavyHash (algoritmo propio)
- Generador de la matriz de kHeavyHash reemplazado (xoshiro256++ → rupixPRNG con multiplicación y sello RUPIX). Los ASIC de Kaspa quedan fuera. Honesto: ventaja de meses, no independencia. Génesis re-minado (misma fecha y mensaje). Testnet relanzada (#3).
- Versión del binario corregida (reportaba 0.4.0). Dependencias: grpc 1.83.2, 0 vulnerabilidades reales. Guard del bucle de generateMatrix.

## [v0.4.5] - 2026-09-14 — Diamante real, primer forjador externo
- Bug de la forja resuelto (el virtual no calculaba su gemsHistory). Primer Diamante real sellado (`780e9027…`). Segundo usuario forjó 3 Diamantes desde su nodo. Primer Platino. Auditoría externa: H-8, H-9, H-10 cerrados.
- **v0.4.4 marcada como defectuosa — no usar** (regresión de verificación introducida por un fix).

## [v0.4.2] - 2026-09-12 — Commitment en header (verificación total)
- El conteo de gemas se sella en el hash de cada bloque, protegido por PoW, validado al recibir, persistido en disco. Halving de testnet a 100,000 bloques. Testnet relanzada (#2). Pruning verificable (gemsHistory viaja en el proof).

## [v0.4.0] - 2026-09-03 — Testnet pública
- Primera testnet pública con binarios verificables (SHA256, compilados por CI). Génesis sin premine (04/03/2026 — RUPIX IS ALIVE). Escalera completa en consenso (5 niveles, 10:1, techos históricos). Burn por transacción. Explorador público. Primer nodo externo.

## [Reinicio] - 2026-06-13 — Desde Kaspa limpio
- El código anterior (v0.2.x, con 1,700 líneas de una IA previa) se descartó por bugs estructurales en cascada. Rupix se reconstruyó desde kaspad limpio, con la economía como ley. Todo lo anterior a esta fecha es historia, no código vigente.

## [v0.2.2] - 2026-05-25 — Primera testnet sincronizable

### Milestone histórico

Por primera vez en la historia del proyecto, un nodo Windows con base de
datos limpia logra sincronizar completamente desde el nodo semilla de
Hetzner y registra en log:

    [INF] PROT: IBD with peer ... finished successfully

Hora exacta: 25 mayo 2026, 23:46 hora México (05:46 UTC).

### Fixed

- **FIX-002 (FinalityDuration testnet)**: cambiado de `1 * time.Minute` a
  `12 * time.Hour`. El valor anterior violaba la invariante de Kaspa
  `MergeSetSizeLimit << FinalityDuration/TargetTimePerBlock`, causando
  poda agresiva e `ErrPrunedBlock` durante IBD. El valor `12 * time.Hour`
  es el estándar de Kaspa testnet.

- **FIX-003 (MaxBlockParents testnet)**: cambiado de `1` a `10`. Con
  `MaxBlockParents=1` el DAG no convergía: una red de 695 bloques
  generaba 196 tips paralelos (28% sin merge), causando
  `ErrMissingParents` durante header sync porque los headers llegaban
  fuera de orden topológico. Valor `10` es el estándar de Kaspa y es
  coherente con `defaultGHOSTDAGK=18`.

### Scope

Solo se modificaron parámetros de **testnet**. Mainnet, Simnet y Devnet
sin cambios.

### Conocido (pendiente)

- `ErrMissingParents` aparece marcado como "non-critical" durante relay
  post-IBD. El nodo lo maneja correctamente, pero se debe investigar si
  el comportamiento es óptimo o si hay margen de mejora.
- Pendiente validación: cliente Windows debe alcanzar `blockCount` igual
  al seed y exponer balance correcto vía `GetBalanceByAddress`.

### Verificable

- Commit del fix: `a01809d3`
- Commit del merge: `b83e9c41`
- Tag: `v0.2.2`
- Log de prueba: cliente Windows con BD limpia (`C:\\RUPIX\\ibd-test-fix003.log`)

---

## [v0.2.1] - 2026-05-21 — IBD-001 cerrado

### Fixed
- **IBD-001 (crítico)**: nodo Windows con base de datos limpia ya no crashea
  con `nil pointer dereference` al sincronizar desde cero.
- Causa raíz: la función `ValidateAndInsertBlockAsTrusted` saltaba las
  validaciones que construyen y almacenan GHOSTDAG data. Sin esa data,
  llamadas subsiguientes al store retornaban not-found, lo cual era
  enmascarado por parches que devolvían datos vacíos con `selectedParent=nil`,
  causando el nil pointer en el pruning manager.
- Fix aplicado: alineamos el flujo IBD con el comportamiento de kaspad
  upstream (referencia: kaspad master, `ibd.go` líneas 519 y 691).

### Removed
- Atajo inseguro "ignore not found durante IBD" en `processHeader` 
  (silenciaba errores legítimos).
- Import huérfano `reachabilitydata` en `reachability_data_store.go`.

### Known issues exposed
- **ErrPrunedBlock**: con el nil pointer eliminado, sale a la luz que
  el testnet poda demasiado agresivo por `FinalityDuration=1min`.
  Pendiente para FIX-002.

### Verificable
- Commit del fix: `00d2f969`
- Commit de merge: `e8a006c7`
- Tag: `v0.2.1`

---

## Cómo verificar el código

```bash
git clone https://github.com/rupixnet/rupixd.git
cd rupixd
git checkout v0.2.1
go build -o rupixd .
```

No confíes, verifica.

