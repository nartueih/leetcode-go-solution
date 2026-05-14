package main

import "fmt"

func reverseVowels(s string) string {
    newStr := []rune(s)
    vowelStr := []rune{}
    for _, r := range newStr {
        if isVowel(r) {
            vowelStr = append(vowelStr, r)
        }
    }
    indx := len(vowelStr) - 1
    for i , r := range newStr {
        if isVowel(r) {
            newStr[i] = vowelStr[indx]
            indx--
        }
    }
    return string(newStr)
    
}

func isVowel(r rune) bool {
    switch r {
        case 'u', 'e', 'o', 'a', 'i', 'U', 'E', 'O', 'A', 'I':
            return true
    }
    return false
}