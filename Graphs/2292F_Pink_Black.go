/*
{
    "problem_name": "Pink-Black",
    "category": "Graphs / DSU / Topological Sort",
    "time_complexity": "O(N + M) -> Single-pass DSU + Kahn's in-degree peeling on 2N-state graph.",
    "space_complexity": "O(N + M) -> Pre-allocated flat int32 arrays (~4.5 MB), zero GC overhead.",
    "formula_used": "Split vertex v into (v, pink) and (v, black); component has alternating closed walk iff state graph has a cycle (indeg > 0 after peeling)."
}
*/
package main

import (
	"os"
	"runtime/debug"
	"strconv"
)

const (
	MAXN = 100005
	MAXS = 200010
	MAXE = 200010
)

var (
	parent   [MAXN]int32
	hasCycle [MAXN]uint8

	head  [MAXS]int32
	indeg [MAXS]int32
	queue [MAXS]int32

	to  [MAXE]int32
	nxt [MAXE]int32

	inBuf  [1 << 16]byte
	inPos  int
	inLen  int
	outBuf = make([]byte, 0, 1<<14)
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

func find(x int32) int32 {
	for parent[x] != x {
		parent[x] = parent[parent[x]]
		x = parent[x]
	}
	return x
}

func union(a, b int32) {
	ra, rb := find(a), find(b)
	if ra != rb {
		parent[rb] = ra
	}
}

func solve() {
	n := readInt()
	m := readInt()

	states := 2 * n
	for i := int32(0); i < n; i++ {
		parent[i] = i
		hasCycle[i] = 0
	}
	for i := int32(0); i < states; i++ {
		head[i] = -1
		indeg[i] = 0
	}

	var edgeIdx int32
	for i := int32(0); i < m; i++ {
		u := readInt() - 1
		v := readInt() - 1
		c := readInt() - 1 // 0 = pink, 1 = black

		union(u, v)

		// Directed transition 1: (u, 1-c) -> (v, c)
		f1 := 2*u + (1 - c)
		t1 := 2*v + c
		to[edgeIdx] = t1
		nxt[edgeIdx] = head[f1]
		head[f1] = edgeIdx
		indeg[t1]++
		edgeIdx++

		// Directed transition 2: (v, 1-c) -> (u, c)
		f2 := 2*v + (1 - c)
		t2 := 2*u + c
		to[edgeIdx] = t2
		nxt[edgeIdx] = head[f2]
		head[f2] = edgeIdx
		indeg[t2]++
		edgeIdx++
	}

	// Kahn's topological peel to eliminate all non-cycle states
	var qh, qt int32
	for i := int32(0); i < states; i++ {
		if indeg[i] == 0 {
			queue[qt] = i
			qt++
		}
	}

	for qh < qt {
		curr := queue[qh]
		qh++
		for e := head[curr]; e != -1; e = nxt[e] {
			nb := to[e]
			indeg[nb]--
			if indeg[nb] == 0 {
				queue[qt] = nb
				qt++
			}
		}
	}

	var ans int32
	for v := int32(0); v < n; v++ {
		if indeg[2*v] > 0 || indeg[2*v+1] > 0 {
			r := find(v)
			if hasCycle[r] == 0 {
				hasCycle[r] = 1
				ans++
			}
		}
	}

	outBuf = strconv.AppendInt(outBuf, int64(ans), 10)
	outBuf = append(outBuf, '\n')
	if len(outBuf) > (1<<14)-32 {
		os.Stdout.Write(outBuf)
		outBuf = outBuf[:0]
	}
}

func main() {
	debug.SetGCPercent(-1)

	t := readInt()
	for i := int32(0); i < t; i++ {
		solve()
	}
	if len(outBuf) > 0 {
		os.Stdout.Write(outBuf)
	}
}
