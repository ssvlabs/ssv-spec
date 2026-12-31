package blindedexecutionpayloadenvelope

import (
	"encoding/hex"

	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
)

// BlindedExecutionPayloadEnvelopeFixedRoot tests the root of the blinded form of a populated full envelope
// against a fixed root (SIP #94 §6). The two sub-roots and the expected root were computed outside this
// repository from the full envelope (a populated Gloas ExecutionPayload and ExecutionRequests), by a standalone
// SSZ merkleization written from the consensus-specs Gloas container definitions and EIP-7495/EIP-7916; the
// full and the blinded envelope have that same root.
func BlindedExecutionPayloadEnvelopeFixedRoot() *EncodingTest {
	envelope := &gloas.BlindedExecutionPayloadEnvelope{
		PayloadRoot:           mustRoot("bd9f333c21682a6916ee593b371a180600100806820b178abfec46ce2adc8086"),
		ExecutionRequestsRoot: mustRoot("cef4197d01ef29ad70c7e9f4e3889ab4bdd44f5df5da042f9ea9cdd89c34184d"),
		BuilderIndex:          gloas.BuilderIndexSelfBuild,
		BeaconBlockRoot:       mustRoot("b0b1b2b3b4b5b6b7b8b9babbbcbdbebfc0c1c2c3c4c5c6c7c8c9cacbcccdcecf"),
		ParentBeaconBlockRoot: mustRoot("b1b2b3b4b5b6b7b8b9babbbcbdbebfc0c1c2c3c4c5c6c7c8c9cacbcccdcecfd0"),
	}
	byts, err := envelope.MarshalSSZ()
	if err != nil {
		panic(err.Error())
	}

	return NewEncodingTest(
		"blinded execution payload envelope fixed root",
		testdoc.BlindedExecutionPayloadEnvelopeFixedRootTestDoc,
		byts,
		mustRoot("46bb11ca0fff8b9f9761d5b3ba72dbf0dbb860ee1d1130cbd913a7a9c440311c"),
	)
}

func mustRoot(s string) phase0.Root {
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != len(phase0.Root{}) {
		panic("invalid root " + s)
	}
	return phase0.Root(b)
}
