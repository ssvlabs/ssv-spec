package gloas

import (
	"encoding/hex"
	"testing"

	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/stretchr/testify/require"
)

// Roots of populatedFullEnvelope, computed outside this repository by a standalone SSZ merkleization written from
// the consensus-specs Gloas container definitions and EIP-7495/EIP-7916 (Python standard library only, checked
// against the published progressive SSZ test vectors). They are written out so that the blinded-to-full root
// equivalence is tested against a fixed root, as SIP #94 §6 requires, and not only by comparing two roots this
// repository's dependencies derive.
const (
	fixedFullEnvelopeRoot      = "46bb11ca0fff8b9f9761d5b3ba72dbf0dbb860ee1d1130cbd913a7a9c440311c"
	fixedPayloadRoot           = "bd9f333c21682a6916ee593b371a180600100806820b178abfec46ce2adc8086"
	fixedExecutionRequestsRoot = "cef4197d01ef29ad70c7e9f4e3889ab4bdd44f5df5da042f9ea9cdd89c34184d"
)

func fixedRoot(t *testing.T, s string) phase0.Root {
	b, err := hex.DecodeString(s)
	require.NoError(t, err)
	var r phase0.Root
	require.Len(t, b, len(r))
	copy(r[:], b)
	return r
}

// TestBlindedEnvelopeFixedRoot checks the full envelope, its payload and its execution requests, and the blinded
// envelope built from the two fixed sub-roots, against the fixed roots above (SIP #94 §6).
func TestBlindedEnvelopeFixedRoot(t *testing.T) {
	full := populatedFullEnvelope(t)
	want := fixedRoot(t, fixedFullEnvelopeRoot)

	fullRoot, err := full.HashTreeRoot()
	require.NoError(t, err)
	require.EqualValues(t, want, fullRoot, "full envelope root")

	payloadRoot, err := full.Payload.HashTreeRoot()
	require.NoError(t, err)
	require.EqualValues(t, fixedRoot(t, fixedPayloadRoot), payloadRoot, "payload root")

	requestsRoot, err := populatedExecutionRequests().HashTreeRoot()
	require.NoError(t, err)
	require.EqualValues(t, fixedRoot(t, fixedExecutionRequestsRoot), requestsRoot, "execution requests root")

	blinded := &BlindedExecutionPayloadEnvelope{
		PayloadRoot:           fixedRoot(t, fixedPayloadRoot),
		ExecutionRequestsRoot: fixedRoot(t, fixedExecutionRequestsRoot),
		BuilderIndex:          BuilderIndexSelfBuild,
		BeaconBlockRoot:       full.BeaconBlockRoot,
		ParentBeaconBlockRoot: full.ParentBeaconBlockRoot,
	}
	blindedRoot, err := blinded.HashTreeRoot()
	require.NoError(t, err)
	require.EqualValues(t, want, blindedRoot, "blinded envelope root")
}
