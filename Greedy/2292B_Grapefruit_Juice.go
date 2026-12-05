/*
	{
	    "problem_name": "Grapefruit Juice",
	    "category": "Greedy / Sortings",
	    "time_complexity": "O(N log N) -> Generic pdqsort + early-break k-batch scan (O(N) fast-path for k == 1 or k == n).",
	    "space_complexity": "O(N) -> Static int32 array (~800 KB), zero heap allocations, GC disabled.",
	    "formula_used": "Sort a ascending; greedily replace consecutive k-batches with juice while batch_sum < p."
	}
*/
package main

import (
	"os"
	"runtime/debug"
	"slices"
	"strconv"
)

const MAXN = 200005

var (
	a [MAXN]int32

	inBuf  [1 << 16]byte
	inPos  int
	inLen  int
	outBuf = make([]byte, 0, 1<<14)
)

func readInt32() int32 {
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
	var val int32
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
		val = val*10 + int32(c-'0')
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
	n := readInt32()
	k := readInt32()
	p := readInt32()
	p64 := int64(p)

	var total int64

	// O(N) streaming fast-path when each fruit can individually become a glass of juice
	if k == 1 {
		for i := int32(0); i < n; i++ {
			x := readInt32()
			if x > p {
				total += int64(x)
			} else {
				total += p64
			}
		}
	} else if k == n {
		// O(N) streaming fast-path when at most one glass of juice is possible
		for i := int32(0); i < n; i++ {
			total += int64(readInt32())
		}
		if p64 > total {
			total = p64
		}
	} else {
		for i := int32(0); i < n; i++ {
			x := readInt32()
			a[i] = x
			total += int64(x)
		}

		slices.Sort(a[:n])

		for i := int32(0); i+k <= n; i += k {
			var batchSum int64
			end := i + k
			for j := i; j < end; j++ {
				batchSum += int64(a[j])
			}
			if batchSum >= p64 {
				break
			}
			total += p64 - batchSum
		}
	}

	outBuf = strconv.AppendInt(outBuf, total, 10)
	outBuf = append(outBuf, '\n')
	if len(outBuf) > (1<<14)-32 {
		flushOut()
	}
}

func main() {
	debug.SetGCPercent(-1)

	t := readInt32()
	for i := int32(0); i < t; i++ {
		solve()
	}
	flushOut()
}
