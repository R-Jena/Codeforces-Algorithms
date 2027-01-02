/*
	{
	    "problem_name": "Suitable Pairs",
	    "category": "Two Pointers / Hashing",
	    "time_complexity": "O(N) -> Single-pass streaming scan tracking the distinct-subarray left boundary and last two positions via randomized open-addressing hashing.",
	    "space_complexity": "O(N) -> Zero-allocation static 4 MB BSS hash table (dynamically masked to O(n) per test case) with 64 KB raw I/O buffers.",
	    "formula_used": "Subarray (i, j) has pairwise distinct elements iff i >= M[j-1] = max_{k < j} prev[k]. Since (i, j) can contain at most one copy of a_j, only i in {last1[a_j], last2[a_j]} can qualify; count those >= max(1, M[j-1])."
	}
*/
package main

import (
	"math/bits"
	"os"
	"runtime/debug"
	"strconv"
	"time"
)

const (
	maxBits = 18
	maxCap  = 1 << maxBits
)

type slot struct {
	key   uint32
	last1 int32
	last2 int32
	ver   int32
}

var (
	ht [maxCap]slot

	inBuf  [1 << 16]byte
	inPos  int
	inLen  int
	outBuf [1 << 16]byte
)

func readUint32() uint32 {
	for {
		if inPos >= inLen {
			var err error
			inLen, err = os.Stdin.Read(inBuf[:])
			inPos = 0
			if err != nil && inLen == 0 {
				return 0
			}
		}
		if b := inBuf[inPos]; b >= '0' && b <= '9' {
			break
		}
		inPos++
	}
	var res uint32
	for {
		if inPos >= inLen {
			var err error
			inLen, err = os.Stdin.Read(inBuf[:])
			inPos = 0
			if err != nil && inLen == 0 {
				return res
			}
		}
		b := inBuf[inPos]
		if b < '0' || b > '9' {
			return res
		}
		res = res*10 + uint32(b-'0')
		inPos++
	}
}

func splitmix64(x *uint64) uint64 {
	*x += 0x9e3779b97f4a7c15
	z := *x
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

func main() {
	debug.SetGCPercent(-1)
	out := outBuf[:0]

	seed := uint64(time.Now().UnixNano()) ^ (uint64(os.Getpid()) << 32)
	saltXor := splitmix64(&seed)
	saltMul := splitmix64(&seed) | 1

	var curVer int32
	t := int(readUint32())
	for ; t > 0; t-- {
		n := int32(readUint32())

		k := uint(bits.Len(uint(n) << 1))
		if k > maxBits {
			k = maxBits
		}
		shift := 64 - k
		mask := uint32(1)<<k - 1

		curVer++
		maxPrev := int32(1)
		var ans int32

		for j := int32(1); j <= n; j++ {
			v := readUint32()
			idx := uint32(((uint64(v) ^ saltXor) * saltMul) >> shift)
			for {
				s := &ht[idx]
				if s.ver != curVer {
					s.ver = curVer
					s.key = v
					s.last1 = j
					s.last2 = 0
					break
				}
				if s.key == v {
					p1 := s.last1
					if p1 >= maxPrev {
						ans++
						if s.last2 >= maxPrev {
							ans++
						}
					}
					if p1 > maxPrev {
						maxPrev = p1
					}
					s.last2 = p1
					s.last1 = j
					break
				}
				idx = (idx + 1) & mask
			}
		}

		out = strconv.AppendInt(out, int64(ans), 10)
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
