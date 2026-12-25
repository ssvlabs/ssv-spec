package validation

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ssvlabs/ssv-spec/types"
)

// Verdict is what message validation decides for a message.
type Verdict int

const (
	// Accept lets the message through, to be processed and forwarded.
	Accept Verdict = iota
	// Ignore drops the message without forwarding it.
	Ignore
	// Reject drops the message and penalizes the peer that sent it.
	Reject
)

func (v Verdict) String() string {
	switch v {
	case Accept:
		return "ACCEPT"
	case Ignore:
		return "IGNORE"
	case Reject:
		return "REJECT"
	default:
		return fmt.Sprintf("Verdict(%d)", int(v))
	}
}

// MarshalJSON writes the verdict by name.
func (v Verdict) MarshalJSON() ([]byte, error) {
	if v != Accept && v != Ignore && v != Reject {
		return nil, fmt.Errorf("unknown verdict %d", int(v))
	}
	return json.Marshal(v.String())
}

// UnmarshalJSON reads a verdict's name.
func (v *Verdict) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	for _, verdict := range []Verdict{Accept, Ignore, Reject} {
		if verdict.String() == name {
			*v = verdict
			return nil
		}
	}
	return fmt.Errorf("unknown verdict %q", name)
}

// Error is the rule that a message fails.
type Error struct {
	// Code is the rule's types error code.
	Code int
	// Verdict is Ignore or Reject.
	Verdict Verdict

	text string
}

func (e *Error) Error() string {
	return e.text
}

// VerdictOf returns the verdict for a message from what MessageValidator.Validate returned for it.
func VerdictOf(err error) Verdict {
	if err == nil {
		return Accept
	}
	var e *Error
	if errors.As(err, &e) {
		return e.Verdict
	}
	// Validate returns no other error.
	panic(fmt.Sprintf("not a validation error: %v", err))
}

// The errors of MessageValidator's rules. A rule rejects for what the message itself shows to be wrong, and
// ignores for what depends on the receiver: its clock, its view of the duties, or what it has received.
var (
	ErrUnexpectedConsensusMessage = &Error{types.MsgValidationUnexpectedConsensusMessageErrorCode, Reject,
		"consensus message for a role that runs no consensus"}
	ErrFullDataTooBig = &Error{types.MsgValidationFullDataTooBigErrorCode, Reject,
		"full data is over the role's limit"}
	ErrFullDataTooBigBeforeGloas = &Error{types.MsgValidationFullDataTooBigErrorCode, Ignore,
		"full data is over the role's limit, for a slot before Gloas"}

	ErrPartialSigWithFullData = &Error{types.MsgValidationPartialSigWithFullDataErrorCode, Reject,
		"partial signature message with full data"}
	ErrUnknownPartialSigType = &Error{types.MsgValidationUnknownPartialSigTypeErrorCode, Reject,
		"unknown partial signature type"}
	ErrPartialSigTypeRoleMismatch = &Error{types.MsgValidationPartialSigTypeRoleMismatchErrorCode, Reject,
		"partial signature type is not one the role admits"}
	ErrTooManyPartialSigs = &Error{types.MsgValidationTooManyPartialSigsErrorCode, Reject,
		"too many partial signatures in the message"}
	ErrInconsistentValidatorIndex = &Error{types.MsgValidationInconsistentValidatorIndexErrorCode, Reject,
		"validator index differs across the message's partial signatures"}

	ErrValidatorRegistrationRetired = &Error{types.MsgValidationValidatorRegistrationRetiredErrorCode, Ignore,
		"validator registrations ended with the Gloas fork"}
	ErrSlotAlreadyAdvanced = &Error{types.MsgValidationSlotAlreadyAdvancedErrorCode, Ignore,
		"signer has already advanced to a later slot"}
	ErrNoDuty = &Error{types.MsgValidationNoDutyErrorCode, Ignore,
		"validator has no duty at the message's slot"}
	ErrPartialSigTypeCount = &Error{types.MsgValidationPartialSigTypeCountErrorCode, Reject,
		"peer sent a second partial signature message of the type for the signer and slot"}
	ErrPartialSigAlreadyReceived = &Error{types.MsgValidationPartialSigAlreadyReceivedErrorCode, Ignore,
		"signer's partial signature message of the type was already received from another peer"}
	ErrSigningRootNotNew = &Error{types.MsgValidationSigningRootNotNewErrorCode, Ignore,
		"partial signature message adds no new signing root"}
	ErrSigningRootBudgetExceeded = &Error{types.MsgValidationSigningRootBudgetExceededErrorCode, Ignore,
		"signer's distinct signing roots for the slot are over the budget"}
	ErrEarlyMessage = &Error{types.MsgValidationEarlyMessageErrorCode, Ignore,
		"message arrived too early for its slot"}
	ErrLateMessage = &Error{types.MsgValidationLateMessageErrorCode, Ignore,
		"message arrived too late for its slot"}
	ErrTooManyDutiesPerEpoch = &Error{types.MsgValidationTooManyDutiesPerEpochErrorCode, Ignore,
		"signer has too many duties in the epoch"}
)

// malformed is a reject for a message that fails its own types' validation, under that validation's error code.
func malformed(err error) *Error {
	rejected := &Error{Verdict: Reject, text: err.Error()}
	if e := (&types.Error{}); errors.As(err, &e) {
		rejected.Code = e.Code
	}
	return rejected
}

// rejectf is a reject under an error code that message validation shares with the types.
func rejectf(code int, format string, args ...any) *Error {
	return &Error{Code: code, Verdict: Reject, text: fmt.Sprintf(format, args...)}
}
