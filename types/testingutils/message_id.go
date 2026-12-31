package testingutils

import "github.com/ssvlabs/ssv-spec/types"

func CommitteeMsgIDForKeySet(keySet *TestKeySet) types.MessageID {
	msgIDBytes := CommitteeMsgID(keySet)
	var msgID types.MessageID
	copy(msgID[:], msgIDBytes)
	return msgID
}

var TestingCommitteeMsgID = func() types.MessageID {
	return CommitteeMsgIDForKeySet(Testing4SharesSet())
}()

var AggregatorMsgID = func() []byte {
	ret := types.NewValidatorMsgID(TestingSSVDomainType, types.ValidatorPK(TestingValidatorPubKey), types.RoleAggregator)
	return ret[:]
}()

var CommitteeMsgID = func(keySet *TestKeySet) []byte {
	return CommitteeMsgIDWithRole(keySet, types.RoleCommittee)
}

// CommitteeMsgIDWithRole returns the message ID of the key set's committee for the given role. For another role
// than the committee's, it is an identifier that differs from CommitteeMsgID in the role alone.
var CommitteeMsgIDWithRole = func(keySet *TestKeySet, role types.RunnerRole) []byte {
	committee := make([]uint64, 0)
	for _, op := range keySet.Committee() {
		committee = append(committee, op.Signer)
	}
	committeeID := types.GetCommitteeID(committee)

	ret := types.NewCommitteeMsgID(TestingSSVDomainType, committeeID, role)
	return ret[:]
}

var ProposerMsgID = func() []byte {
	ret := types.NewValidatorMsgID(TestingSSVDomainType, types.ValidatorPK(TestingValidatorPubKey), types.RoleProposer)
	return ret[:]
}()

var SyncCommitteeContributionMsgID = func() []byte {
	ret := types.NewValidatorMsgID(TestingSSVDomainType, types.ValidatorPK(TestingValidatorPubKey), types.RoleSyncCommitteeContribution)
	return ret[:]
}()

var VoluntaryExitMsgID = func() []byte {
	ret := types.NewValidatorMsgID(TestingSSVDomainType, types.ValidatorPK(TestingValidatorPubKey), types.RoleVoluntaryExit)
	return ret[:]
}()

var ProposerPreferencesMsgID = func() []byte {
	ret := types.NewValidatorMsgID(TestingSSVDomainType, types.ValidatorPK(TestingValidatorPubKey), types.RoleProposerPreferences)
	return ret[:]
}()

var PTCAttesterMsgID = func() []byte {
	ret := types.NewValidatorMsgID(TestingSSVDomainType, types.ValidatorPK(TestingValidatorPubKey), types.RolePTCAttester)
	return ret[:]
}()
