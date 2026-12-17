/*
	{
	    "problem_name": "Diverse String",
	    "category": "Strings / Greedy / Math",
	    "time_complexity": "O(N) per test case",
	    "space_complexity": "O(N)",
	    "formula_used": "diversity(s) = 1 + a*(a+1)/2 + b*(b+1)/2 where a = min(n, max(c0, c1) + k) and b = n - a."
	}
*/
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var t int
	fmt.Fscan(in, &t)

	for ; t > 0; t-- {
		var n, k int
		var s string
		fmt.Fscan(in, &n, &k, &s)

		c1 := strings.Count(s, "1")
		c0 := n - c1

		a := int64(min(n, max(c0, c1)+k))
		b := int64(n) - a

		ans := 1 + a*(a+1)/2 + b*(b+1)/2
		fmt.Fprintln(out, ans)
	}
}
