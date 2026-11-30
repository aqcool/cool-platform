package auth

import (
	"os"
)

// keyPathFromEnv retrieves the JWT key path from the environment variable.
func keyPathFromEnv(key string) string {
	return os.Getenv(key)
}

// cookieNameFromEnv retrieves the cookie name from the environment variable.
func cookieNameFromEnv(key string) string {
	if name := os.Getenv(key); name != "" {
		return name
	}
	return "access_token"
}