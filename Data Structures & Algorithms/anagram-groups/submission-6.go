func groupAnagrams(strs []string) [][]string {

hash := make(map[string][]string)

for _, w := range strs {

    key:= SortStr(w)

    hash[key]= append(hash[key], w)
}

var res [][] string

for _, words := range hash{

res = append(res, words)

}
return res
}

func SortStr(str string)string {

    runes := []rune(str)

    sort.Slice(runes, func(a, b int)bool{
        return runes[a] < runes[b]
    })

    return string(runes)
}


