func intersection(nums1 []int, nums2 []int) []int {

	set1 := make(map[int]bool)

	for _, i:= range nums1{

		set1[i]= true
	}

	set2 := make(map[int]bool)

	for _, j:= range nums2{

		set2[j]= true
    
}

res := []int{}

for k := range set1{
	if set2[k] {
		res = append(res, k)
	}
}

return res
}
