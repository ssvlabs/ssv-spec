package ssv

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/types"
)

// This file adds, as testing utils, the Encode, Decode and GetRoot methods
// so that structures follow the types.Encoder and types.Root interface

// State
func (pcs *State) Encode() ([]byte, error) {
	return json.Marshal(pcs)
}

func (pcs *State) Decode(data []byte) error {
	return json.Unmarshal(data, &pcs)
}

func (pcs *State) GetRoot() ([32]byte, error) {
	marshaledRoot, err := pcs.Encode()
	if err != nil {
		return [32]byte{}, errors.Wrap(err, "could not encode State")
	}
	ret := sha256.Sum256(marshaledRoot)
	return ret, nil
}

func (pcs *State) MarshalJSON() ([]byte, error) {

	// Create alias without duty
	type StateAlias struct {
		PreConsensusContainer  *PartialSigContainer
		PostConsensusContainer *PartialSigContainer
		RunningInstance        *qbft.Instance
		DecidedValue           []byte
		Finished               bool
		ValidatorDuty          *types.ValidatorDuty `json:"ValidatorDuty,omitempty"`
		CommitteeDuty          *types.CommitteeDuty `json:"CommitteeDuty,omitempty"`
	}

	alias := &StateAlias{
		PreConsensusContainer:  pcs.PreConsensusContainer,
		PostConsensusContainer: pcs.PostConsensusContainer,
		RunningInstance:        pcs.RunningInstance,
		DecidedValue:           pcs.DecidedValue,
		Finished:               pcs.Finished,
	}

	if pcs.StartingDuty == nil {
		return nil, fmt.Errorf("can't marshal BaseRunner.State.StartingDuty is nil")
	}

	if validatorDuty, ok := pcs.StartingDuty.(*types.ValidatorDuty); ok {
		alias.ValidatorDuty = validatorDuty
	} else if committeeDuty, ok := pcs.StartingDuty.(*types.CommitteeDuty); ok {
		alias.CommitteeDuty = committeeDuty
	} else {
		return nil, fmt.Errorf("can't marshal BaseRunner.State.StartingDuty: expected ValidatorDuty or CommitteeDuty, got: %T", pcs.StartingDuty)
	}
	byts, err := json.Marshal(alias)

	return byts, err
}

func (pcs *State) UnmarshalJSON(data []byte) error {

	// Create alias without duty
	type StateAlias struct {
		PreConsensusContainer  *PartialSigContainer
		PostConsensusContainer *PartialSigContainer
		RunningInstance        *qbft.Instance
		DecidedValue           []byte
		Finished               bool
		ValidatorDuty          *types.ValidatorDuty `json:"ValidatorDuty,omitempty"`
		CommitteeDuty          *types.CommitteeDuty `json:"CommitteeDuty,omitempty"`
	}

	aux := &StateAlias{}

	// Unmarshal the JSON data into the auxiliary struct
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	var startingDuty types.Duty
	switch {
	case aux.ValidatorDuty != nil && aux.CommitteeDuty != nil:
		return fmt.Errorf("can't unmarshal BaseRunner.State.StartingDuty: payload contains both ValidatorDuty and CommitteeDuty")
	case aux.ValidatorDuty != nil:
		startingDuty = aux.ValidatorDuty
	case aux.CommitteeDuty != nil:
		startingDuty = aux.CommitteeDuty
	default:
		return fmt.Errorf("can't unmarshal BaseRunner.State.StartingDuty: expected ValidatorDuty or CommitteeDuty")
	}

	pcs.PreConsensusContainer = aux.PreConsensusContainer
	pcs.PostConsensusContainer = aux.PostConsensusContainer
	pcs.RunningInstance = aux.RunningInstance
	pcs.DecidedValue = aux.DecidedValue
	pcs.Finished = aux.Finished
	pcs.StartingDuty = startingDuty

	return nil
}

// Committee
func (c *Committee) Encode() ([]byte, error) {
	return json.Marshal(c)
}

func (c *Committee) Decode(data []byte) error {
	return json.Unmarshal(data, &c)
}

func (c *Committee) GetRoot() ([32]byte, error) {
	marshaledRoot, err := c.Encode()
	if err != nil {
		return [32]byte{}, errors.Wrap(err, "could not encode state")
	}
	ret := sha256.Sum256(marshaledRoot)
	return ret, nil
}

func (c *Committee) MarshalJSON() ([]byte, error) {

	type CommitteeAlias struct {
		Runners         map[phase0.Slot]Runner
		CommitteeMember types.CommitteeMember
		Share           map[phase0.ValidatorIndex]*types.Share
	}

	// Create object and marshal
	alias := &CommitteeAlias{
		Runners:         c.Runners,
		CommitteeMember: c.CommitteeMember,
		Share:           c.Share,
	}

	byts, err := json.Marshal(alias)

	return byts, err
}

func (c *Committee) UnmarshalJSON(data []byte) error {

	type CommitteeAlias struct {
		Runners         map[phase0.Slot]*CommitteeRunner
		CommitteeMember types.CommitteeMember
		Share           map[phase0.ValidatorIndex]*types.Share
	}

	// Unmarshal the JSON data into the auxiliary struct
	aux := &CommitteeAlias{}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	// Assign fields
	c.Runners = nil // a null map stays null, so the root does not change on a round trip
	if aux.Runners != nil {
		c.Runners = make(map[phase0.Slot]Runner, len(aux.Runners))
		for slot, runner := range aux.Runners {
			c.Runners[slot] = runner
		}
	}
	c.CommitteeMember = aux.CommitteeMember
	c.Share = aux.Share

	return nil
}

// Runners

// ProposerRunner
func (r *ProposerRunner) Encode() ([]byte, error) {
	return json.Marshal(r)
}

func (r *ProposerRunner) Decode(data []byte) error {
	return json.Unmarshal(data, &r)
}

func (r *ProposerRunner) GetRoot() ([32]byte, error) {
	marshaledRoot, err := r.Encode()
	if err != nil {
		return [32]byte{}, errors.Wrap(err, "could not encode ProposerRunner")
	}
	ret := sha256.Sum256(marshaledRoot)
	return ret, nil
}

// CommitteeRunner
func (cr CommitteeRunner) Encode() ([]byte, error) {
	return json.Marshal(cr)
}

func (cr CommitteeRunner) Decode(data []byte) error {
	return json.Unmarshal(data, &cr)
}

func (cr CommitteeRunner) GetRoot() ([32]byte, error) {
	marshaledRoot, err := cr.Encode()
	if err != nil {
		return [32]byte{}, errors.Wrap(err, "could not encode CommitteeRunner")
	}
	ret := sha256.Sum256(marshaledRoot)
	return ret, nil
}

// AggregatorRunner
func (r *AggregatorRunner) Encode() ([]byte, error) {
	return json.Marshal(r)
}

func (r *AggregatorRunner) Decode(data []byte) error {
	return json.Unmarshal(data, &r)
}

func (r *AggregatorRunner) GetRoot() ([32]byte, error) {
	marshaledRoot, err := r.Encode()
	if err != nil {
		return [32]byte{}, errors.Wrap(err, "could not encode AggregatorRunner")
	}
	ret := sha256.Sum256(marshaledRoot)
	return ret, nil
}

// SyncCommitteeAggregatorRunner
func (r *SyncCommitteeAggregatorRunner) Encode() ([]byte, error) {
	return json.Marshal(r)
}

func (r *SyncCommitteeAggregatorRunner) Decode(data []byte) error {
	return json.Unmarshal(data, &r)
}

func (r *SyncCommitteeAggregatorRunner) GetRoot() ([32]byte, error) {
	marshaledRoot, err := r.Encode()
	if err != nil {
		return [32]byte{}, errors.Wrap(err, "could not encode SyncCommitteeAggregatorRunner")
	}
	ret := sha256.Sum256(marshaledRoot)
	return ret, nil
}

// ProposerPreferencesRunner
func (r *ProposerPreferencesRunner) Encode() ([]byte, error) {
	return json.Marshal(r)
}

func (r *ProposerPreferencesRunner) Decode(data []byte) error {
	return json.Unmarshal(data, &r)
}

func (r *ProposerPreferencesRunner) GetRoot() ([32]byte, error) {
	marshaledRoot, err := r.Encode()
	if err != nil {
		return [32]byte{}, errors.Wrap(err, "could not encode ProposerPreferencesRunner")
	}
	ret := sha256.Sum256(marshaledRoot)
	return ret, nil
}

// ProposerPreferencesSlotRunner
func (r *ProposerPreferencesSlotRunner) Encode() ([]byte, error) {
	return json.Marshal(r)
}

func (r *ProposerPreferencesSlotRunner) Decode(data []byte) error {
	return json.Unmarshal(data, &r)
}

func (r *ProposerPreferencesSlotRunner) GetRoot() ([32]byte, error) {
	marshaledRoot, err := r.Encode()
	if err != nil {
		return [32]byte{}, errors.Wrap(err, "could not encode ProposerPreferencesSlotRunner")
	}
	ret := sha256.Sum256(marshaledRoot)
	return ret, nil
}

// PTCAttesterRunner
func (r *PTCAttesterRunner) Encode() ([]byte, error) {
	return json.Marshal(r)
}

func (r *PTCAttesterRunner) Decode(data []byte) error {
	return json.Unmarshal(data, &r)
}

func (r *PTCAttesterRunner) GetRoot() ([32]byte, error) {
	marshaledRoot, err := r.Encode()
	if err != nil {
		return [32]byte{}, errors.Wrap(err, "could not encode PTCAttesterRunner")
	}
	ret := sha256.Sum256(marshaledRoot)
	return ret, nil
}

// VoluntaryExitRunner
func (r *VoluntaryExitRunner) Encode() ([]byte, error) {
	return json.Marshal(r)
}

func (r *VoluntaryExitRunner) Decode(data []byte) error {
	return json.Unmarshal(data, &r)
}

func (r *VoluntaryExitRunner) GetRoot() ([32]byte, error) {
	marshaledRoot, err := r.Encode()
	if err != nil {
		return [32]byte{}, errors.Wrap(err, "could not encode VoluntaryExitRunner")
	}
	ret := sha256.Sum256(marshaledRoot)
	return ret, nil
}
