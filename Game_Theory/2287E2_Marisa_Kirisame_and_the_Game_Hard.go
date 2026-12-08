/*
	{
	    "problem_name": "Marisa Kirisame and the Game (Hard Version)",
	    "problem_code": "Codeforces 2287E2",
	    "category": "Game Theory (primary) / Suffix DP over value-groups / Sparse Table / Sortings",
	    "time_complexity": "O((N + M) log(N + M)) -> descending sort + O(1)-amortised suffix DP with O(log) sparse-table exit jumps per frame.",
	    "space_complexity": "O(N + M) -> static int32 slabs (groups, prefix walk, 18-level sparse tables, frame memo), zero GC churn.",
	    "formula_used": "Equal top block of size c => 'frame': walk x = sum(own - opp) over value-groups (desc); mover wins on x >= c, loses on x <= -(c+1). At a tied group landing on x == c-1 (mover decides) or x == -c (opponent decides), the decider may cash out into a nested frame of size r in [1, min(p,q)] with the other player moving."
	}
*/
package main

import (
	"os"
	"runtime/debug"
	"slices"
)

const (
	MAXN = 200010 // n + m upper bound (value-groups and prefix walk)
	LOG  = 18
	INF  = int32(1 << 30)
)

var (
	a [MAXN]int32
	b [MAXN]int32

	// Value-groups in descending order: gp[k] = Alice copies, gq[k] = Marisa copies
	gp [MAXN]int32
	gq [MAXN]int32

	// Prefix walk from Alice's view: S[k+1] = S[k] + gp[k] - gq[k]
	S [MAXN]int32

	// Sparse tables over S for O(log) "first exit" jumps
	mx [LOG][MAXN]int32
	mn [LOG][MAXN]int32

	// lastWin[d][T] / lastDraw[d][T]: smallest tied-group index k (seen so far, scanning
	// bottom-up) with S[k+1] == T whose best nest option is a WIN / DRAW for decider d.
	lastWin  [2][2 * MAXN]int32
	lastDraw [2][2 * MAXN]int32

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
	m := readInt32()
	for i := int32(0); i < n; i++ {
		a[i] = readInt32()
	}
	for j := int32(0); j < m; j++ {
		b[j] = readInt32()
	}

	// Ascending sort; we sweep from the tail to get descending order for free
	slices.Sort(a[:n])
	slices.Sort(b[:m])

	// Merge into descending value-groups (p = Alice count, q = Marisa count)
	K := int32(0)
	for i, j := n-1, m-1; i >= 0 || j >= 0; K++ {
		var v int32
		if j < 0 || (i >= 0 && a[i] >= b[j]) {
			v = a[i]
		} else {
			v = b[j]
		}
		var p, q int32
		for i >= 0 && a[i] == v {
			p++
			i--
		}
		for j >= 0 && b[j] == v {
			q++
			j--
		}
		gp[K], gq[K] = p, q
	}

	// O(1) resolution: strictly larger global max, or more copies of the shared max, wins
	if gp[0] != gq[0] {
		if gp[0] > gq[0] {
			outBuf = append(outBuf, 'A', '\n')
		} else {
			outBuf = append(outBuf, 'B', '\n')
		}
		return
	}

	// Prefix walk + sparse tables on S[0..K]
	S[0] = 0
	for k := int32(0); k < K; k++ {
		S[k+1] = S[k] + gp[k] - gq[k]
	}
	L := K + 1
	for i := int32(0); i < L; i++ {
		mx[0][i] = S[i]
		mn[0][i] = S[i]
	}
	for lv := 1; lv < LOG; lv++ {
		half := int32(1) << (lv - 1)
		if int32(1)<<lv > L {
			break
		}
		for i := int32(0); i+(int32(1)<<lv) <= L; i++ {
			mx[lv][i] = max(mx[lv-1][i], mx[lv-1][i+half])
			mn[lv][i] = min(mn[lv-1][i], mn[lv-1][i+half])
		}
	}

	// firstGE / firstLE: first t in [g+1, K] with S[t] >= X (resp. <= Y); returns
	// the *group* index t-1 at which the walk exits, or INF if it never does.
	firstGE := func(g, X int32) int32 {
		pos := g + 1
		for lv := LOG - 1; lv >= 0; lv-- {
			if pos+(int32(1)<<lv)-1 <= K && mx[lv][pos] < X {
				pos += int32(1) << lv
			}
		}
		if pos <= K {
			return pos - 1
		}
		return INF
	}
	firstLE := func(g, Y int32) int32 {
		pos := g + 1
		for lv := LOG - 1; lv >= 0; lv-- {
			if pos+(int32(1)<<lv)-1 <= K && mn[lv][pos] > Y {
				pos += int32(1) << lv
			}
		}
		if pos <= K {
			return pos - 1
		}
		return INF
	}

	// Reset the per-target memo over the reachable prefix-value range
	off := n + m
	for t := int32(0); t <= 2*off; t++ {
		lastWin[0][t], lastWin[1][t] = INF, INF
		lastDraw[0][t], lastDraw[1][t] = INF, INF
	}

	// frame(g, c, who): equal top block of size c, `who` to move (0 = Alice, 1 = Marisa),
	// remaining pieces = groups g..K-1. Returns +1 (A wins), -1 (B wins), 0 (draw).
	frame := func(g, c, who int32) int32 {
		other := 1 - who
		var wExit, lExit, T1, T2 int32
		if who == 0 {
			wExit = firstGE(g, S[g]+c)
			lExit = firstLE(g, S[g]-(c+1))
			T1, T2 = S[g]+(c-1), S[g]-c
		} else {
			wExit = firstLE(g, S[g]-c)
			lExit = firstGE(g, S[g]+c+1)
			T1, T2 = S[g]-(c-1), S[g]+c
		}
		// Earliest decisive event: threshold exit, or a winning cash-out by a decider
		pos, winner := wExit, who
		if lExit < pos {
			pos, winner = lExit, other
		}
		if w := lastWin[who][T1+off]; w < pos { // mover decides at x == c-1
			pos, winner = w, who
		}
		if w := lastWin[other][T2+off]; w < pos { // opponent decides at x == -c
			pos, winner = w, other
		}
		if pos >= INF {
			return 0 // walk exhausted inside the band -> draw
		}
		// An earlier drawing cash-out available to the would-be loser neutralises the win
		var d int32
		if winner == who {
			d = lastDraw[other][T2+off]
		} else {
			d = lastDraw[who][T1+off]
		}
		if d < pos {
			return 0
		}
		if winner == 0 {
			return 1
		}
		return -1
	}

	// Bottom-up over tied groups: evaluate every nested frame, publish nest verdicts
	for k := K - 1; k >= 1; k-- {
		p, q := gp[k], gq[k]
		if p == 0 || q == 0 {
			continue
		}
		lim := min(p, q)
		nbA, nbM := int32(-1), int32(1) // Alice maximises, Marisa minimises
		for r := int32(1); r <= lim; r++ {
			if v := frame(k+1, r, 1); v > nbA {
				nbA = v
			}
			if v := frame(k+1, r, 0); v < nbM {
				nbM = v
			}
		}
		T := S[k+1] + off
		if nbA == 1 {
			lastWin[0][T] = k
		} else if nbA == 0 {
			lastDraw[0][T] = k
		}
		if nbM == -1 {
			lastWin[1][T] = k
		} else if nbM == 0 {
			lastDraw[1][T] = k
		}
	}

	switch frame(1, gp[0], 0) {
	case 1:
		outBuf = append(outBuf, 'A', '\n')
	case -1:
		outBuf = append(outBuf, 'B', '\n')
	default:
		outBuf = append(outBuf, 'C', '\n')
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
