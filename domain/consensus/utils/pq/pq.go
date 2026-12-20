// Package pq (Rupix, 17-dic-2026): firmas post-cuanticas para Rupix.
//
// Esquema: SLH-DSA-SHA2-128s (NIST FIPS 205, «SPHINCS+»), elegido en CUANTICO.md porque su
// seguridad descansa solo en hashes (lo mismo que sostiene la mineria), la clave publica mide
// 32 bytes (cabe en una direccion normal) y el costo (firma de 7,856 bytes) lo paga quien
// gasta, no quien recibe. Implementacion: CIRCL (Cloudflare), via el registro de esquemas.
//
// Este paquete es la UNICA puerta a la libreria: consenso, wallet y tests pasan por aqui, y
// los tamanos se comprueban en tiempo de arranque para que un esquema equivocado reviente
// antes de tocar un bloque.
package pq

import (
	"crypto/rand"

	"github.com/cloudflare/circl/sign"
	"github.com/cloudflare/circl/sign/schemes"
	"github.com/pkg/errors"
)

const (
	// Nombre es el identificador del esquema en el registro de CIRCL.
	Nombre = "SLH-DSA-SHA2-128s"
	// PublicKeySize es el tamano exacto de la clave publica (bytes): cabe donde hoy cabe una
	// clave Schnorr de 32 bytes.
	PublicKeySize = 32
	// SignatureSize es el tamano exacto de una firma (bytes).
	SignatureSize = 7856
	// SeedSize es el tamano de la semilla de la que se deriva un par de llaves. CIRCL v1.6.5
	// usa 64 bytes para SLH-DSA-128s (el primer borrador decia 48 y la guardia de arranque lo
	// detuvo en el seed el 20-dic-2026: para eso esta).
	SeedSize = 64
)

var esquema sign.Scheme

func init() {
	esquema = schemes.ByName(Nombre)
	if esquema == nil {
		panic("pq: la libreria no trae " + Nombre)
	}
	if esquema.PublicKeySize() != PublicKeySize || esquema.SignatureSize() != SignatureSize || esquema.SeedSize() != SeedSize {
		panic("pq: tamanos inesperados para " + Nombre + ": la libreria no es la que Rupix espera")
	}
}

// PublicKey es una clave publica SLH-DSA serializada (PublicKeySize bytes).
type PublicKey []byte

// PrivateKey es una clave privada SLH-DSA serializada. Nunca sale de la wallet.
type PrivateKey []byte

// GenerateKey crea un par de llaves con aleatoriedad del sistema.
func GenerateKey() (PublicKey, PrivateKey, error) {
	var seed [SeedSize]byte
	if _, err := rand.Read(seed[:]); err != nil {
		return nil, nil, errors.Wrap(err, "pq: sin aleatoriedad")
	}
	return DeriveKey(seed[:])
}

// DeriveKey deriva un par de llaves de una semilla de SeedSize bytes, de forma determinista:
// misma semilla, mismas llaves. La wallet la obtiene de la frase semilla (ver cmd/rupixwallet).
func DeriveKey(seed []byte) (PublicKey, PrivateKey, error) {
	if len(seed) != SeedSize {
		return nil, nil, errors.Errorf("pq: la semilla debe medir %d bytes, mide %d", SeedSize, len(seed))
	}
	pk, sk := esquema.DeriveKey(seed)
	pkb, err := pk.MarshalBinary()
	if err != nil {
		return nil, nil, errors.Wrap(err, "pq: clave publica")
	}
	skb, err := sk.MarshalBinary()
	if err != nil {
		return nil, nil, errors.Wrap(err, "pq: clave privada")
	}
	return PublicKey(pkb), PrivateKey(skb), nil
}

// Sign firma un mensaje (en Rupix, el hash de firma de la transaccion, 32 bytes).
func Sign(sk PrivateKey, mensaje []byte) ([]byte, error) {
	k, err := esquema.UnmarshalBinaryPrivateKey(sk)
	if err != nil {
		return nil, errors.Wrap(err, "pq: clave privada invalida")
	}
	firma := esquema.Sign(k, mensaje, nil)
	if len(firma) != SignatureSize {
		return nil, errors.Errorf("pq: firma de %d bytes, esperaba %d", len(firma), SignatureSize)
	}
	return firma, nil
}

// Verify comprueba una firma. Devuelve false (nunca panic) ante cualquier entrada mal formada:
// es lo que el consenso necesita para rechazar sin caerse.
func Verify(pk PublicKey, mensaje, firma []byte) bool {
	if len(pk) != PublicKeySize || len(firma) != SignatureSize {
		return false
	}
	k, err := esquema.UnmarshalBinaryPublicKey(pk)
	if err != nil {
		return false
	}
	return esquema.Verify(k, mensaje, firma, nil)
}
