package maxmsgsize

import (
	"testing"

	"github.com/attestantio/go-eth2-client/spec/electra"
	"github.com/stretchr/testify/require"

	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
)

// TestRoleLimitsAreLargestValues pins each role's full data limit to the size of the role's largest value, and
// that value to the vectors' constants.
func TestRoleLimitsAreLargestValues(t *testing.T) {
	for _, tc := range []struct {
		role  types.RunnerRole
		value types.Encoder
		want  int
	}{
		{types.RoleCommittee, maxBeaconVote(), MaxSizeBeaconVote},
		{types.RoleAggregator, maxAggregatorConsensusData(), MaxSizeAggregatorConsensusData},
		{types.RoleProposer, maxConsensusData(), MaxSizeFullConsensusData},
		{types.RoleSyncCommitteeContribution, maxSyncCommitteeContributionConsensusData(), MaxSizeSyncCommitteeContributionConsensusData},
	} {
		t.Run(tc.role.String(), func(t *testing.T) {
			limit, ok := types.MaxFullDataSize(tc.role)
			require.True(t, ok)
			require.Equal(t, tc.want, limit)

			encoded, err := tc.value.Encode()
			require.NoError(t, err)
			require.Len(t, encoded, limit)
		})
	}

	for _, role := range []types.RunnerRole{types.RoleVoluntaryExit, types.RolePTCAttester, types.RoleProposerPreferences, types.RoleUnknown, 4, 6} {
		_, ok := types.MaxFullDataSize(role)
		require.False(t, ok, role.String())
	}

	require.Equal(t, 120, MaxSizeBeaconVote)
	require.Equal(t, 131308, MaxSizeAggregatedAttestation)
	require.Equal(t, 131644, MaxSizeAggregatorConsensusData)
	require.Equal(t, 3608, MaxSizeSyncCommitteeContributionConsensusData)
	require.Equal(t, 8388836, MaxSizeFullConsensusData)
}

// TestLargestValuesAreValid checks that the largest values are ones their value checks decode, and that the
// aggregate of the aggregator's is at its bound.
func TestLargestValuesAreValid(t *testing.T) {
	require.NoError(t, maxAggregatorConsensusData().Validate())
	require.NoError(t, maxSyncCommitteeContributionConsensusData().Validate())
	require.NoError(t, maxGloasProposerConsensusDataWithoutDepositRequests().Validate())

	aggregate, err := maxAggregatedAttestation().MarshalSSZ()
	require.NoError(t, err)
	require.Len(t, aggregate, MaxSizeAggregatedAttestation)
}

// TestLargestGloasProposal pins the size of the largest proposal without deposit requests, and what each deposit
// request adds to it: the chain does not limit them, so they alone can take a proposal to the proposer's limit.
func TestLargestGloasProposal(t *testing.T) {
	proposal := maxGloasProposalWithoutDepositRequests()
	encoded, err := proposal.MarshalSSZ()
	require.NoError(t, err)
	require.Len(t, encoded, MaxSizeGloasProposalDataWithoutDepositRequests)

	value, err := maxGloasProposerConsensusDataWithoutDepositRequests().Encode()
	require.NoError(t, err)
	require.Len(t, value, MaxSizeGloasProposerConsensusDataWithoutDepositRequests)

	requests := proposal.Block.Body.ParentExecutionRequests
	requests.Deposits = append(requests.Deposits, &electra.DepositRequest{WithdrawalCredentials: make([]byte, 32)})
	require.NoError(t, gloas.ValidateListLimits(proposal.Block))
	encoded, err = proposal.MarshalSSZ()
	require.NoError(t, err)
	require.Len(t, encoded, MaxSizeGloasProposalDataWithoutDepositRequests+SizeDepositRequest)

	// The proposer's limit leaves room for this many deposit requests.
	require.Equal(t, 30907, (MaxSizeDataSSZ-MaxSizeGloasProposalDataWithoutDepositRequests)/SizeDepositRequest)
}
