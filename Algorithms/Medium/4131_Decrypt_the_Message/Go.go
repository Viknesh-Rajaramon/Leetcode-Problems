package main

import (
	"strconv"
	"strings"
)

func decryptMessage(s string) string {
	result, tokens := make([]string, 0), strings.Split(s, " ")
	for _, token := range tokens {
		p := strings.Split(token, "#")
		letters := p[0]
		key, _ := strconv.Atoi(p[1])
		shift := key % 26
		var decrypt strings.Builder
		for i := 0; i < len(letters); i++ {
			c := (int(letters[i]-'a') - shift + 26) % 26
			decrypt.WriteByte(byte(c) + 'a')
		}

		result = append(result, decrypt.String())
	}

	return strings.Join(result, " ")
}
