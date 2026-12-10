package valcheckattestations

import (
	"encoding/hex"

	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/valcheck"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// MinoritySlashableLastShare tests that the slashability check covers every share, not only the first: the vote is
// slashable for the last of the shares only, and is rejected.
func MinoritySlashableLastShare() tests.SpecTest {
	data := testingutils.TestBeaconVote
	input, err := data.Encode()
	if err != nil {
		panic(err.Error())
	}
	slot := phase0.Slot(testingutils.TestingDutySlotGloas)

	keySet := testingutils.Testing4SharesSet()
	sharesPKBytes := make([]types.ShareValidatorPK, 0)
	for _, opShare := range testingutils.SortedMapKeys(keySet.Shares) {
		sharesPKBytes = append(sharesPKBytes, opShare.Value.Serialize())
	}
	slashableMap := map[string][]phase0.Slot{
		hex.EncodeToString(sharesPKBytes[len(sharesPKBytes)-1]): {slot},
	}

	return valcheck.NewSpecTest(
		"attestation value check with the last share slashable",
		testdoc.ValCheckAttestationMinoritySlashableLastShareDoc,
		types.BeaconTestNetwork,
		types.RoleCommittee,
		slot,
		input,
		*data.Source,
		*data.Target,
		slashableMap,
		sharesPKBytes,
		types.SlashableAttestationErrorCode,
		false,
	)
}
