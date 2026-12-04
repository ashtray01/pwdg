package pkcert

import (
	"crypto/mlkem"
	"encoding/pem"
	"fmt"
)

// PEM block types used for the post-quantum key pair.
const (
	MLKEMDecapsulationPEMType = "ML-KEM-768 DECAPSULATION KEY"
	MLKEMEncapsulationPEMType = "ML-KEM-768 ENCAPSULATION KEY"
)

// MLKEMKeyPair generates an ML-KEM-768 key pair (FIPS 203) and returns the
// decapsulation (secret) and encapsulation (public) keys as PEM blocks whose
// contents are the raw key bytes.
//
// X.509 support for post-quantum keys is not standardized yet, so these keys
// cannot be embedded in the self-signed certificates produced by this
// package. They are exported as standalone PEM files for future use, once
// PQ-enabled X.509 profiles and tooling become available.
func MLKEMKeyPair() (decapsulationPEM, encapsulationPEM []byte, err error) {
	decapsulationKey, err := mlkem.GenerateKey768()
	if err != nil {
		return nil, nil, fmt.Errorf("pkcert: generate ML-KEM-768 key: %w", err)
	}
	encapsulationKey := decapsulationKey.EncapsulationKey()

	decapsulationPEM = pem.EncodeToMemory(&pem.Block{
		Type:  MLKEMDecapsulationPEMType,
		Bytes: decapsulationKey.Bytes(),
	})
	encapsulationPEM = pem.EncodeToMemory(&pem.Block{
		Type:  MLKEMEncapsulationPEMType,
		Bytes: encapsulationKey.Bytes(),
	})
	return decapsulationPEM, encapsulationPEM, nil
}
