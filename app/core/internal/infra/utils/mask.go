package utils

import (
	"fmt"
	"strings"
)

// Email 脱敏邮箱
func Email(email string) string {
	if email == "" {
		return ""
	}
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email
	}
	name := parts[0]
	domain := parts[1]

	if len(name) <= 1 {
		return fmt.Sprintf("***@%s", domain)
	}
	if len(name) == 2 {
		return fmt.Sprintf("%s***@%s", name[:1], domain)
	}
	return fmt.Sprintf("%s***%s@%s", name[:1], name[len(name)-1:], domain)
}

// Mobile 脱敏手机号
func Mobile(mobile string) string {
	if mobile == "" || len(mobile) < 7 {
		return mobile
	}
	return fmt.Sprintf("%s****%s", mobile[:3], mobile[7:])
}
