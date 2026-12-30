package validation

import (
	"context"
	"fmt"
	"time"

	pubsub "github.com/libp2p/go-libp2p-pubsub"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/pkg/errors"
	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/ssv"
	"github.com/ssvlabs/ssv-spec/types"
)

// MsgValidatorFunc represents a message validator
type MsgValidatorFunc = func(ctx context.Context, p peer.ID, msg *pubsub.Message) pubsub.ValidationResult

// PubsubValidator returns the validator as a pubsub message validator, which takes a message's time of arrival
// from the node's clock.
func (v *MessageValidator) PubsubValidator() MsgValidatorFunc {
	return func(_ context.Context, p peer.ID, msg *pubsub.Message) pubsub.ValidationResult {
		signedSSVMsg, err := DecodePubsubMsg(msg)
		if err != nil {
			return pubsub.ValidationReject
		}

		switch VerdictOf(v.Validate(signedSSVMsg, p, time.Now())) {
		case Accept:
			return pubsub.ValidationAccept
		case Ignore:
			return pubsub.ValidationIgnore
		default:
			return pubsub.ValidationReject
		}
	}
}

// MsgValidation returns a validator that checks a message against one runner: that the runner, as it stands,
// would process it. It predates MessageValidator's rules and shares only the two on full data with them: a
// consensus message's is within the role's limit, and a partial signature message has none. It serves a runner
// with one duty at a time. It cannot serve the committee or the proposer preferences, whose messages are for
// several slots at once, nor a duty whose partial signatures may arrive before it starts (SIP #94 §3 and §5):
// there is no runner state yet to check those against.
func MsgValidation(runner ssv.Runner) MsgValidatorFunc {
	return func(ctx context.Context, p peer.ID, msg *pubsub.Message) pubsub.ValidationResult {
		signedSSVMsg, err := DecodePubsubMsg(msg)
		if err != nil {
			return pubsub.ValidationReject
		}

		if err := signedSSVMsg.Validate(); err != nil {
			return pubsub.ValidationReject
		}

		switch signedSSVMsg.SSVMessage.GetType() {
		case types.SSVConsensusMsgType:
			if ValidateFullDataSize(signedSSVMsg) != nil {
				return pubsub.ValidationIgnore
			}
			if validateConsensusMsg(runner, signedSSVMsg) != nil {
				return pubsub.ValidationReject
			}
		case types.SSVPartialSignatureMsgType:
			// Full data is a consensus message's value. A partial signature message has none.
			if len(signedSSVMsg.FullData) > 0 {
				return pubsub.ValidationReject
			}
			if validatePartialSigMsg(runner, signedSSVMsg.SSVMessage.Data) != nil {
				return pubsub.ValidationReject
			}
		default:
			return pubsub.ValidationReject
		}

		return pubsub.ValidationAccept
	}
}

func DecodePubsubMsg(msg *pubsub.Message) (*types.SignedSSVMessage, error) {
	byts := msg.GetData()
	ret := &types.SignedSSVMessage{}
	if err := ret.Decode(byts); err != nil {
		return nil, err
	}
	return ret, nil
}

func validateConsensusMsg(runner ssv.Runner, signedMsg *types.SignedSSVMessage) error {

	contr := runner.GetBaseRunner().QBFTController

	msg, err := qbft.NewProcessingMessage(signedMsg)
	if err != nil {
		return errors.Wrap(err, "could not get ProcessingMessage from signed message")
	}

	if err := contr.BaseMsgValidation(msg); err != nil {
		return err
	}

	/**
	Main controller processing flow
	_______________________________
	All decided msgs are processed the same, out of instance
	All valid future msgs are saved in a container and can trigger highest decided futuremsg
	All other msgs (not future or decided) are processed normally by an existing instance (if found)
	*/
	isDecided, err := qbft.IsDecidedMsg(contr.CommitteeMember, msg)
	if err != nil {
		return err
	}
	if isDecided {
		return qbft.ValidateDecided(contr.GetConfig(), msg, contr.CommitteeMember)
	}

	if msg.QBFTMessage.Height > contr.Height {
		return validateFutureMsg(contr.GetConfig(), signedMsg, contr.CommitteeMember)
	}

	if inst := contr.StoredInstances.FindInstance(msg.QBFTMessage.Height); inst != nil {
		return inst.BaseMsgValidation(msg)
	}
	return errors.New("unknown instance")
}

func validatePartialSigMsg(runner ssv.Runner, data []byte) error {
	signedMsg := &types.PartialSignatureMessages{}
	if err := signedMsg.Decode(data); err != nil {
		return err
	}

	if signedMsg.Type == types.PostConsensusPartialSig {
		return runner.GetBaseRunner().ValidatePostConsensusMsg(runner, signedMsg)
	}
	return runner.GetBaseRunner().ValidatePreConsensusMsg(runner, signedMsg)
}

func validateFutureMsg(
	config qbft.IConfig,
	msg *types.SignedSSVMessage,
	committeeMember *types.CommitteeMember,
) error {
	if err := msg.Validate(); err != nil {
		return errors.Wrap(err, "invalid decided msg")
	}

	if len(msg.OperatorIDs) != 1 {
		return errors.New("allows 1 signer")
	}

	// verify signature
	if err := types.Verify(msg, committeeMember.Committee); err != nil {
		return types.WrapError(types.MessageSignatureInvalidErrorCode, fmt.Errorf("msg signature invalid: %w", err))
	}

	return nil
}
