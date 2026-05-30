func maxDifference(s string) int {

	count:= make(map[rune]int)

	

	for _, ch := range s{

		count[ch]++
	}

	maxodd:= 0
	mineven:= len(s)

	for _, freq:= range count {
		if freq%2 == 1{
			if freq > maxodd {
				maxodd = freq
			}
		}else {
			if freq < mineven{
				mineven = freq
			}
		}
	}
	return maxodd - mineven
}
