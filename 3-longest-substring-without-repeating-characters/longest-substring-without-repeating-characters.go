func lengthOfLongestSubstring(s string) int {
    lastSeen := make(map[byte]int)

    l := 0
    answer := 0
    for r:=0;r<len(s);r++{
        curr := s[r]
        if lastSeen[curr] > l {
            l = lastSeen[curr]
        }
        lastSeen[curr] = r + 1
        answer = max(answer, r-l+1)
    }

    return answer
}

func max(a, b int) int {
    if a > b {
        return a
    }
    return b
}