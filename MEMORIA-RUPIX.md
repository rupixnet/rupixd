# MEMORIA RUPIX

> La historia de Rupix contada en orden: qué pasó, por qué se decidió cada cosa y qué creímos y después cambiamos.
> Cada hecho lleva su fuente (commit, tag o archivo) para que cualquiera lo verifique.
> Es la base de lo que responderá Stevenson Rux, el asistente de Rupix.
>
> **Estado:** en construcción. Los capítulos marcados *(por escribir)* se escriben con calma, uno por uno, con revisión del fundador.
>
> **Sobre las fechas:** van en hora de la Ciudad de México. Los commits guardan la hora en UTC, así que el trabajo de la noche aparece en git con fecha del día siguiente.

## Lo permanente (ER, 1-nov-2026): el cerebro de Rupix en cuatro líneas

Esto no es una lección de un día; es la forma de trabajar, y se relee antes de cada sesión.

1. **Siempre mejorando en seguridad.** Cada release trae algo que hace a Rupix más difícil de romper o más fácil de verificar; si no, no es release.
2. **Siempre mejorando para el usuario.** La persona que llega sola, desde Windows, sin leer nada, debe poder encender su luz y entender lo que ve. Lo que la confunde es un bug.
3. **Siempre guardar todo.** Repo, web, explorador, guías ES/EN, CHANGELOG, CONTEXTO, LOGROS, MEMORIA, MAINNET, X: el mismo día, verificado con el hash en GitHub. Nada se borra; lo viejo va a `retirados/` o aquí.
4. **Probar antes de decir o hacer.** Ninguna afirmación sin comprobación propia (dos fuentes, un comando con salida, un test en verde); ningún paso en el seed sin plan, sin prueba en frío y sin cadena única que se detenga en rojo. Decir «no lo he verificado» es parte del método.

5. **Ningún plazo depende de una persona.** (10-nov-2026) La lista de checkpoints caducó con el #4 sin publicar porque el aviso vivía en un chat y pasaron cinco días sin abrirlo. Todo plazo de la red lo vigila el propio nodo (lo escribe en su log) y una tarea automática externa; una persona es el respaldo, nunca el mecanismo. Cuando algo así pasa, lo correcto no es disculparse: es decir el hecho con fecha, arreglar la causa y cerrar el hueco rápido.

6. **Sin comparaciones con Bitcoin.** (ER, 15-nov-2026) Rupix no se mide contra Bitcoin en ningún texto; si se nombra, con respeto y como agradecimiento. Compararse con otras redes (Kaspa, de donde venimos, sobre todo) sí vale cuando aporta.

7. **Rupix no es remesas ni pagos comerciales.** (ER, 12-dic-2026) Rupix es dinero de trabajo verificable con una escalera de escasez (Gold → Kings). La idea de remesas México–EE. UU. era de los primeros chats (marzo) y quedó atrás con el proyecto; cualquier texto que la mencione como objetivo está viejo y se corrige.
8. **Nacer post-cuántico es la ventaja número 1.** (ER, 12-dic-2026) Rupix entra a mainnet con direcciones post-cuánticas opcionales y la regla de migración publicada (`CUANTICO.md`). No se anuncia «resistente a la cuántica»; se anuncia «la puerta abierta y la regla escrita».

9. **«Ubuntu 24.04 + Go 1.26.6 + gcc 13.x» no es un sistema fijo.** (23-dic-2026) La v0.7.2 dio 4/4 DIFIERE con el mismo código, el mismo Go y la misma imagen de runner que la v0.7.1 (4/4 IGUAL el 8-dic): el seed se había actualizado solo (libc6 10-dic, gcc-13 13-dic, binutils 16-dic). Dos máquinas «iguales» divergen en semanas. Desde v0.7.3 el compilador de C es zig 0.13.0 (tarball con sha256 fijo, musl estático) en el CI y en el verificador: el sistema declarado es un archivo, no una distribución. La regla «DIFIERE = no se despliega» funcionó: la cadena se detuvo antes de tocar el seed. **Segunda parte (29-dic):** la v0.7.3, ya con zig, dio 4/4 DIFIERE otra vez. No se adivinó: `cmp` + `strings` mostraron 1.6 MB de información de depuración con las rutas de la libc de zig, distintas en cada máquina. «Mismo compilador» no basta: un binario reproducible no puede llevar dentro **nada** que dependa de dónde se compiló; desde v0.7.4 el enlazador quita toda la depuración y los símbolos (`-Wl,-s`). Y la prueba de reproducibilidad se hace **antes** de etiquetar, con el compilador en dos rutas distintas, no solo dos veces seguidas en la misma. **Tercera parte (29-dic, v0.7.4):** 4/4 IGUAL por fin, y el binario decía `0.7.3`: cambié catorce archivos y no `version/version.go`. Lo que una persona debe recordar en cada release, se olvida; lo que la máquina comprueba, no. Desde v0.7.5 el CI se niega a publicar si `rupixd --version` no coincide con la etiqueta, y el verificador lo compara también.

Compromiso de ER (1-nov-2026): **al publicar v0.7.0 se paga el seed 2 en EE. UU.** y él mismo busca gente que mantenga Rupix encendido.

## Índice

1. Por qué existe Rupix *(por escribir)*
2. El primer intento y el reinicio del 11 de junio *(por escribir; material: sección HISTORIA del CONTEXTO, commit `dc6e22c`, tag `v0.2.4-archive-experimental`)*
3. El arranque limpio del 18 de junio *(por escribir)*
4. La economía sellada *(por escribir)*
5. El génesis y la primera transacción *(por escribir)*
6. Los primeros de fuera *(por escribir)*
7. La costura: el sello de gemas y los bugs de septiembre *(por escribir)*
8. El auditor y la honestidad radical *(por escribir)*
9. v0.5: checkpoints y tests en verde *(por escribir)*
10. El test del King y la v0.6.0 *(por escribir)*
11. La comunidad de Kaspa *(por escribir)*
12. El 26 de septiembre *(por escribir)*
13. Hacia dónde va *(por escribir)*
14. Lo que creímos y después cambiamos *(empezado, abajo)*
- Apéndice: línea de tiempo *(por escribir)*

---

## 14. Lo que creímos y después cambiamos

Esta sección no se borra ni se maquilla. Cada entrada dice qué se creía, qué resultó cierto y dónde está la prueba.

### El algoritmo: RandomX y Autolykos → RupixHeavyHash
En notas de otra etapa se planeó migrar a RandomX (minado por CPU) y, después, a Autolykos v2. No se hizo. El algoritmo de Rupix es **RupixHeavyHash**: el motor de Kaspa (kHeavyHash) con generador y semilla propios desde v0.5.0 (16-sep), y dominio keccak propio desde v0.6.0. Las notas viejas quedaron marcadas como de otra etapa el 26-sep (commit `65a6fde`).

### Cómo se describe Rupix: "activo digital escaso" → "moneda digital que no controla nadie"
Hasta el 26-sep, el README, la web y el CONTEXTO decían "activo digital escaso, como el oro" y "valor para guardar". Ese día el fundador lo cambió: "no lo somos". En testnet no tiene valor de mercado, y prometer valor sería vender humo. La regla desde entonces: se dice lo que Rupix es (moneda digital, sin dueño, sin premine, 42 millones que nadie puede cambiar, cada vez más escasa) y no para qué se usa ni cuánto vale; el rumbo lo pone la gente. Commits `c9a3719` y `27f864a` (repo) y `a33b753` (web).

### La alarma de descalificados que no podía sonar
El 23-sep el auditor pidió vigilar los bloques descalificados. La alarma se hizo la noche del 25-sep (commit `0a76230`) y caminaba hacia atrás por la cadena seleccionada. Por construcción nunca podía ver un bloque descalificado, porque esos quedan fuera de esa cadena: dijo "OK" 134 veces sin poder sonar. El mensaje de su commit afirmaba que "habría cazado el bug del King el día 18"; era falso. El 26-sep el nodo empezó a registrar cada descalificación y la alarma pasó a leer ese registro; si no ve actividad, dice ERROR en vez de OK (commit `195940d`). Probada con un log falso. Falta la prueba de punta a punta en devnet.

### "El mempool no valida la escalera"
Una nota de trabajo (`NOTAS-H1-MEMPOOL.md`) decía que el mempool solo revisaba anti-spam y formato. Al leer el código el 26-sep resultó falso: al insertar una transacción, el mempool llama a la validación del consenso, que ejecuta `checkLevelRules`. Quedan pendientes un test que lo demuestre y el Nivel B (topes históricos). Commit `8167c10b`.

### El README que se quedó atrás
El 26-sep el README todavía decía que el fix del bug del King "saldría en v0.6.0", cuando ya había salido, y fechaba al tercer nodo externo (16-sep) en v0.6.0, cuando era v0.5.0. Además presentaba el primer Diamante real, el primer forjador externo y el primer Platino (14-sep) sin aclarar que fueron en testnets anteriores, no en la #4. Corregido en el commit `8167c10b`.

### El CHANGELOG sin su versión más importante
La v0.6.0 salió y el CHANGELOG pasó 6 días sin su entrada. Se agregó el 26-sep (commit `90995c9`).

### "Dos forjadores externos"
El CONTEXTO decía que había dos forjadores externos en la historia. Era uno: JC. Corregido el 26-sep (commit `b15cbf1`).

### "22 vulnerabilidades"
Un plan viejo hablaba de 22 vulnerabilidades en las dependencias; el README dice 0 según govulncheck. El 26-sep se agregó al CONTEXTO un pendiente basado en ese plan viejo, sin verificar, y se quitó el mismo día (commit `be765fc`). Queda correr govulncheck otra vez para confirmar el 0.

### La devnet olvidada
La devnet de pruebas de v0.6.0 quedó prendida dos días en el seed, con 1.8 GB de RAM y su puerto P2P abierto a internet. Se apagó el 26-sep y quedó escrita la regla: las devnets solo corren mientras se usan (commit `8d6884f`).

### La falsa alarma del explorer
El 26-sep se creyó que el explorer mostraba nombres viejos de la escalera ("Zafiro", "Esmeralda"). Venía de una copia vieja en el espacio de trabajo del asistente: el explorer real ya decía Diamante, Platino, Rodio y Kings. La lección: verificar contra la fuente viva antes de corregir.

### "Un halving cada décadas"
El comentario del parámetro más visible de la economía, en `params.go`, decía que el halving de mainnet ocurría cada "~décadas". Son **~16 meses**: 42 millones de bloques a un bloque por segundo son unos 486 días. Lo encontró el auditor en su barrido del 27-sep. La emisión siempre estuvo bien (el test `TestTotalSupply` suma exactamente 42M); lo que mentía era el comentario.

### La constante de 150 que "definía la emisión"
Al revisar ese comentario apareció `constants.BlocksPerHalving = 150`, con un comentario que decía que definía la emisión y el calendario de niveles. Nadie la usaba: el consenso toma el valor de cada red (100,000 en testnet, 42 millones en mainnet). Un revisor la habría leído como si el halving fuera cada 150 bloques. Se eliminó el 27-sep.

### La página del explorer que se quedó en 10,000
El explorer sirve su página desde una carpeta del servidor, y el repo tenía otra copia. El 27-sep resultó que la del repo estaba vieja: decía que el halving de la testnet era cada 10,000 bloques. La viva decía 100,000, que es lo correcto. Si alguien hubiera desplegado la del repo, la escalera se habría mostrado mal. Se sincronizaron y quedó escrito cuál es la fuente.

### El explorer que nadie cuidaba y el nodo v0.3.0 dormido
El 27-sep, al versionar la operación del seed, apareció que el explorer llevaba desde el 9-sep lanzado a mano: su servicio estaba muerto y tras un reinicio no habría vuelto. Y el servicio del nodo v0.3.0 seguía habilitado, apuntando a la misma carpeta y puerto que el nodo actual: al reiniciar se habrían peleado. Nadie lo vio porque todo funcionaba. Se arregló antes del reinicio del kernel y el servicio viejo se guardó, no se borró.

### El checkpoint que habría partido la red
El 18-sep los checkpoints pasaron su prueba en devnet. El 27-sep, al preparar el primero real sobre el Diamante de JC, se releyó el código: rechaza cualquier bloque con el DAA del checkpoint y otro hash. En la devnet había un solo minero y nunca hubo dos bloques con el mismo DAA; en la red real, con dos mineros, sí puede haberlos. Un checkpoint en el lugar equivocado habría dejado a los nodos nuevos sin poder sincronizar. Se encontró antes de publicar nada.

### Los 1,000 que no salían
Mandar 100 RUPIX desde el seed tardó 9 segundos; mandar 1,000 se cortaba a los 2 minutos exactos. En lugar de subir el tiempo de espera y seguir, se midió: armar el envío tardó 2.2, 6.9, 16.0, 28.6, 44.2 y 64.1 segundos para 100 a 600 RUPIX. Duplicar el monto cuadruplicaba el tiempo. La causa estaba en la wallet heredada: recalcula la comisión rearmando toda la transacción por cada pedazo que agrega, y el minero tenía 78,329 pedazos de 0.25 y 0.5. No era la red. Se explicó con números antes de arreglarlo. La noche siguiente se arregló: la comisión se estima en tiempo lineal durante la selección y la exacta se calcula una sola vez al final. Misma wallet, mismo método: los 1,000 pasaron de cortarse a los 120 segundos a salir en 0.82.

### El gitignore que escondía la wallet
El `.gitignore` tenía la línea `rupixwallet` para ignorar el binario compilado. Sin la barra inicial, esa línea también tapaba la carpeta `cmd/rupixwallet`: `git add` ahí fallaba en silencio. Se descubrió el 28-sep porque un commit del arreglo de la wallet nunca ocurrió y la medición siguiente compiló el código viejo, dando los mismos tiempos de siempre. La moraleja quedó en el método: después de cada commit se verifica en GitHub que de verdad exista, y la medición imprime de qué commit salió el binario.

### El medio RUPIX del halving 2
El 28-sep escribimos "el Gold emitido cuadró con la regla al entero exacto" y "nunca hay Gold de más". Al día siguiente, revisando los mismos números para la web: la regla daba 82,025.5, el nodo tenía 81,915.87, y con 110 quemados más una recompensa sin cobrar el nodo debía tener como máximo 81,915.38. Había 0.5 RUPIX de más. El auditor lo explicó con el código: cada bloque cobra según su propio DAA score, no según el del bloque que lo mergea; cuatro bloques minados en 199,99x y cobrados pasado el 200,000 conservan los 0.25. La emisión por era no es exactamente bloques × recompensa; es eso más un exceso acotado en cada frontera. Unos pocos RUPIX en toda la vida de la cadena, como Bitcoin tampoco emite exactamente 21M. La lección no es el medio RUPIX: es que "al entero exacto" se escribió sin haber restado todo lo que había que restar. Se corrigió en README, LOGROS y la web, y `TestTotalSupply` ahora dice "por calendario" y documenta la cota.

### El CI que decía rojo por cosas de otro
El 30-sep, verificando la release v0.6.1, el workflow `Tests` de GitHub salió en rojo. Al mirar el historial: llevaba rojo en cada push desde hacía semanas y nadie lo había leído, mientras `go test ./...` pasaba en el seed. Reproducido paso por paso: `gofmt` limpio, `go vet` limpio, la suite completa limpia; lo que fallaba eran piezas heredadas de Kaspa (sus "stability tests", un `go get -d` viejo) y, escondidos entre ellas, dos avisos reales de `staticcheck` que sí eran nuestros. Uno de ellos era un bug pequeño en la wallet: el output de quema se agregaba al mock de la transacción *después* de armarlo, así que nunca contaba en la comisión estimada; un colchón de 100 rupias lo tapaba desde hacía semanas. Un CI que siempre está rojo no avisa de nada, y lo que avisaba de verdad quedó enterrado. El workflow heredado quedó guardado en `.github/workflows-retirados/`; el nuevo corre solo lo que es de Rupix, para que el verde signifique algo.

### La verificación que no podía fallar
Al publicar la especificación, un bucle corría cada test citado y mostraba `ok`. Los diecinueve dieron `ok`. Pero cada línea decía `[no tests to run]`: el `head -1` tomaba la primera línea que devuelve `go test ./domain/...`, la del paquete raíz, donde ningún test se llama así. Una verificación que no puede fallar no verifica nada. Se repitió con `-v` buscando `--- PASS: <nombre>` y entonces sí apareció lo que había que ver: `TestPOW` no existía como test que corre, estaba en `t.Skip`. La lección es doble: la comprobación tiene que poder decir que no, y un `Skip` sale verde igual que un `PASS`.

### El test que no era idempotente
Un bloque de comandos se pegó dos veces y el script de parche insertó `DefaultAppDir` y `languageSubCmd` por segunda vez: el código dejó de compilar. La comprobación "¿ya está el texto viejo?" no sirve cuando el texto nuevo contiene al viejo. Desde entonces cada inserción comprueba la marca nueva antes de tocar nada, y una doble corrida no rompe.

### La forja se acepta en el bloque siguiente
El primer intento del test de topes decía que el Diamante 2,100,000 "no se contó": el bloque entró, pero el conteo guardado no subió. No era un bug: en un DAG las transacciones de un bloque las acepta el bloque que lo mergea, no él mismo. Ya estaba escrito en el test del mempool ("el siguiente bloque acepta las forjas") y se había olvidado. Lo que salió de reescribirlo valió más que el test: el builder honesto simula el virtual y se niega a incluir una forja que rompa el tope, y un bloque fabricado a mano con ella se rechaza entero al insertarlo.

*(30-sep, tarde: esa última frase era el hueco. Ver "El veneno del tope".)*

### El veneno del tope
"Un bloque que exceda el tope se rechaza entero" sonaba a la regla más dura posible. El auditor vio lo que eso permite: si el bloque envenenado llega a ser punta, cada bloque honesto que lo mergee o construya encima se rechaza con él. Una forja de 10 Gold para tirar a los mineros honestos. La regla correcta es la que ya usábamos para toda transacción inválida por UTXO: el bloque entra y la transacción, sola, no se acepta. Sin efectos colaterales: el Gold sigue vivo, el sello no cambia, nadie más pierde. La lección: la severidad de un rechazo no es una virtud; en un DAG, rechazar un bloque es castigar a quien lo mergea, y eso lo puede provocar cualquiera.

### Archivos completos, no parches
El primer arreglo del tope se aplicó con un heredoc y varios `sed` encadenados en el seed. Uno de ellos no encontró su ancla, no dijo nada, y el código quedó a medias: `mergeSetHashes[0]` en un mergeset vacío, pánico en el primer bloque después del génesis. ER lo dijo claro: "no me gusta parchar en términos breves". Desde entonces, cuando se toca consenso, viaja el archivo completo, con su hash comprobado al llegar, y el test se corre con `-v` esperando `--- PASS: <nombre>`. Un parche que puede fallar en silencio no es más rápido: es más lento, porque el fallo aparece después y lejos.

### "Todavía nadie preguntó"
Al pasar `TestTopeDeDiamantesEnBloqueReal` a la regla nueva, dos rondas se fueron en afirmar que un bloque era UTXOValid cuando el consenso decía `UTXOPendingVerification`. No era un veredicto: en un DAG, el UTXO de un bloque solo se resuelve si está en la cadena seleccionada; un hermano que empata en peso, o un hijo construido solo sobre él, se quedan en "todavía nadie preguntó". La prueba correcta hace lo que haría un minero honesto: construir sobre la punta actual **y** el bloque dudoso a la vez; ese bloque es el más pesado, el virtual lo sigue, y ahí sí hay respuesta. El auditor lo dijo mejor: *el estado de un bloque fuera de la cadena seleccionada no es veredicto; es la trampa clásica al escribir tests sobre un DAG, y dos rondas es barato por aprenderla.*

### El exit que decía dos cosas
`go test ./domain/... | grep -v '^ok'` con `pipefail` devuelve 1 cuando el `grep` no encuentra nada (todo ok) y también cuando `go test` falla. La misma cifra para el mejor y el peor caso. Y en ese mismo bloque un tecleo (`&<`) mandó la cadena a segundo plano y corrió la suite en paralelo con la copia del archivo. Se repitió con `go test` a un archivo y su código de salida solo, y el filtro aparte. Es la tercera vez que la lección es la misma: una verificación tiene que poder decir que no, y tiene que decir solo una cosa.

### Los trabajadores huérfanos del fuzzer
La primera noche de fuzzing el seed llegó a carga 22 sobre 4 núcleos. `pkill -f fuzz-noche.sh` mataba el script, pero los procesos que de verdad gastan CPU se llaman `.test -test.fuzzworker`, y cada reinicio dejaba los anteriores vivos. Tres arranques, nueve huérfanos. La lección es de siempre con otra cara: antes de reiniciar algo, comprobar que lo anterior murió de verdad (`pgrep` del nombre real, no del que uno cree), y correr lo pesado con `nice` y en su propia copia de trabajo (`git worktree`) para no pisar la rama en la que se sigue trabajando.

### Repetir una verdad no la hace más verdad
El 2-oct, ER lo dijo claro: "ya me lo dijiste muchas veces". Tenía razón. Una verdad incómoda (el revisor con nombre) dicha tres veces en una noche deja de ser información y se vuelve ruido; peor, hace que lo demás suene negativo cuando no lo es. Lo que hay que decir se dice una vez, bien dicho, se escribe donde corresponde (MAINNET.md), y no se vuelve a traer hasta que haya novedad. La honestidad incluye saber callarse.

### Primero se copia la evidencia, luego se limpia
El fuzzer dejó su primer hallazgo (un caso de 9 bytes) en la copia de trabajo de la noche. El bloque de la mañana hacía `git worktree remove --force` y después `cp`: en ese orden. El archivo desapareció con la copia y el único rastro era "nil pointer", sin saber dónde. Se recuperó porque el fuzzer sabe volver (lo encontró de nuevo en 27 segundos), pero pudo no ser así. Regla: cualquier limpieza va **después** de poner a salvo lo que se quiere conservar, y el bloque se lee dos veces antes de mandarlo cuando borra algo.

### El fuzzer encontró en 31 minutos lo que ningún test nuestro buscaba
Teníamos 347 tests y ninguno mandaba basura de 9 bytes al conversor de mensajes de red. El fuzzer no sabe de reglas de Rupix; sabe mutar bytes hasta que algo cruje. Crujió un conversor heredado que ni habíamos leído, en un camino (recepción de red) donde un pánico apaga el proceso. La lección no es "había un bug": es que las pruebas que escribe uno prueban lo que uno imaginó; la máquina prueba lo que uno no imaginó. Los dos hacen falta, y el fuzzing se queda corriendo cada noche.

### Un fuzzer que compara el código consigo mismo no prueba nada
El 5-oct, al escribir el último objetivo de fuzzing (la escalera), la tentación era "generar transacciones y ver que no haga pánico". Eso solo prueba que no se cae; no prueba que decida bien. Lo que vale es un **oráculo escrito aparte**, desde la especificación y sin mirar el validador, y que el fuzzer busque un caso donde los dos discrepen. Si el oráculo y el código se parecen porque uno se copió del otro, están de acuerdo también en los errores. Regla: toda prueba de "veredicto" necesita una segunda fuente de verdad independiente; si no la hay, la prueba está midiendo coherencia, no corrección.

### No se le cambian los archivos a un proceso que los está leyendo
El fuzz nocturno corre en `/root/rupixd` leyendo `tools/fuzz-noche.sh` y compilando cada objetivo cuando le toca. Mergear en esa copia a medio camino habría cambiado el script debajo del `sh` que lo ejecuta y el código debajo del `go test` que viene. Por eso los pushes de la noche del 5-oct salieron desde un worktree aparte (`/root/rupixd-level`) y la copia principal se pone al día cuando el fuzz termine. Regla: el checkout donde corre algo largo se congela hasta que termine; lo demás se hace en otro worktree.

### "Todo guardado" solo cuando lo vi en `git fetch`
El 6-oct a la 01:18 mandé el bundle del cierre del 5-oct (LOGROS, dos lecciones de MEMORIA, CONTEXTO) y seguí con otras cosas. ER nunca corrió ese bloque: la conversación se fue a otro tema y yo di por hecho que sí. Esa misma noche escribí "todo guardado" dos veces. Se descubrió el 7-oct, al ir a escribir el cierre siguiente y no encontrar la sección anterior. El trabajo se recuperó del bundle, pero la afirmación fue falsa. Regla: "verificado en GitHub" significa que yo corrí `git fetch origin` y vi el hash; ninguna otra cosa cuenta, y menos mi memoria de haber mandado algo.

### El reemplazo que no encontró su objetivo y se calló
El 7-oct, un script que cambiaba la firma de una función no la encontró (gofmt la había partido en tres líneas), no avisó, y cambió solo las llamadas. El resultado compiló, pasó los tests, y `go vet` quedó rojo. Encima, el bloque del seed llevaba `;` en vez de `&&` entre el vet y el merge, así que el merge pasó con vet rojo y `main` quedó en rojo hasta el arreglo siguiente. Dos reglas: todo reemplazo de texto afirma que encontró lo que buscaba (`assert`), y un bloque de merge o release es una sola cadena de `&&` de principio a fin: un paso rojo no deja pasar al siguiente.

### `git fetch` a la rama que está activa se rechaza
Dos veces la misma noche: `git fetch bundle rama:rama` con `rama` ya en checkout. Git lo rechaza, el `&&` corta, y lo que sigue parece que corrió pero no. Regla: antes de traer un bundle, `git checkout main`; después, `git checkout rama`. Y leer la salida completa, no solo la última línea.

### La lista de archivos de una release se escribe una vez y se sigue siempre
14-oct: `guide.html` (la guía de la web en inglés) se quedó en v0.6.3 durante dos releases porque cada vez "actualicé las guías" de memoria y solo toqué `guia.html`. "Todo en los dos idiomas, siempre" no se cumple de memoria: se cumple con una lista. Ahora está en OPERACIONES ("Publicar una release") y se recorre entera, con `grep` de la versión anterior en todo el repo y en toda la web antes de publicar.

### Una herramienta que puede destruir se prueba lejos del seed, y se niega ante lo que no creó
16-oct: el instalador de un comando, recién escrito, se corrió en el seed 1 (ER tenía la sesión del seed abierta; el comando era para la máquina nueva). Reemplazó el servicio del nodo y el seed quedó en DAA 0 diez minutos. Nada se perdió porque `ops/systemd/` guardaba el `.service` desde el 27-sep. Reglas que salen de aquí: (1) todo lo que instala o reemplaza **muestra el plan y pide confirmación**, y **se niega** si encuentra algo que no creó; (2) una herramienta nueva que toca servicios se estrena en una máquina que no sea el seed, nunca al revés; (3) los comandos que mando para "la máquina nueva" empiezan con una comprobación de hostname (`test "$(hostname)" != rupix-seed-1`) hasta que exista la máquina nueva.

### En la urgencia también vale la regla del checkout del fuzz
16-oct: para restaurar el seed hice `git pull` en `/root/rupixd` mientras corría el fuzz #8. El commit solo tocaba docs y un script, así que no pasó nada, pero la regla existe para no tener que comprobarlo: el worktree `/root/rupixd-rel` estaba a un `cd` de distancia.

### Tres bundles con el mismo nombre son dos de más
7-oct: mandé tres `contexto-v07.bundle` distintos en una hora; ER subió el primero creyendo que era el último y `main` quedó a medias hasta el día siguiente. Cada bundle lleva nombre propio y único (`king-script.bundle`), y el bloque que lo consume comprueba el sha256 del que corresponde.

### Una herramienta de verificación distingue "no lo puedo comprobar" de "está mal"
21-oct: `rupixwallet verificar` pintó FALLO en los checkpoints #1 y #2 al primer nodo externo que lo corrió (JC), cuando su nodo estaba perfecto: esos bloques son anteriores a su punto de poda y ya no se pueden releer por RPC, aunque el nodo los exigió al sincronizar. Un FALLO falso en la primera pantalla que ve un recién llegado cuesta más que un bug: cuesta la confianza. Regla: toda comprobación que no se pueda hacer se reporta como AVISO con la razón, nunca como FALLO; FALLO se reserva para lo que se comprobó y está mal.

### "Reproducible" significa que nada de la máquina entra al binario
22-oct: la v0.6.7 dio 4/4 DIFIERE en nuestra propia verificación. Mismo código, mismo Go, mismas banderas; 8 KB distintos. Con `CGO_ENABLED=1` y `-extldflags=-static`, el enlace final lo hace el gcc/glibc del sistema, y GitHub cambió su runner a GCC 15.2 mientras el seed sigue en 13.3. Seis releases habían dado 4/4 solo porque las dos máquinas tenían el mismo sistema: la reproducibilidad era una coincidencia, no una propiedad. Primer intento (v0.6.8): `CGO_ENABLED=0`. **No compiló**: `go-secp256k1` y `go-muhash` son C, y lo afirmé sin comprobar las dependencias. Peor: di el paso de publicar sin candado y se publicó con la suite sin correr. Regla real: el sistema que enlaza se **declara y se fija** (runner `ubuntu-24.04`, nunca `latest`; el verificador exige ese mismo gcc); y la cadena de release lleva la suite y la publicación juntas, de modo que un rojo detiene el push por construcción, no por disciplina. Dos lecciones chicas de la misma noche: la rama de release se llama `rel-vX.Y.Z` (nombrarla igual que el tag hizo ambiguo el push), y una release que no pasa el 4/4 se marca «no usar» y se reemplaza, nunca se despliega "mientras tanto".

### Un encadenado que se espera a sí mismo, y cuatro días sin mirar el log
17-oct: dejé el fuzz #9 "encadenado" con `while pgrep -f "sh tools/fuzz-noche.sh"; do sleep 60; done; …`. La propia línea de comando del `sh -c` contiene esa cadena, así que `pgrep -f` se encontraba a sí mismo y el bucle nunca terminó. Nadie lo revisó hasta el 22-oct, cuando el auditor preguntó por las horas. Dos reglas: nada se "deja encadenado" sin comprobar al día siguiente que arrancó (un `tail` del log en la primera sesión); y para esperar a un proceso se usa su PID o un archivo testigo, nunca `pgrep -f` con una cadena que el propio esperador lleva encima.

---

*No confíes, verifica.*
