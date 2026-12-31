package gloas

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	eth2gloas "github.com/attestantio/go-eth2-client/spec/gloas"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/herumi/bls-eth-go-binary/bls"
	"github.com/stretchr/testify/require"
)

// The devnet-8 fixtures are real Gloas data from the public glamsterdam-devnet-8 chain (mainnet preset): the
// finalized block of slot 144352 (TestingDevnet8SignedBeaconBlockSSZ) and its execution payload envelope, each as
// a beacon node of that network serves it. The two files are the fixtures of the SSV node's golden tests
// (ssvlabs/ssv, protocol/v2/types/gloas/testdata), fetched as SSZ from beacon.glamsterdam-devnet-8.ethpandaops.io:
// the block from /eth/v2/beacon/blocks/{block_id}, the envelope from
// /eth/v1/beacon/execution_payload_envelopes/{block_id}.
//
// The other values are that node's too. The block root (TestingDevnet8BeaconBlockRoot) is the root of
// /eth/v1/beacon/headers/144352. The public key is that of validator 84667, the block's proposer, in
// /eth/v1/beacon/states/{state_id}/validators/84667. The genesis validators root is in /eth/v1/beacon/genesis, and
// the fork version is GLOAS_FORK_VERSION in /eth/v1/config/spec.
//
// EIP-7688 and EIP-7916 change merkleization only, so a round trip cannot catch a wrong hash_tree_root. The tests
// below compare with the chain instead: the block's type is go-eth2-client's, and the chain is what tells whether
// that library's root is the right one. A root does not tell whether each field decodes under its own name, so
// TestBeaconBlockFieldsMatchChain compares fields.
const (
	devnet8BlockSlot             = 144352
	devnet8EnvelopeFile          = "devnet8_gloas_envelope_144352.ssz"
	devnet8ProposerPubKey        = "a2d358758c872ab8c0ec9faac8594cc18a3f23f7a74301b7890876d70844aca7337972624a13496c5b811585d926286d"
	devnet8GenesisValidatorsRoot = "bb4a1a9e3f7f4e10edcd734e4acc3b5ffd4f830efe0af2748fa458cfee5d2658"
)

// What the network's explorer records of the block, at dora.glamsterdam-devnet-8.ethpandaops.io/api/v1/slot/144352:
// the beacon node no longer serves a block that old. The block hash and the gas limit are the payload's, which
// the bid commits to.
const (
	devnet8ProposerIndex = 84667
	devnet8ParentRoot    = "22a00589b0c0b6a0752ff93d0d499b05e98bb57b8d46976011dce7fafd4303a9"
	devnet8StateRoot     = "96d0d5a2562b010f90702b6138987049bfafad0cffbb61e0870d9a8663f54acf"
	devnet8BlockHash     = "f4d461f7ca0ae853770436a681577c1514647089ba5ed36515962dd18130cc82"
	devnet8GasLimit      = 197264687
)

// devnet8GloasForkVersion is devnet-8's GLOAS_FORK_VERSION, the fork of slot 144352.
var devnet8GloasForkVersion = phase0.Version{0x80, 0x73, 0x31, 0x83}

// devnet8SignedBeaconBlock decodes the devnet-8 block and checks that it re-encodes to the same bytes.
func devnet8SignedBeaconBlock(t *testing.T) *SignedBeaconBlock {
	signed := &SignedBeaconBlock{}
	require.NoError(t, signed.UnmarshalSSZ(TestingDevnet8SignedBeaconBlockSSZ))
	reencoded, err := signed.MarshalSSZ()
	require.NoError(t, err)
	require.Equal(t, TestingDevnet8SignedBeaconBlockSSZ, reencoded, "the block must re-encode to the same bytes")
	require.EqualValues(t, devnet8BlockSlot, signed.Message.Slot)
	return signed
}

// sha256Pair hashes two 32-byte chunks into their parent, as SSZ merkleization does.
func sha256Pair(left, right [32]byte) [32]byte {
	return sha256.Sum256(append(left[:], right[:]...))
}

// TestBeaconBlockRootMatchesChain pins the block's hash_tree_root, the root the §4 proposer signs and the §6
// envelope refers to, to the chain's. The block's progressive body holds real data in three of its progressive
// lists: one attestation, two payload attestations and the bid's five blob KZG commitments.
//
// It also derives the signed block's root, which the chain does not publish, from the chain's block root and the
// block's signature by SHA-256 alone: the "signed beacon block devnet-8 chain root" spec vector expects that
// root, so that the vector, too, rests on the chain's root and not on a root this repository's codec computed.
func TestBeaconBlockRootMatchesChain(t *testing.T) {
	signed := devnet8SignedBeaconBlock(t)
	body := signed.Message.Body
	require.Len(t, body.Attestations, 1)
	require.Len(t, body.PayloadAttestations, 2)
	require.Len(t, body.SignedExecutionPayloadBid.Message.BlobKZGCommitments, 5)

	root, err := signed.Message.HashTreeRoot()
	require.NoError(t, err)
	require.EqualValues(t, TestingDevnet8BeaconBlockRoot, root, "the block's hash_tree_root must be the chain's")

	// A 96-byte signature merkleizes as four 32-byte chunks, the last one zero, and a signed block as its two
	// fields' roots.
	var chunks [4][32]byte
	for i := range 3 {
		copy(chunks[i][:], signed.Signature[32*i:])
	}
	signatureRoot := sha256Pair(sha256Pair(chunks[0], chunks[1]), sha256Pair(chunks[2], chunks[3]))
	signedRoot, err := signed.HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, sha256Pair(TestingDevnet8BeaconBlockRoot, signatureRoot), signedRoot,
		"the signed block's hash_tree_root must follow from the chain's block root")
}

// TestBeaconBlockFieldsMatchChain checks that the block's fields decode under their own names. The root cannot
// tell: two fields of one type that trade places in the type decode real data to the same bytes and the same root.
//
// The block's fields, and the bid's block hash and gas limit, are compared with the explorer's record. That record
// has neither the bid's value nor its execution payment, so those two are read from the block's bytes, at their
// places in consensus-specs' ExecutionPayloadBid.
func TestBeaconBlockFieldsMatchChain(t *testing.T) {
	block := devnet8SignedBeaconBlock(t).Message
	bid := block.Body.SignedExecutionPayloadBid.Message

	require.EqualValues(t, devnet8ProposerIndex, block.ProposerIndex)
	require.EqualValues(t, fixedRoot(t, devnet8ParentRoot), block.ParentRoot)
	require.EqualValues(t, fixedRoot(t, devnet8StateRoot), block.StateRoot)
	require.EqualValues(t, fixedRoot(t, devnet8BlockHash), bid.BlockHash)
	require.EqualValues(t, devnet8GasLimit, bid.GasLimit)
	require.EqualValues(t, devnet8BlockSlot, bid.Slot)
	require.Equal(t, block.ParentRoot, bid.ParentBlockRoot)

	// The bid starts with parent_block_hash, parent_block_root, block_hash and prev_randao (32 bytes each) and
	// fee_recipient (20), then gas_limit, builder_index, slot, value and execution_payment (8 each). The chain's
	// parent_block_root and block_hash find it in the block's bytes, and its gas_limit and slot confirm the place.
	known := bytes.Join([][]byte{bid.ParentBlockRoot[:], bid.BlockHash[:]}, nil)
	require.Equal(t, 1, bytes.Count(TestingDevnet8SignedBeaconBlockSSZ, known))
	bidBytes := TestingDevnet8SignedBeaconBlockSSZ[bytes.Index(TestingDevnet8SignedBeaconBlockSSZ, known)-32:]
	uint64At := func(offset int) uint64 { return binary.LittleEndian.Uint64(bidBytes[offset:]) }
	require.EqualValues(t, devnet8GasLimit, uint64At(148))
	require.EqualValues(t, devnet8BlockSlot, uint64At(164))

	require.EqualValues(t, uint64At(172), bid.Value)
	require.EqualValues(t, uint64At(180), bid.ExecutionPayment)
	require.NotEqual(t, bid.Value, bid.ExecutionPayment, "equal amounts would not tell the two fields apart")
}

// TestBeaconBlockProposerSignatureVerifies runs the check a beacon node runs on a submitted block: the proposer's
// BLS signature must verify over the block's signing root under DOMAIN_BEACON_PROPOSER at the slot's fork. The
// signature is the chain's own statement of the block root, so this holds only if the root computed here is the
// one the proposer signed. The domain and the signing root are built from go-eth2-client's containers.
func TestBeaconBlockProposerSignatureVerifies(t *testing.T) {
	require.NoError(t, bls.Init(bls.BLS12_381))
	require.NoError(t, bls.SetETHmode(bls.EthModeDraft07))

	signed := devnet8SignedBeaconBlock(t)
	root, err := signed.Message.HashTreeRoot()
	require.NoError(t, err)

	forkDataRoot, err := (&phase0.ForkData{
		CurrentVersion:        devnet8GloasForkVersion,
		GenesisValidatorsRoot: fixedRoot(t, devnet8GenesisValidatorsRoot),
	}).HashTreeRoot()
	require.NoError(t, err)
	// compute_domain: the domain type, which is zero for DOMAIN_BEACON_PROPOSER, then 28 bytes of the fork data root.
	var domain phase0.Domain
	copy(domain[4:], forkDataRoot[:28])
	signingRoot, err := (&phase0.SigningData{ObjectRoot: root, Domain: domain}).HashTreeRoot()
	require.NoError(t, err)

	pubKeyBytes, err := hex.DecodeString(devnet8ProposerPubKey)
	require.NoError(t, err)
	var pubKey bls.PublicKey
	require.NoError(t, pubKey.Deserialize(pubKeyBytes))
	// A copy of the signature: herumi's cgo bindings reject a pointer into a Go struct that holds Go pointers.
	var signature bls.Sign
	require.NoError(t, signature.Deserialize(append([]byte(nil), signed.Signature[:]...)))
	require.True(t, signature.VerifyByte(&pubKey, signingRoot[:]),
		"the proposer's signature must verify over the block's signing root")
}

// TestBlindedEnvelopeRootMatchesFullEnvelopeOnChainData checks the root equivalence that §6 envelope signing
// rests on (SIP #94 §6) on real data: the devnet-8 block's own envelope, with a payload of 112 transactions,
// blinds to the root the full envelope has. The full envelope is decoded with go-eth2-client's type, as this
// package does not define it.
//
// The envelope is an external builder's, and its key is not in the fixture, so the envelope's root cannot be
// pinned the way the block's is. What ties the fixture to the chain is the block: the envelope names the block's
// root and parent root, and the block's bid commits to the envelope's payload hash and execution-requests root.
// TestBlindedEnvelopeFixedRoot checks the equivalence against a fixed root, on a synthetic envelope.
func TestBlindedEnvelopeRootMatchesFullEnvelopeOnChainData(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", devnet8EnvelopeFile))
	require.NoError(t, err)
	signedEnvelope := &eth2gloas.SignedExecutionPayloadEnvelope{}
	require.NoError(t, signedEnvelope.UnmarshalSSZ(raw))
	reencoded, err := signedEnvelope.MarshalSSZ()
	require.NoError(t, err)
	require.Equal(t, raw, reencoded, "the envelope must re-encode to the same bytes")

	envelope := signedEnvelope.Message
	require.EqualValues(t, devnet8BlockSlot, envelope.Payload.SlotNumber)
	require.Len(t, envelope.Payload.Transactions, 112)

	fullRoot, err := envelope.HashTreeRoot()
	require.NoError(t, err)
	payloadRoot, err := envelope.Payload.HashTreeRoot()
	require.NoError(t, err)
	requestsRoot, err := envelope.ExecutionRequests.HashTreeRoot()
	require.NoError(t, err)

	// It is the envelope of the block whose root is pinned to the chain's.
	block := devnet8SignedBeaconBlock(t).Message
	bid := block.Body.SignedExecutionPayloadBid.Message
	require.Equal(t, TestingDevnet8BeaconBlockRoot, envelope.BeaconBlockRoot)
	require.Equal(t, block.ParentRoot, envelope.ParentBeaconBlockRoot)
	require.EqualValues(t, bid.BuilderIndex, envelope.BuilderIndex)
	require.Equal(t, bid.BlockHash, envelope.Payload.BlockHash)
	require.EqualValues(t, bid.ExecutionRequestsRoot, requestsRoot)

	blinded := &BlindedExecutionPayloadEnvelope{
		PayloadRoot:           payloadRoot,
		ExecutionRequestsRoot: requestsRoot,
		BuilderIndex:          BuilderIndex(envelope.BuilderIndex),
		BeaconBlockRoot:       envelope.BeaconBlockRoot,
		ParentBeaconBlockRoot: envelope.ParentBeaconBlockRoot,
	}
	blindedRoot, err := blinded.HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, fullRoot, blindedRoot, "the blinded envelope's hash_tree_root must be the full envelope's")
}
