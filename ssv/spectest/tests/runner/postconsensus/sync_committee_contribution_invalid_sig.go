package postconsensus

import (
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// signedContributionRoots returns the roots of the testing contributions at the places, signed by the validator.
func signedContributionRoots(ks *testingutils.TestKeySet, places ...int) []string {
	roots := make([]string, 0, len(places))
	for _, place := range places {
		roots = append(roots, testingutils.GetSSZRootNoError(testingutils.TestingSignedSyncCommitteeContributions(
			testingutils.TestingSyncCommitteeContributions[place], testingutils.TestingContributionProofsSigned[place], ks)))
	}
	return roots
}

// SyncCommitteeContributionInvalidSig tests that an invalid partial signature for one contribution does not hold
// back the others: each contribution is submitted when it has a quorum of valid partial signatures.
func SyncCommitteeContributionInvalidSig() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()

	msg := func(partialSigs *types.PartialSignatureMessages) *types.SignedSSVMessage {
		return testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, partialSigs))
	}
	valid := func(operator types.OperatorID) *types.SignedSSVMessage {
		return msg(testingutils.PostConsensusSyncCommitteeContributionMsg(ks.Shares[operator], operator, ks))
	}

	return tests.NewMultiMsgProcessingSpecTest(
		"post consensus sync committee contribution invalid partial signature",
		testdoc.PostConsensusSyncCommitteeContributionInvalidSigDoc,
		[]*tests.MsgProcessingSpecTest{
			{
				// Operator 3's message completes the quorums: the second and third contributions are submitted, and
				// the first one with operator 4's message.
				Name: "of the first contribution",
				Runner: decideRunner(
					testingutils.SyncCommitteeContributionRunner(ks),
					&testingutils.TestingSyncCommitteeContributionDuty,
					testingutils.TestSyncCommitteeContributionConsensusData,
				),
				Duty: &testingutils.TestingSyncCommitteeContributionDuty,
				Messages: []*types.SignedSSVMessage{
					valid(1),
					valid(2),
					msg(testingutils.PostConsensusSyncCommitteeContributionBadSigsMsg(ks.Shares[3], 3, ks, 0)),
					valid(4),
				},
				BeaconBroadcastedRoots:        signedContributionRoots(ks, 1, 2, 0),
				OrderedBeaconBroadcastedRoots: true,
				DontStartDuty:                 true,
				ExpectedErrorCode:             types.ReconstructSignatureErrorCode,
			},
		},
		ks,
	)
}

// SyncCommitteeContributionInvalidSig7Operators tests that the sync committee contribution's duty goes on until
// every contribution is submitted. Of seven operators five are a quorum, so two contributions can be short of it
// by different numbers of partial signatures, and return to it on different messages.
func SyncCommitteeContributionInvalidSig7Operators() tests.SpecTest {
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
		"post consensus sync committee contribution invalid partial signature 7 operators",
		testdoc.PostConsensusSyncCommitteeContributionInvalidSig7OperatorsDoc,
		[]*tests.MsgProcessingSpecTest{
			{
				// Operator 5's message completes the quorums: the third contribution is submitted, the second is left
				// one valid partial signature short and the first two. Operator 6's message brings the second back,
				// and operator 7's the first.
				Name: "contributions that return to quorum one after the other",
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
				BeaconBroadcastedRoots:        signedContributionRoots(ks, 2, 1, 0),
				OrderedBeaconBroadcastedRoots: true,
				DontStartDuty:                 true,
				ExpectedErrorCode:             types.ReconstructSignatureErrorCode,
			},
			{
				// The mirror of the case above. Operator 5's message completes the quorums: the first contribution is
				// submitted, the second is left one valid partial signature short and the third two. Operator 6's
				// message brings the second back, and operator 7's the third, so the first root is the first to finish.
				Name: "contributions that return to quorum one after the other, the first one first",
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
					invalid(4, 2),
					invalid(5, 1, 2),
					valid(6),
					valid(7),
				},
				BeaconBroadcastedRoots:        signedContributionRoots(ks, 0, 1, 2),
				OrderedBeaconBroadcastedRoots: true,
				DontStartDuty:                 true,
				ExpectedErrorCode:             types.ReconstructSignatureErrorCode,
			},
		},
		ks,
	)
}
