package payloadattestationmessage

import (
	"encoding/hex"

	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// PayloadAttestationMessageEncoding tests encoding and decoding a PayloadAttestationMessage object (SIP #94 §3).
//
// The container is go-eth2-client's (gloas.PayloadAttestationMessage), so a root that the type computes would follow
// any change of it. The expected root is a fixed one instead, computed outside this repository from the consensus-specs
// definition of the container, by SHA-256 alone: no SSZ library computed it.
func PayloadAttestationMessageEncoding() *EncodingTest {

	m := testingutils.TestPayloadAttestationMessage

	byts, err := m.MarshalSSZ()
	if err != nil {
		panic(err.Error())
	}
	root, err := hex.DecodeString("7dab6721c69c296c40d842d79198f52adeedc3753eb30bc0c2484b6b14d45e68")
	if err != nil {
		panic(err.Error())
	}

	return NewEncodingTest(
		"payload attestation message encoding",
		testdoc.PayloadAttestationMessageEncodingTestDoc,
		byts,
		[32]byte(root),
	)
}
