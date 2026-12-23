package soroauth_test

import (
	"crypto/sha256"
	"testing"

	"github.com/stellar/go-stellar-sdk/keypair"

	"github.com/soroauth/soroauth-go/internal/readmesnippets"
	"github.com/soroauth/soroauth-go/signertest"
)

// TestDocumentedExampleSignerConformance runs the signer that
// docs/adding-a-signer.md points at through the shared Signer conformance
// suite. The example lives in internal/readmesnippets with the other
// documented code; its test lives here, in the package that owns those
// snippets, so a documented implementation cannot drift out of the Signer
// contract unnoticed.
func TestDocumentedExampleSignerConformance(t *testing.T) {
	kp, err := keypair.FromRawSeed(sha256.Sum256([]byte("soroauth-doc-example-signer")))
	if err != nil {
		t.Fatalf("deriving the example keypair: %v", err)
	}
	signertest.Run(t, signertest.Config{
		Signer:        readmesnippets.NewExampleSigner(kp),
		Deterministic: true,
	})
}
