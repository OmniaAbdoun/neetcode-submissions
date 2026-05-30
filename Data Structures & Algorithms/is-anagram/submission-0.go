func isAnagram(s string, t string) bool {
    if len(s) != len(t) {
        return false
    }

    Maps := make(map[rune]int)
    Mapt := make(map[rune]int)

    // count s
    for _, ch := range s {
        Maps[ch]++
    }

    // count t
    for _, ch := range t {
        Mapt[ch]++
    }

    // compare maps
    for key, value := range Maps {
        if Mapt[key] != value {
            return false
        }
    }

    return true
}
