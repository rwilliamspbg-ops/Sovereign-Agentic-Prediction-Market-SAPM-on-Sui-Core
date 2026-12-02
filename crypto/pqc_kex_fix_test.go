// SPDX-License-Identifier: Apache-2.0
package crypto

import (
	"bytes"
	"encoding/hex"
	"testing"

	kyber "github.com/cloudflare/circl/kem/kyber/kyber768"
)

func TestDecapsulateCiphertextLength(t *testing.T) {
	a, err := NewHybridKEX()
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewHybridKEX()
	if err != nil {
		t.Fatal(err)
	}
	shared, ct, err := a.Encapsulate(b.ExportPublic())
	if err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string][]byte{
		"nil":       nil,
		"empty":     {},
		"short":     ct[:len(ct)-1],
		"oversized": append(append([]byte{}, ct...), 0),
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("panic: %v", r)
				}
			}()
			if _, err := b.Decapsulate(a.ExportPublic(), bad); err == nil {
				t.Fatal("expected error")
			}
		})
	}
	if len(ct) != kyber.CiphertextSize {
		t.Fatal("unexpected ct size")
	}
	got, err := b.Decapsulate(a.ExportPublic(), ct)
	if err != nil || !bytes.Equal(got, shared) {
		t.Fatalf("valid control failed: %v", err)
	}
}

func TestDeriveSessionKeysNoAliasing(t *testing.T) {
	base := make([]byte, 0, 32)
	base = append(base, "SAPM hybrid kex v1"...)
	shared := bytes.Repeat([]byte{7}, 64)

	keys, err := DeriveSessionKeys(shared, nil, base, 32)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(keys.ClientWriteKey, keys.ServerWriteKey) {
		t.Fatal("client and server write keys identical")
	}
	if bytes.Equal(keys.ClientWriteKey, keys.ExporterKey) || bytes.Equal(keys.ServerWriteKey, keys.ExporterKey) {
		t.Fatal("exporter key collides with a write key")
	}
	for label, got := range map[string][]byte{
		"|client write": keys.ClientWriteKey,
		"|server write": keys.ServerWriteKey,
		"|exporter":     keys.ExporterKey,
	} {
		want, _ := DeriveSymmetricKey(shared, nil, append(append([]byte{}, base...), label...), 32)
		if !bytes.Equal(got, want) {
			t.Fatalf("label %q mis-derived", label)
		}
	}
	if !bytes.Equal(base[:cap(base)][len(base):], make([]byte, cap(base)-len(base))) {
		t.Fatal("infoBase backing array was mutated")
	}
}

func TestResumptionPSKInfoVector(t *testing.T) {
	base := make([]byte, 0, 32)
	base = append(base, "SAPM hybrid kex v1"...)
	shared := bytes.Repeat([]byte{7}, 64)
	got, err := DeriveResumptionPSK(shared, nil, base, 32)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := DeriveSymmetricKey(shared, nil, []byte("SAPM hybrid kex v1|resumption psk"), 32)
	if !bytes.Equal(got, want) {
		t.Fatalf("PSK info mismatch: %s", hex.EncodeToString(got))
	}
}
