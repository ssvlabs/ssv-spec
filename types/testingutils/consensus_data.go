package testingutils

import (
	"crypto/sha256"

	"github.com/attestantio/go-eth2-client/spec"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	ssz "github.com/ferranbt/fastssz"

	"github.com/ssvlabs/ssv-spec/types"
)

// ==================================================
// Aggregator
// ==================================================

var TestAggregatorConsensusData = func(version spec.DataVersion) *types.ValidatorConsensusData {
	return &types.ValidatorConsensusData{
		Duty:    *TestingAggregatorDuty(version),
		DataSSZ: TestingAggregateAndProofBytesV(version),
		Version: version,
	}
}
var TestAggregatorConsensusDataByts = func(version spec.DataVersion) []byte {
	byts, _ := TestAggregatorConsensusData(version).Encode()
	return byts
}

// ==================================================
// Attester
// ==================================================

// Used only as invalid test case
var TestAttesterConsensusData = &types.ValidatorConsensusData{
	Duty:    *TestingAttesterDuty(spec.DataVersionPhase0).ValidatorDuties[0],
	DataSSZ: TestingAttestationDataBytes(spec.DataVersionPhase0),
	Version: spec.DataVersionPhase0,
}
var TestAttesterConsensusDataByts, _ = TestAttesterConsensusData.Encode()

// ==================================================
// Sync Committee
// ==================================================

// Used only as invalid test case
var TestSyncCommitteeConsensusData = &types.ValidatorConsensusData{
	Duty:    *TestingSyncCommitteeDuty(spec.DataVersionPhase0).ValidatorDuties[0],
	DataSSZ: TestingSyncCommitteeBlockRoot[:],
	Version: spec.DataVersionPhase0,
}
var TestSyncCommitteeConsensusDataByts, _ = TestSyncCommitteeConsensusData.Encode()

// ==================================================
// Proposer
// ==================================================

var TestProposerConsensusDataV = func(version spec.DataVersion) *types.ValidatorConsensusData {
	duty := TestingProposerDutyV(version)
	return &types.ValidatorConsensusData{
		Duty:    *duty,
		Version: version,
		DataSSZ: TestingBeaconBlockBytesV(version),
	}
}

var TestProposerConsensusDataBytsV = func(version spec.DataVersion) []byte {
	cd := TestProposerConsensusDataV(version)
	byts, _ := cd.Encode()
	return byts
}

var TestProposerBlindedBlockConsensusDataV = func(version spec.DataVersion) *types.ValidatorConsensusData {
	return &types.ValidatorConsensusData{
		Duty:    *TestingProposerDutyV(version),
		Version: version,
		DataSSZ: TestingBlindedBeaconBlockBytesV(version),
	}
}

var TestProposerBlindedBlockConsensusDataBytsV = func(version spec.DataVersion) []byte {
	cd := TestProposerBlindedBlockConsensusDataV(version)
	byts, _ := cd.Encode()
	return byts
}

// TestProposerConsensusDataMutatedBlockByts returns cd encoded with its block's slot and proposer index changed by
// mutate. cd's own duty is encoded as is.
func TestProposerConsensusDataMutatedBlockByts(cd *types.ValidatorConsensusData, mutate func(*phase0.Slot, *phase0.ValidatorIndex)) []byte {
	blk, _, err := cd.GetBlockData() // decodes a fresh copy
	if err != nil {
		panic(err.Error())
	}

	var obj ssz.Marshaler
	switch {
	case blk.Version == spec.DataVersionCapella && blk.Blinded:
		mutate(&blk.CapellaBlinded.Slot, &blk.CapellaBlinded.ProposerIndex)
		obj = blk.CapellaBlinded
	case blk.Version == spec.DataVersionCapella:
		mutate(&blk.Capella.Slot, &blk.Capella.ProposerIndex)
		obj = blk.Capella
	case blk.Version == spec.DataVersionDeneb && blk.Blinded:
		mutate(&blk.DenebBlinded.Slot, &blk.DenebBlinded.ProposerIndex)
		obj = blk.DenebBlinded
	case blk.Version == spec.DataVersionDeneb:
		mutate(&blk.Deneb.Block.Slot, &blk.Deneb.Block.ProposerIndex)
		obj = blk.Deneb
	case blk.Version == spec.DataVersionElectra && blk.Blinded:
		mutate(&blk.ElectraBlinded.Slot, &blk.ElectraBlinded.ProposerIndex)
		obj = blk.ElectraBlinded
	case blk.Version == spec.DataVersionElectra:
		mutate(&blk.Electra.Block.Slot, &blk.Electra.Block.ProposerIndex)
		obj = blk.Electra
	case blk.Version == spec.DataVersionFulu && blk.Blinded:
		mutate(&blk.FuluBlinded.Slot, &blk.FuluBlinded.ProposerIndex)
		obj = blk.FuluBlinded
	case blk.Version == spec.DataVersionFulu:
		mutate(&blk.Fulu.Block.Slot, &blk.Fulu.Block.ProposerIndex)
		obj = blk.Fulu
	default:
		panic("unsupported version")
	}

	dataSSZ, err := obj.MarshalSSZ()
	if err != nil {
		panic(err.Error())
	}
	ret, err := (&types.ValidatorConsensusData{Duty: cd.Duty, Version: cd.Version, DataSSZ: dataSSZ}).Encode()
	if err != nil {
		panic(err.Error())
	}
	return ret
}

// ==================================================
// Sync Committee Contribution
// ==================================================

var TestSyncCommitteeContributionConsensusData = &types.ValidatorConsensusData{
	Duty:    TestingSyncCommitteeContributionDuty,
	DataSSZ: TestingContributionsDataBytes,
	Version: spec.DataVersionPhase0,
}
var TestSyncCommitteeContributionConsensusDataByts, _ = TestSyncCommitteeContributionConsensusData.Encode()
var TestSyncCommitteeContributionConsensusDataRoot = func() [32]byte {
	return sha256.Sum256(TestSyncCommitteeContributionConsensusDataByts)
}()
