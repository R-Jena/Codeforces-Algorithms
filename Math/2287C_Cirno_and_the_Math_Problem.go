/*
{
    "problem_name": "Cirno and the Math Problem",
    "category": "Math / Number Theory / DP / Bitsets",
    "time_complexity": "O((M^2 log M) / 64) -> Cache-blocked 2048-bit windowed Mobius DP over F2[z] with sorted CSR early-exit.",
    "space_complexity": "O(M * W / 64) -> ~6 MB static BSS (L3-cache resident squarefree table), zero heap allocations, GC disabled.",
    "formula_used": "P_x(z) = z ^ (z * XOR_{d|x, d squarefree} S_d(z)) mod 2; propagate single carry bit across 2048-bit degree chunks."
}
*/
package main

import (
	"os"
	"runtime/debug"
)

const (
	MAXM   = 50005
	MAXQ   = 10005
	MAXSQ  = 15500
	MAXDIV = 360000
	WORDS  = 32
	CHUNK  = WORDS * 64 // 2048 bits per horizontal degree window
)

var (
	qN       [MAXQ]int32
	qM       [MAXQ]int32
	ans      [MAXQ]byte
	qHead    [MAXM]int32
	qNext    [MAXQ]int32
	maxMForN [MAXM]int32

	isComp   [MAXM]uint8
	isNotSq  [MAXM]uint8
	sqVal    [MAXSQ]int32
	divStart [MAXM + 2]int32
	divPos   [MAXM + 2]int32
	divIds   [MAXDIV]int32

	S      [MAXSQ][WORDS]uint64
	carryS [MAXSQ]uint8
	carry  [MAXM]uint8

	inBuf  [1 << 16]byte
	inPos  int
	inLen  int
	outBuf [MAXQ * 2]byte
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

func main() {
	debug.SetGCPercent(-1)

	t := readInt32()
	for i := int32(0); i < MAXM; i++ {
		qHead[i] = -1
	}

	var maxN, maxM int32
	for i := int32(0); i < t; i++ {
		n := readInt32()
		m := readInt32()
		qN[i] = n
		qM[i] = m
		ans[i] = '0'

		if n <= m {
			qNext[i] = qHead[m]
			qHead[m] = i
			if n > maxN {
				maxN = n
			}
			if m > maxM {
				maxM = m
			}
			if m > maxMForN[n] {
				maxMForN[n] = m
			}
		}
	}

	if maxN > 0 {
		// Suffix max of m_i for all queries with n_i >= L
		for n := maxN - 1; n >= 1; n-- {
			if maxMForN[n+1] > maxMForN[n] {
				maxMForN[n] = maxMForN[n+1]
			}
		}

		// Sieve squarefree integers in [2, maxM/2]
		halfM := maxM >> 1
		for p := int32(2); p*p <= halfM; p++ {
			if isComp[p] == 0 {
				for j := p * p; j <= halfM; j += p {
					isComp[j] = 1
				}
				p2 := p * p
				for j := p2; j <= halfM; j += p2 {
					isNotSq[j] = 1
				}
			}
		}

		var numSq int32
		for d := int32(2); d <= halfM; d++ {
			if isNotSq[d] == 0 {
				sqVal[numSq] = d
				numSq++
			}
		}

		// Build CSR of squarefree divisors d in [2, halfM] in strictly increasing order of d
		for id := int32(0); id < numSq; id++ {
			d := sqVal[id]
			for mult := d; mult <= maxM; mult += d {
				divStart[mult+1]++
			}
		}
		for x := int32(1); x <= maxM; x++ {
			divStart[x+1] += divStart[x]
			divPos[x] = divStart[x]
		}
		for id := int32(0); id < numSq; id++ {
			d := sqVal[id]
			for mult := d; mult <= maxM; mult += d {
				divIds[divPos[mult]] = id
				divPos[mult]++
			}
		}

		// Process polynomial degrees in 2048-bit horizontal chunks
		activeSq := numSq
		for L := int32(0); L <= maxN; L += CHUNK {
			R := L + CHUNK
			var limitM int32
			if L == 0 {
				limitM = maxMForN[1]
			} else {
				limitM = maxMForN[L]
			}
			halfLimit := limitM >> 1

			var F [WORDS]uint64
			var carryF uint8

			if L > 0 {
				for activeSq > 0 && sqVal[activeSq-1] > halfLimit {
					activeSq--
				}
				clear(S[:activeSq])
				clear(carryS[:activeSq])

				// Seed carry-in from x = L - 1 (deg(P_{L-1}) = L - 1 < L)
				x0 := L - 1
				if x0 <= limitM {
					cx := carry[x0]
					if cx != 0 {
						carryF ^= cx
						maxD := limitM - x0
						start, end := divStart[x0], divStart[x0+1]
						for e := start; e < end; e++ {
							id := divIds[e]
							if sqVal[id] > maxD {
								break
							}
							carryS[id] ^= cx
						}
					}
					carry[x0] = 0
				}
			}

			startX := L
			if startX == 0 {
				startX = 1
			}

			for x := startX; x <= limitM; x++ {
				start, end := divStart[x], divStart[x+1]

				// 1. Accumulate coprime predecessor sum via Mobius XOR over squarefree divisors
				cSum := carryF
				sum := F
				readLim := x - 1
				if halfLimit < readLim {
					readLim = halfLimit
				}
				for e := start; e < end; e++ {
					id := divIds[e]
					if sqVal[id] > readLim {
						break
					}
					cSum ^= carryS[id]
					sd := &S[id]
					for k := 0; k < WORDS; k += 8 {
						sum[k] ^= sd[k]
						sum[k+1] ^= sd[k+1]
						sum[k+2] ^= sd[k+2]
						sum[k+3] ^= sd[k+3]
						sum[k+4] ^= sd[k+4]
						sum[k+5] ^= sd[k+5]
						sum[k+6] ^= sd[k+6]
						sum[k+7] ^= sd[k+7]
					}
				}

				// 2. Multiply by z (1-bit left shift) + carry-in bit (+ z^1 in chunk 0)
				var P [WORDS]uint64
				P[0] = (sum[0] << 1) | uint64(cSum)
				if L == 0 {
					P[0] ^= 2
				}
				for k := 1; k < WORDS; k++ {
					P[k] = (sum[k] << 1) | (sum[k-1] >> 63)
				}

				// 3. Update prefix XOR F and all future-needed S[id] tables
				cx := carry[x]
				carryF ^= cx
				for k := 0; k < WORDS; k += 8 {
					F[k] ^= P[k]
					F[k+1] ^= P[k+1]
					F[k+2] ^= P[k+2]
					F[k+3] ^= P[k+3]
					F[k+4] ^= P[k+4]
					F[k+5] ^= P[k+5]
					F[k+6] ^= P[k+6]
					F[k+7] ^= P[k+7]
				}

				maxD := limitM - x
				for e := start; e < end; e++ {
					id := divIds[e]
					if sqVal[id] > maxD {
						break
					}
					carryS[id] ^= cx
					sd := &S[id]
					for k := 0; k < WORDS; k += 8 {
						sd[k] ^= P[k]
						sd[k+1] ^= P[k+1]
						sd[k+2] ^= P[k+2]
						sd[k+3] ^= P[k+3]
						sd[k+4] ^= P[k+4]
						sd[k+5] ^= P[k+5]
						sd[k+6] ^= P[k+6]
						sd[k+7] ^= P[k+7]
					}
				}

				// Save top bit of P_x as carry-in for next degree chunk
				carry[x] = uint8(P[WORDS-1] >> 63)

				// 4. Answer offline queries ending at m = x in this degree window
				for qi := qHead[x]; qi != -1; qi = qNext[qi] {
					qn := qN[qi]
					if qn >= L && qn < R {
						bit := qn - L
						ans[qi] = '0' + byte((F[bit>>6]>>(bit&63))&1)
					}
				}
			}
		}
	}

	outPos := 0
	for i := int32(0); i < t; i++ {
		outBuf[outPos] = ans[i]
		outBuf[outPos+1] = '\n'
		outPos += 2
	}
	os.Stdout.Write(outBuf[:outPos])
}
