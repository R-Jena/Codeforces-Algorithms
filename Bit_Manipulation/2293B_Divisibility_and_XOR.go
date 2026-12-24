/*
	{
	    "problem_name": "Divisibility and XOR",
	    "category": "Bit Manipulation / Constructive Algorithms",
	    "time_complexity": "O(N) per test case",
	    "space_complexity": "O(1) auxiliary",
	    "formula_used": "Exists iff k <= n + 1; output [1, 3, 6, 12, ..., 3 * 2^(n-1)] of length n + 1 with telescoping XOR = 2^n."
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

	var t, n, k int
	fmt.Fscan(in, &t)

	for ; t > 0; t-- {
		fmt.Fscan(in, &n, &k)

		if k > n+1 {
			fmt.Fprintln(out, "NO")
			continue
		}

		fmt.Fprintln(out, "YES")
		fmt.Fprintln(out, n+1)
		fmt.Fprint(out, 1)
		for i := 0; i < n; i++ {
			fmt.Fprint(out, " ", int64(3)<<i)
		}
		out.WriteByte('\n')
	}
}
