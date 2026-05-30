func intersection(nums1 []int, nums2 []int) []int {

	res := make(map[int]bool)

	for _, i:= range nums1{
		for _, j:= range nums2{

			if i == j {
				res[i] = true 
				break

				fmt.Println(res)
			}
		}
	}

	result:= []int{}

	for k := range res {

		result = append(result, k)
	}

	return result
    
}
