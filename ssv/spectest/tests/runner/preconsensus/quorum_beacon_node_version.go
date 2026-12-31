package preconsensus

import (
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// QuorumBeaconNodeVersion tests the Version of the value that the aggregator and the sync committee contribution
// runners propose (SIP #94 §2): Gloas, though the beacon node names Electra for the aggregate and the contributions.
func QuorumBeaconNodeVersion() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	version := gloas.DataVersionGloas
	namesElectra := &tests.BeaconNodeBehaviour{NamesElectra: true}

	return tests.NewMultiMsgProcessingSpecTest(
		"pre consensus quorum beacon node version",
		testdoc.PreConsensusQuorumBeaconNodeVersionDoc,
		[]*tests.MsgProcessingSpecTest{
			{
				Name:       "aggregator selection proof",
				Runner:     testingutils.AggregatorRunner(ks),
				Duty:       testingutils.TestingAggregatorDuty(version),
				BeaconNode: namesElectra,
				Messages: []*types.SignedSSVMessage{
					testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgAggregator(nil, testingutils.PreConsensusSelectionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1, version))),
					testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgAggregator(nil, testingutils.PreConsensusSelectionProofMsg(ks.Shares[2], ks.Shares[2], 2, 2, version))),
					testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgAggregator(nil, testingutils.PreConsensusSelectionProofMsg(ks.Shares[3], ks.Shares[3], 3, 3, version))),
				},
				OutputMessages: []*types.PartialSignatureMessages{
					testingutils.PreConsensusSelectionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1, version), // broadcasts when starting a new duty
				},
				QBFTProposals: [][]byte{testingutils.TestAggregatorConsensusDataByts(version)},
			},
			{
				Name:       "sync committee aggregator selection proof",
				Runner:     testingutils.SyncCommitteeContributionRunner(ks),
				Duty:       &testingutils.TestingSyncCommitteeContributionDuty,
				BeaconNode: namesElectra,
				Messages: []*types.SignedSSVMessage{
					testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, testingutils.PreConsensusContributionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1))),
					testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, testingutils.PreConsensusContributionProofMsg(ks.Shares[2], ks.Shares[2], 2, 2))),
					testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, testingutils.PreConsensusContributionProofMsg(ks.Shares[3], ks.Shares[3], 3, 3))),
				},
				OutputMessages: []*types.PartialSignatureMessages{
					testingutils.PreConsensusContributionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1), // broadcasts when starting a new duty
				},
				QBFTProposals: [][]byte{testingutils.TestSyncCommitteeContributionConsensusDataByts},
			},
		},
		ks,
	)
}
