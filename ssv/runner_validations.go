package ssv

import (
	"bytes"
	"sort"

	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"

	"github.com/ssvlabs/ssv-spec/types"
)

func (b *BaseRunner) ValidatePreConsensusMsg(runner Runner, psigMsgs *types.PartialSignatureMessages) error {
	if !b.hasRunningDuty() {
		return types.NewError(types.NoRunningDutyErrorCode, "no running duty")
	}

	if err := b.validatePartialSigMsgForSlot(psigMsgs, b.State.StartingDuty.DutySlot()); err != nil {
		return err
	}

	if err := b.validateValidatorIndexInPartialSigMsg(psigMsgs); err != nil {
		return err
	}

	roots, domain, err := runner.expectedPreConsensusRootsAndDomain()
	if err != nil {
		return err
	}

	return b.verifyExpectedRoot(runner, psigMsgs, roots, domain)
}

// Verify each signature in container removing the invalid ones
func (b *BaseRunner) FallBackAndVerifyEachSignature(container *PartialSigContainer, root [32]byte,
	committee []*types.ShareMember, validatorIndex phase0.ValidatorIndex) {

	signatures := container.GetSignatures(validatorIndex, root)

	for operatorID, signature := range signatures {
		if err := b.verifyBeaconPartialSignature(operatorID, signature, root, committee); err != nil {
			container.Remove(validatorIndex, operatorID, root)
		}
	}
}

// reconstructQuorumSig reconstructs the validator's signature over root from the container's partial signatures.
// On failure it verifies each and drops the invalid ones. If the valid ones are still a quorum it reconstructs
// from them, as no later message would bring the root to quorum again; otherwise a later message does.
func (b *BaseRunner) reconstructQuorumSig(container *PartialSigContainer, root [32]byte, share *types.Share) (phase0.BLSSignature, error) {
	sig, err := b.State.ReconstructBeaconSig(container, root, share.ValidatorPubKey[:], share.ValidatorIndex)
	if err != nil {
		b.FallBackAndVerifyEachSignature(container, root, share.Committee, share.ValidatorIndex)
		if container.HasQuorum(share.ValidatorIndex, root) {
			sig, err = b.State.ReconstructBeaconSig(container, root, share.ValidatorPubKey[:], share.ValidatorIndex)
		}
		if err != nil {
			return phase0.BLSSignature{}, err
		}
	}
	var ret phase0.BLSSignature
	copy(ret[:], sig)
	return ret, nil
}

func (b *BaseRunner) ValidatePostConsensusMsg(runner Runner, psigMsgs *types.PartialSignatureMessages) error {
	if !b.hasRunningDuty() {
		// A finished proposer keeps accepting post-consensus packets while its §6 envelope root is short of
		// quorum (SIP #94 §4); every other finished or never-started duty rejects.
		if p, ok := runner.(*ProposerRunner); !ok || !p.awaitingEnvelope() {
			return types.NewError(types.NoRunningDutyErrorCode, "no running duty")
		}
	}

	// TODO https://github.com/ssvlabs/ssv-spec/issues/142 need to fix with this issue solution instead.
	if len(b.State.DecidedValue) == 0 {
		return types.NewError(types.NoDecidedValueErrorCode, "no decided value")
	}

	if b.State.RunningInstance == nil {
		return types.NewError(types.NoRunningConsensusInstanceErrorCode, "no running consensus instance")
	}
	decided, decidedValueBytes := b.State.RunningInstance.IsDecided()
	if !decided {
		return types.NewError(types.ConsensusInstanceNotDecidedErrorCode, "consensus instance not decided")
	}

	switch runner.(type) {
	case *CommitteeRunner:
		decidedValue := &types.BeaconVote{}
		if err := decidedValue.Decode(decidedValueBytes); err != nil {
			return errors.Wrap(err, "failed to parse decided value to BeaconData")
		}

		return b.validatePartialSigMsgForSlot(psigMsgs, b.State.StartingDuty.DutySlot())
	default:
		// Deriving the roots decodes the decided value, so a malformed one is rejected before the packet is checked.
		expectedRoots, err := runner.expectedPostConsensusSigningRoots()
		if err != nil {
			return errors.Wrap(err, "failed to derive the post-consensus roots of the decided value")
		}

		// The slot to validate partials against is the running duty's — as in the committee case above — not
		// the decided value's own Duty.Slot, so the check never depends on trusting the decided value's contents.
		if err := b.validatePartialSigMsgForSlot(psigMsgs, b.State.StartingDuty.DutySlot()); err != nil {
			return err
		}

		if err := b.validateValidatorIndexInPartialSigMsg(psigMsgs); err != nil {
			return err
		}

		return b.verifyExpectedPostConsensusRoots(psigMsgs, expectedRoots)
	}
}

func (b *BaseRunner) validateDecidedConsensusData(runner Runner, val types.Encoder) error {
	byts, err := val.Encode()
	if err != nil {
		return errors.Wrap(err, "could not encode decided value")
	}
	if err := runner.GetValCheckF()(byts); err != nil {
		return errors.Wrap(err, "decided value is invalid")
	}

	return nil
}

// verifyExpectedPostConsensusRoots validates a post-consensus packet against the expected signing roots (SIP #94
// §4): every message root must equal an expected root, each expected root is covered at most once, and every
// required root must be present; anything else rejects the whole packet. An optional root (the proposer's §6
// envelope entry) may be absent, so a block-only packet stays valid.
func (b *BaseRunner) verifyExpectedPostConsensusRoots(psigMsgs *types.PartialSignatureMessages, expectedRoots []PostConsensusSigningRoot) error {
	// Match each message to an expected root, covering each at most once: an unexpected root, or a second
	// entry for an already-covered one, rejects the packet.
	covered := make(map[[32]byte]struct{})
	for _, msg := range psigMsgs.Messages {
		matched := false
		for _, expectedRoot := range expectedRoots {
			if expectedRoot.Root != msg.SigningRoot {
				continue
			}
			if _, dup := covered[expectedRoot.Root]; dup {
				return types.NewError(types.WrongRootsCountErrorCode, "duplicate expected signing root")
			}
			covered[expectedRoot.Root] = struct{}{}
			matched = true
			break
		}
		if !matched {
			return types.NewError(types.WrongSigningRootErrorCode, "unexpected signing root")
		}
	}

	// Every required root must be covered; optional roots (the §6 envelope) may be absent.
	for _, expectedRoot := range expectedRoots {
		if _, ok := covered[expectedRoot.Root]; !expectedRoot.Optional && !ok {
			return types.NewError(types.WrongRootsCountErrorCode, "missing required signing root")
		}
	}
	return nil
}

// expectedSigningRoots returns the signing roots of objs under the domain of the running duty's epoch, each one
// required, for a runner whose post-consensus packet signs all of them under one domain.
func (b *BaseRunner) expectedSigningRoots(runner Runner, objs []types.HashRoot, domainType phase0.DomainType) ([]PostConsensusSigningRoot, error) {
	epoch := b.BeaconNetwork.EstimatedEpochAtSlot(b.State.StartingDuty.DutySlot())
	domain, err := runner.GetBeaconNode().DomainData(epoch, domainType)
	if err != nil {
		return nil, errors.Wrap(err, "could not get post-consensus root domain")
	}
	ret := make([]PostConsensusSigningRoot, 0, len(objs))
	for _, obj := range objs {
		root, err := types.ComputeETHSigningRoot(obj, domain)
		if err != nil {
			return nil, errors.Wrap(err, "could not compute ETH signing root")
		}
		ret = append(ret, PostConsensusSigningRoot{Root: root})
	}
	return ret, nil
}

func (b *BaseRunner) verifyExpectedRoot(runner Runner, psigMsgs *types.PartialSignatureMessages, expectedRootObjs []types.HashRoot, domain phase0.DomainType) error {
	if len(expectedRootObjs) != len(psigMsgs.Messages) {
		return types.NewError(types.WrongRootsCountErrorCode, "wrong expected roots count")
	}

	// convert expected roots to map and mark unique roots when verified
	sortedExpectedRoots, err := func(expectedRootObjs []types.HashRoot) ([][32]byte, error) {
		epoch := b.BeaconNetwork.EstimatedEpochAtSlot(b.State.StartingDuty.DutySlot())
		d, err := runner.GetBeaconNode().DomainData(epoch, domain)
		if err != nil {
			return nil, errors.Wrap(err, "could not get pre consensus root domain")
		}

		ret := make([][32]byte, 0)
		for _, rootI := range expectedRootObjs {
			r, err := types.ComputeETHSigningRoot(rootI, d)
			if err != nil {
				return nil, errors.Wrap(err, "could not compute ETH signing root")
			}
			ret = append(ret, r)
		}

		sort.Slice(ret, func(i, j int) bool {
			return string(ret[i][:]) < string(ret[j][:])
		})
		return ret, nil
	}(expectedRootObjs)
	if err != nil {
		return err
	}

	sortedRoots := func(msgs types.PartialSignatureMessages) [][32]byte {
		ret := make([][32]byte, 0)
		for _, msg := range msgs.Messages {
			ret = append(ret, msg.SigningRoot)
		}

		sort.Slice(ret, func(i, j int) bool {
			return string(ret[i][:]) < string(ret[j][:])
		})
		return ret
	}(*psigMsgs)

	// verify roots
	for i, r := range sortedRoots {
		if !bytes.Equal(sortedExpectedRoots[i][:], r[:]) {
			return types.NewError(types.WrongSigningRootErrorCode, "wrong signing root")
		}
	}
	return nil
}
