/*
	{
	    "problem_name": "Satori Komeiji and the Metro",
	    "category": "Two Pointers / Prefix Sum / Greedy",
	    "time_complexity": "O(N) per test case",
	    "space_complexity": "O(N)",
	    "formula_used": "One train stops everywhere; skip contiguous [i+1..j] on the second train to minimize max(M - P[i], P[j], M + P[i] - P[j]) via two pointers."
	}
*/
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Split(bufio.ScanWords)
	nextInt := func() int {
		sc.Scan()
		v, _ := strconv.Atoi(sc.Text())
		return v
	}

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	t := nextInt()
	for ; t > 0; t-- {
		n := nextInt()
		p := make([]int64, n+1)
		for i := 1; i <= n; i++ {
			p[i] = p[i-1] + int64(nextInt())
		}

		total := p[n]
		ans := total

		j := 2
		for i := 1; i <= n-2; i++ {
			if j <= i {
				j = i + 1
			}
			target := total + p[i]
			for j < n && 2*p[j] < target {
				j++
			}
			if j < n {
				ans = min(ans, max(total-p[i], p[j]))
			}
			if j-1 > i {
				ans = min(ans, max(total-p[i], target-p[j-1]))
			}
		}

		fmt.Fprintln(out, ans)
	}
}
