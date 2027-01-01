/*
	{
	    "problem_name": "Weight of All Permutations",
	    "category": "Math / Combinatorics / Sorting",
	    "time_complexity": "O(N) -> Linearity-of-expectation reduction with pass-skipping 10-bit LSD radix sort (n > 512) and zero-alloc pdqsort (n <= 512).",
	    "space_complexity": "O(N) -> Zero-allocation static uint32 arrays (~3.6 MB max BSS, lazily faulted) with 64 KB raw I/O buffers.",
	    "formula_used": "weight(b) = n - sum_{k=1}^{n-1} [b_k == b_{k+1}]. By symmetry across all n! permutations, sum of weights = (n - 1)! * (n^2 - sum_v c_v * (c_v - 1)) mod 998244353."
	}
*/
package main

import (
	"os"
	"runtime/debug"
	"slices"
	"strconv"
)

const (
	maxN        = 300005
	mod  uint64 = 998244353
)

var (
	fact [maxN]uint32
	arr  [maxN]uint32
	tmp  [maxN]uint32
	c0   [1024]uint32
	c1   [1024]uint32
	c2   [1024]uint32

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

func main() {
	debug.SetGCPercent(-1)
	out := outBuf[:0]

	fact[0] = 1
	factBuilt := 0

	t := int(readUint32())
	for ; t > 0; t-- {
		n := int(readUint32())
		if n == 1 {
			_ = readUint32()
			out = append(out, '1', '\n')
			if len(out) > len(outBuf)-32 {
				os.Stdout.Write(out)
				out = outBuf[:0]
			}
			continue
		}

		for i := 0; i < n; i++ {
			arr[i] = readUint32()
		}

		src := arr[:n]
		if n <= 512 {
			slices.Sort(src)
		} else {
			clear(c0[:])
			clear(c1[:])
			clear(c2[:])
			for i := 0; i < n; i++ {
				v := src[i]
				c0[v&1023]++
				c1[(v>>10)&1023]++
				c2[(v>>20)&1023]++
			}

			dst := tmp[:n]
			un := uint32(n)

			if c0[src[0]&1023] != un {
				var sum uint32
				for i := 0; i < 1024; i++ {
					c := c0[i]
					c0[i] = sum
					sum += c
				}
				for i := 0; i < n; i++ {
					v := src[i]
					b := v & 1023
					dst[c0[b]] = v
					c0[b]++
				}
				src, dst = dst, src
			}

			if c1[(src[0]>>10)&1023] != un {
				var sum uint32
				for i := 0; i < 1024; i++ {
					c := c1[i]
					c1[i] = sum
					sum += c
				}
				for i := 0; i < n; i++ {
					v := src[i]
					b := (v >> 10) & 1023
					dst[c1[b]] = v
					c1[b]++
				}
				src, dst = dst, src
			}

			if c2[(src[0]>>20)&1023] != un {
				var sum uint32
				for i := 0; i < 1024; i++ {
					c := c2[i]
					c2[i] = sum
					sum += c
				}
				for i := 0; i < n; i++ {
					v := src[i]
					b := (v >> 20) & 1023
					dst[c2[b]] = v
					c2[b]++
				}
				src, dst = dst, src
			}
		}

		var eqPairs uint64
		prev := src[0]
		var run uint64 = 1
		for i := 1; i < n; i++ {
			if src[i] == prev {
				run++
			} else {
				eqPairs += run * (run - 1)
				prev = src[i]
				run = 1
			}
		}
		eqPairs += run * (run - 1)

		if n-1 > factBuilt {
			f := uint64(fact[factBuilt])
			for i := factBuilt + 1; i < n; i++ {
				f = (f * uint64(i)) % mod
				fact[i] = uint32(f)
			}
			factBuilt = n - 1
		}

		un64 := uint64(n)
		rem := un64*un64 - eqPairs
		ans := (rem % mod) * uint64(fact[n-1]) % mod

		out = strconv.AppendUint(out, ans, 10)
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
