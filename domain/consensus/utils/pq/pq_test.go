package pq

import (
	"bytes"
	"testing"
)

// TestSLHDSA (Rupix, 17-dic-2026): tamanos exactos, derivacion determinista, firmar y
// verificar, y rechazo de todo lo alterado (firma, mensaje, clave) sin panic.
func TestSLHDSA(t *testing.T) {
	seed := bytes.Repeat([]byte{7}, SeedSize)
	pk, sk, err := DeriveKey(seed)
	if err != nil {
		t.Fatal(err)
	}
	if len(pk) != PublicKeySize {
		t.Fatalf("clave publica de %d bytes, esperaba %d", len(pk), PublicKeySize)
	}
	pk2, _, err := DeriveKey(seed)
	if err != nil || !bytes.Equal(pk, pk2) {
		t.Fatalf("misma semilla debe dar la misma clave")
	}
	if _, _, err := DeriveKey(seed[:10]); err == nil {
		t.Fatalf("semilla corta debe fallar")
	}
	msg := bytes.Repeat([]byte{0xab}, 32)
	firma, err := Sign(sk, msg)
	if err != nil {
		t.Fatal(err)
	}
	if len(firma) != SignatureSize {
		t.Fatalf("firma de %d bytes, esperaba %d", len(firma), SignatureSize)
	}
	if !Verify(pk, msg, firma) {
		t.Fatalf("una firma correcta debe verificar")
	}
	// Alteraciones: cada una debe fallar sin panic.
	mal := append([]byte{}, firma...)
	mal[100] ^= 1
	if Verify(pk, msg, mal) {
		t.Fatalf("firma alterada aceptada")
	}
	otro := append([]byte{}, msg...)
	otro[0] ^= 1
	if Verify(pk, otro, firma) {
		t.Fatalf("mensaje alterado aceptado")
	}
	pkMal := append([]byte{}, pk...)
	pkMal[0] ^= 1
	if Verify(pkMal, msg, firma) {
		t.Fatalf("clave alterada aceptada")
	}
	if Verify(pk[:31], msg, firma) || Verify(pk, msg, firma[:100]) || Verify(nil, nil, nil) {
		t.Fatalf("entradas mal formadas deben dar false")
	}
	// Dos llaves distintas no se verifican cruzadas.
	pkB, _, _ := GenerateKey()
	if Verify(pkB, msg, firma) {
		t.Fatalf("firma de A aceptada con clave de B")
	}
}
