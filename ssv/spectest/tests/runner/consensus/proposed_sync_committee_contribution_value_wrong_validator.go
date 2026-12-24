package consensus

import (
	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// ProposedSyncCommitteeContributionValueWrongValidator tests that the sync committee contribution runner rejects a
// proposal whose value fails the value check, which QBFT runs on a proposed value. The check has no rule for the
// contributions themselves, so the value breaks a duty rule: it is the valid value of the running duty, except
// that its duty names another validator.
// valcheckduty.WrongValidatorIndex tests the rule on its own, ValidMessage is the positive control, and
// InvalidDecidedValue has the runner's check on a decided value.
func ProposedSyncCommitteeContributionValueWrongValidator() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	duty := testingutils.TestingSyncCommitteeContributionDuty

	wrongDuty := duty
	wrongDuty.ValidatorIndex = duty.ValidatorIndex + 1
	wrongValue, err := (&types.ValidatorConsensusData{
		Duty:    wrongDuty,
		Version: gloas.DataVersionGloas,
		DataSSZ: testingutils.TestingContributionsDataBytes,
	}).Encode()
	if err != nil {
		panic(err.Error())
	}

	return &tests.MsgProcessingSpecTest{
		Name:          "consensus proposed sync committee contribution value for wrong validator",
		Documentation: testdoc.ConsensusProposedSyncCommitteeContributionValueWrongValidatorDoc,
		Runner:        testingutils.SyncCommitteeContributionRunner(ks),
		Duty:          &duty,
		Messages: []*types.SignedSSVMessage{
			testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, testingutils.PreConsensusContributionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1))),
			testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, testingutils.PreConsensusContributionProofMsg(ks.Shares[2], ks.Shares[2], 2, 2))),
			testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, testingutils.PreConsensusContributionProofMsg(ks.Shares[3], ks.Shares[3], 3, 3))),
			// Operator 1 is the testing runners' leader.
			testingutils.TestingProposalMessageWithIdentifierAndFullData(
				ks.OperatorKeys[1], types.OperatorID(1), testingutils.SyncCommitteeContributionMsgID, wrongValue,
				qbft.Height(duty.Slot)),
		},
		// The runner's own contribution proof shares only: it signs no contribution.
		OutputMessages: []*types.PartialSignatureMessages{
			testingutils.PreConsensusContributionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1),
		},
		ExpectedErrorCode: types.WrongValidatorIndexErrorCode,
	}
}
