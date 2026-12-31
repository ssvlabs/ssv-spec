package gloas

import (
	_ "embed"

	bitfield "github.com/OffchainLabs/go-bitfield"
	"github.com/attestantio/go-eth2-client/spec/altair"
	"github.com/attestantio/go-eth2-client/spec/bellatrix"
	"github.com/attestantio/go-eth2-client/spec/capella"
	"github.com/attestantio/go-eth2-client/spec/deneb"
	"github.com/attestantio/go-eth2-client/spec/electra"
	eth2gloas "github.com/attestantio/go-eth2-client/spec/gloas"
	"github.com/attestantio/go-eth2-client/spec/phase0"
)

// TestingParentRoot and TestingStateRoot are the fixture block's parent and state roots: non-zero and distinct,
// so a §6 envelope whose parent_beacon_block_root is not taken from the block's parent root gets another root
// (SIP #94 §6).
var (
	TestingParentRoot = phase0.Root{0x70, 0x61, 0x72, 0x65, 0x6e, 0x74}
	TestingStateRoot  = phase0.Root{0x73, 0x74, 0x61, 0x74, 0x65}
)

// TestingBeaconBlock returns a minimal self-build Gloas BeaconBlock for the slot, with the required
// fixed-size body fields populated so it round-trips through SSZ. The bid is for the block's slot and parent,
// as the proposer value check requires (SIP #94 §4), and commits the execution-requests root of an empty
// ExecutionRequests; the §6 blinded envelope derived from the decided block copies that same root straight
// from the bid (SIP #94 §6), so its post-consensus signing root is well-defined. For use in tests.
func TestingBeaconBlock(slot phase0.Slot) *BeaconBlock {
	requestsRoot, err := (&ExecutionRequests{}).HashTreeRoot()
	if err != nil {
		panic(err.Error())
	}
	return &BeaconBlock{
		Slot: slot,
		// == testingutils.TestingValidatorIndex (gloas can't import testingutils): must match the duty's
		// validator so the proposer-index value check (SIP #94 §4) accepts the fixture block.
		ProposerIndex: 1,
		ParentRoot:    TestingParentRoot,
		StateRoot:     TestingStateRoot,
		Body: &BeaconBlockBody{
			ETH1Data:      &phase0.ETH1Data{BlockHash: make([]byte, 32)},
			SyncAggregate: &altair.SyncAggregate{SyncCommitteeBits: bitfield.NewBitvector512()},
			SignedExecutionPayloadBid: &SignedExecutionPayloadBid{Message: &ExecutionPayloadBid{
				ParentBlockRoot:       TestingParentRoot,
				BuilderIndex:          BuilderIndexSelfBuild,
				Slot:                  slot,
				ExecutionRequestsRoot: requestsRoot,
			}},
			ParentExecutionRequests: &ExecutionRequests{},
		},
	}
}

// TestingBlockLists is the number of elements in each of a block's limited lists (see ValidateListLimits), for
// TestingBeaconBlockWithLists.
type TestingBlockLists struct {
	ProposerSlashings, AttesterSlashings, Attestations, Deposits, VoluntaryExits, BLSToExecutionChanges int
	PayloadAttestations                                                                                 int
	WithdrawalRequests, ConsolidationRequests, BuilderDepositRequests, BuilderExitRequests              int
	BlobKZGCommitments                                                                                  int
	// AttestingIndices1 and AttestingIndices2 are the numbers of attesting indices in the first and in the second
	// attestation of each attester slashing.
	AttestingIndices1, AttestingIndices2 int
	// AggregationBits is the number of aggregation bits of each attestation. Zero stands for one.
	AggregationBits uint64
}

// TestingBeaconBlockWithLists returns TestingBeaconBlock for the slot with the given number of elements in each
// of its limited lists. The elements are empty but complete, so the block encodes. For use in tests.
func TestingBeaconBlockWithLists(slot phase0.Slot, lists TestingBlockLists) *BeaconBlock {
	attestationData := func() *phase0.AttestationData {
		return &phase0.AttestationData{Source: &phase0.Checkpoint{}, Target: &phase0.Checkpoint{}}
	}
	header := func() *phase0.SignedBeaconBlockHeader {
		return &phase0.SignedBeaconBlockHeader{Message: &phase0.BeaconBlockHeader{}}
	}
	indexedAttestation := func(attestingIndices int) *eth2gloas.IndexedAttestation {
		return &eth2gloas.IndexedAttestation{AttestingIndices: make([]uint64, attestingIndices), Data: attestationData()}
	}

	block := TestingBeaconBlock(slot)
	body := block.Body
	for i := 0; i < lists.ProposerSlashings; i++ {
		body.ProposerSlashings = append(body.ProposerSlashings, &phase0.ProposerSlashing{SignedHeader1: header(), SignedHeader2: header()})
	}
	for i := 0; i < lists.AttesterSlashings; i++ {
		body.AttesterSlashings = append(body.AttesterSlashings, &eth2gloas.AttesterSlashing{
			Attestation1: indexedAttestation(lists.AttestingIndices1),
			Attestation2: indexedAttestation(lists.AttestingIndices2),
		})
	}
	aggregationBits := max(lists.AggregationBits, 1)
	for i := 0; i < lists.Attestations; i++ {
		body.Attestations = append(body.Attestations, &eth2gloas.Attestation{
			AggregationBits: bitfield.NewBitlist(aggregationBits),
			Data:            attestationData(),
			CommitteeBits:   bitfield.NewBitvector64(),
		})
	}
	for i := 0; i < lists.Deposits; i++ {
		proof := make([][]byte, 33)
		for j := range proof {
			proof[j] = make([]byte, 32)
		}
		body.Deposits = append(body.Deposits, &phase0.Deposit{
			Proof: proof,
			Data:  &phase0.DepositData{WithdrawalCredentials: make([]byte, 32)},
		})
	}
	for i := 0; i < lists.VoluntaryExits; i++ {
		body.VoluntaryExits = append(body.VoluntaryExits, &phase0.SignedVoluntaryExit{Message: &phase0.VoluntaryExit{}})
	}
	for i := 0; i < lists.BLSToExecutionChanges; i++ {
		body.BLSToExecutionChanges = append(body.BLSToExecutionChanges, &capella.SignedBLSToExecutionChange{Message: &capella.BLSToExecutionChange{}})
	}
	for i := 0; i < lists.PayloadAttestations; i++ {
		body.PayloadAttestations = append(body.PayloadAttestations, &PayloadAttestation{
			AggregationBits: bitfield.NewBitvector512(),
			Data:            &PayloadAttestationData{},
		})
	}

	requests := body.ParentExecutionRequests
	for i := 0; i < lists.WithdrawalRequests; i++ {
		requests.Withdrawals = append(requests.Withdrawals, &electra.WithdrawalRequest{})
	}
	for i := 0; i < lists.ConsolidationRequests; i++ {
		requests.Consolidations = append(requests.Consolidations, &electra.ConsolidationRequest{})
	}
	for i := 0; i < lists.BuilderDepositRequests; i++ {
		requests.BuilderDeposits = append(requests.BuilderDeposits, &BuilderDepositRequest{WithdrawalCredentials: make([]byte, 32)})
	}
	for i := 0; i < lists.BuilderExitRequests; i++ {
		requests.BuilderExits = append(requests.BuilderExits, &BuilderExitRequest{})
	}

	bid := body.SignedExecutionPayloadBid.Message
	bid.BlobKZGCommitments = make([]deneb.KZGCommitment, lists.BlobKZGCommitments)
	return block
}

// TestingExternalBuilderIndex is a non-self-build BuilderIndex for the §4 external-bid path — any value
// other than BuilderIndexSelfBuild marks the bid as won by an external builder.
const TestingExternalBuilderIndex = BuilderIndex(3)

// TestingBeaconBlockExternalBuild returns the minimal Gloas block of TestingBeaconBlock but with an
// external-builder bid (BuilderIndex != BuilderIndexSelfBuild) that pays feeRecipient: the §4 path where produce
// yields a bare block and no envelope, so the decided value's payload_root is zero. The proposer value check
// accepts the block only if feeRecipient is the validator's (SIP #94 §4). For use in tests.
func TestingBeaconBlockExternalBuild(slot phase0.Slot, feeRecipient bellatrix.ExecutionAddress) *BeaconBlock {
	blk := TestingBeaconBlock(slot)
	bid := blk.Body.SignedExecutionPayloadBid.Message
	bid.BuilderIndex = TestingExternalBuilderIndex
	bid.FeeRecipient = feeRecipient
	return blk
}

// TestingDevnet6SignedBeaconBlockSSZ is a real Gloas SignedBeaconBlock (slot 66) captured from lighthouse v8.2.0
// on glamsterdam-devnet-6; its ParentExecutionRequests carries the EIP-8282 five-list ExecutionRequests (all
// empty). For use in tests.
//
//go:embed testdata/devnet6_gloas_block.ssz
var TestingDevnet6SignedBeaconBlockSSZ []byte

// TestingDevnet8SignedBeaconBlockSSZ is a real Gloas SignedBeaconBlock from glamsterdam-devnet-8 (mainnet preset):
// the finalized block of slot 144352, as a beacon node of that network serves it. Beyond the devnet-6 block it has
// a second payload attestation, an external bid with five blob KZG commitments, and a root that the chain
// confirms (TestingDevnet8BeaconBlockRoot). For use in tests.
//
//go:embed testdata/devnet8_gloas_block_144352.ssz
var TestingDevnet8SignedBeaconBlockSSZ []byte

// TestingDevnet8BeaconBlockRoot is the chain's root of that block,
// 0x1f6c7bd0c7a6dc446057bacc566df52117dbfb3ee586148948271d6821cf22f1: the root of the network's header for slot
// 144352, and so the hash_tree_root of the BeaconBlock that its proposer signed. For use in tests.
var TestingDevnet8BeaconBlockRoot = phase0.Root{
	0x1f, 0x6c, 0x7b, 0xd0, 0xc7, 0xa6, 0xdc, 0x44, 0x60, 0x57, 0xba, 0xcc, 0x56, 0x6d, 0xf5, 0x21,
	0x17, 0xdb, 0xfb, 0x3e, 0xe5, 0x86, 0x14, 0x89, 0x48, 0x27, 0x1d, 0x68, 0x21, 0xcf, 0x22, 0xf1,
}
