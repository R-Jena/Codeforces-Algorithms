/*
{
    "problem_name": "Sticky Key",
    "category": "Strings",
    "time_complexity": "O(N) per test case",
    "space_complexity": "O(1) auxiliary",
    "formula_used": "Count maximal contiguous runs of length >= 2 (indices i >= 1 where s[i] == s[i-1] and (i == 1 || s[i-1] != s[i-2]))."
}
*/
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var t, n int
	var s string
	fmt.Fscan(in, &t)

	for ; t > 0; t-- {
		fmt.Fscan(in, &n, &s)

		ans := 0
		for i := 1; i <= n; i++ {
			if s[i] == s[i-1] && (i == 1 || s[i-1] != s[i-2]) {
				ans++
			}
		}

		fmt.Fprintln(out, ans)
	}
}
