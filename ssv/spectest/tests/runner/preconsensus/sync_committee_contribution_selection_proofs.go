package preconsensus

import (
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// contributionValue returns the testing contribution duty's value with the contributions.
func contributionValue(contributions types.Contributions) []byte {
	dataSSZ, err := contributions.MarshalSSZ()
	if err != nil {
		panic(err.Error())
	}
	byts, err := (&types.ValidatorConsensusData{
		Duty:    testingutils.TestingSyncCommitteeContributionDuty,
		Version: gloas.DataVersionGloas,
		DataSSZ: dataSSZ,
	}).Encode()
	if err != nil {
		panic(err.Error())
	}
	return byts
}

// SyncCommitteeContributionSelectionProofs tests which contributions the sync committee contribution runner
// proposes, and when: one per subnet of the duty, with that subnet's selection proof, once every subnet has a
// quorum of valid partial selection proofs.
func SyncCommitteeContributionSelectionProofs() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	duty := &testingutils.TestingSyncCommitteeContributionDuty

	msg := func(partialSigs *types.PartialSignatureMessages) *types.SignedSSVMessage {
		return testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, partialSigs))
	}
	valid := func(operator types.OperatorID) *types.SignedSSVMessage {
		return msg(testingutils.PreConsensusContributionProofMsg(ks.Shares[operator], ks.Shares[operator], operator, operator))
	}
	// invalid returns the operator's message with an invalid partial signature at the place.
	invalid := func(operator types.OperatorID, place int) *types.SignedSSVMessage {
		return msg(testingutils.PreConsensusContributionProofBadSigsMsg(ks.Shares[operator], ks.Shares[operator], operator, operator, place))
	}

	// Two of the duty's three sync committee indices are of subnet 0.
	subnets := []uint64{0, 0, 1}
	ofSubnets := func(operator types.OperatorID) *types.PartialSignatureMessages {
		return testingutils.PreConsensusContributionProofSubnetsMsg(ks.Shares[operator], ks.Shares[operator], operator, operator, subnets)
	}
	apart := []uint64{1, 0, 1}
	ofApart := func(operator types.OperatorID) *types.PartialSignatureMessages {
		return testingutils.PreConsensusContributionProofSubnetsMsg(ks.Shares[operator], ks.Shares[operator], operator, operator, apart)
	}
	contributionsOfSubnets := testingutils.TestingContributionsDataForSlot(duty.Slot)[:2]

	return tests.NewMultiMsgProcessingSpecTest(
		"pre consensus sync committee contribution selection proofs",
		testdoc.PreConsensusSyncCommitteeContributionSelectionProofsDoc,
		[]*tests.MsgProcessingSpecTest{
			{
				Name:   "selection proofs in another order",
				Runner: testingutils.SyncCommitteeContributionRunner(ks),
				Duty:   duty,
				Messages: []*types.SignedSSVMessage{
					valid(1),
					valid(2),
					msg(testingutils.PreConsensusWrongOrderContributionProofMsg(ks.Shares[3], ks.Shares[3], 3, 3)),
				},
				OutputMessages: []*types.PartialSignatureMessages{
					testingutils.PreConsensusContributionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1), // broadcasts when starting a new duty
				},
				QBFTProposals: [][]byte{contributionValue(testingutils.TestingContributionsData)},
			},
			{
				Name:       "two sync committee indices of one subnet",
				Runner:     testingutils.SyncCommitteeContributionRunner(ks),
				Duty:       duty,
				BeaconNode: &tests.BeaconNodeBehaviour{SyncCommitteeSubnets: subnets},
				Messages:   []*types.SignedSSVMessage{msg(ofSubnets(1)), msg(ofSubnets(2)), msg(ofSubnets(3))},
				OutputMessages: []*types.PartialSignatureMessages{
					ofSubnets(1), // broadcasts when starting a new duty
				},
				QBFTProposals: [][]byte{contributionValue(contributionsOfSubnets)},
			},
			{
				Name:       "two sync committee indices of one subnet, apart",
				Runner:     testingutils.SyncCommitteeContributionRunner(ks),
				Duty:       duty,
				BeaconNode: &tests.BeaconNodeBehaviour{SyncCommitteeSubnets: apart},
				Messages:   []*types.SignedSSVMessage{msg(ofApart(1)), msg(ofApart(2)), msg(ofApart(3))},
				OutputMessages: []*types.PartialSignatureMessages{
					ofApart(1), // broadcasts when starting a new duty
				},
				QBFTProposals: [][]byte{contributionValue(types.Contributions{testingutils.TestingContributionsDataForSlot(duty.Slot)[1], testingutils.TestingContributionsDataForSlot(duty.Slot)[0]})},
			},
			{
				// Operator 3's first message leaves two subnets short of a quorum. Its second message brings one of
				// them back, and operator 4's the other.
				Name:   "subnet that returns to quorum alone",
				Runner: testingutils.SyncCommitteeContributionRunner(ks),
				Duty:   duty,
				Messages: []*types.SignedSSVMessage{
					valid(1),
					invalid(2, 1),
					invalid(3, 0),
					valid(3),
					valid(4),
				},
				OutputMessages: []*types.PartialSignatureMessages{
					testingutils.PreConsensusContributionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1), // broadcasts when starting a new duty
				},
				QBFTProposals:     [][]byte{contributionValue(testingutils.TestingContributionsData)},
				ExpectedErrorCode: types.ReconstructSignatureErrorCode,
			},
		},
		ks,
	)
}

// SyncCommitteeContributionSelectionProofs7Operators tests that the sync committee contribution runner goes on
// with the valid partial selection proofs of a subnet that has a quorum of them. Of seven operators five are a
// quorum, so a subnet can hold more than a quorum when it is first reconstructed, and no later message would bring
// it to quorum again.
func SyncCommitteeContributionSelectionProofs7Operators() tests.SpecTest {
	ks := testingutils.Testing7SharesSet()

	msg := func(partialSigs *types.PartialSignatureMessages) *types.SignedSSVMessage {
		return testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, partialSigs))
	}
	valid := func(operator types.OperatorID) *types.SignedSSVMessage {
		return msg(testingutils.PreConsensusContributionProofMsg(ks.Shares[operator], ks.Shares[operator], operator, operator))
	}
	invalid := func(operator types.OperatorID, place int) *types.SignedSSVMessage {
		return msg(testingutils.PreConsensusContributionProofBadSigsMsg(ks.Shares[operator], ks.Shares[operator], operator, operator, place))
	}

	return tests.NewMultiMsgProcessingSpecTest(
		"pre consensus sync committee contribution selection proofs 7 operators",
		testdoc.PreConsensusSyncCommitteeContributionSelectionProofs7OperatorsDoc,
		[]*tests.MsgProcessingSpecTest{
			{
				// Operator 5's message leaves the second subnet short of a quorum. Operator 6's brings it back, and
				// leaves the first subnet with a quorum once its invalid partial signature is dropped.
				Name:   "invalid partial signature in a subnet that keeps its quorum",
				Runner: testingutils.SyncCommitteeContributionRunner(ks),
				Duty:   &testingutils.TestingSyncCommitteeContributionDuty,
				Messages: []*types.SignedSSVMessage{
					valid(1),
					valid(2),
					valid(3),
					valid(4),
					invalid(5, 1),
					invalid(6, 0),
				},
				OutputMessages: []*types.PartialSignatureMessages{
					testingutils.PreConsensusContributionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1), // broadcasts when starting a new duty
				},
				ExpectedErrorCode: types.ReconstructSignatureErrorCode,
			},
		},
		ks,
	)
}
