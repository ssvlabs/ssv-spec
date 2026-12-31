package types

import (
	"testing"

	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/stretchr/testify/require"
)

// TestMainnetForkAtEpoch pins the mainnet fork schedule: the genesis domain up to the Alan fork epoch, the Alan
// domain from it.
func TestMainnetForkAtEpoch(t *testing.T) {
	const alanEpoch = phase0.Epoch(327_375)

	for _, tc := range []struct {
		epoch phase0.Epoch
		want  DomainType
	}{
		{0, GenesisMainnet},
		{alanEpoch - 1, GenesisMainnet},
		{alanEpoch, AlanMainnet},
		{alanEpoch + 1, AlanMainnet},
	} {
		fork, err := MainnetNetworkID.ForkAtEpoch(tc.epoch)
		require.NoError(t, err)
		require.Equal(t, tc.want, fork.Domain, "epoch %d", tc.epoch)
	}
}
