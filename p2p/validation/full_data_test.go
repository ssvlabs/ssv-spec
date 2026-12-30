package validation

import (
	"context"
	"testing"

	pubsub "github.com/libp2p/go-libp2p-pubsub"
	pubsub_pb "github.com/libp2p/go-libp2p-pubsub/pb"
	"github.com/stretchr/testify/require"

	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// consensusMsgWithFullData returns a consensus message of the role that passes SignedSSVMessage.Validate and
// carries size bytes of full data.
func consensusMsgWithFullData(role types.RunnerRole, size int) *types.SignedSSVMessage {
	return &types.SignedSSVMessage{
		Signatures:  [][]byte{make([]byte, 256)},
		OperatorIDs: []types.OperatorID{1},
		SSVMessage: &types.SSVMessage{
			MsgType: types.SSVConsensusMsgType,
			MsgID:   types.NewValidatorMsgID(testingutils.TestingSSVDomainType, types.ValidatorPK(testingutils.TestingValidatorPubKey), role),
			Data:    []byte{1},
		},
		FullData: make([]byte, size),
	}
}

func TestValidateFullDataSize(t *testing.T) {
	for _, tc := range []struct {
		role  types.RunnerRole
		limit int
	}{
		{types.RoleCommittee, 120},
		{types.RoleAggregator, 131644},
		{types.RoleSyncCommitteeContribution, 3608},
		// The proposer's limit is FullData's own, so a message over it does not decode in the first place.
		{types.RoleProposer, 8388836},
	} {
		t.Run(tc.role.String(), func(t *testing.T) {
			require.NoError(t, ValidateFullDataSize(consensusMsgWithFullData(tc.role, 0)))
			require.NoError(t, ValidateFullDataSize(consensusMsgWithFullData(tc.role, tc.limit)))
			require.Error(t, ValidateFullDataSize(consensusMsgWithFullData(tc.role, tc.limit+1)))
		})
	}

	// A role that decides no value has no limit: its consensus messages are invalid whatever they carry.
	for _, role := range []types.RunnerRole{types.RoleVoluntaryExit, types.RolePTCAttester, types.RoleProposerPreferences} {
		require.NoError(t, ValidateFullDataSize(consensusMsgWithFullData(role, 8388836)), role.String())
	}
}

// TestMsgValidationIgnoresOversizedFullData checks that MsgValidation applies the rule, and before it reads the
// runner: the runner is nil here.
func TestMsgValidationIgnoresOversizedFullData(t *testing.T) {
	encoded, err := consensusMsgWithFullData(types.RoleCommittee, 121).Encode()
	require.NoError(t, err)

	result := MsgValidation(nil)(context.Background(), "", &pubsub.Message{Message: &pubsub_pb.Message{Data: encoded}})
	require.Equal(t, pubsub.ValidationIgnore, result)
}

// TestMsgValidationRejectsPartialSigWithFullData checks that MsgValidation rejects a partial signature message that
// carries full data, though its runner would process the message.
func TestMsgValidationRejectsPartialSigWithFullData(t *testing.T) {
	ks := testingutils.Testing4SharesSet()
	runner := testingutils.ProposerRunner(ks)
	require.NoError(t, runner.StartNewDuty(testingutils.TestingProposerDutyV(gloas.DataVersionGloas), ks.Threshold))

	// Operator 2's randao partial signature, which the running duty takes.
	msg := testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgProposer(nil,
		testingutils.PreConsensusRandaoMsgV(ks.Shares[2], 2, gloas.DataVersionGloas)))
	validate := func() pubsub.ValidationResult {
		encoded, err := msg.Encode()
		require.NoError(t, err)
		return MsgValidation(runner)(context.Background(), "", &pubsub.Message{Message: &pubsub_pb.Message{Data: encoded}})
	}
	require.Equal(t, pubsub.ValidationAccept, validate())

	msg.FullData = []byte{1}
	require.Equal(t, pubsub.ValidationReject, validate())
}
