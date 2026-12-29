import(
	"sort"
)

func groupAnagrams(strs []string) [][]string {
	groups := make(map[string][]string)

	for _, s := range strs{
		bytes := []byte(s)
		sort.Slice(bytes, func(i, j int) bool {return bytes[i]<bytes[j]})
		sorted:= string(bytes)
		groups[sorted] = append(groups[sorted], s)
	}  

	result := make([][]string, 0, len(groups))
	for _, group := range groups{
		result = append(result, group)
	}
	return result
}
