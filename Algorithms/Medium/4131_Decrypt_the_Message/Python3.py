class Solution:
    def decryptMessage(self, s: str) -> str:
        result, tokens = [], s.split(" ")
        for token in tokens:
            p = token.split("#")
            letters = p[0]
            shift = int(p[1]) % 26
            
            decrypt = []
            for i in range(len(letters)):
                c = (ord(letters[i]) - ord('a') - shift + 26) % 26
                decrypt.append(chr(c + ord('a')))

            result.append("".join(decrypt))

        return " ".join(result)
