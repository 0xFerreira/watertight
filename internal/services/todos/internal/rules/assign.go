package rules

import "uuid"

// CanAssign refuses passing a todo to yourself or back to who gave it to you: a new holder gets every delay again.
func CanAssign(holder, to uuid.UUID, givenBy *uuid.UUID) bool {
	return to != holder && (givenBy == nil || to != *givenBy)
}
