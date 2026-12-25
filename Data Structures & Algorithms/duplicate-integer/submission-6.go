func hasDuplicate(nums []int) bool {
    seen := make(map[int]int)
	for _, n := range(nums){
		seen[n]++
		if seen[n]>1{
			return true
		}
	}
	return false
}
