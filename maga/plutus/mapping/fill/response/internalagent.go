package response

func IsInternalAgent(agentID int64) bool {
	internalAgent := map[int64]struct{}{
		12:    {},
		19:    {},
		8533:  {},
		7514:  {},
		544:   {},
		21920: {},
	}

	_, ok := internalAgent[agentID]
	return ok
}
