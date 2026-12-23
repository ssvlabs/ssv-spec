package postconsensus

import (
	"fmt"

	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// NilSSVMessage tests a SignedSSVMessage with wrong data that can't be decoded
func NilSSVMessage() tests.SpecTest {

	ks := testingutils.Testing4SharesSet()
	expectedErrorCode := types.NilSSVMessageErrorCode
	invalidMsg := &types.SignedSSVMessage{
		Signatures:  [][]byte{{1, 2, 3, 4}},
		OperatorIDs: []types.OperatorID{1},
		SSVMessage:  nil,
	}

	multiSpecTest := tests.NewMultiMsgProcessingSpecTest(
		"post consensus nil ssvmessage",
		testdoc.PostConsensusNilMsgDoc,
		[]*tests.MsgProcessingSpecTest{
			{
				Name: "sync committee contribution",
				Runner: decideRunner(
					testingutils.SyncCommitteeContributionRunner(ks),
					&testingutils.TestingSyncCommitteeContributionDuty,
					testingutils.TestSyncCommitteeContributionConsensusData,
				),
				Duty:                    &testingutils.TestingSyncCommitteeContributionDuty,
				Messages:                []*types.SignedSSVMessage{invalidMsg},
				PostDutyRunnerStateRoot: "f58387d4d4051a2de786e4cbf9dc370a8b19a544f52af04f71195feb3863fc5c",
				DontStartDuty:           true,
				ExpectedErrorCode:       expectedErrorCode,
			},
			{
				Name: "proposer",
				Runner: decideRunner(
					testingutils.ProposerRunner(ks),
					testingutils.TestingProposerDutyV(gloas.DataVersionGloas),
					testingutils.TestProposerConsensusDataV(gloas.DataVersionGloas),
				),
				Duty:              testingutils.TestingProposerDutyV(gloas.DataVersionGloas),
				Messages:          []*types.SignedSSVMessage{invalidMsg},
				DontStartDuty:     true,
				ExpectedErrorCode: expectedErrorCode,
			},
		},
		ks,
	)

	for _, version := range testingutils.SupportedAggregatorVersions {
		multiSpecTest.Tests = append(multiSpecTest.Tests, &tests.MsgProcessingSpecTest{
			Name: fmt.Sprintf("aggregator (%s)", version.String()),
			Runner: decideRunner(
				testingutils.AggregatorRunner(ks),
				testingutils.TestingAggregatorDuty(version),
				testingutils.TestAggregatorConsensusData(version),
			),
			Duty:                    testingutils.TestingAggregatorDuty(version),
			Messages:                []*types.SignedSSVMessage{invalidMsg},
			PostDutyRunnerStateRoot: "1fb182fb19e446d61873abebc0ac85a3a9637b51d139cdbd7d8cb70cf7ffec82",
			DontStartDuty:           true,
			ExpectedErrorCode:       expectedErrorCode,
		},
		)
	}

	for _, version := range testingutils.SupportedAttestationVersions {
		multiSpecTest.Tests = append(multiSpecTest.Tests, []*tests.MsgProcessingSpecTest{

			{
				Name: fmt.Sprintf("attester (%s)", version.String()),
				Runner: decideCommitteeRunner(
					testingutils.CommitteeRunner(ks),
					testingutils.TestingAttesterDuty(version),
					&testingutils.TestBeaconVote,
				),
				Duty:              testingutils.TestingAttesterDuty(version),
				Messages:          []*types.SignedSSVMessage{invalidMsg},
				DontStartDuty:     true,
				ExpectedErrorCode: expectedErrorCode,
			},
			{
				Name: fmt.Sprintf("sync committee (%s)", version.String()),
				Runner: decideCommitteeRunner(
					testingutils.CommitteeRunner(ks),
					testingutils.TestingSyncCommitteeDuty(version),
					&testingutils.TestBeaconVote,
				),
				Duty:              testingutils.TestingSyncCommitteeDuty(version),
				Messages:          []*types.SignedSSVMessage{invalidMsg},
				DontStartDuty:     true,
				ExpectedErrorCode: expectedErrorCode,
			},
			{
				Name: fmt.Sprintf("attester and sync committee (%s)", version.String()),
				Runner: decideCommitteeRunner(
					testingutils.CommitteeRunner(ks),
					testingutils.TestingAttesterAndSyncCommitteeDuties(version),
					&testingutils.TestBeaconVote,
				),
				Duty:              testingutils.TestingAttesterAndSyncCommitteeDuties(version),
				Messages:          []*types.SignedSSVMessage{invalidMsg},
				DontStartDuty:     true,
				ExpectedErrorCode: expectedErrorCode,
			},
		}...)
	}

	return multiSpecTest
}
