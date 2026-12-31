package preconsensus

import (
	ssz "github.com/ferranbt/fastssz"

	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// QuorumNextEpoch tests a quorum of selection proofs for a duty of another slot than the other vectors' duties:
// the runner proposes the aggregate, or the contributions, of its own duty's slot, which the value check requires.
func QuorumNextEpoch() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	version := gloas.DataVersionGloas

	// valueOf returns the duty's value with the data.
	valueOf := func(duty *types.ValidatorDuty, data ssz.Marshaler) []byte {
		dataSSZ, err := data.MarshalSSZ()
		if err != nil {
			panic(err.Error())
		}
		byts, err := (&types.ValidatorConsensusData{Duty: *duty, Version: version, DataSSZ: dataSSZ}).Encode()
		if err != nil {
			panic(err.Error())
		}
		return byts
	}

	aggregatorDuty := testingutils.TestingAggregatorDutyNextEpoch(version)
	aggregateAndProof := testingutils.TestingGloasAggregateAndProofV(aggregatorDuty.ValidatorIndex, version)
	aggregateAndProof.Aggregate.Data.Slot = aggregatorDuty.Slot

	contributionDuty := testingutils.TestingSyncCommitteeContributionNexEpochDuty
	contributions := testingutils.TestingContributionsDataForSlot(contributionDuty.Slot)

	return tests.NewMultiMsgProcessingSpecTest(
		"pre consensus quorum next epoch",
		testdoc.PreConsensusQuorumNextEpochDoc,
		[]*tests.MsgProcessingSpecTest{
			{
				Name:   "aggregator selection proof",
				Runner: testingutils.AggregatorRunner(ks),
				Duty:   aggregatorDuty,
				Messages: []*types.SignedSSVMessage{
					testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgAggregator(nil, testingutils.PreConsensusSelectionProofNextEpochMsg(ks.Shares[1], ks.Shares[1], 1, 1, version))),
					testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgAggregator(nil, testingutils.PreConsensusSelectionProofNextEpochMsg(ks.Shares[2], ks.Shares[2], 2, 2, version))),
					testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgAggregator(nil, testingutils.PreConsensusSelectionProofNextEpochMsg(ks.Shares[3], ks.Shares[3], 3, 3, version))),
				},
				OutputMessages: []*types.PartialSignatureMessages{
					testingutils.PreConsensusSelectionProofNextEpochMsg(ks.Shares[1], ks.Shares[1], 1, 1, version), // broadcasts when starting a new duty
				},
				QBFTProposals: [][]byte{valueOf(aggregatorDuty, aggregateAndProof)},
			},
			{
				Name:   "sync committee aggregator selection proof",
				Runner: testingutils.SyncCommitteeContributionRunner(ks),
				Duty:   &contributionDuty,
				Messages: []*types.SignedSSVMessage{
					testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, testingutils.PreConsensusContributionProofNextEpochMsg(ks.Shares[1], ks.Shares[1], 1, 1))),
					testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, testingutils.PreConsensusContributionProofNextEpochMsg(ks.Shares[2], ks.Shares[2], 2, 2))),
					testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, testingutils.PreConsensusContributionProofNextEpochMsg(ks.Shares[3], ks.Shares[3], 3, 3))),
				},
				OutputMessages: []*types.PartialSignatureMessages{
					testingutils.PreConsensusContributionProofNextEpochMsg(ks.Shares[1], ks.Shares[1], 1, 1), // broadcasts when starting a new duty
				},
				QBFTProposals: [][]byte{valueOf(&contributionDuty, &contributions)},
			},
		},
		ks,
	)
}
