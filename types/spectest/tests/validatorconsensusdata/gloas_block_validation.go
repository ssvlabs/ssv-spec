package validatorconsensusdata

import (
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// GloasBlockValidation tests a valid consensus data with a Gloas block (SIP #94 §4)
func GloasBlockValidation() *ValidatorConsensusDataTest {
	return NewValidatorConsensusDataTest(
		"valid gloas block",
		testdoc.ValidatorConsensusDataTestGloasBlockDoc,
		*testingutils.TestProposerConsensusDataV(gloas.DataVersionGloas),
		0,
	)
}

// InvalidGloasBlockValidation tests an invalid consensus data with empty Gloas proposal data
func InvalidGloasBlockValidation() *ValidatorConsensusDataTest {
	version := gloas.DataVersionGloas

	cd := &types.ValidatorConsensusData{
		Duty:    *testingutils.TestingProposerDutyV(version),
		Version: version,
		DataSSZ: []byte{},
	}
	return NewValidatorConsensusDataTest(
		"invalid gloas block",
		testdoc.ValidatorConsensusDataTestInvalidGloasBlockDoc,
		*cd,
		types.UnmarshalSSZErrorCode,
	)
}

// NonGloasVersionValidation tests an invalid consensus data whose Version is not Gloas, carrying valid Gloas
// proposal data (SIP #94 §4 pins the version)
func NonGloasVersionValidation() *ValidatorConsensusDataTest {
	cd := testingutils.TestProposerConsensusDataV(gloas.DataVersionGloas)
	cd.Version = gloas.DataVersionGloas - 1

	return NewValidatorConsensusDataTest(
		"non-gloas version",
		testdoc.ValidatorConsensusDataTestNonGloasVersionDoc,
		*cd,
		types.UnknownBlockVersionErrorCode,
	)
}

// GloasBlockListOverLimitValidation tests an invalid consensus data whose block holds one attestation more than
// a Gloas block may. The list is progressive, so the block decodes, and the limit is checked on its own
// (SIP #94 §4).
func GloasBlockListOverLimitValidation() *ValidatorConsensusDataTest {
	return gloasBlockOverLimitTest(
		"gloas block list over limit",
		testdoc.ValidatorConsensusDataTestGloasBlockListOverLimitDoc,
		gloas.TestingBlockLists{Attestations: 9}, // one over MAX_ATTESTATIONS_ELECTRA
	)
}

// GloasBlockAttestingIndicesOverLimitValidation tests an invalid consensus data whose block has an attester
// slashing whose first attestation holds one attesting index more than it may. That list is progressive too, so
// the block decodes: the beacon chain asserts the limit in is_valid_indexed_attestation (SIP #94 §4).
func GloasBlockAttestingIndicesOverLimitValidation() *ValidatorConsensusDataTest {
	return gloasBlockOverLimitTest(
		"gloas block attesting indices over limit",
		testdoc.ValidatorConsensusDataTestGloasBlockAttestingIndicesOverLimitDoc,
		gloas.TestingBlockLists{AttesterSlashings: 1, AttestingIndices1: 131073}, // one over MAX_VALIDATORS_PER_COMMITTEE * MAX_COMMITTEES_PER_SLOT
	)
}

// gloasBlockOverLimitTest is an invalid consensus data whose block holds the given lists, one of them over its
// limit: it is rejected with the list-limit error code.
func gloasBlockOverLimitTest(name, documentation string, lists gloas.TestingBlockLists) *ValidatorConsensusDataTest {
	version := gloas.DataVersionGloas
	duty := testingutils.TestingProposerDutyV(version)

	dataSSZ, err := (&gloas.GloasProposalData{
		Block:       gloas.TestingBeaconBlockWithLists(duty.Slot, lists),
		PayloadRoot: testingutils.TestingGloasPayloadRoot,
	}).MarshalSSZ()
	if err != nil {
		panic(err.Error())
	}

	return NewValidatorConsensusDataTest(
		name,
		documentation,
		types.ValidatorConsensusData{Duty: *duty, Version: version, DataSSZ: dataSSZ},
		types.ProposerBlockListLimitErrorCode,
	)
}
