package proposerpreferences

import (
	"encoding/hex"

	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// ProposerPreferencesEncoding tests encoding and decoding a ProposerPreferences object (SIP #94 §5).
//
// The container is go-eth2-client's (gloas.ProposerPreferences), so a root that the type computes would follow any
// change of it. The expected root is a fixed one instead, computed outside this repository from the consensus-specs
// definition of the container, by SHA-256 alone: no SSZ library computed it.
func ProposerPreferencesEncoding() *EncodingTest {

	p := testingutils.TestProposerPreferences

	byts, err := p.MarshalSSZ()
	if err != nil {
		panic(err.Error())
	}
	root, err := hex.DecodeString("67243defb8fd5cc27e9df10d1c89b80484bb839e3f8b0ca59a3af04825fba527")
	if err != nil {
		panic(err.Error())
	}

	return NewEncodingTest(
		"proposer preferences encoding",
		testdoc.ProposerPreferencesEncodingTestDoc,
		byts,
		[32]byte(root),
	)
}
