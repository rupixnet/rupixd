package dagconfig

import "github.com/rupixnet/rupixd/domain/consensus/model/externalapi"

// mustHash (Rupix) convierte el hash hexadecimal de un checkpoint publicado.
// Si el texto no es un hash valido, el nodo no arranca: mejor fallar al
// arrancar que correr con un checkpoint mal escrito.
func mustHash(hexHash string) *externalapi.DomainHash {
	h, err := externalapi.NewDomainHashFromString(hexHash)
	if err != nil {
		panic("checkpoint con hash invalido: " + hexHash + ": " + err.Error())
	}
	return h
}

// testnetCheckpoints (Rupix): los checkpoints publicados de la testnet.
// Cada uno esta anunciado en CHECKPOINTS.md con red, blue score, hash, fecha y
// version. Regla (v0.6.1): todo bloque con blue score >= X + MergeDepth debe
// tener a H en su pasado. Caducan todos juntos en TestnetParams.CheckpointsExpireDAAScore (una sola caducidad para la lista).
var testnetCheckpoints = []Checkpoint{
	// #1 — 29-sep-2026, testnet #4, v0.6.1. Punto de poda que el seed y el nodo de
	// la comunidad (JC) ya compartian, verificado desde los dos nodos por separado.
	{BlueScore: 86400, Hash: mustHash("7e2ece393c7d991c86e7ba915276cd85b5fc19e8647d5d197fa26bf116604fad")},
	// #2 — 7-oct-2026, testnet #4, v0.6.4. Punto de poda del seed (269,575 bloques encima al
	// publicarlo). Confirmacion externa: pendiente (ningun nodo ajeno encendido ese dia);
	// se anota en CHECKPOINTS.md cuando un nodo externo reporte el mismo pruningPointHash.
	{BlueScore: 691200, Hash: mustHash("ef79c0b3382489f8d4859608a86fe05411e60978e30fa9f3350272f26f8b9669")},
	// #3 — 22-oct-2026 (UTC), testnet #4, v0.6.7. Punto de poda que el seed y el nodo #2 de la
	// comunidad (JC, Windows, sincronizado desde cero el 19-oct) reportaron a la vez con el
	// mismo hash (virtual DAA 2,249,754 y 2,249,737); GetBlock desde los dos nodos: blue 1,987,200,
	// DAA 1,987,552. Primer checkpoint confirmado por un nodo ajeno antes de publicarse.
	{BlueScore: 1987200, Hash: mustHash("64305497e2210ec865b84eb98b5dfe5565d2f6a6af69498e0b6d8d465936356e")},
	// #4 — 10-nov-2026 (UTC), testnet #4, v0.7.0. Punto de poda del seed (virtual DAA 3,898,050):
	// blue 3,628,800, DAA 3,629,539 (bloque del 6-nov-2026 15:57 UTC). Publicado DESPUES de que
	// caducara la lista anterior (DAA 3,900,000): el hueco esta contado en CHECKPOINTS.md.
	// Confirmacion: segundo nodo de ER (laptop Windows, desde cero, 14-nov) tiene el hash en su cadena de
	// puntos de poda; confirmacion de un tercero pendiente. Tabla en CHECKPOINTS.md.
	{BlueScore: 3628800, Hash: mustHash("86e75db9138eb60bf61cb1c6a265270f2b5f95b0cac33cea95bf3fa3858a3738")},
	// #5 — 23-dic-2026 (UTC), testnet #4, v0.7.2. Punto de poda del seed (virtual DAA 7,609,884):
	// blue 7,344,000, DAA 7,345,747 (bloque del 20-dic-2026 05:02 UTC). Publicado DESPUES de que
	// caducara la lista anterior (DAA 5,600,000, ~29-nov): segundo hueco, contado en CHECKPOINTS.md.
	// Confirmacion: solo el seed al publicar; externa pendiente (tabla en CHECKPOINTS.md).
	{BlueScore: 7344000, Hash: mustHash("710dcd07005b62a06ce326c9972bb95e3e61c66768c26ba81ed49c7d3298023c")},
}
