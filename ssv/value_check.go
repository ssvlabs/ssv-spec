package ssv

import (
	"bytes"
	"fmt"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
	"math"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/types"
)

func dutyValueCheck(
	duty *types.ValidatorDuty,
	network types.BeaconNetwork,
	expectedType types.BeaconRole,
	validatorPK types.ValidatorPK,
	validatorIndex phase0.ValidatorIndex,
) error {
	if network.EstimatedEpochAtSlot(duty.Slot) > network.EstimatedCurrentEpoch()+1 {
		return types.NewError(types.DutyEpochTooFarFutureErrorCode, "duty epoch is into far future")
	}

	if expectedType != duty.Type {
		return types.NewError(types.WrongBeaconRoleTypeErrorCode, "wrong beacon role type")
	}

	if !bytes.Equal(validatorPK[:], duty.PubKey[:]) {
		return types.NewError(types.WrongValidatorPubkeyErrorCode, "wrong validator pk")
	}

	if validatorIndex != duty.ValidatorIndex {
		return types.NewError(types.WrongValidatorIndexErrorCode, "wrong validator index")
	}

	return nil
}

func BeaconVoteValueCheckF(
	signer types.BeaconSigner,
	slot phase0.Slot,
	sharePublicKeys []types.ShareValidatorPK,
	expectedSource phase0.Epoch,
	expectedTarget phase0.Epoch,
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

		attestationData := &phase0.AttestationData{
			Slot: slot,
			// Consensus data is unaware of CommitteeIndex
			// We use -1 to not run into issues with the duplicate value slashing check:
			// (data_1 != data_2 and data_1.target.epoch == data_2.target.epoch)
			Index:           math.MaxUint64,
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

// ProposerValueCheckF validates the proposer QBFT value. runningDutySlot reports the slot of the duty this
// runner is running, so a value for any other slot is rejected: the value's duty comes from the leader, so the
// block-vs-duty checks below alone can't stop duty and block slots being shifted together. A nil provider skips
// the check and is for isolated value-check tests only.
func ProposerValueCheckF(
	signer types.BeaconSigner,
	network types.BeaconNetwork,
	validatorPK types.ValidatorPK,
	validatorIndex phase0.ValidatorIndex,
	sharePublicKey []byte,
	runningDutySlot func() phase0.Slot,
) qbft.ProposedValueCheckF {
	return func(data []byte) error {
		cd := &types.ValidatorConsensusData{}
		if err := cd.Decode(data); err != nil {
			return errors.Wrap(err, "failed decoding consensus data")
		}
		// A nil provider or a 0 slot (no running duty) skips the check.
		if runningDutySlot != nil {
			if want := runningDutySlot(); want != 0 && cd.Duty.Slot != want {
				return types.NewError(types.ProposerDutySlotMismatchErrorCode,
					fmt.Sprintf("consensus data duty slot %d does not match running duty slot %d", cd.Duty.Slot, want))
			}
		}
		if err := cd.Validate(); err != nil {
			return types.NewError(types.QBFTValueInvalidErrorCode, "invalid value")
		}

		if err := dutyValueCheck(&cd.Duty, network, types.BNRoleProposer, validatorPK, validatorIndex); err != nil {
			return errors.Wrap(err, "duty invalid")
		}

		blockData, _, err := cd.GetBlockData()
		if err != nil {
			return errors.Wrap(err, "could not get block data")
		}

		slot, err := blockData.Slot()
		if err != nil {
			return errors.Wrap(err, "failed to get slot from block data")
		}
		if slot != cd.Duty.Slot {
			return types.NewError(types.ProposerBlockSlotMismatchErrorCode,
				fmt.Sprintf("block slot %d does not match duty slot %d", slot, cd.Duty.Slot))
		}
		proposerIndex, err := blockData.ProposerIndex()
		if err != nil {
			return errors.Wrap(err, "failed to get proposer index from block data")
		}
		if proposerIndex != cd.Duty.ValidatorIndex {
			return types.NewError(types.ProposerBlockProposerIndexMismatchErrorCode,
				fmt.Sprintf("block proposer index %d does not match duty validator index %d",
					proposerIndex, cd.Duty.ValidatorIndex))
		}
		return signer.IsBeaconBlockSlashable(sharePublicKey, slot)
	}
}

func AggregatorValueCheckF(
	signer types.BeaconSigner,
	network types.BeaconNetwork,
	validatorPK types.ValidatorPK,
	validatorIndex phase0.ValidatorIndex,
) qbft.ProposedValueCheckF {
	return func(data []byte) error {
		cd := &types.ValidatorConsensusData{}
		if err := cd.Decode(data); err != nil {
			return errors.Wrap(err, "failed decoding consensus data")
		}
		if err := cd.Validate(); err != nil {
			return types.NewError(types.QBFTValueInvalidErrorCode, "invalid value")
		}

		if err := dutyValueCheck(&cd.Duty, network, types.BNRoleAggregator, validatorPK, validatorIndex); err != nil {
			return errors.Wrap(err, "duty invalid")
		}
		return nil
	}
}

func SyncCommitteeContributionValueCheckF(
	signer types.BeaconSigner,
	network types.BeaconNetwork,
	validatorPK types.ValidatorPK,
	validatorIndex phase0.ValidatorIndex,
) qbft.ProposedValueCheckF {
	return func(data []byte) error {
		cd := &types.ValidatorConsensusData{}
		if err := cd.Decode(data); err != nil {
			return errors.Wrap(err, "failed decoding consensus data")
		}
		if err := cd.Validate(); err != nil {
			return types.NewError(types.QBFTValueInvalidErrorCode, "invalid value")
		}

		if err := dutyValueCheck(&cd.Duty, network, types.BNRoleSyncCommitteeContribution, validatorPK, validatorIndex); err != nil {
			return errors.Wrap(err, "duty invalid")
		}

		//contributions, _ := cd.GetSyncCommitteeContributions()
		//
		//for _, c := range contributions {
		//	// TODO check we have selection proof for contribution
		//	// TODO check slot == duty slot
		//	// TODO check beacon block root somehow? maybe all beacon block roots should be equal?
		//
		//}
		return nil
	}
}
