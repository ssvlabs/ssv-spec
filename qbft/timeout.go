package qbft

import (
	"time"

	"github.com/pkg/errors"

	"github.com/ssvlabs/ssv-spec/types"
)

// At the moment, these variables are useful for the node implementation
// TODO: It's usage should be updated in the PR https://github.com/ssvlabs/ssv-spec/pull/352
var (
	QuickTimeoutThreshold = Round(8)
	QuickTimeout          = 2 * time.Second
	SlowTimeout           = 2 * time.Minute
	// CutoffRound which round the instance should stop its timer and progress no further
	CutoffRound = 12 // stop processing attestations after 8*2+120*3 = 6.2 min (~ 1 epoch)
)

func (i *Instance) UponRoundTimeout() error {
	if !i.CanProcessMessages() {
		return types.NewError(types.TimeoutInstanceErrorCode, "instance stopped processing timeouts")
	}

	newRound := i.State.Round + 1
	if !i.advanceRound(newRound) {
		return nil
	}

	roundChange, err := CreateRoundChange(i.State, i.signer, newRound, i.StartValue)
	if err != nil {
		return errors.Wrap(err, "could not generate round change msg")
	}

	if err := i.Broadcast(roundChange); err != nil {
		return errors.Wrap(err, "failed to broadcast round change message")
	}

	return nil
}

// advanceRound moves the instance to newRound and clears the proposal accepted for the previous round.
// If newRound reaches the cutoff, the instance stops there: it returns false, arms no timer, and the
// caller must not broadcast a round change or proposal for that round. Otherwise it arms the round timer
// and returns true. Every round advance (timeout, f+1 round-change speedup, leader jump to a justified
// round, future justified proposal) goes through here, so all of them stop the same way at the cutoff
// (SIP-105).
func (i *Instance) advanceRound(newRound Round) bool {
	i.State.Round = newRound
	i.State.ProposalAcceptedForCurrentRound = nil
	if !i.CanProcessMessages() {
		return false
	}
	i.config.GetTimer().TimeoutForRound(newRound)
	return true
}
