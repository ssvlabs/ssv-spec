package gloas

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/attestantio/go-eth2-client/spec/bellatrix"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/stretchr/testify/require"
)

// A BuilderIndex is a decimal string in JSON, as its doc says: no JSON number holds BuilderIndexSelfBuild exactly.
func TestBuilderIndex_JSON(t *testing.T) {
	b, err := json.Marshal(BuilderIndexSelfBuild)
	require.NoError(t, err)
	require.Equal(t, `"18446744073709551615"`, string(b))

	var dec BuilderIndex
	require.NoError(t, json.Unmarshal(b, &dec))
	require.Equal(t, BuilderIndexSelfBuild, dec)
}

func TestPayloadAttestationData_JSON(t *testing.T) {
	d := &PayloadAttestationData{
		BeaconBlockRoot:   phase0.Root{0x01, 0x02},
		Slot:              42,
		PayloadPresent:    true,
		BlobDataAvailable: false,
	}
	b, err := json.Marshal(d)
	require.NoError(t, err)
	// Lock the beacon-API wire form: snake_case keys, slot as a decimal string, root as 0x-hex.
	require.JSONEq(t, `{"beacon_block_root":"0x0102000000000000000000000000000000000000000000000000000000000000","slot":"42","payload_present":true,"blob_data_available":false}`, string(b))

	var dec PayloadAttestationData
	require.NoError(t, json.Unmarshal(b, &dec))
	require.Equal(t, d, &dec)
}

func TestPayloadAttestationMessage_JSON(t *testing.T) {
	m := &PayloadAttestationMessage{
		ValidatorIndex: 7,
		Data: &PayloadAttestationData{
			BeaconBlockRoot:   phase0.Root{0xaa},
			Slot:              9,
			PayloadPresent:    true,
			BlobDataAvailable: true,
		},
		Signature: phase0.BLSSignature{0xbb, 0xcc},
	}
	b, err := json.Marshal(m)
	require.NoError(t, err)
	dataJSON, err := json.Marshal(m.Data)
	require.NoError(t, err)
	require.JSONEq(t, fmt.Sprintf(`{"validator_index":"7","data":%s,"signature":"%#x"}`, dataJSON, m.Signature), string(b))

	var dec PayloadAttestationMessage
	require.NoError(t, json.Unmarshal(b, &dec))
	require.Equal(t, m, &dec)
}

func TestProposerPreferences_JSON(t *testing.T) {
	p := &ProposerPreferences{
		DependentRoot:  phase0.Root{0x01, 0x02},
		ProposalSlot:   42,
		ValidatorIndex: 7,
		FeeRecipient:   bellatrix.ExecutionAddress{0xaa, 0xbb},
		TargetGasLimit: 36_000_000,
	}
	b, err := json.Marshal(p)
	require.NoError(t, err)
	// Lock the beacon-API wire form: snake_case keys, uint64 as decimal strings, root/address 0x-hex.
	require.JSONEq(t, fmt.Sprintf(
		`{"dependent_root":"%#x","proposal_slot":"42","validator_index":"7","fee_recipient":"%#x","target_gas_limit":"36000000"}`,
		p.DependentRoot, p.FeeRecipient), string(b))

	var dec ProposerPreferences
	require.NoError(t, json.Unmarshal(b, &dec))
	require.Equal(t, p, &dec)
}

func TestSignedProposerPreferences_JSON(t *testing.T) {
	s := &SignedProposerPreferences{
		Message: &ProposerPreferences{
			DependentRoot:  phase0.Root{0xaa},
			ProposalSlot:   9,
			ValidatorIndex: 3,
			FeeRecipient:   bellatrix.ExecutionAddress{0x11},
			TargetGasLimit: 30_000_000,
		},
		Signature: phase0.BLSSignature{0xbb, 0xcc},
	}
	b, err := json.Marshal(s)
	require.NoError(t, err)
	msgJSON, err := json.Marshal(s.Message)
	require.NoError(t, err)
	require.JSONEq(t, fmt.Sprintf(`{"message":%s,"signature":"%#x"}`, msgJSON, s.Signature), string(b))

	var dec SignedProposerPreferences
	require.NoError(t, json.Unmarshal(b, &dec))
	require.Equal(t, s, &dec)
}
