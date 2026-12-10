/*
	{
	    "problem_name": "Marisa Kirisame and the Game (Easy Version)",
	    "category": "Game Theory / DP / Sortings",
	    "time_complexity": "O(N * M) worst-case -> Decoupled monotonic threshold DP with active-range shrinking and O(1) top-dominance fast-path.",
	    "space_complexity": "O(N + M) -> Pre-allocated static int32 arrays (~240 KB), in-place DP updates, zero GC overhead.",
	    "formula_used": "g[c][i] = max(f[c-1][i], f[c][i+1]); f[c][i] = min(g[c-1][i], dec(g[c][i], j0)); A wins iff f(A,B)[1]==1, B wins iff g(B,A)[1]==1."
	}
*/
package main

import (
	"os"
	"runtime/debug"
	"slices"
)

const MAXN = 10005

var (
	a    [MAXN]int32
	b    [MAXN]int32
	fA0  [MAXN]int32
	gA0  [MAXN]int32
	curF [MAXN]int32
	curG [MAXN]int32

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

// Returns (player1 wins moving first, player1 wins moving second) for descending 1-indexed x[1..n], y[1..m]
func canWin(x, y []int32, n, m int32) (bool, bool) {
	m1 := m + 1
	inf := m + 2

	jPtr := m
	for i := n; i >= 1; {
		v := x[i]
		ra := i
		la := i
		for la > 1 && x[la-1] == v {
			la--
		}
		cntA := ra - la + 1

		for jPtr >= 1 && y[jPtr] < v {
			jPtr--
		}

		if jPtr < 1 || y[jPtr] != v {
			j0 := jPtr + 1
			for k := la; k <= ra; k++ {
				fA0[k] = j0
				gA0[k] = j0
			}
		} else {
			rb := jPtr
			lb := jPtr
			for lb > 1 && y[lb-1] == v {
				lb--
			}
			cntB := rb - lb + 1
			jPtr = lb - 1

			C := cntA
			if cntB < C {
				C = cntB
			}

			// Copies exceeding cntB immediately dominate once y[j] <= v
			for k := la; k <= ra-C; k++ {
				fA0[k] = lb
				gA0[k] = lb
			}

			i0 := ra + 1
			j0 := rb + 1

			if i0 > n {
				for c := int32(1); c <= C; c++ {
					ic := ra - c + 1
					jc := rb - c + 1
					fA0[ic] = jc + 1
					gA0[ic] = jc + 1
				}
			} else {
				copy(curF[i0:n+1], fA0[i0:n+1])
				copy(curG[i0:n+1], gA0[i0:n+1])

				hi := n
				for hi >= i0 && curF[hi] == inf && curG[hi] == inf {
					hi--
				}

				for c := int32(1); c <= C; c++ {
					ic := ra - c + 1
					jc := rb - c + 1

					if hi < i0 {
						fA0[ic] = jc + 1
						gA0[ic] = jc + 1
						continue
					}

					prevF := inf
					for idx := hi; idx >= i0; idx-- {
						g := curF[idx]
						if prevF > g {
							g = prevF
						}
						d := g
						if d <= m1 && d > j0 {
							d--
						}
						f := curG[idx]
						if d < f {
							f = d
						}
						curG[idx] = g
						curF[idx] = f
						prevF = f
					}

					for hi >= i0 && curF[hi] == inf && curG[hi] == inf {
						hi--
					}

					if curF[i0] <= j0 {
						fA0[ic] = jc
					} else {
						fA0[ic] = jc + 1
					}
					if curG[i0] <= j0 {
						gA0[ic] = jc
					} else {
						gA0[ic] = jc + 1
					}
				}
			}
		}

		i = la - 1
	}

	return fA0[1] == 1, gA0[1] == 1
}

func solve() {
	n := readInt32()
	m := readInt32()

	for i := int32(1); i <= n; i++ {
		a[i] = readInt32()
	}
	for j := int32(1); j <= m; j++ {
		b[j] = readInt32()
	}

	slices.Sort(a[1 : n+1])
	for l, r := int32(1), n; l < r; l, r = l+1, r-1 {
		a[l], a[r] = a[r], a[l]
	}
	slices.Sort(b[1 : m+1])
	for l, r := int32(1), m; l < r; l, r = l+1, r-1 {
		b[l], b[r] = b[r], b[l]
	}

	// O(1) global max & max-count dominance fast-path
	if a[1] > b[1] {
		outBuf = append(outBuf, 'A', '\n')
		return
	}
	if b[1] > a[1] {
		outBuf = append(outBuf, 'B', '\n')
		return
	}

	ca := int32(1)
	for ca < n && a[ca+1] == a[1] {
		ca++
	}
	cb := int32(1)
	for cb < m && b[cb+1] == b[1] {
		cb++
	}
	if ca > cb {
		outBuf = append(outBuf, 'A', '\n')
		return
	}
	if cb > ca {
		outBuf = append(outBuf, 'B', '\n')
		return
	}

	aliceWins, _ := canWin(a[:n+1], b[:m+1], n, m)
	if aliceWins {
		outBuf = append(outBuf, 'A', '\n')
	} else {
		_, marisaWins := canWin(b[:m+1], a[:n+1], m, n)
		if marisaWins {
			outBuf = append(outBuf, 'B', '\n')
		} else {
			outBuf = append(outBuf, 'C', '\n')
		}
	}

	if len(outBuf) > (1<<14)-8 {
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
