package maxmsgsize

import (
	"github.com/OffchainLabs/go-bitfield"
	"github.com/attestantio/go-eth2-client/spec/altair"
	eth2gloas "github.com/attestantio/go-eth2-client/spec/gloas"
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
)

// The largest values of the aggregator and of the sync committee contribution. With MaxSizeBeaconVote, the
// committee's, and MaxSizeFullConsensusData, the proposer's, they are the limits that message validation sets on
// the full data of a consensus message (types.MaxFullDataSize).
const (
	// MaxSizeAggregatedAttestation is the size of the aggregate that the aggregator's limit allows for.
	MaxSizeAggregatedAttestation = types.MaxAggregatedAttestationSize // 131308
	// MaxSizeAggregatorConsensusData is the size of the largest aggregator value.
	MaxSizeAggregatorConsensusData = types.MaxAggregatorValueSize // 131644
	// MaxSizeSyncCommitteeContributionConsensusData is the size of the largest sync committee contribution value.
	MaxSizeSyncCommitteeContributionConsensusData = types.MaxSyncCommitteeContributionValueSize // 3608
)

// The largest proposal the beacon chain accepts is far below the proposer's limit, unless its parent payload holds
// many deposit requests, which the chain does not limit. It limits every other list of a Gloas block
// (gloas.BeaconBlock.ValidateListLimits), and the aggregation bits and attesting indices by a slot's committees.
const (
	// MaxSizeGloasProposalDataWithoutDepositRequests is the size of the largest GloasProposalData the beacon chain
	// accepts whose parent payload holds no deposit requests.
	MaxSizeGloasProposalDataWithoutDepositRequests = 2454408
	// SizeDepositRequest is what each deposit request of the parent payload adds to it.
	SizeDepositRequest = 192
	// MaxSizeGloasProposerConsensusDataWithoutDepositRequests is the size of the proposer value that holds that
	// proposal.
	MaxSizeGloasProposerConsensusDataWithoutDepositRequests = 2454636
)

// maxAggregatedAttestation is an aggregate of MaxSizeAggregatedAttestation bytes: its aggregation bits fill 131072
// bytes, the last bit of which is the bitlist's delimiter.
func maxAggregatedAttestation() *eth2gloas.Attestation {
	attestation := maxGloasAttestation().Attestation
	attestation.AggregationBits = bitfield.NewBitlist(131072*8 - 1)
	return attestation
}

func maxAggregatorConsensusData() *types.ValidatorConsensusData {
	aggregateAndProof := &eth2gloas.AggregateAndProof{
		AggregatorIndex: 1,
		Aggregate:       maxAggregatedAttestation(),
		SelectionProof:  phase0.BLSSignature([96]byte{1}),
	}
	dataSSZ, err := aggregateAndProof.MarshalSSZ()
	if err != nil {
		panic(err)
	}

	duty := maxValidatorDuty()
	duty.Type = types.BNRoleAggregator
	return &types.ValidatorConsensusData{
		Duty:    duty,
		Version: gloas.DataVersionGloas,
		DataSSZ: dataSSZ,
	}
}

func maxSyncCommitteeContributionConsensusData() *types.ValidatorConsensusData {
	contributions := types.Contributions{}
	for i := 0; i < 13; i++ {
		contributions = append(contributions, &types.Contribution{
			SelectionProofSig: [96]byte{1},
			Contribution: altair.SyncCommitteeContribution{
				Slot:              1,
				BeaconBlockRoot:   [32]byte{1},
				SubcommitteeIndex: 1,
				AggregationBits:   bitfield.NewBitvector128(),
				Signature:         phase0.BLSSignature([96]byte{1}),
			},
		})
	}
	dataSSZ, err := contributions.MarshalSSZ()
	if err != nil {
		panic(err)
	}

	duty := maxValidatorDuty()
	duty.Type = types.BNRoleSyncCommitteeContribution
	return &types.ValidatorConsensusData{
		Duty:    duty,
		Version: gloas.DataVersionGloas,
		DataSSZ: dataSSZ,
	}
}

// maxGloasProposalWithoutDepositRequests is the largest proposal the beacon chain accepts whose parent payload holds
// no deposit requests: every limited list of the block at its limit, and every attestation and attester slashing
// with a bit or an index for each validator of a slot's committees.
func maxGloasProposalWithoutDepositRequests() *gloas.GloasProposalData {
	block := gloas.TestingBeaconBlockWithLists(1, gloas.TestingBlockLists{
		ProposerSlashings:      gloas.MaxProposerSlashings,
		AttesterSlashings:      gloas.MaxAttesterSlashings,
		Attestations:           gloas.MaxAttestations,
		Deposits:               gloas.MaxDeposits,
		VoluntaryExits:         gloas.MaxVoluntaryExits,
		BLSToExecutionChanges:  gloas.MaxBLSToExecutionChanges,
		PayloadAttestations:    gloas.MaxPayloadAttestations,
		WithdrawalRequests:     gloas.MaxWithdrawalRequestsPerPayload,
		ConsolidationRequests:  gloas.MaxConsolidationRequestsPerPayload,
		BuilderDepositRequests: gloas.MaxBuilderDepositRequestsPerPayload,
		BuilderExitRequests:    gloas.MaxBuilderExitRequestsPerPayload,
		BlobKZGCommitments:     gloas.MaxBlobCommitmentsPerBlock,
		AttestingIndices1:      gloas.MaxAttestingIndices,
		AttestingIndices2:      gloas.MaxAttestingIndices,
		AggregationBits:        maxBeaconChainAggregationBits,
	})
	return &gloas.GloasProposalData{Block: block, PayloadRoot: phase0.Root{1}}
}

func maxGloasProposerConsensusDataWithoutDepositRequests() *types.ValidatorConsensusData {
	dataSSZ, err := maxGloasProposalWithoutDepositRequests().MarshalSSZ()
	if err != nil {
		panic(err)
	}

	duty := maxValidatorDuty()
	duty.Type = types.BNRoleProposer
	return &types.ValidatorConsensusData{
		Duty:    duty,
		Version: gloas.DataVersionGloas,
		DataSSZ: dataSSZ,
	}
}

// MaxAggregatorConsensusData pins the size of the largest aggregator value. Its DataSSZ is far below the tag
// maximum, which is the proposer's.
func MaxAggregatorConsensusData() *StructureSizeTest {
	return NewStructureSizeTest(
		"max aggregator ValidatorConsensusData",
		testdoc.StructureSizeTestMaxAggregatorConsensusDataDoc,
		maxAggregatorConsensusData(),
		MaxSizeAggregatorConsensusData,
		false,
	)
}

// MaxSyncCommitteeContributionConsensusData pins the size of the largest sync committee contribution value.
func MaxSyncCommitteeContributionConsensusData() *StructureSizeTest {
	return NewStructureSizeTest(
		"max sync committee contribution ValidatorConsensusData",
		testdoc.StructureSizeTestMaxSyncCommitteeContributionConsensusDataDoc,
		maxSyncCommitteeContributionConsensusData(),
		MaxSizeSyncCommitteeContributionConsensusData,
		false,
	)
}

// MaxGloasProposerConsensusDataWithoutDepositRequests pins the size of the proposer value that holds the largest
// proposal the beacon chain accepts whose parent payload holds no deposit requests. It is not the proposer's
// largest value, which MaxConsensusData pins.
func MaxGloasProposerConsensusDataWithoutDepositRequests() *StructureSizeTest {
	return NewStructureSizeTest(
		"max Gloas proposer ValidatorConsensusData without deposit requests",
		testdoc.StructureSizeTestMaxGloasProposerConsensusDataWithoutDepositRequestsDoc,
		maxGloasProposerConsensusDataWithoutDepositRequests(),
		MaxSizeGloasProposerConsensusDataWithoutDepositRequests,
		false,
	)
}
