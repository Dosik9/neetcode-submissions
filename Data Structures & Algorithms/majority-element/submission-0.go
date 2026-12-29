func majorityElement(nums []int) int {
    counts := make(map[int]int)
	majority, maxCount := 0, 0
	for _, n := range nums{
		counts[n]++
		if counts[n] > maxCount{
			maxCount = counts[n]
			majority = n
		}
	}
	return majority
}
