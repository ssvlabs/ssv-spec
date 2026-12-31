package postconsensus

import (
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// CommitteeFailedSubmit tests that the committee runner makes both of its submits whatever becomes of the other.
// Operator 3's message completes the quorums. Operator 4's is still taken after it: the duty is not finished.
func CommitteeFailedSubmit() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	version := gloas.DataVersionGloas
	duty := testingutils.TestingAttesterAndSyncCommitteeDuties(version)

	messages := func() []*types.SignedSSVMessage {
		msgs := make([]*types.SignedSSVMessage, 0, 4)
		for operator := types.OperatorID(1); operator <= 4; operator++ {
			msgs = append(msgs, testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgCommittee(ks, nil,
				testingutils.PostConsensusAttestationAndSyncCommitteeMsg(ks.Shares[operator], operator, version))))
		}
		return msgs
	}

	return tests.NewMultiMsgProcessingSpecTest(
		"post consensus committee failed submit",
		testdoc.PostConsensusCommitteeFailedSubmitDoc,
		[]*tests.MsgProcessingSpecTest{
			{
				Name:     "attestations",
				Runner:   decideCommitteeRunner(testingutils.CommitteeRunner(ks), duty, &testingutils.TestBeaconVote),
				Duty:     duty,
				Messages: messages(),
				BeaconBroadcastedRoots: []string{
					testingutils.GetSSZRootNoError(testingutils.TestingSignedSyncCommitteeBlockRoot(ks, version)),
				},
				BeaconNode:        &tests.BeaconNodeBehaviour{FailAttestationSubmit: true},
				DontStartDuty:     true,
				ExpectedErrorCode: types.CommitteeAttestationSubmitFailedErrorCode,
			},
			{
				Name:     "sync committee messages",
				Runner:   decideCommitteeRunner(testingutils.CommitteeRunner(ks), duty, &testingutils.TestBeaconVote),
				Duty:     duty,
				Messages: messages(),
				BeaconBroadcastedRoots: []string{
					testingutils.GetSSZRootNoError(testingutils.TestingAttestationResponseBeaconObject(ks, version)),
				},
				BeaconNode:        &tests.BeaconNodeBehaviour{FailSyncMessageSubmit: true},
				DontStartDuty:     true,
				ExpectedErrorCode: types.CommitteeSyncMessageSubmitFailedErrorCode,
			},
		},
		ks,
	)
}

// SyncCommitteeContributionFailedSubmit tests that a contribution the beacon node refuses does not hold back the
// others that the same message brings to quorum.
func SyncCommitteeContributionFailedSubmit() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()

	valid := func(operator types.OperatorID) *types.SignedSSVMessage {
		return testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil,
			testingutils.PostConsensusSyncCommitteeContributionMsg(ks.Shares[operator], operator, ks)))
	}

	return tests.NewMultiMsgProcessingSpecTest(
		"post consensus sync committee contribution failed submit",
		testdoc.PostConsensusSyncCommitteeContributionFailedSubmitDoc,
		[]*tests.MsgProcessingSpecTest{
			{
				// Operator 3's message completes the quorums: the first contribution is refused, and the second and
				// third are submitted. Operator 4's message is still taken: the duty is not finished.
				Name: "of the first contribution",
				Runner: decideRunner(
					testingutils.SyncCommitteeContributionRunner(ks),
					&testingutils.TestingSyncCommitteeContributionDuty,
					testingutils.TestSyncCommitteeContributionConsensusData,
				),
				Duty:                          &testingutils.TestingSyncCommitteeContributionDuty,
				Messages:                      []*types.SignedSSVMessage{valid(1), valid(2), valid(3), valid(4)},
				BeaconBroadcastedRoots:        signedContributionRoots(ks, 1, 2),
				OrderedBeaconBroadcastedRoots: true,
				BeaconNode:                    &tests.BeaconNodeBehaviour{FailContributionSubmitSubnets: []uint64{0}},
				DontStartDuty:                 true,
				ExpectedErrorCode:             types.SyncCommitteeContributionSubmitFailedErrorCode,
			},
		},
		ks,
	)
}

// SyncCommitteeContributionFailedSubmit7Operators tests that the sync committee contribution's duty is finished by
// its submitted contributions, not by their quorums. Of seven operators five are a quorum, so a contribution can
// return to quorum, and be submitted, after another one was refused.
func SyncCommitteeContributionFailedSubmit7Operators() tests.SpecTest {
	ks := testingutils.Testing7SharesSet()

	msg := func(partialSigs *types.PartialSignatureMessages) *types.SignedSSVMessage {
		return testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, partialSigs))
	}
	valid := func(operator types.OperatorID) *types.SignedSSVMessage {
		return msg(testingutils.PostConsensusSyncCommitteeContributionMsg(ks.Shares[operator], operator, ks))
	}
	invalid := func(operator types.OperatorID, places ...int) *types.SignedSSVMessage {
		return msg(testingutils.PostConsensusSyncCommitteeContributionBadSigsMsg(ks.Shares[operator], operator, ks, places...))
	}

	return tests.NewMultiMsgProcessingSpecTest(
		"post consensus sync committee contribution failed submit 7 operators",
		testdoc.PostConsensusSyncCommitteeContributionFailedSubmit7OperatorsDoc,
		[]*tests.MsgProcessingSpecTest{
			{
				// Operator 5's message completes the quorums: the third contribution is submitted, the second is left
				// one valid partial signature short and the first two. Operator 6's message brings the second back,
				// which is refused. Operator 7's brings the first back, which is submitted: every contribution has
				// its quorum now, and the duty is not finished.
				Name: "contribution that returns to quorum after another is refused",
				Runner: decideRunner(
					testingutils.SyncCommitteeContributionRunner(ks),
					&testingutils.TestingSyncCommitteeContributionDuty,
					testingutils.TestSyncCommitteeContributionConsensusData,
				),
				Duty: &testingutils.TestingSyncCommitteeContributionDuty,
				Messages: []*types.SignedSSVMessage{
					valid(1),
					valid(2),
					valid(3),
					invalid(4, 0),
					invalid(5, 0, 1),
					valid(6),
					valid(7),
				},
				BeaconBroadcastedRoots:        signedContributionRoots(ks, 2, 0),
				OrderedBeaconBroadcastedRoots: true,
				BeaconNode:                    &tests.BeaconNodeBehaviour{FailContributionSubmitSubnets: []uint64{1}},
				DontStartDuty:                 true,
				ExpectedErrorCode:             types.SyncCommitteeContributionSubmitFailedErrorCode,
			},
		},
		ks,
	)
}
