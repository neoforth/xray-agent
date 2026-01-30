package reconcile

import "context"

// UserExecutor defines how users are applied to the runtime system (Xray).
// Reconcile logic depends only on this interface, not on any concrete backend.
type UserExecutor interface {
	// Add adds or updates a user identified by email and uuid.
	// Inbound is NOT part of user data and must be handled by the implementation.
	Add(ctx context.Context, email, uuid string) error

	// Remove removes a user by email.
	Remove(ctx context.Context, email string) error
}
