class Solution {
public:
    int candyDistribution(int numAdults, int numChildren) {
        int adult_rounds = numAdults/4, children_rounds = numChildren/8;
        if (adult_rounds >= children_rounds+1)
            return children_rounds*5;

        numChildren -= adult_rounds * 8;
        numChildren -= (12 - numAdults%4);
        if (numChildren < 0)
            return adult_rounds * 5;
        
        return (adult_rounds + numChildren/12 + 1) * 5;
    }
};
