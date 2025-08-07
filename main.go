package main

import (
	"fmt"
	"strings"
)

func IsPalindrome(s string) bool {
	s = strings.ToLower(s)

	for i := 0; i < len(s)/2; i++ {
		if s[i] != s[len(s)-1-i] {
			return false
		}
	}

	return true
}

func main() {
	fmt.Println(IsPalindrome("Madam"))
	fmt.Println(IsPalindrome("Racecar"))
	fmt.Println(IsPalindrome("Hello"))
	fmt.Println(IsPalindrome("Level"))
}
