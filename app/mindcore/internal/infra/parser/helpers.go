package parser

import "strings"

func parserString(value any) string {
	text, _ := value.(string)
	return strings.TrimSpace(text)
}
