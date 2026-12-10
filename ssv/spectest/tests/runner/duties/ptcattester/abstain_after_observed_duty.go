package ptcattester

import (
	"github.com/ssvlabs/ssv-spec/ssv"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// AbstainAfterObservedDuty tests that an abstaining duty does not keep the previous duty's observation (SIP #94
// §3): the runner ran an earlier slot's duty with its observation frozen, then starts a duty for a slot with no
// block. It freezes nothing, so a peer partial for that slot is rejected for lack of an observation.
func AbstainAfterObservedDuty() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()

	// The earlier duty, with its observation frozen. The state is set directly, not by starting the duty here:
	// that would broadcast while the vector is built, which a run from the JSON cannot reproduce.
	runner := testingutils.PTCAttesterRunner(ks)
	runner.GetBaseRunner().State = ssv.NewRunnerState(ks.Threshold, testingutils.TestingPTCAttesterDuty())
	runner.(*ssv.PTCAttesterRunner).PayloadAttestationData = testingutils.TestingPayloadAttestationData(testingutils.TestingDutySlotGloas)

	return &tests.MsgProcessingSpecTest{
		Name:          "ptc attestation abstain after an observed duty",
		Documentation: testdoc.PTCAttesterAbstainAfterObservedDutyDoc,
		Runner:        runner,
		Duty:          testingutils.TestingPTCAttesterAbstainDuty(),
		Messages: []*types.SignedSSVMessage{
			testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgPTCAttester(nil, testingutils.PreConsensusPTCAbstainSlotMsg(ks.Shares[2], 2))),
		},
		OutputMessages:    []*types.PartialSignatureMessages{},
		ExpectedErrorCode: types.PTCAttesterNoObservationErrorCode,
	}
}
