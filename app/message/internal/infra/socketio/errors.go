package socketio

import "errors"

var (
	// ErrUnauthorized indicates unauthorized connection attempt.
	ErrUnauthorized = errors.New("unauthorized")

	// ErrNotParticipant indicates user is not a participant of the conversation.
	ErrNotParticipant = errors.New("not a participant")

	// ErrInvalidMessage indicates invalid message format.
	ErrInvalidMessage = errors.New("invalid message")
)
