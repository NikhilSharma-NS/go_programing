package ransom_note

import "fmt"

func CanConstruct(ransomNote string, magazine string) bool {

	mapinput := make(map[rune]int)

	for _, value := range magazine {
		v, ok := mapinput[value]
		if ok {
			mapinput[value] = v + 1
		} else {
			mapinput[value] = 1
		}
	}

	for _, value := range ransomNote {
		v, ok := mapinput[value]
		fmt.Println(v, ok)
		if !ok {
			return false
		} else if v != 0 {
			mapinput[value] = v - 1
		} else {
			return false
		}
	}
	return true
}

func CanConstruct_improve(ransomNote string, magazine string) bool {
	counts := make(map[rune]int)

	for _, ch := range magazine {
		counts[ch]++
	}

	for _, ch := range ransomNote {
		if counts[ch] == 0 {
			return false
		}
		counts[ch]--
	}

	return true
}
