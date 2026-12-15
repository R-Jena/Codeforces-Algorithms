/*
	{
	    "problem_name": "Big XOR Prblm",
	    "category": "Bit Manipulation / Constructive Algorithms",
	    "time_complexity": "O(N) -> O(log N) bitmask construction + O(N) output.",
	    "space_complexity": "O(1) -> Zero slice allocations, decisions packed into a single bitmask.",
	    "formula_used": "Target bits [1..p+1] = 1 (m >= 2k = 2^(p+2) - 2); greedily toggle 2^j from j = p down to 0 whenever bit (j + 1) of XOR is 0."
	}
*/
package main

import (
	"bufio"
	"fmt"
	"math/bits"
	"os"
)

func xor1ToN(n int) int {
	switch n & 3 {
	case 0:
		return n
	case 1:
		return 1
	case 2:
		return n + 1
	default:
		return 0
	}
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var t, n int
	fmt.Fscan(in, &t)

	for ; t > 0; t-- {
		fmt.Fscan(in, &n)

		p := bits.Len(uint(n)) - 1
		x := xor1ToN(n)
		mask := 0

		for j := p; j >= 0; j-- {
			if (x>>(j+1))&1 == 0 {
				mask |= 1 << j
				x ^= (1 << j) | (1 << (j + 1))
			}
		}

		nextPow, bit := 1, 0
		for i := 1; i <= n; i++ {
			if i > 1 {
				out.WriteByte(' ')
			}
			if i == nextPow {
				if (mask>>bit)&1 == 1 {
					out.WriteByte('1')
				} else {
					out.WriteByte('0')
				}
				nextPow <<= 1
				bit++
			} else {
				out.WriteByte('0')
			}
		}
		out.WriteByte('\n')
	}
}
