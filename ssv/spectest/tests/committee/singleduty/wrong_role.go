package committeesingleduty

import (
	"github.com/attestantio/go-eth2-client/spec"
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/committee"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// WrongRole tests that a committee rejects a message whose MessageID carries a runner role other than RoleCommittee.
func WrongRole() tests.SpecTest {
	expectedError := types.CommitteeWrongRoleErrorCode

	// Keys
	numValidators := 10
	validatorsIndexList := testingutils.ValidatorIndexList(numValidators)
	ksMap := testingutils.KeySetMapForValidators(numValidators)
	ks := testingutils.TestingKeySetMap[phase0.ValidatorIndex(validatorsIndexList[0])]

	// Setup msg params
	commMsgID := testingutils.CommitteeMsgID(ks)
	version := spec.DataVersionElectra
	height := qbft.Height(testingutils.TestingDutySlotV(version))

	// proposalWithRole returns a proposal for the committee, addressed with the given runner role and signed by
	// operator 1.
	proposalWithRole := func(role types.RunnerRole) *types.SignedSSVMessage {
		msg := testingutils.TestingProposalMessageWithIdentifierAndFullData(
			ks.OperatorKeys[1], types.OperatorID(1), commMsgID, testingutils.TestBeaconVoteByts, height)

		msgID := msg.SSVMessage.MsgID
		var committeeID types.CommitteeID
		executorID := msgID.GetDutyExecutorID()
		copy(committeeID[:], executorID[len(executorID)-len(committeeID):])
		msg.SSVMessage.MsgID = types.NewCommitteeMsgID(types.DomainType(msgID.GetDomain()), committeeID, role)

		// Sign again, so that the role is the only thing wrong with the message.
		newSignature, err := types.SignSSVMessage(ks.OperatorKeys[1], msg.SSVMessage)
		if err != nil {
			panic(err)
		}
		msg.Signatures[0] = newSignature

		return msg
	}

	return committee.NewMultiCommitteeSpecTest(
		"wrong role",
		testdoc.CommitteeWrongRoleDoc,
		[]*committee.CommitteeSpecTest{
			{
				Name:      "attestation",
				Committee: testingutils.BaseCommittee(ksMap),
				Input: []interface{}{
					testingutils.TestingAttesterDutyForValidators(version, validatorsIndexList),
					proposalWithRole(types.RunnerRole(99)),
				},
				ExpectedErrorCode: expectedError,
			},
			{
				Name:      "sync committee",
				Committee: testingutils.BaseCommittee(ksMap),
				Input: []interface{}{
					testingutils.TestingSyncCommitteeDutyForValidators(version, validatorsIndexList),
					proposalWithRole(types.RunnerRole(99)),
				},
				ExpectedErrorCode: expectedError,
			},
			{
				Name:      "attestations and sync committees",
				Committee: testingutils.BaseCommittee(ksMap),
				Input: []interface{}{
					testingutils.TestingCommitteeDuty(validatorsIndexList, validatorsIndexList, version),
					proposalWithRole(types.RunnerRole(99)),
				},
				ExpectedErrorCode: expectedError,
			},
			{
				Name:      "aggregator role",
				Committee: testingutils.BaseCommittee(ksMap),
				Input: []interface{}{
					testingutils.TestingAttesterDutyForValidators(version, validatorsIndexList),
					proposalWithRole(types.RoleAggregator),
				},
				ExpectedErrorCode: expectedError,
			},
		},
		ks,
	)
}
