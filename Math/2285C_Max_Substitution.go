/*
{
    "problem_name": "Max Substitution",
    "category": "Math / Combinatorics / Sorting",
    "time_complexity": "O(N log N) per test case",
    "space_complexity": "O(N)",
    "formula_used": "Sort descending; ans = 1 + sum((a[k-1] - 1)^k) mod (10^9 + 7) over the strictly decreasing prefix where a[k-1] > a[k]."
}
*/
package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
)

const mod int64 = 1_000_000_007

func modPow(base int64, exp int) int64 {
	res := int64(1)
	base %= mod
	for exp > 0 {
		if exp&1 == 1 {
			res = (res * base) % mod
		}
		base = (base * base) % mod
		exp >>= 1
	}
	return res
}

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
		a := make([]int, n)
		for i := 0; i < n; i++ {
			a[i] = nextInt()
		}

		slices.Sort(a)
		slices.Reverse(a)

		ans := int64(1)
		for k := 1; k <= n; k++ {
			if k < n && a[k-1] == a[k] {
				break
			}
			if a[k-1] == 1 {
				break
			}
			ans = (ans + modPow(int64(a[k-1]-1), k)) % mod
		}

		fmt.Fprintln(out, ans)
	}
}
