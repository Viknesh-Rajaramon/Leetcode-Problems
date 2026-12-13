package main

func replaceDigits(s string) string {
	result, n := make([]byte, 0), len(s)
	for i := 0; i < n; i += 2 {
		result = append(result, s[i])
		if i+1 < n {
			result = append(result, s[i]+s[i+1]-'0')
		}
	}

	return string(result)
}
