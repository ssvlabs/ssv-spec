package gloas

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/attestantio/go-eth2-client/spec/bellatrix"
	"github.com/attestantio/go-eth2-client/spec/electra"
	eth2gloas "github.com/attestantio/go-eth2-client/spec/gloas"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/stretchr/testify/require"
)

// TestBuilderRequestAuthMatchesGoEth2Client checks the two containers that this package defines and go-eth2-client
// has too: a value's encoding must decode into go-eth2-client's type, encode back to the same bytes, and hash to
// the same root. Both sides are merkleized by the same library (dynamic-ssz), so this pins the containers' shape
// and tags, not the library.
func TestBuilderRequestAuthMatchesGoEth2Client(t *testing.T) {
	auth := &BuilderRequestAuth{Data: filled(0x72, 300), Slot: 66}

	for _, tc := range []struct {
		name string
		ours sszContainer
		ref  sszContainer
	}{
		{"BuilderRequestAuth", auth, &eth2gloas.BuilderRequestAuth{}},
		{
			"SignedBuilderRequestAuth",
			&SignedBuilderRequestAuth{Message: auth, Signature: filledSignature(0x76)},
			&eth2gloas.SignedBuilderRequestAuth{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			encoded, err := tc.ours.MarshalSSZ()
			require.NoError(t, err)
			root, err := tc.ours.HashTreeRoot()
			require.NoError(t, err)

			require.NoError(t, tc.ref.UnmarshalSSZ(encoded), "decode into go-eth2-client spec/gloas type")
			refEncoded, err := tc.ref.MarshalSSZ()
			require.NoError(t, err)
			require.Equal(t, encoded, refEncoded, "encoding must match go-eth2-client spec/gloas")
			refRoot, err := tc.ref.HashTreeRoot()
			require.NoError(t, err)
			require.Equal(t, refRoot, root, "hash_tree_root must match go-eth2-client spec/gloas")
		})
	}
}

// sszContainer is what the test above needs of a container, ssv-spec's or go-eth2-client's.
type sszContainer interface {
	MarshalSSZ() ([]byte, error)
	UnmarshalSSZ(data []byte) error
	HashTreeRoot() ([32]byte, error)
}

// TestBlindedEnvelopeRootMatchesGoEth2ClientFullEnvelope pins the root equivalence that §6 envelope signing
// rests on (SIP #94 §6): the blinded envelope, which carries hash_tree_root(payload) and
// hash_tree_root(execution_requests) in place of the two fields, must hash to the same root as the full
// ExecutionPayloadEnvelope, or the cluster's signature would not verify for the envelope the beacon node
// publishes. The full types are go-eth2-client's, as this package does not define them.
//
// Both roots come from the same library here too. TestBlindedEnvelopeFixedRoot checks them against a fixed root
// produced independently, as SIP #94 §6 also asks, and TestBlindedEnvelopeRootMatchesFullEnvelopeOnChainData
// checks the equivalence on a real envelope.
func TestBlindedEnvelopeRootMatchesGoEth2ClientFullEnvelope(t *testing.T) {
	full := populatedFullEnvelope(t)
	fullRoot, err := full.HashTreeRoot()
	require.NoError(t, err)
	payloadRoot, err := full.Payload.HashTreeRoot()
	require.NoError(t, err)
	requestsRoot, err := full.ExecutionRequests.HashTreeRoot()
	require.NoError(t, err)

	blinded := &BlindedExecutionPayloadEnvelope{
		PayloadRoot:           payloadRoot,
		ExecutionRequestsRoot: requestsRoot,
		BuilderIndex:          full.BuilderIndex,
		BeaconBlockRoot:       full.BeaconBlockRoot,
		ParentBeaconBlockRoot: full.ParentBeaconBlockRoot,
	}
	blindedRoot, err := blinded.HashTreeRoot()
	require.NoError(t, err)

	require.Equal(t, fullRoot, blindedRoot,
		"blinded envelope hash_tree_root must match the full go-eth2-client ExecutionPayloadEnvelope's")
}

// filled returns n bytes counting up from seed, so that populated fields hold distinct data.
func filled(seed byte, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = seed + byte(i)
	}
	return b
}

func filledRoot(seed byte) (r phase0.Root) {
	copy(r[:], filled(seed, len(r)))
	return r
}

func filledSignature(seed byte) (s phase0.BLSSignature) {
	copy(s[:], filled(seed, len(s)))
	return s
}

func filledPubKey(seed byte) (p phase0.BLSPubKey) {
	copy(p[:], filled(seed, len(p)))
	return p
}

func filledAddress(seed byte) (a bellatrix.ExecutionAddress) {
	copy(a[:], filled(seed, len(a)))
	return a
}

// populatedExecutionRequests returns Gloas execution requests with all five lists non-empty; the deposits are
// enough to spill into a progressive list's third subtree.
func populatedExecutionRequests() *ExecutionRequests {
	requests := &ExecutionRequests{
		Withdrawals: []*electra.WithdrawalRequest{
			{SourceAddress: filledAddress(0x90), ValidatorPubkey: filledPubKey(0x91), Amount: 1},
			{SourceAddress: filledAddress(0x92), ValidatorPubkey: filledPubKey(0x93), Amount: 2},
		},
		Consolidations: []*electra.ConsolidationRequest{
			{SourceAddress: filledAddress(0x94), SourcePubkey: filledPubKey(0x95), TargetPubkey: filledPubKey(0x96)},
		},
		BuilderDeposits: []*BuilderDepositRequest{
			{Pubkey: filledPubKey(0x97), WithdrawalCredentials: filled(0x98, 32), Amount: 3, Signature: filledSignature(0x99)},
			{Pubkey: filledPubKey(0x9a), WithdrawalCredentials: filled(0x9b, 32), Amount: 4, Signature: filledSignature(0x9c)},
		},
		BuilderExits: []*BuilderExitRequest{
			{SourceAddress: filledAddress(0x9d), Pubkey: filledPubKey(0x9e)},
		},
	}
	for i := byte(0); i < 6; i++ {
		requests.Deposits = append(requests.Deposits, &electra.DepositRequest{
			Pubkey:                filledPubKey(0x80 + i),
			WithdrawalCredentials: filled(0x81+i, 32),
			Amount:                32_000_000_000,
			Signature:             filledSignature(0x82 + i),
			Index:                 uint64(i),
		})
	}
	return requests
}

// populatedFullEnvelope returns go-eth2-client's full ExecutionPayloadEnvelope with a populated payload and the
// populated requests above. The payload is built through its JSON form: its base fee is a type from a module
// this one does not import directly.
func populatedFullEnvelope(t *testing.T) *eth2gloas.ExecutionPayloadEnvelope {
	hex := func(b []byte) string { return fmt.Sprintf("%#x", b) }
	payloadJSON, err := json.Marshal(map[string]any{
		"parent_hash":      hex(filled(0xa0, 32)),
		"fee_recipient":    hex(filled(0xa1, 20)),
		"state_root":       hex(filled(0xa2, 32)),
		"receipts_root":    hex(filled(0xa3, 32)),
		"logs_bloom":       hex(filled(0xa4, 256)),
		"prev_randao":      hex(filled(0xa5, 32)),
		"block_number":     "100",
		"gas_limit":        "36000000",
		"gas_used":         "21000",
		"timestamp":        "1700000000",
		"extra_data":       hex(filled(0xa6, 8)),
		"base_fee_per_gas": "7",
		"block_hash":       hex(filled(0xa7, 32)),
		"transactions":     []string{hex(filled(0xa8, 40)), hex(filled(0xa9, 3)), hex(filled(0xaa, 120))},
		"withdrawals": []map[string]string{
			{"index": "1", "validator_index": "2", "address": hex(filled(0xab, 20)), "amount": "3"},
			{"index": "4", "validator_index": "5", "address": hex(filled(0xac, 20)), "amount": "6"},
		},
		"blob_gas_used":     "131072",
		"excess_blob_gas":   "262144",
		"block_access_list": hex(filled(0xad, 50)),
		"slot_number":       "66",
	})
	require.NoError(t, err)
	payload := &eth2gloas.ExecutionPayload{}
	require.NoError(t, json.Unmarshal(payloadJSON, payload))

	return &eth2gloas.ExecutionPayloadEnvelope{
		Payload:               payload,
		ExecutionRequests:     populatedExecutionRequests(),
		BuilderIndex:          BuilderIndexSelfBuild,
		BeaconBlockRoot:       filledRoot(0xb0),
		ParentBeaconBlockRoot: filledRoot(0xb1),
	}
}
