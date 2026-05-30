func majorityElement(nums []int) int {

	count:= make(map[int]int)

	for _, num:= range nums {
		count[num]++

		// {5:4, 1:3}
	}
	for num, val := range count {
        
		if val > len(nums)/2{
			// 4 > 3  true
			// 3 > 3  false
			return num
		}
	}
    return -1
}
