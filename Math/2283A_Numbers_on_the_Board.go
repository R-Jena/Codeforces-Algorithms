/*
	{
	    "problem_name": "Numbers on the Board",
	    "category": "Math / Greedy",
	    "time_complexity": "O(1) per test case -> Closed-form subset-sum root collapse.",
	    "space_complexity": "O(1) -> Fixed 64KB static I/O buffers, zero heap allocations, GC disabled.",
	    "formula_used": "If l > 0 or r < 0: ans = r - l; else (l <= 0 <= r): ans = max(0, |l + r| - 1)."
	}
*/
package main

import (
	"os"
	"runtime/debug"
	"strconv"
)

var (
	inBuf  [1 << 16]byte
	inPos  int
	inLen  int
	outArr [1 << 16]byte
	outBuf = outArr[:0]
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
		c := inBuf[inPos]
		if c >= '0' || c == '-' {
			break
		}
		inPos++
	}
	neg := false
	if inBuf[inPos] == '-' {
		neg = true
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
	if neg {
		return -val
	}
	return val
}

func flushOut() {
	if len(outBuf) > 0 {
		os.Stdout.Write(outBuf)
		outBuf = outArr[:0]
	}
}

func main() {
	debug.SetGCPercent(-1)

	t := readInt32()
	for i := int32(0); i < t; i++ {
		l := readInt32()
		r := readInt32()

		var ans int32
		if l > 0 || r < 0 {
			ans = r - l
		} else {
			s := l + r
			if s < 0 {
				s = -s
			}
			if s > 1 {
				ans = s - 1
			}
		}

		outBuf = strconv.AppendInt(outBuf, int64(ans), 10)
		outBuf = append(outBuf, '\n')
		if len(outBuf) > (1<<16)-16 {
			flushOut()
		}
	}
	flushOut()
}
