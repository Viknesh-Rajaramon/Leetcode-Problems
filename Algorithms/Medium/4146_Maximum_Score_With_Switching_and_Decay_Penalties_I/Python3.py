from collections import deque

class Solution:
    def maxScore(self, events: list[list[int]], transitionCost: list[list[int]], decay: list[int]) -> int:
        n = len(events)
        hulls = [deque(), deque(), deque()]
        max_b_zero, pref, dp = [-(1 << 62)] * 3, [0, 0, 0], [0, 0, 0]
        for i in range(n):
            if i == 0:
                entry = [0, 0, 0]
            else:
                entry = [
                    max(dp[1] - transitionCost[1][0], dp[2] - transitionCost[2][0]),
                    max(dp[0] - transitionCost[0][1], dp[2] - transitionCost[2][1]),
                    max(dp[0] - transitionCost[0][2], dp[1] - transitionCost[1][2]),
                ]

            curr_dp = [0, 0, 0]
            for s in range(3):
                if decay[s] == 0:
                    max_b_zero[s] = max(max_b_zero[s], entry[s] - pref[s])
                    pref[s] += events[i][s]
                    curr_dp[s] = pref[s] + max_b_zero[s]
                else:
                    m = decay[s] * (i << 1)
                    b = ((entry[s] - pref[s]) << 1) - decay[s]*i*(i - 1)
                    dq = hulls[s]
                    while len(dq) >= 2:
                        if (dq[-2][1] - dq[-1][1]) * (m - dq[-1][0]) < (dq[-1][1] - b) * (dq[-1][0] - dq[-2][0]):
                            break
                        
                        dq.pop()
                    
                    dq.append((m, b))

                    while len(dq) >= 2 and dq[0][0] * i + dq[0][1] <= dq[1][0] * i + dq[1][1]:
                        dq.popleft()

                    pref[s] += events[i][s]
                    best_2x = dq[0][0] * i + dq[0][1] + (pref[s] << 1) - decay[s] * i*(i + 1)
                    curr_dp[s] = best_2x >> 1
            
            dp = curr_dp

        return max(dp)
