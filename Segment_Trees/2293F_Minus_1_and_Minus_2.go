/*
	{
	    "problem_name": "Minus 1 and Minus 2",
	    "category": "Segment Trees / Data Structures / Math",
	    "time_complexity": "O((N + Q) * (B + log(N/B))) -> 16-element L1-blocked iterative segment tree (2*M layout) with O(1) monoid composition.",
	    "space_complexity": "O(N) -> ~3 MB total heap: residue-collapsed 48-byte nodes + 1-byte packed metadata (1.8 MB L3-resident tree) and 1.2 MB int32 array.",
	    "formula_used": "Since L_i and -r_i both share residue -S_i (mod 3), the 3 floor values m[0..2] collapse to a single scalar lower bound b via m[s] = b + ((-s - sum3 - b) mod 3), shrinking each parity chain from 40 B to 24 B."
	}
*/
package main

import (
	"os"
	"runtime/debug"
)

const (
	posInf int64 = 1e17
	negInf int64 = -1e17
	modOff int64 = 3e17

	blockShift = 4
	blockSize  = 1 << blockShift
	blockMask  = blockSize - 1
)

type node struct {
	ed, eu, eb int64
	od, ou, ob int64
}

var (
	negMod3 = [7]uint8{0, 2, 1, 0, 2, 1, 0}
	mod3Tbl = [6]int64{0, 1, 2, 0, 1, 2}
	rot6    [3][64]uint8

	inBuf  [1 << 16]byte
	inPos  int
	inLen  int
	outBuf [1 << 16]byte
)

func readInt() int {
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
	res := 0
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
		res = res*10 + int(b-'0')
		inPos++
	}
}

func buildBlock(arr []int32, n int, bIdx int, dst *node) uint8 {
	start := bIdx << blockShift
	end := start + blockSize
	if end > n {
		end = n
	}

	var ed, od int64
	eu, ou := posInf, posInf
	eb, ob := negInf, negInf
	var sum3 uint8
	var ok uint8 = 0x3F

	i := start
	for ; i+1 < end; i += 2 {
		v0 := int64(arr[i])
		hv0 := (v0 >> 1) + ((v0 & 1) << 1)
		ed += hv0
		eb += hv0
		if eb < 0 {
			eb = 0
		}
		if ob+2 > v0 {
			if ob > v0 {
				ok &^= 0x38
			} else {
				b3 := uint8(uint64(ob+modOff) % 3)
				if ob == v0 {
					ok &^= (7 ^ (1 << negMod3[sum3+b3])) << 3
				} else {
					ok &^= 1 << (negMod3[sum3+b3+2] + 3)
				}
			}
		}
		if cand := v0 - od; cand < ou {
			ou = cand
		}
		od -= v0
		ob -= v0
		sum3 += uint8(v0 % 3)
		if sum3 >= 3 {
			sum3 -= 3
		}

		v1 := int64(arr[i+1])
		hv1 := (v1 >> 1) + ((v1 & 1) << 1)
		if eb+2 > v1 {
			if eb > v1 {
				ok &^= 7
			} else {
				b3 := uint8(uint64(eb+modOff) % 3)
				if eb == v1 {
					ok &^= 7 ^ (1 << negMod3[sum3+b3])
				} else {
					ok &^= 1 << negMod3[sum3+b3+2]
				}
			}
		}
		if cand := v1 - ed; cand < eu {
			eu = cand
		}
		ed -= v1
		eb -= v1
		od += hv1
		ob += hv1
		if ob < 0 {
			ob = 0
		}
		sum3 += uint8(v1 % 3)
		if sum3 >= 3 {
			sum3 -= 3
		}
	}

	if i < end {
		v0 := int64(arr[i])
		hv0 := (v0 >> 1) + ((v0 & 1) << 1)
		ed += hv0
		eb += hv0
		if eb < 0 {
			eb = 0
		}
		if ob+2 > v0 {
			if ob > v0 {
				ok &^= 0x38
			} else {
				b3 := uint8(uint64(ob+modOff) % 3)
				if ob == v0 {
					ok &^= (7 ^ (1 << negMod3[sum3+b3])) << 3
				} else {
					ok &^= 1 << (negMod3[sum3+b3+2] + 3)
				}
			}
		}
		if cand := v0 - od; cand < ou {
			ou = cand
		}
		od -= v0
		ob -= v0
		sum3 += uint8(v0 % 3)
		if sum3 >= 3 {
			sum3 -= 3
		}
	}

	dst.ed, dst.eu, dst.eb = ed, eu, eb
	dst.od, dst.ou, dst.ob = od, ou, ob
	return (sum3 << 6) | ok
}

func merge(dst, l, r *node, lm, rm uint8) uint8 {
	lSum := lm >> 6
	dSum := lSum + (rm >> 6)
	if dSum >= 3 {
		dSum -= 3
	}
	ok := (lm & 0x3F) & rot6[lSum][rm&0x3F]

	ld, rd, ru, lb := l.ed, r.ed, r.eu, l.eb
	dst.ed = ld + rd
	u := ru - ld
	if l.eu < u {
		u = l.eu
	}
	dst.eu = u
	if lb+2 > ru {
		if lb > ru {
			ok &^= 7
		} else {
			b3 := uint8(uint64(lb+modOff) % 3)
			if lb == ru {
				ok &^= 7 ^ (1 << negMod3[lSum+b3])
			} else {
				ok &^= 1 << negMod3[lSum+b3+2]
			}
		}
	}
	b := lb + rd
	if r.eb > b {
		b = r.eb
	}
	dst.eb = b

	ld, rd, ru, lb = l.od, r.od, r.ou, l.ob
	dst.od = ld + rd
	u = ru - ld
	if l.ou < u {
		u = l.ou
	}
	dst.ou = u
	if lb+2 > ru {
		if lb > ru {
			ok &^= 0x38
		} else {
			b3 := uint8(uint64(lb+modOff) % 3)
			if lb == ru {
				ok &^= (7 ^ (1 << negMod3[lSum+b3])) << 3
			} else {
				ok &^= 1 << (negMod3[lSum+b3+2] + 3)
			}
		}
	}
	b = lb + rd
	if r.ob > b {
		b = r.ob
	}
	dst.ob = b

	return (dSum << 6) | ok
}

func applyRange(arr []int32, start, end int, xE, xO int64, s uint8) (int64, int64, uint8, bool) {
	for i := start; i < end; i++ {
		v := int64(arr[i])
		hv := (v >> 1) + ((v & 1) << 1)
		s += uint8(v % 3)
		if s >= 3 {
			s -= 3
		}
		fS := int64(negMod3[s])
		if i&1 == 0 {
			if xO > v {
				return 0, 0, 0, false
			}
			xO -= v
			xE += hv
			if fS > xE {
				xE = fS
			}
		} else {
			if xE > v {
				return 0, 0, 0, false
			}
			xE -= v
			xO += hv
			if fS > xO {
				xO = fS
			}
		}
	}
	return xE, xO, s, true
}

func applyNode(nd *node, m uint8, xE, xO int64, s uint8) (int64, int64, uint8, bool) {
	if ((m>>s)&1) == 0 || ((m>>(s+3))&1) == 0 || xE > nd.eu || xO > nd.ou {
		return 0, 0, 0, false
	}
	s += m >> 6
	if s >= 3 {
		s -= 3
	}
	r := negMod3[s]

	xE += nd.ed
	if nd.eb+2 > xE {
		eb3 := uint8(uint64(nd.eb+modOff) % 3)
		if me := nd.eb + mod3Tbl[r+3-eb3]; me > xE {
			xE = me
		}
	}

	xO += nd.od
	if nd.ob+2 > xO {
		ob3 := uint8(uint64(nd.ob+modOff) % 3)
		if mo := nd.ob + mod3Tbl[r+3-ob3]; mo > xO {
			xO = mo
		}
	}

	return xE, xO, s, true
}

func main() {
	debug.SetGCPercent(-1)
	out := outBuf[:0]

	for s := uint8(0); s < 3; s++ {
		for m := uint8(0); m < 64; m++ {
			var res uint8
			for k := uint8(0); k < 3; k++ {
				nk := (k + s) % 3
				if (m>>nk)&1 != 0 {
					res |= 1 << k
				}
				if (m>>(nk+3))&1 != 0 {
					res |= 1 << (k + 3)
				}
			}
			rot6[s][m] = res
		}
	}

	n := readInt()
	q := readInt()

	arr := make([]int32, n)
	for i := 0; i < n; i++ {
		arr[i] = int32(readInt())
	}

	numBlocks := (n + blockMask) >> blockShift
	tree := make([]node, 2*numBlocks)
	meta := make([]uint8, 2*numBlocks)

	for b := 0; b < numBlocks; b++ {
		meta[numBlocks+b] = buildBlock(arr, n, b, &tree[numBlocks+b])
	}
	for i := numBlocks - 1; i >= 1; i-- {
		meta[i] = merge(&tree[i], &tree[i<<1], &tree[i<<1|1], meta[i<<1], meta[i<<1|1])
	}

	var rightNodes [20]int

	for ; q > 0; q-- {
		tp := readInt()
		if tp == 1 {
			idx := readInt() - 1
			arr[idx] = int32(readInt())
			b := idx >> blockShift
			p := numBlocks + b
			meta[p] = buildBlock(arr, n, b, &tree[p])
			for p >>= 1; p >= 1; p >>= 1 {
				meta[p] = merge(&tree[p], &tree[p<<1], &tree[p<<1|1], meta[p<<1], meta[p<<1|1])
			}
		} else {
			l0 := readInt() - 1
			r0 := readInt() - 1

			var valid bool
			if l0 == r0 {
				valid = arr[l0] == 0
			} else {
				var xE, xO int64
				var s uint8
				ok := true

				bL := l0 >> blockShift
				bR := r0 >> blockShift

				if bL == bR {
					xE, xO, s, ok = applyRange(arr, l0, r0, 0, 0, 0)
				} else {
					if l0&blockMask != 0 {
						xE, xO, s, ok = applyRange(arr, l0, (bL+1)<<blockShift, 0, 0, 0)
						bL++
					}
					if ok && bL < bR {
						rn := 0
						for L, R := numBlocks+bL, numBlocks+bR; L < R; L, R = L>>1, R>>1 {
							if L&1 == 1 {
								xE, xO, s, ok = applyNode(&tree[L], meta[L], xE, xO, s)
								if !ok {
									break
								}
								L++
							}
							if R&1 == 1 {
								R--
								rightNodes[rn] = R
								rn++
							}
						}
						if ok {
							for i := rn - 1; i >= 0; i-- {
								idx := rightNodes[i]
								xE, xO, s, ok = applyNode(&tree[idx], meta[idx], xE, xO, s)
								if !ok {
									break
								}
							}
						}
					}
					if ok {
						xE, xO, s, ok = applyRange(arr, bR<<blockShift, r0, xE, xO, s)
					}
				}

				if ok {
					ar := int64(arr[r0])
					if (int64(s)+ar)%3 == 0 {
						var lVal, rTilde int64
						if r0&1 == 1 {
							lVal, rTilde = xE, xO
						} else {
							lVal, rTilde = xO, xE
						}
						valid = lVal <= ar && (rTilde<<1)+ar <= 0
					}
				}
			}

			if valid {
				out = append(out, 'Y', 'E', 'S', '\n')
			} else {
				out = append(out, 'N', 'O', '\n')
			}
			if len(out) > len(outBuf)-8 {
				os.Stdout.Write(out)
				out = outBuf[:0]
			}
		}
	}

	if len(out) > 0 {
		os.Stdout.Write(out)
	}
}
