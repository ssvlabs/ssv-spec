package committeesingleduty

import (
	"github.com/attestantio/go-eth2-client/spec"

	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/committee"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// UnexpectedPartialSigType tests that a committee rejects a partial signature message whose type is not
// post-consensus. A committee has no pre-consensus phase, so it handles no other type.
func UnexpectedPartialSigType() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	version := spec.DataVersionElectra

	validatorsIndexList := testingutils.ValidatorIndexList(1)
	ksMap := testingutils.KeySetMapForValidators(1)

	// msgWithType returns a well-formed post-consensus message of operator 1 with only the type changed.
	msgWithType := func(msgType types.PartialSigMsgType) *types.SignedSSVMessage {
		psigMsgs := testingutils.PostConsensusAttestationMsg(ks.Shares[1], 1, version)
		psigMsgs.Type = msgType
		return testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgCommittee(ks, nil, psigMsgs))
	}

	testCase := func(name string, msgType types.PartialSigMsgType) *committee.CommitteeSpecTest {
		return &committee.CommitteeSpecTest{
			Name:      name,
			Committee: testingutils.BaseCommittee(ksMap),
			Input: []interface{}{
				testingutils.TestingAttesterDutyForValidators(version, validatorsIndexList),
				msgWithType(msgType),
			},
			ExpectedErrorCode: types.CommitteeUnexpectedPartialSigTypeErrorCode,
		}
	}

	return committee.NewMultiCommitteeSpecTest(
		"unexpected partial signature type",
		testdoc.CommitteeUnexpectedPartialSigTypeDoc,
		[]*committee.CommitteeSpecTest{
			testCase("randao", types.RandaoPartialSig),
			testCase("selection proof", types.SelectionProofPartialSig),
			testCase("contribution proof", types.ContributionProofs),
			testCase("unknown type", types.PartialSigMsgType(99)),
		},
		ks,
	)
}
