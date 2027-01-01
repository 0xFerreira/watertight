package rules

const (
	shortestPassword = 8
	longestPassword  = 72 // bcrypt refuses more bytes
)

func IsPassword(password string) bool {
	return len(password) >= shortestPassword && len(password) <= longestPassword
}
