package testingutils

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ssvlabs/ssv-spec/types"
)

// TestKnownDomainTypes keeps TestingKnownDomainTypes equal to the spec's own list: adding a domain to the spec,
// or removing one, without updating the vectors' list fails here.
func TestKnownDomainTypes(t *testing.T) {
	require.ElementsMatch(t, types.KnownDomainTypes(), TestingKnownDomainTypes)
}
