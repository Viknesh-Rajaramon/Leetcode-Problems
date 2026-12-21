class Solution:
    def extremumRatioSum(self, nums: list[int]) -> float:
        def solve(l: int, r: int) -> float:
            if l == r:
                return 1.0
            
            mid = (l+r) >> 1
            result = solve(l, mid) + solve(mid+1, r)
            
            l_min, l_max = [nums[mid]], [nums[mid]]
            for i in range(mid-1, l-1, -1):
                l_min.append(min(l_min[-1], nums[i]))
                l_max.append(max(l_max[-1], nums[i]))
            
            r_min, r_max = [nums[mid+1]], [nums[mid+1]]
            for i in range(mid+2, r+1):
                r_min.append(min(r_min[-1], nums[i]))
                r_max.append(max(r_max[-1], nums[i]))
            
            pref_r_max = [0]
            for num in r_max:
                pref_r_max.append(pref_r_max[-1] + num)

            pref_r_inv_min = [0.0]
            for num in r_min:
                pref_r_inv_min.append(pref_r_inv_min[-1] + (1.0 / num))
            
            nL, nR, p_max, p_min = mid+1-l, r-mid, 0, 0
            for i in range(nL):
                while p_max < nR and r_max[p_max] <= l_max[i]:
                    p_max += 1
                
                while p_min < nR and r_min[p_min] >= l_min[i]:
                    p_min += 1
                
                if p_max <= p_min:
                    result += p_max * (l_max[i] / l_min[i])
                    result += (pref_r_max[p_min] - pref_r_max[p_max]) / l_min[i]
                else:
                    result += p_min * (l_max[i] / l_min[i])
                    result += l_max[i] * (pref_r_inv_min[p_max] - pref_r_inv_min[p_min])
            
            p_max, p_min = 0, 0
            for i in range(nR):                
                while p_max < nL and l_max[p_max] < r_max[i]:
                    p_max += 1
                
                while p_min < nL and l_min[p_min] > r_min[i]:
                    p_min += 1
                
                result += min(p_max, p_min) * (r_max[i] / r_min[i])
                    
            return result

        return solve(0, len(nums)-1)
