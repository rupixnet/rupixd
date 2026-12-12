# Rupix y los ordenadores cuánticos: exposición real, opciones y regla de migración

**Escrito el 12-dic-2026 (testnet #4, v0.7.1). Estado: propuesta para decidir antes de la versión candidata a mainnet.** English summary at the end.

Este documento existe porque la pregunta llegó ("¿y si un ordenador cuántico rompe las firmas?") y la respuesta honesta tiene tres partes: cuánto nos afecta de verdad, qué podemos hacer antes de nacer, y qué pasará con quien no se mueva. No vende miedo ni vende inmunidad.

## 1. Qué se rompe y qué no

Un ordenador cuántico suficientemente grande (todavía no existe; las estimaciones serias van de 5 a 15 años, con algunos fabricantes hablando de sistemas tolerantes a fallos hacia 2029) podría **calcular la clave privada a partir de la clave pública** de las firmas de curva elíptica (secp256k1, Schnorr y ECDSA), que son las que Rupix hereda de Kaspa y usa todo el ecosistema.

- **Lo que sí se rompería:** las firmas. Quien tenga tu clave pública podría gastar tus monedas.
- **Lo que no se rompe:** la minería (kHeavyHash: un cuántico solo da una ventaja de raíz cuadrada, como a cualquier hash), los hashes de bloques y transacciones, la escalera de gemas como regla, la quema, el conteo sellado. La cadena seguiría siendo válida; lo que cambiaría es **quién puede gastar**.

## 2. Nuestra exposición, sin tapujos: es mayor que la de otras redes

En Kaspa, y por tanto en Rupix, **la dirección es la clave pública** (pay-to-pubkey: el script de salida contiene los 32 bytes de la clave Schnorr). En redes donde la dirección es un hash de la clave, la clave solo se revela al gastar, así que las monedas quietas están a salvo hasta el primer gasto. En la nuestra, **la clave queda expuesta desde que recibes**. El día que exista la máquina, el 100 % del Gold y de las gemas en direcciones clásicas sería alcanzable, no solo las monedas "viejas".

Esto no es un defecto de Kaspa ni nuestro: es una decisión de diseño con ventajas (direcciones más simples, verificación más barata). Pero obliga a decir la verdad: **Rupix hoy no está preparado**, y la preparación tiene que venir antes de mainnet, no después.

## 3. La ventaja de no haber nacido

Las redes grandes tienen que convencer a millones de personas de mover fondos a direcciones nuevas. Nosotros podemos **nacer con la puerta post-cuántica abierta** y con la regla de migración escrita antes del bloque 1. Es una de las pocas cosas en las que llegar después es una ventaja.

## 4. Las opciones (estándares NIST de 2024, implementados en Go por Cloudflare CIRCL)

| | SLH-DSA (FIPS 205, «SPHINCS+») | ML-DSA (FIPS 204, «Dilithium») |
|---|---|---|
| Se apoya en | **Solo hashes** (lo mismo que ya sostiene la minería) | Retículos (matemática más nueva) |
| Clave pública | **32 bytes** (128s) | 1,312 bytes (44) / 1,952 (65) |
| Firma | 7,856 bytes (128s) / 17,088 (128f) | 2,420 bytes (44) / 3,309 (65) |
| Firmar | Lento (del orden de un segundo en 128s) | Rápido |
| Verificar | Rápido | Rápido |
| Madurez | La más conservadora: sus supuestos son los de SHA-2 | Más nueva; es el estándar «principal» de NIST |

Lo que esto significa en Rupix, con las reglas que ya tenemos (masa: 1 gramo por byte de transacción, 10 por byte de script de salida; bloque máximo 500,000 gramos; transacción estándar máxima 100,000; quema 1,000 rupias + 10 por byte):

- **Con SLH-DSA-128s la dirección sigue siendo de 32 bytes**: la salida pesa lo mismo que hoy; lo que crece es el **gasto** (≈ 7.9 KB por firma). Un gasto PQ quema ≈ 80,000 rupias (0.0008 RUPIX) y caben ~60 por bloque, ~12 firmas por transacción estándar.
- **Con ML-DSA la clave pública va en la salida**: con pay-to-pubkey cada dirección pesaría 1.3 KB × 10 gramos = 13,000 gramos **por salida**, y las direcciones serían ilegibles. Habría que pasar a pay-to-hash para ML-DSA, que es otro cambio de diseño encima.

**Recomendación (Claude, 12-dic-2026): SLH-DSA-SHA2-128s.** Razones: la seguridad descansa en lo mismo que la minería (hashes); la clave pública cabe en una dirección normal; el costo lo paga quien gasta, no quien recibe; y es la opción que menos cambia lo que ya existe. El precio es que un gasto PQ pesa unas 100 veces más que uno clásico: aceptable para una red que mina un bloque por segundo y que quema por byte.

## 5. Cómo entraría en el código (sin cambiar lo que ya existe)

1. **Una familia nueva de versiones de script**: hoy las versiones 0–4 son Gold y las cuatro gemas con firma clásica. Se reservan las versiones **16–20** para Gold, Diamante, Platino, Rodio y Kings **con firma SLH-DSA**. Misma escalera, mismas reglas de forja; solo cambia cómo se firma el gasto. La forja de una gema PQ exige quemar 10 del nivel anterior **del mismo tipo de firma** (no se mezclan), para que el conteo sellado siga siendo uno por nivel y tipo.
2. **Direcciones** con prefijo propio (`rupixq:` / `rupixtestq:`), mismo tamaño que hoy (32 bytes de clave).
3. **Wallet**: generar llaves PQ a partir de la misma frase semilla (derivación distinta, documentada), firmar, mostrar en `balance` y `historial` qué parte del saldo está en direcciones PQ.
4. **Tests**: vectores oficiales de FIPS 205; gasto clásico → PQ, PQ → PQ, forja PQ; rechazo de firmas mezcladas; masa y quema calculadas.
5. **Especificación**: sección nueva con cada regla y su test; la revisión abierta (regla 12) la mira antes de la candidata.

Nada de esto toca las direcciones clásicas: siguen funcionando igual. Quien quiera moverse, se mueve; quien no, no.

## 6. La regla de migración (escrita antes de nacer, como los checkpoints)

- **Señal de alarma**: cuando se publique y reproduzca de forma independiente la rotura de una clave de curva elíptica de al menos 128 bits de seguridad efectiva (o una demostración equivalente avalada por NIST), Rupix declara el **periodo de migración** el mismo día en todos los canales.
- **Periodo de migración**: 12 meses desde la declaración. Durante ese tiempo la wallet avisa en cada `balance` qué saldo sigue en direcciones clásicas y cómo moverlo con un solo comando.
- **Lo que no pasa, ni entonces**: nadie congela, mueve ni rescata fondos ajenos. Quien no migre queda expuesto, igual que en cualquier red; la regla «nadie puede congelar ni revertir fondos, ni nosotros» no se rompe ni por esto. Se dice así, con todas sus letras, desde hoy.
- **Lo que sí puede pasar por el proceso público** («Cómo cambia Rupix», MAINNET §3b): que una versión futura deje de aceptar firmas clásicas en bloques nuevos, con dos meses de aviso y confirmación de nodos ajenos. Eso no confisca nada: las monedas siguen ahí para quien tenga su clave PQ; solo cierra la puerta vieja.

## 7. Qué decide ER y cuándo

1. **Algoritmo**: SLH-DSA-128s (recomendado) o ML-DSA-44 (más chico, más nuevo, obliga a pay-to-hash).
2. **Cuándo entra**: en testnet #5 (v0.8.x), antes de la versión candidata, para que no cuente como cambio de consenso en la candidata (regla 2) y para que la revisión abierta lo vea.
3. **Si entra en las 17 reglas**: como parte de la 16 («parámetros congelados y explicados»): «Rupix nace con direcciones post-cuánticas opcionales y la regla de migración publicada».

Lo que no haremos: anunciar «Rupix es resistente a la cuántica». Lo honesto es: **Rupix nace con la puerta abierta y la regla escrita; cruzarla es decisión de cada quien.**

---

## English summary

A large enough quantum computer (none exists yet; serious estimates say 5–15 years) could derive private keys from the elliptic-curve public keys Rupix inherits from Kaspa. Mining (hashes) and the chain itself are not broken; who can spend is. Our exposure is **larger** than in hash-address networks: in Kaspa/Rupix the address *is* the public key, so every balance is exposed from the moment it receives funds. Rupix has one advantage: it has not launched mainnet, so it can be born with an optional post-quantum address type and the migration rule written before block 1. Options: SLH-DSA (FIPS 205; hash-based; 32-byte public key, ~7.9 KB signature) or ML-DSA (FIPS 204; lattice; 1.3 KB public key, ~2.4 KB signature). Recommendation: **SLH-DSA-SHA2-128s**, because its security rests on hashes like mining does, the public key fits a normal address, and the cost (≈0.0008 RUPIX burned per spend, ~60 spends per block) is paid by the spender. Implementation: script versions 16–20 (Gold and the four gems with SLH-DSA), `rupixq:` addresses, wallet support, official test vectors, specification section. Migration rule: on an independently reproduced break of a ≥128-bit elliptic-curve key, a 12-month migration period is declared the same day on every channel; nobody freezes, moves or rescues anyone's funds, not even then; a future version may stop accepting classic signatures only through the public process (MAINNET §3b). We will not claim "quantum resistant": Rupix is born with the door open and the rule written; walking through it is everyone's own decision.

*No confíes, verifica. ER y Claude · Don't trust, verify. ER and Claude*
