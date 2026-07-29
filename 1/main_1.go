package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

func main() {
	var num int = 10
	var numOct int = 070
	var numHex int = 0x80B
	var floatVar float64 = 3.14
	var str string = "hello world"
	var boolVar bool = true
	var complexVar complex64 = 1 + 2i

	fmt.Printf("Type of %d is %s\n", num, printType(num))
	fmt.Printf("Type of %d is %s\n", numOct, printType(numOct))
	fmt.Printf("Type of %d is %s\n", numHex, printType(numHex))
	fmt.Printf("Type of %f is %s\n", floatVar, printType(floatVar))
	fmt.Printf("Type of %s is %s\n", str, printType(str))
	fmt.Printf("Type of %t is %s\n", boolVar, printType(boolVar))
	fmt.Printf("Type of %f is %s\n", complexVar, printType(complexVar))

	strJoined := joinStrings(
		intToString(num),
		intToString(numOct),
		intToString(numHex),
		floatToString(floatVar),
		str,
		boolToString(boolVar),
		complexToString(complexVar),
	)

	runes := strToRunes(strJoined)
	hashValue := hash(runes, "go-2024")
	fmt.Printf("Hash value=%s\n", hashValue)
}

func printType(value any) string {
	return fmt.Sprintf("%T", value)
}

func intToString(num int) string {
	return strconv.Itoa(num)
}

func floatToString(num float64) string {
	return strconv.FormatFloat(num, 'g', -1, 64)
}

func boolToString(val bool) string {
	return fmt.Sprintf("%t", val)
}

func complexToString(num complex64) string {
	return strconv.FormatComplex(complex128(num), 'g', -1, 64)
}

func joinStrings(strs ...string) string {
	return strings.Join(strs, " ")
}

func strToRunes(str string) []rune {
	return []rune(str)
}

func hash(runes []rune, salt string) string {
	h := sha256.New()
	h.Write([]byte(string(runes) + salt))
	return hex.EncodeToString(h.Sum(nil))
}
