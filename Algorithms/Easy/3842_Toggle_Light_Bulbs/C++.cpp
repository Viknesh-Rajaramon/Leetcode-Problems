class Solution {
public:
    vector<int> toggleLightBulbs(vector<int>& bulbs) {
        unordered_set<int> s;
        for (int bulb : bulbs) {
            if (s.count(bulb))
                s.erase(bulb);
            else
                s.insert(bulb);
        }

        vector<int> result(s.begin(), s.end());
        sort(result.begin(), result.end());
        return result;
    }
};
