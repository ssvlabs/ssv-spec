package types

// The size of each role's largest value. Message validation holds the full data of a consensus message to its
// role's (MaxFullDataSize), not to the one limit of SignedSSVMessage.FullData.
//
// A value over its role's size does not decode, except an aggregator's: a Gloas aggregate's aggregation bits are
// a progressive bitlist (EIP-7916), which has no bound. The aggregator's value check applies the size itself.
const (
	// maxValidatorDutySize is the largest ValidatorDuty: its fixed part and 13 sync committee indices.
	maxValidatorDutySize = 108 + 13*8

	// maxValidatorConsensusDataOverhead is a ValidatorConsensusData besides its DataSSZ: two offsets, the Version
	// and the largest Duty.
	maxValidatorConsensusDataOverhead = 4 + 8 + 4 + maxValidatorDutySize

	// MaxCommitteeValueSize is the size of a BeaconVote, which is fixed.
	MaxCommitteeValueSize = 120

	// MaxProposerValueSize is a ValidatorConsensusData with its DataSSZ at the limit, 2^23. It is FullData's own
	// limit. The largest proposal the beacon chain accepts is far below it, unless its parent payload holds many
	// deposit requests, the one list of a Gloas block that the chain does not limit.
	MaxProposerValueSize = maxValidatorConsensusDataOverhead + 8388608 // 8388836

	// MaxAggregatedAttestationSize is the aggregate that the aggregator's limit allows for: one with 131072 bytes
	// of aggregation bits. The beacon chain's largest has an eighth of that, a bit per validator of a slot's
	// committees, and takes 16621 bytes.
	MaxAggregatedAttestationSize = 4 + 128 + 96 + 8 + 131072 // 131308

	// MaxAggregatorValueSize is a ValidatorConsensusData holding an AggregateAndProof: the aggregator's index, the
	// aggregate's offset, the selection proof and the aggregate. The limit is on the whole value, so an aggregate
	// may exceed MaxAggregatedAttestationSize by what a smaller duty leaves.
	MaxAggregatorValueSize = maxValidatorConsensusDataOverhead + 8 + 4 + 96 + MaxAggregatedAttestationSize // 131644

	// MaxSyncCommitteeContributionValueSize is a ValidatorConsensusData holding 13 contributions, each an offset, a
	// selection proof and a SyncCommitteeContribution.
	MaxSyncCommitteeContributionValueSize = maxValidatorConsensusDataOverhead + 13*(4+96+160) // 3608
)

// MaxFullDataSize returns the limit on the full data of the role's consensus messages: the size of the role's
// largest value. ok is false for a role that decides no value.
func MaxFullDataSize(role RunnerRole) (size int, ok bool) {
	switch role {
	case RoleCommittee:
		return MaxCommitteeValueSize, true
	case RoleAggregator:
		return MaxAggregatorValueSize, true
	case RoleProposer:
		return MaxProposerValueSize, true
	case RoleSyncCommitteeContribution:
		return MaxSyncCommitteeContributionValueSize, true
	default:
		return 0, false
	}
}
