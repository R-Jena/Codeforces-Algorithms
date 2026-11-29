/*
{
    "problem_name": "Missed Call",
    "category": "Trees / DP / Graphs",
    "time_complexity": "O(N + M) -> Two linear passes with raw syscall I/O & GC disabled.",
    "space_complexity": "O(N + M) -> In-place uint64 bit-packing (nu|nv overwritten by ans).",
    "formula_used": "data[i] = (nu<<32)|nv in forward pass; overwritten by nu*rnv + nv*rnu in backward pass"
}
*/
package main

import (
	"os"
	"runtime/debug"
	"strconv"
)

const MAXN = 400005

var (
	uArr [MAXN]int32
	vArr [MAXN]int32
	eArr [MAXN]int32
	cnt  [MAXN]int32
	last [MAXN]int32

	// Forward pass: (nu << 32) | nv. Backward pass: overwritten in-place with ans[i].
	data [MAXN]uint64

	// Raw 64KB syscall buffers (zero bufio overhead)
	inBuf  [1 << 16]byte
	inPos  int
	inLen  int
	outBuf = make([]byte, 0, 1<<16)
)

func readInt() int32 {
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
	n := readInt()
	m := readInt()

	for i := int32(1); i < n; i++ {
		uArr[i] = readInt()
		vArr[i] = readInt()
		last[i] = 0
	}
	for i := int32(1); i <= n; i++ {
		cnt[i] = 1
	}
	for i := int32(1); i <= m; i++ {
		eArr[i] = readInt()
	}

	// 1. Forward pass: pack (nu, nv) into data[i]
	for i := int32(1); i <= m; i++ {
		e := eArr[i]
		u, v := uArr[e], vArr[e]
		l := last[e]

		cu, cv := cnt[u], cnt[v]
		data[i] = (uint64(uint32(cu-l)) << 32) | uint64(uint32(cv-l))

		merged := cu + cv - l
		cnt[u] = merged
		cnt[v] = merged
		last[e] = merged
	}

	for i := int32(1); i < n; i++ {
		last[i] = 0
	}
	for i := int32(1); i <= n; i++ {
		cnt[i] = 1
	}

	// 2. Backward pass: unpack (nu, nv) and overwrite data[i] with ans[i]
	for i := m; i >= 1; i-- {
		e := eArr[i]
		u, v := uArr[e], vArr[e]
		l := last[e]

		cu, cv := cnt[u], cnt[v]
		packed := data[i]
		nu := packed >> 32
		nv := packed & 0xFFFFFFFF

		data[i] = nu*uint64(uint32(cv-l)) + nv*uint64(uint32(cu-l))

		merged := cu + cv - l
		cnt[u] = merged
		cnt[v] = merged
		last[e] = merged
	}

	for i := int32(1); i <= m; i++ {
		if i > 1 {
			outBuf = append(outBuf, ' ')
		}
		outBuf = strconv.AppendUint(outBuf, data[i], 10)
		if len(outBuf) > (1<<16)-32 {
			flushOut()
		}
	}
	outBuf = append(outBuf, '\n')
}

func main() {
	debug.SetGCPercent(-1)

	t := readInt()
	for i := int32(0); i < t; i++ {
		solve()
	}
	flushOut()
}
