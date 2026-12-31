package consensus

import (
	"crypto/rsa"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// DecidedSyncCommitteeContributionValueWrongSlot tests that a decided sync committee contribution value for a slot
// other than the running duty's is rejected by the value check's running-slot bind, so the runner never signs
// contributions of a slot it is not contributing for.
func DecidedSyncCommitteeContributionValueWrongSlot() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	duty := testingutils.TestingSyncCommitteeContributionDuty
	wrongSlot := duty.Slot + 1

	// A value that is valid on its own terms but for the next slot: its duty and its contributions are of that slot.
	wrongDuty := duty
	wrongDuty.Slot = wrongSlot
	contributions := testingutils.TestingContributionsDataForSlot(wrongSlot)
	dataSSZ, err := contributions.MarshalSSZ()
	if err != nil {
		panic(err.Error())
	}
	wrongValue, err := (&types.ValidatorConsensusData{Duty: wrongDuty, Version: gloas.DataVersionGloas, DataSSZ: dataSSZ}).Encode()
	if err != nil {
		panic(err.Error())
	}

	return &tests.MsgProcessingSpecTest{
		Name:          "consensus decided sync committee contribution value for wrong slot",
		Documentation: testdoc.ConsensusDecidedSyncCommitteeContributionValueWrongSlotDoc,
		Runner:        testingutils.SyncCommitteeContributionRunner(ks),
		Duty:          &duty,
		Messages: []*types.SignedSSVMessage{
			testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, testingutils.PreConsensusContributionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1))),
			testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, testingutils.PreConsensusContributionProofMsg(ks.Shares[2], ks.Shares[2], 2, 2))),
			testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, testingutils.PreConsensusContributionProofMsg(ks.Shares[3], ks.Shares[3], 3, 3))),
			testingutils.TestingCommitMultiSignerMessageWithHeightIdentifierAndFullData(
				[]*rsa.PrivateKey{ks.OperatorKeys[1], ks.OperatorKeys[2], ks.OperatorKeys[3]},
				[]types.OperatorID{1, 2, 3},
				qbft.Height(duty.Slot),
				testingutils.SyncCommitteeContributionMsgID,
				wrongValue,
			),
		},
		// The runner's own contribution proof shares only: it signs no contribution.
		OutputMessages: []*types.PartialSignatureMessages{
			testingutils.PreConsensusContributionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1),
		},
		ExpectedErrorCode: types.SyncCommitteeContributionDutySlotMismatchErrorCode,
	}
}
