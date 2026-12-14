/*
{
    "problem_name": "Rhythmic String",
    "category": "Math / Number Theory",
    "time_complexity": "O(N log N + N^2) worst-case -> Compressed uint32 values with 2*val[i] pointer jump and dominated-multiple pruning.",
    "space_complexity": "O(N)",
    "formula_used": "Compress sorted array into (val, freq); skip dominated multiples and values > maxVal/2; ans = n - best."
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
		a := make([]uint32, n)
		for i := 0; i < n; i++ {
			a[i] = uint32(nextInt())
		}

		slices.Sort(a)

		// Compress into unique (val, freq) pairs
		val := make([]uint32, 0, n)
		freq := make([]int, 0, n)
		best := 1
		for _, x := range a {
			if len(val) > 0 && val[len(val)-1] == x {
				freq[len(freq)-1]++
				if freq[len(freq)-1] > best {
					best = freq[len(freq)-1]
				}
			} else {
				val = append(val, x)
				freq = append(freq, 1)
			}
		}

		m := len(val)
		covered := make([]bool, m)
		start, rem := 0, n

		for i := 0; i < m; i++ {
			if covered[i] {
				continue
			}
			limit := val[i] * 2
			for start < m && val[start] < limit {
				rem -= freq[start]
				start++
			}
			if start == m {
				break
			}
			if freq[i]+rem <= best {
				continue
			}

			cnt := freq[i]
			vi := val[i]
			for j := start; j < m; j++ {
				if val[j]%vi == 0 {
					cnt += freq[j]
					covered[j] = true
				}
			}
			if cnt > best {
				best = cnt
			}
		}

		fmt.Fprintln(out, n-best)
	}
}
