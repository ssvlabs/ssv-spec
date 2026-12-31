package ssv

import (
	"bytes"
	"fmt"

	"github.com/attestantio/go-eth2-client/spec/bellatrix"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
)

func dutyValueCheck(
	duty *types.ValidatorDuty,
	network types.BeaconNetwork,
	expectedType types.BeaconRole,
	validatorPK types.ValidatorPK,
	validatorIndex phase0.ValidatorIndex,
) error {
	dutyEpoch, currentEpoch := network.EstimatedEpochAtSlot(duty.Slot), network.EstimatedCurrentEpoch()
	if dutyEpoch > currentEpoch+1 {
		return types.NewError(types.DutyEpochTooFarFutureErrorCode,
			fmt.Sprintf("duty epoch %d is more than one epoch ahead of the current epoch %d", dutyEpoch, currentEpoch))
	}

	if expectedType != duty.Type {
		return types.NewError(types.WrongBeaconRoleTypeErrorCode,
			fmt.Sprintf("duty type %s does not match expected type %s", duty.Type, expectedType))
	}

	if !bytes.Equal(validatorPK[:], duty.PubKey[:]) {
		return types.NewError(types.WrongValidatorPubkeyErrorCode,
			fmt.Sprintf("duty pubkey %#x does not match the validator's pubkey %#x", duty.PubKey, validatorPK))
	}

	if validatorIndex != duty.ValidatorIndex {
		return types.NewError(types.WrongValidatorIndexErrorCode,
			fmt.Sprintf("duty validator index %d does not match the validator's index %d",
				duty.ValidatorIndex, validatorIndex))
	}

	return nil
}

// BeaconVoteValueCheckF validates the committee QBFT value (SIP #94 §2): the vote's invariants, the expected
// checkpoints, the same-slot rule, and slashability. The slashability data carries the decided attestation
// index, so a vote that differs from a signed one only in the index is a double vote.
//
// sameSlotBlock reports whether this operator's own view establishes that the block with the given root was
// proposed at slot (e.g. a head event naming that root and slot). A vote for such a block must carry index 0:
// one with index 1 is rejected, so the round changes instead of the cluster signing an attestation the network
// rejects (a SHOULD in SIP #94 §2). The view must be fixed when the instance starts: QBFT runs this check again
// on justified re-proposals and decided values, and a view that changed in between would reject a value the
// operator already prepared. Nil skips the rule, for an operator with no such view.
func BeaconVoteValueCheckF(
	signer types.BeaconSigner,
	slot phase0.Slot,
	sharePublicKeys []types.ShareValidatorPK,
	expectedSource phase0.Epoch,
	expectedTarget phase0.Epoch,
	sameSlotBlock func(blockRoot phase0.Root) bool,
) qbft.ProposedValueCheckF {
	return func(data []byte) error {
		bv := types.BeaconVote{}
		if err := bv.Decode(data); err != nil {
			return types.WrapError(types.DecodeBeaconVoteErrorCode, fmt.Errorf("failed decoding beacon vote: %w", err))
		}

		if err := bv.Validate(); err != nil {
			return err
		}

		if bv.Source.Epoch != expectedSource {
			return types.NewError(types.CheckpointMismatch,
				fmt.Sprintf("attestation data source checkpoint %d does not match expected %d",
					bv.Source.Epoch, expectedSource))
		}

		if bv.Target.Epoch != expectedTarget {
			return types.NewError(types.CheckpointMismatch,
				fmt.Sprintf("attestation data target checkpoint %d does not match expected %d",
					bv.Target.Epoch, expectedTarget))
		}

		if bv.AttestationDataIndex != 0 && sameSlotBlock != nil && sameSlotBlock(bv.BlockRoot) {
			return types.NewError(types.BeaconVoteSameSlotIndexErrorCode,
				"attestation data index must be 0 for a block of the attestation's own slot")
		}

		attestationData := &phase0.AttestationData{
			Slot:            slot,
			Index:           bv.AttestationDataIndex,
			BeaconBlockRoot: bv.BlockRoot,
			Source:          bv.Source,
			Target:          bv.Target,
		}

		for _, sharePublicKey := range sharePublicKeys {
			if err := signer.IsAttestationSlashable(sharePublicKey, attestationData); err != nil {
				return err
			}
		}
		return nil
	}
}

// ProposerValueCheckF validates the proposer QBFT value.
//
// feeRecipient is the validator's fee recipient, which an external bid must pay: the share's, the one the slot's
// proposer preferences sign (SIP #94 §5; see executePreferenceRound).
//
// runningDutySlot reports the running duty's slot so a value for any other slot is rejected before consensus can
// commit it. It is the only slot guard (there is no post-decide backstop), so production callers must pass a real
// provider; nil skips the bind and is for isolated value-check tests only.
func ProposerValueCheckF(
	signer types.BeaconSigner,
	network types.BeaconNetwork,
	validatorPK types.ValidatorPK,
	validatorIndex phase0.ValidatorIndex,
	sharePublicKey []byte,
	feeRecipient bellatrix.ExecutionAddress,
	runningDutySlot func() phase0.Slot,
) qbft.ProposedValueCheckF {
	return func(data []byte) error {
		cd := &types.ValidatorConsensusData{}
		if err := cd.Decode(data); err != nil {
			return types.WrapError(types.ProposerConsensusDataDecodeErrorCode, errors.Wrap(err, "failed decoding consensus data"))
		}
		// Bind the value to the running duty's slot (SIP #94 §4): QBFT decides whatever the leader proposes, and
		// an instance decided on another slot's value can never serve the running duty. A nil provider (isolated
		// value-check tests) or a 0 slot (no running duty) skips the bind.
		if runningDutySlot != nil {
			if want := runningDutySlot(); want != 0 && cd.Duty.Slot != want {
				return types.NewError(types.ProposerDutySlotMismatchErrorCode,
					fmt.Sprintf("consensus data duty slot %d does not match running duty slot %d", cd.Duty.Slot, want))
			}
		}

		// The Validate rules pin the leader-stamped Version to Gloas (SIP #94 §4) and decode the proposal.
		proposalData, err := cd.ValidatedBlockData()
		if err != nil {
			return types.NewError(types.QBFTValueInvalidErrorCode, fmt.Sprintf("invalid value: %v", err))
		}

		if err := dutyValueCheck(&cd.Duty, network, types.BNRoleProposer, validatorPK, validatorIndex); err != nil {
			return errors.Wrap(err, "duty invalid")
		}

		block := proposalData.Block
		// The block must be for the duty's slot (SIP #94 §4).
		if block.Slot != cd.Duty.Slot {
			return types.NewError(types.ProposerBlockSlotMismatchErrorCode,
				fmt.Sprintf("block slot %d does not match duty slot %d", block.Slot, cd.Duty.Slot))
		}
		// The block must name the duty's validator, whose key signs it; the beacon node would reject any other
		// proposer index, losing the slot (SIP #94 §4).
		if block.ProposerIndex != cd.Duty.ValidatorIndex {
			return types.NewError(types.ProposerBlockProposerIndexMismatchErrorCode,
				fmt.Sprintf("block proposer index %d does not match duty validator index %d",
					block.ProposerIndex, cd.Duty.ValidatorIndex))
		}
		// The bid must be this block's, for its slot and on its parent: the beacon chain rejects a block whose bid
		// names another slot or parent (process_execution_payload_bid), so signing such a value would lose the
		// slot at publication instead of changing round.
		bid := block.Body.SignedExecutionPayloadBid.Message
		if bid.Slot != block.Slot {
			return types.NewError(types.ProposerBidSlotMismatchErrorCode,
				fmt.Sprintf("bid slot %d does not match block slot %d", bid.Slot, block.Slot))
		}
		if bid.ParentBlockRoot != block.ParentRoot {
			return types.NewError(types.ProposerBidParentRootMismatchErrorCode,
				fmt.Sprintf("bid parent block root %#x does not match block parent root %#x",
					bid.ParentBlockRoot, block.ParentRoot))
		}
		// An external bid must pay the validator's fee recipient (SIP #94 §4): its builder pays the address the bid
		// names (process_execution_payload_bid), and nothing else in the value ties the bid to the validator. What
		// the bid pays does not matter, so one that pays through the execution layer only, or nothing, is checked
		// too. A self-build bid pays nothing, and is not checked.
		selfBuild := bid.BuilderIndex == gloas.BuilderIndexSelfBuild
		if !selfBuild && bid.FeeRecipient != feeRecipient {
			return types.NewError(types.ProposerBidFeeRecipientMismatchErrorCode,
				fmt.Sprintf("external bid fee recipient %#x does not match the validator's fee recipient %#x",
					bid.FeeRecipient, feeRecipient))
		}
		// payload_root is non-zero iff the bid is self-build (SIP #94 §4).
		payloadZero := proposalData.PayloadRoot == phase0.Root{}
		if selfBuild == payloadZero {
			return types.NewError(types.QBFTValueInvalidErrorCode, "payload_root presence does not match self-build bid")
		}
		return signer.IsBeaconBlockSlashable(sharePublicKey, block.Slot)
	}
}

// AggregatorValueCheckF validates the aggregator QBFT value: its size, the consensus data (a Gloas
// AggregateAndProof, see ValidatorConsensusData.Validate), the duty, and that the aggregate and proof is the
// duty's:
//   - it names the duty's validator as its aggregator (SIP #94 §2): that validator's key signs it
//   - its attestation is of the duty's slot, which the selection proof is for
//
// The network rejects an aggregate and proof that fails either, so signing one would lose the duty.
//
// The size is checked because decoding does not bound it: a Gloas aggregate's aggregation bits are a progressive
// bitlist. The bound is the one message validation sets on the full data (types.MaxFullDataSize), so the two
// agree on what an aggregator's value may be.
//
// runningDutySlot binds the value to the running duty's slot, as in ProposerValueCheckF: production callers
// must pass a real provider, and nil skips the bind for isolated value-check tests.
func AggregatorValueCheckF(
	signer types.BeaconSigner,
	network types.BeaconNetwork,
	validatorPK types.ValidatorPK,
	validatorIndex phase0.ValidatorIndex,
	runningDutySlot func() phase0.Slot,
) qbft.ProposedValueCheckF {
	return func(data []byte) error {
		if len(data) > types.MaxAggregatorValueSize {
			return types.NewError(types.AggregatorValueTooBigErrorCode,
				fmt.Sprintf("consensus data of %d bytes is over the aggregator's limit of %d",
					len(data), types.MaxAggregatorValueSize))
		}
		cd := &types.ValidatorConsensusData{}
		if err := cd.Decode(data); err != nil {
			return errors.Wrap(err, "failed decoding consensus data")
		}
		// An instance decided on another slot's value can never serve the running duty. A nil provider or a 0
		// slot (no running duty) skips the bind.
		if runningDutySlot != nil {
			if want := runningDutySlot(); want != 0 && cd.Duty.Slot != want {
				return types.NewError(types.AggregatorDutySlotMismatchErrorCode,
					fmt.Sprintf("consensus data duty slot %d does not match running duty slot %d", cd.Duty.Slot, want))
			}
		}
		if err := cd.Validate(); err != nil {
			return types.NewError(types.QBFTValueInvalidErrorCode, fmt.Sprintf("invalid value: %v", err))
		}

		if err := dutyValueCheck(&cd.Duty, network, types.BNRoleAggregator, validatorPK, validatorIndex); err != nil {
			return errors.Wrap(err, "duty invalid")
		}

		aggregateAndProof, _, err := cd.GetAggregateAndProof()
		if err != nil {
			return errors.Wrap(err, "could not get aggregate and proof")
		}
		if aggregateAndProof.Gloas.AggregatorIndex != cd.Duty.ValidatorIndex {
			return types.NewError(types.AggregatorIndexMismatchErrorCode,
				fmt.Sprintf("aggregate and proof aggregator index %d does not match duty validator index %d",
					aggregateAndProof.Gloas.AggregatorIndex, cd.Duty.ValidatorIndex))
		}
		if aggregateAndProof.Gloas.Aggregate.Data.Slot != cd.Duty.Slot {
			return types.NewError(types.AggregatorAggregateSlotMismatchErrorCode,
				fmt.Sprintf("aggregate slot %d does not match duty slot %d",
					aggregateAndProof.Gloas.Aggregate.Data.Slot, cd.Duty.Slot))
		}
		return nil
	}
}

// SyncCommitteeContributionValueCheckF validates the sync committee contribution QBFT value: the consensus data
// (the Contributions at the Gloas version, see ValidatorConsensusData.Validate), the duty, and that the
// contributions are ones the runner can sign and submit:
//   - there is at least one: a duty with none to make ends without consensus
//   - each is of the duty's slot, which its selection proof is for
//   - no two are equal: equal ones have one post-consensus signing root, which a message may hold once only
//     (see verifyExpectedPostConsensusRoots)
//
// The network drops a contribution of another slot, and the post-consensus round rejects every operator's
// message for a value with no contribution or with a repeated one. So a value that fails any of the three
// would lose the duty.
//
// runningDutySlot binds the value to the running duty's slot, as in ProposerValueCheckF: production callers
// must pass a real provider, and nil skips the bind for isolated value-check tests.
//
// TODO: check each contribution's selection proof and beacon block root.
func SyncCommitteeContributionValueCheckF(
	signer types.BeaconSigner,
	network types.BeaconNetwork,
	validatorPK types.ValidatorPK,
	validatorIndex phase0.ValidatorIndex,
	runningDutySlot func() phase0.Slot,
) qbft.ProposedValueCheckF {
	return func(data []byte) error {
		cd := &types.ValidatorConsensusData{}
		if err := cd.Decode(data); err != nil {
			return errors.Wrap(err, "failed decoding consensus data")
		}
		// An instance decided on another slot's value can never serve the running duty. A nil provider or a 0
		// slot (no running duty) skips the bind.
		if runningDutySlot != nil {
			if want := runningDutySlot(); want != 0 && cd.Duty.Slot != want {
				return types.NewError(types.SyncCommitteeContributionDutySlotMismatchErrorCode,
					fmt.Sprintf("consensus data duty slot %d does not match running duty slot %d", cd.Duty.Slot, want))
			}
		}
		if err := cd.Validate(); err != nil {
			return types.NewError(types.QBFTValueInvalidErrorCode, fmt.Sprintf("invalid value: %v", err))
		}

		if err := dutyValueCheck(&cd.Duty, network, types.BNRoleSyncCommitteeContribution, validatorPK, validatorIndex); err != nil {
			return errors.Wrap(err, "duty invalid")
		}

		contributions, err := cd.GetSyncCommitteeContributions()
		if err != nil {
			return errors.Wrap(err, "could not get contributions")
		}
		if len(contributions) == 0 {
			return types.NewError(types.SyncCommitteeContributionsEmptyErrorCode, "no contributions")
		}
		seen := make(map[[32]byte]struct{}, len(contributions))
		for _, c := range contributions {
			if c.Contribution.Slot != cd.Duty.Slot {
				return types.NewError(types.SyncCommitteeContributionSlotMismatchErrorCode,
					fmt.Sprintf("contribution slot %d does not match duty slot %d", c.Contribution.Slot, cd.Duty.Slot))
			}
			root, err := c.HashTreeRoot()
			if err != nil {
				return errors.Wrap(err, "could not hash contribution")
			}
			if _, repeated := seen[root]; repeated {
				return types.NewError(types.SyncCommitteeContributionRepeatedErrorCode,
					fmt.Sprintf("contribution of subcommittee %d is repeated", c.Contribution.SubcommitteeIndex))
			}
			seen[root] = struct{}{}
		}
		return nil
	}
}
