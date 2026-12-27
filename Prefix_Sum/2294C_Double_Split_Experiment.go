/*
	{
	    "problem_name": "Double Split Experiment",
	    "category": "Prefix Sum / Math / Hashing",
	    "time_complexity": "O(N) -> Single-pass prefix sum construction and divisor-filtered sweep with O(1) versioned hash table resets.",
	    "space_complexity": "O(N) -> Zero-allocation static int32 prefix array (~800 KB) and 16384-slot open-addressing hash table (~192 KB) with 64 KB raw I/O buffers.",
	    "formula_used": "P_i * (S - P_j) = P_j - P_i rearranges to (P_i + 1) * (T - P_j) = T where T = S + 1. If T == 0: count pairs (i < j) with P_i == -1 or P_j == 0; else count divisor pairs via static hash table."
	}
*/
package main

import (
	"os"
	"runtime/debug"
	"strconv"
)

const (
	maxN   = 200005
	htSize = 1 << 14
	htMask = htSize - 1
)

var (
	pref  [maxN]int32
	htKey [htSize]int32
	htVal [htSize]int32
	htVer [htSize]int32

	inBuf  [1 << 16]byte
	inPos  int
	inLen  int
	outBuf [1 << 16]byte
)

func readInt() int32 {
	for {
		if inPos >= inLen {
			var err error
			inLen, err = os.Stdin.Read(inBuf[:])
			inPos = 0
			if err != nil && inLen == 0 {
				return 0
			}
		}
		b := inBuf[inPos]
		if (b >= '0' && b <= '9') || b == '-' {
			break
		}
		inPos++
	}
	neg := false
	if inBuf[inPos] == '-' {
		neg = true
		inPos++
	}
	var res int32
	for {
		if inPos >= inLen {
			var err error
			inLen, err = os.Stdin.Read(inBuf[:])
			inPos = 0
			if err != nil && inLen == 0 {
				if neg {
					return -res
				}
				return res
			}
		}
		b := inBuf[inPos]
		if b < '0' || b > '9' {
			if neg {
				return -res
			}
			return res
		}
		res = res*10 + int32(b-'0')
		inPos++
	}
}

func main() {
	debug.SetGCPercent(-1)
	out := outBuf[:0]

	var curVer int32
	t := readInt()
	for ; t > 0; t-- {
		n := readInt()

		var sum int32
		for i := int32(1); i < n; i++ {
			sum += readInt()
			pref[i] = sum
		}
		sum += readInt()

		targetSum := sum + 1
		var ans int64

		if targetSum == 0 {
			var cntNegOne int32
			for j := int32(2); j < n; j++ {
				if pref[j-1] == -1 {
					cntNegOne++
				}
				if pref[j] == 0 {
					ans += int64(j - 1)
				} else {
					ans += int64(cntNegOne)
				}
			}
		} else {
			curVer++
			absT := targetSum
			if absT < 0 {
				absT = -absT
			}

			for j := int32(2); j < n; j++ {
				x := pref[j-1] + 1
				if x != 0 && x >= -absT && x <= absT && targetSum%x == 0 {
					h := uint32(x)
					h = (h ^ (h >> 16)) * 0x7feb352d
					idx := (h ^ (h >> 15)) & htMask
					for {
						if htVer[idx] != curVer {
							htVer[idx] = curVer
							htKey[idx] = x
							htVal[idx] = 1
							break
						}
						if htKey[idx] == x {
							htVal[idx]++
							break
						}
						idx = (idx + 1) & htMask
					}
				}

				y := targetSum - pref[j]
				if y != 0 && y >= -absT && y <= absT && targetSum%y == 0 {
					need := targetSum / y
					h := uint32(need)
					h = (h ^ (h >> 16)) * 0x7feb352d
					idx := (h ^ (h >> 15)) & htMask
					for htVer[idx] == curVer {
						if htKey[idx] == need {
							ans += int64(htVal[idx])
							break
						}
						idx = (idx + 1) & htMask
					}
				}
			}
		}

		out = strconv.AppendInt(out, ans, 10)
		out = append(out, '\n')
		if len(out) > len(outBuf)-32 {
			os.Stdout.Write(out)
			out = outBuf[:0]
		}
	}

	if len(out) > 0 {
		os.Stdout.Write(out)
	}
}
