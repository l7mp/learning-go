package printer

import (
	"fmt"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

func printBool(b bool) string {
	return fmt.Sprintf("received variable of type boolean with value %t", b)
}

func printInt(i int) string {
	return fmt.Sprintf("received variable of type integer with value %d", i)
}

func printHex(i int) string {
	return fmt.Sprintf("received variable of type integer in hexadecimal form with value %x", i)
}

func printFloat(f float64) string {
	return fmt.Sprintf("received variable of type float with value %.2f", f)
}

func printString(s string) string {
	return fmt.Sprintf("received variable of type string with value %q", s)
}

func concatStrings(a, b string) string {
	return a + b
}

func printConcatStrings(a, b string) string {
	return printString(concatStrings(a, b))
}
