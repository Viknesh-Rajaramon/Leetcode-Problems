class Solution {
public:
    string decryptMessage(string s) {
        vector<string> temp;
        stringstream ss(s);
        string token;
        while (ss >> token) {
            size_t pos = token.find('#');
            string letters = token.substr(0, pos);
            int shift = stoi(token.substr(pos + 1)) % 26;
            string decrypted = "";
            for (int i = 0; i < letters.size(); ++i) {
                int c = (letters[i] - 'a' - shift + 26) % 26;
                decrypted += char(c + 'a');
            }

            temp.push_back(decrypted);
        }

        string result = "";
        for (int i = 0; i < temp.size(); ++i) {
            if (i > 0)
                result += " ";
            
            result += temp[i];
        }

        return result;
    }
};
