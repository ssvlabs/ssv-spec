package ssv

import (
	"fmt"
	"sync"

	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/types"
)

type CreateRunnerFn func(shareMap map[phase0.ValidatorIndex]*types.Share) Runner

type Committee struct {
	Runners         map[phase0.Slot]Runner
	CommitteeMember types.CommitteeMember
	CreateRunnerFn  CreateRunnerFn
	Share           map[phase0.ValidatorIndex]*types.Share

	validateOnce sync.Once
	validateErr  error
}

// NewCommittee creates a new cluster
func NewCommittee(
	committeeMember types.CommitteeMember,
	share map[phase0.ValidatorIndex]*types.Share,
	createRunnerFn CreateRunnerFn,
) *Committee {
	c := &Committee{
		Runners:         make(map[phase0.Slot]Runner),
		CommitteeMember: committeeMember,
		CreateRunnerFn:  createRunnerFn,
		Share:           share,
	}
	return c
}

func (c *Committee) validateInvariants() error {
	c.validateOnce.Do(func() {
		if err := (&c.CommitteeMember).Validate(); err != nil {
			c.validateErr = errors.Wrap(err, "invalid committee member")
			return
		}
		if err := validateShareMap(c.Share); err != nil {
			c.validateErr = errors.Wrap(err, "invalid share map")
			return
		}
	})
	return c.validateErr
}

// StartDuty starts a new duty for the given slot
func (c *Committee) StartDuty(duty *types.CommitteeDuty) error {
	if err := c.validateInvariants(); err != nil {
		return err
	}
	if duty == nil {
		return types.NewError(types.UnknownDutyRoleDataErrorCode, "nil committee duty")
	}
	if len(duty.ValidatorDuties) == 0 {
		return types.NewError(types.NoBeaconDutiesErrorCode, "no beacon duties")
	}
	if _, exists := c.Runners[duty.Slot]; exists {
		return fmt.Errorf("CommitteeRunner for slot %d already exists", duty.Slot)
	}

	// Filter duty and create share map according validators that belong to c.Share
	dutyShares := make(map[phase0.ValidatorIndex]*types.Share)
	filteredDuty := &types.CommitteeDuty{
		Slot: duty.Slot,
	}

	for _, bduty := range duty.ValidatorDuties {
		if bduty == nil {
			// Preserve the previous best-effort behavior for malformed foreign entries:
			// only duties that can be matched to this committee's shares are enforced.
			continue
		}
		if _, exists := c.Share[bduty.ValidatorIndex]; !exists {
			continue
		}
		if err := bduty.Validate(); err != nil {
			return errors.Wrap(err, "invalid validator duty")
		}
		dutyShares[bduty.ValidatorIndex] = c.Share[bduty.ValidatorIndex]
		filteredDuty.ValidatorDuties = append(filteredDuty.ValidatorDuties, bduty)
	}

	if len(dutyShares) == 0 {
		return types.NewError(types.NoValidatorSharesErrorCode, "no shares for duty's validators")
	}

	if err := filteredDuty.Validate(); err != nil {
		return errors.Wrap(err, "invalid committee duty")
	}

	c.Runners[filteredDuty.Slot] = c.CreateRunnerFn(dutyShares)

	return c.Runners[filteredDuty.Slot].StartNewDuty(filteredDuty, c.CommitteeMember.GetQuorum())
}

// ProcessMessage processes Network Message of all types
func (c *Committee) ProcessMessage(signedSSVMessage *types.SignedSSVMessage) error {
	if err := c.validateInvariants(); err != nil {
		return err
	}

	// Validate message
	if err := signedSSVMessage.Validate(); err != nil {
		return errors.Wrap(err, "invalid SignedSSVMessage")
	}

	// Verify SignedSSVMessage's signature
	if err := types.Verify(signedSSVMessage, c.CommitteeMember.Committee); err != nil {
		return types.WrapError(types.SSVMessageHasInvalidSignatureErrorCode, fmt.Errorf("SignedSSVMessage has an invalid signature: %w", err))
	}

	msg := signedSSVMessage.SSVMessage
	if err := c.validateMessage(msg); err != nil {
		return errors.Wrap(err, "Message invalid")
	}
	if msg.GetID().GetRoleType() != types.RoleCommittee {
		return types.NewError(types.CommitteeWrongRoleErrorCode, "msg role is invalid")
	}

	switch msg.GetType() {
	case types.SSVConsensusMsgType:
		qbftMsg := &qbft.Message{}
		if err := qbftMsg.Decode(msg.GetData()); err != nil {
			return errors.Wrap(err, "could not get consensus Message from network Message")
		}

		if err := qbftMsg.Validate(); err != nil {
			return errors.Wrap(err, "invalid qbft Message")
		}

		runner, exists := c.Runners[phase0.Slot(qbftMsg.Height)]
		if !exists {
			return types.NewError(types.NoRunnerForSlotErrorCode, "no runner found for message's slot")
		}
		return runner.ProcessConsensus(signedSSVMessage)
	case types.SSVPartialSignatureMsgType:
		pSigMessages := &types.PartialSignatureMessages{}
		if err := pSigMessages.Decode(msg.GetData()); err != nil {
			return errors.Wrap(err, "could not get post consensus Message from network Message")
		}

		// Validate
		if len(signedSSVMessage.OperatorIDs) != 1 {
			return fmt.Errorf("PartialSignatureMessage has more than 1 signer")
		}

		if err := pSigMessages.ValidateForSigner(signedSSVMessage.OperatorIDs[0]); err != nil {
			return errors.Wrap(err, "invalid PartialSignatureMessages")
		}

		if pSigMessages.Type != types.PostConsensusPartialSig {
			return types.NewError(types.CommitteeUnexpectedPartialSigTypeErrorCode,
				fmt.Sprintf("unknown partial signature message type: %v", pSigMessages.Type))
		}
		runner, exists := c.Runners[pSigMessages.Slot]
		if !exists {
			return types.NewError(types.NoRunnerForSlotErrorCode, "no runner found for message's slot")
		}
		return runner.ProcessPostConsensus(pSigMessages)
	default:
		return fmt.Errorf("unknown msg")
	}
}

func (c *Committee) validateMessage(msg *types.SSVMessage) error {
	if !(c.CommitteeMember.CommitteeID.MessageIDBelongs(msg.GetID())) {
		return types.NewError(types.MessageIDCommitteeIDMismatchErrorCode, "msg ID doesn't match committee ID")
	}

	if len(msg.GetData()) == 0 {
		return fmt.Errorf("msg data is invalid")
	}

	return nil
}
