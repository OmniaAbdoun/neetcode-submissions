func isPalindrome(s string) bool {

    left := 0
    right:= len(s)-1

    for left < right {


    for left < right && 
    !((s[left]>= 'a'&& s[left]<= 'z') ||
      (s[left]>= 'A'&& s[left]<= 'Z') ||
      (s[left]>= '0'&& s[left]<= '9')) {

      left++
      }

      

    for left < right && 
    !((s[right]>= 'a'&& s[right]<= 'z') ||
      (s[right]>= 'A'&& s[right]<= 'Z') ||
      (s[right]>= '0'&& s[right]<= '9')) {

    right--
      }

    charleft:= s[left]
    if charleft >= 'A' && charleft <= 'Z' {
    
    charleft += 32

    }
    
    charright:= s[right]
    if charright >= 'A' && charright <= 'Z' {

    charright += 32
    }

    if charleft != charright {
        return false
    }
    left++
    right--
    } 
    
return true 
}


