/*
	{
	    "problem_name": "Unexpected Precipitation",
	    "category": "Game Theory / DP",
	    "time_complexity": "O(N) -> Single backward minimax pass per test case.",
	    "space_complexity": "O(N) -> Single pre-allocated int64 diff array (~1.6 MB), zero heap allocations.",
	    "formula_used": "dpS = max(diff[i] + dpS, dpA); dpA = min(-diff[i] + dpA, dpS) with diff[i] = x[i] - y[i]"
	}
*/
package main

import (
	"os"
	"runtime/debug"
)

const MAXN = 200005

var (
	diff [MAXN]int64

	inBuf  [1 << 16]byte
	inPos  int
	inLen  int
	outBuf = make([]byte, 0, 1<<14)
)

func readInt64() int64 {
	for {
		if inPos == inLen {
			inLen, _ = os.Stdin.Read(inBuf[:])
			inPos = 0
			if inLen == 0 {
				return 0
			}
		}
		if inBuf[inPos] >= '0' {
			break
		}
		inPos++
	}
	var val int64
	for {
		if inPos == inLen {
			inLen, _ = os.Stdin.Read(inBuf[:])
			inPos = 0
			if inLen == 0 {
				break
			}
		}
		c := inBuf[inPos]
		if c < '0' {
			break
		}
		val = val*10 + int64(c-'0')
		inPos++
	}
	return val
}

func flushOut() {
	if len(outBuf) > 0 {
		os.Stdout.Write(outBuf)
		outBuf = outBuf[:0]
	}
}

func solve() {
	n := int(readInt64())

	for i := 0; i < n; i++ {
		diff[i] = readInt64()
	}
	for i := 0; i < n; i++ {
		diff[i] -= readInt64()
	}

	var dpS, dpA int64
	for i := n - 1; i >= 0; i-- {
		d := diff[i]

		buyS := d + dpS
		nextS := dpA
		if buyS > nextS {
			nextS = buyS
		}

		buyA := -d + dpA
		nextA := dpS
		if buyA < nextA {
			nextA = buyA
		}

		dpS = nextS
		dpA = nextA
	}

	if dpS > 0 {
		outBuf = append(outBuf, "Sunny\n"...)
	} else if dpS < 0 {
		outBuf = append(outBuf, "Aubrey\n"...)
	} else {
		outBuf = append(outBuf, "Draw\n"...)
	}

	if len(outBuf) > (1<<14)-16 {
		flushOut()
	}
}

func main() {
	debug.SetGCPercent(-1)

	t := int(readInt64())
	for i := 0; i < t; i++ {
		solve()
	}
	flushOut()
}
