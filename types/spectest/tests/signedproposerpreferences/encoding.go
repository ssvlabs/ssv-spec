package signedproposerpreferences

import (
	"encoding/hex"

	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// SignedProposerPreferencesEncoding tests encoding and decoding a SignedProposerPreferences object (SIP #94 §5).
//
// The container is go-eth2-client's (gloas.SignedProposerPreferences), so a root that the type computes would follow
// any change of it. The expected root is a fixed one instead, computed outside this repository from the consensus-specs
// definition of the container, by SHA-256 alone: no SSZ library computed it.
func SignedProposerPreferencesEncoding() *EncodingTest {

	s := testingutils.TestSignedProposerPreferences

	byts, err := s.MarshalSSZ()
	if err != nil {
		panic(err.Error())
	}
	root, err := hex.DecodeString("b5aba3d9abd49a9ced3fb420b89dd06f3fd40e1aae6cdc4d38a8874940a5f480")
	if err != nil {
		panic(err.Error())
	}

	return NewEncodingTest(
		"signed proposer preferences encoding",
		testdoc.SignedProposerPreferencesEncodingTestDoc,
		byts,
		[32]byte(root),
	)
}
