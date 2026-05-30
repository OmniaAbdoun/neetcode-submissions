func intersection(nums1 []int, nums2 []int) []int {

	seen := make(map[int]int)

	for _, num:= range nums1 {

		seen[num]= 1
	}

	res := []int{}

	for _, num := range nums2{

		if seen[num]== 1 {

			seen[num]= 0 
			res = append(res, num)
		}

	}
    return res
}
