package validatorconsensusdata

import (
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// ConsensusDataEncoding tests encoding and decoding ValidatorConsensusData for all duties
func ConsensusDataEncoding(name, documentation string, cd *types.ValidatorConsensusData) *EncodingTest {

	byts, err := cd.Encode()
	if err != nil {
		panic(err.Error())
	}
	root, err := cd.HashTreeRoot()
	if err != nil {
		panic(err.Error())
	}

	return NewEncodingTest(
		name,
		documentation,
		byts,
		root,
	)
}

func ProposerConsensusDataEncoding() *EncodingTest {
	return ConsensusDataEncoding(
		"proposer encoding",
		testdoc.ValidatorConsensusDataEncodingTestProposerDoc,
		testingutils.TestProposerConsensusDataV(gloas.DataVersionGloas),
	)
}
func AggregatorConsensusDataEncoding() *EncodingTest {
	return ConsensusDataEncoding(
		"aggregation encoding",
		testdoc.ValidatorConsensusDataEncodingTestAggregatorDoc,
		testingutils.TestAggregatorConsensusData(gloas.DataVersionGloas),
	)
}
func SyncCommitteeContributionConsensusDataEncoding() *EncodingTest {
	return ConsensusDataEncoding(
		"sync committee contribution encoding",
		testdoc.ValidatorConsensusDataEncodingTestSyncCommitteeContributionDoc,
		testingutils.TestSyncCommitteeContributionConsensusData,
	)
}
