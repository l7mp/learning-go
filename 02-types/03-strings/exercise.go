package strings

import "unicode/utf8"

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

func multilineString() string {
	return `some
multiline
string`
}

func stringLen(s string) int {
	return len(s)
}

func trimFirstChar(s string) string {
	_, size := utf8.DecodeRuneInString(s)
	return s[size:]
}

func trimLastChar(s string) string {
	_, size := utf8.DecodeLastRuneInString(s)
	return s[:len(s)-size]
}

func swapFirstChar(s string) string {
	if s == "" {
		return ""
	}
	return prependChar(trimFirstChar(s))
}

func swapLastChar(s string) string {
	if s == "" {
		return ""
	}
	return appendChar(trimLastChar(s))
}

func prependChar(s string) string {
	return "A" + s
}

func appendChar(s string) string {
	return s + "A"
}
