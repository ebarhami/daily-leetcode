func generateParenthesis(n int) []string {
    answer := make([]string, 0)

    var dfs func(O, C int, s string)
    dfs = func(O, C int, s string) {
        if O == 0 && C == 0 {
            answer = append(answer, s)
        }

        if O > 0 {
            dfs(O-1, C, s + "(")
        }
        if C > O {
            dfs(O, C-1, s + ")")
        }
    }

    dfs(n-1, n, "(")

    return answer
}

/*

(()(
)(
*/