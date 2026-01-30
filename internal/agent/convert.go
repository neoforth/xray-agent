package agent

import (
	"github.com/neoforth/xray-agent/internal/model"
	"github.com/neoforth/xray-agent/internal/repository"
)

// convertUsers converts database user records into
// the declarative UserState used by the reconcile layer.
//
// IMPORTANT:
// - inbound is NOT part of user state
// - email is the unique identifier
// - any change in UUID or Status will trigger a rebuild in reconcile
func convertUsers(
	dbUsers map[string]repository.User,
) map[string]model.UserState {

	out := make(map[string]model.UserState, len(dbUsers))

	for email, u := range dbUsers {
		out[email] = model.UserState{
			Email:  email,
			UUID:   u.UUID,
			Status: u.Status,
		}
	}

	return out
}
