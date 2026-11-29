package types

// https://github.com/ssvlabs/ssv-spec/issues/423 - this can be taken down to one byte on the wire
type RunnerRole int32

const (
	RoleCommittee                 = RunnerRole(0)
	RoleAggregator                = RunnerRole(1)
	RoleProposer                  = RunnerRole(2)
	RoleSyncCommitteeContribution = RunnerRole(3)

	RoleValidatorRegistration = RunnerRole(4)
	RoleVoluntaryExit         = RunnerRole(5)

	// Gloas (ePBS) roles, per SIP #94. Value 6 stays unused.
	RolePTCAttester         = RunnerRole(7)
	RoleProposerPreferences = RunnerRole(8)

	RoleUnknown = RunnerRole(-1)
)

// String returns name of the runner role
func (r RunnerRole) String() string {
	switch r {
	case RoleCommittee:
		return "COMMITTEE_RUNNER"
	case RoleAggregator:
		return "AGGREGATOR_RUNNER"
	case RoleProposer:
		return "PROPOSER_RUNNER"
	case RoleSyncCommitteeContribution:
		return "SYNC_COMMITTEE_CONTRIBUTION_RUNNER"
	case RoleValidatorRegistration:
		return "VALIDATOR_REGISTRATION_RUNNER"
	case RoleVoluntaryExit:
		return "VOLUNTARY_EXIT_RUNNER"
	case RolePTCAttester:
		return "PTC_ATTESTER_RUNNER"
	case RoleProposerPreferences:
		return "PROPOSER_PREFERENCES_RUNNER"
	default:
		return "UNDEFINED"
	}
}
