package testingutils

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ssvlabs/ssv-spec/types/gloas"
)

// TestGloasAggregateAndProofFixedRoot pins the hash tree root of the testing Gloas aggregate and proof, which the
// aggregator signs (SIP #94 §2), to a fixed one. Its attestation is a progressive container with a progressive
// bitlist, and every other test takes the root from the SSZ library. The fixed root was computed by hand, outside
// this repository.
func TestGloasAggregateAndProofFixedRoot(t *testing.T) {
	root, err := TestingGloasAggregateAndProofV(TestingValidatorIndex, gloas.DataVersionGloas).HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, "fb0b963dd16940e85bd4b4b19829783fc3a7abb9b8060d92db49351199026f15", hex.EncodeToString(root[:]))
}
