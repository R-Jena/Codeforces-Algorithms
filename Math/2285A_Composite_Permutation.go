/*
	{
	    "problem_name": "Composite Permutation",
	    "category": "Math / Constructive Algorithms",
	    "time_complexity": "O(N) per test case",
	    "space_complexity": "O(1)",
	    "formula_used": "No solution for n <= 3; for n >= 4, swap 1 and 4 in the identity permutation (p[1]=4, p[4]=1, p[i]=i)."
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
	fmt.Fscan(in, &t)

	for ; t > 0; t-- {
		fmt.Fscan(in, &n)
		if n < 4 {
			fmt.Fprintln(out, -1)
			continue
		}

		for i := 1; i <= n; i++ {
			if i > 1 {
				out.WriteByte(' ')
			}
			switch i {
			case 1:
				fmt.Fprint(out, 4)
			case 4:
				fmt.Fprint(out, 1)
			default:
				fmt.Fprint(out, i)
			}
		}
		out.WriteByte('\n')
	}
}
