/*
	{
	    "problem_name": "Mooclear Reactor 3",
	    "category": "Graphs / DSU / Data Structures",
	    "time_complexity": "O((N + M) + Q * (B + M/(64*B))) -> Heavy-Light (B=96) with lazy bitsets, partitioned Light-only CSR, and symmetric Heavy checks.",
	    "space_complexity": "O(N + M) -> Reused flat int32 CSR/DSU arrays and bounded lazy bitset pools (~15 MB peak, zero GC pointer scans).",
	    "formula_used": "Partition Light CSR into [Heavy | Light] neighbors; allocate adjHeavy bitset only for sz >= max(16, W/2) with hDegSum > 0, and inHeavy only for hSz > W."
	}
*/
package main

import (
	"bufio"
	"os"
	"strconv"
	"time"
)

const heavyThresh = 96

func readInt(in *bufio.Reader) int {
	var res int
	for {
		c, err := in.ReadByte()
		if err != nil {
			return 0
		}
		if c > 32 {
			res = int(c - '0')
			break
		}
	}
	for {
		c, err := in.ReadByte()
		if err != nil || c <= 32 {
			break
		}
		res = res*10 + int(c-'0')
	}
	return res
}

func grow32(s []int32, n int) []int32 {
	if cap(s) < n {
		return make([]int32, n)
	}
	return s[:n]
}

func grow64(s []uint64, n int) []uint64 {
	if cap(s) < n {
		return make([]uint64, n)
	}
	return s[:n]
}

type bitsetPool struct {
	w    int
	data []uint64
	free []int32
}

func (p *bitsetPool) reset(w int) {
	p.w = w
	p.data = p.data[:0]
	p.free = p.free[:0]
}

func (p *bitsetPool) alloc() int32 {
	if n := len(p.free); n > 0 {
		id := p.free[n-1]
		p.free = p.free[:n-1]
		off := int(id) * p.w
		clear(p.data[off : off+p.w])
		return id
	}
	off := len(p.data)
	need := off + p.w
	if cap(p.data) >= need {
		p.data = p.data[:need]
		clear(p.data[off:need])
	} else {
		newCap := cap(p.data) * 2
		if newCap < need {
			newCap = need
		}
		nd := make([]uint64, need, newCap)
		copy(nd, p.data)
		p.data = nd
	}
	return int32(off / p.w)
}

func (p *bitsetPool) freeID(id int32) {
	p.free = append(p.free, id)
}

func (p *bitsetPool) words(id int32) []uint64 {
	off := int(id) * p.w
	return p.data[off : off+p.w]
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<16)
	out := bufio.NewWriterSize(os.Stdout, 1<<16)
	defer out.Flush()

	seed := uint64(time.Now().UnixNano()) | 1
	var numBuf [16]byte

	var (
		ex, ey                            []int32
		deg, hid, hDeg                    []int32
		adjStart, adjTo                   []int32
		comp, sz, lDegSum, hDegSum, vNext []int32
		iHead, iTail                      []int32
		lHead, lTail, lSz                 []int32
		hHead, hTail, hSz                 []int32
		adjID, inID                       []int32
		edgeKeys, heavyAdjStatic          []uint64
		edgeMask                          uint64
		adjPool, inPool                   bitsetPool
		W                                 int
	)

	hasEdge := func(u, v int32) bool {
		if u > v {
			u, v = v, u
		}
		k := (uint64(u) << 20) | uint64(v)
		h := (k ^ seed) * 0x9e3779b97f4a7c15
		idx := (h ^ (h >> 32)) & edgeMask
		for {
			cur := edgeKeys[idx]
			if cur == 0 {
				return false
			}
			if cur == k {
				return true
			}
			idx = (idx + 1) & edgeMask
		}
	}

	addCompToAdjBS := func(src, dstRoot int32) {
		dst := adjPool.words(adjID[dstRoot])
		for x := hHead[src]; x != 0; x = vNext[x] {
			hx := int(hid[x])
			srcW := heavyAdjStatic[hx*W : (hx+1)*W]
			for k := 0; k < W; k++ {
				dst[k] |= srcW[k]
			}
		}
		for x := lHead[src]; x != 0; x = vNext[x] {
			l := adjStart[x]
			r := l + hDeg[x]
			for idx := l; idx < r; idx++ {
				hv := hid[adjTo[idx]]
				dst[hv>>6] |= 1 << (hv & 63)
			}
		}
	}

	addCompToInBS := func(src, dstRoot int32) {
		dst := inPool.words(inID[dstRoot])
		for x := hHead[src]; x != 0; x = vNext[x] {
			hx := hid[x]
			dst[hx>>6] |= 1 << (hx & 63)
		}
	}

	resetIso := func(start int32) {
		for cur := start; cur != 0; {
			nxt := vNext[cur]
			comp[cur] = cur
			sz[cur] = 1
			lDegSum[cur] = 0
			hDegSum[cur] = 0
			vNext[cur] = 0
			iHead[cur], iTail[cur] = cur, cur
			lHead[cur], lTail[cur], lSz[cur] = 0, 0, 0
			hHead[cur], hTail[cur], hSz[cur] = 0, 0, 0
			cur = nxt
		}
	}

	resetLight := func(start int32) {
		for cur := start; cur != 0; {
			nxt := vNext[cur]
			comp[cur] = cur
			sz[cur] = 1
			lDegSum[cur] = deg[cur] - hDeg[cur]
			hDegSum[cur] = hDeg[cur]
			vNext[cur] = 0
			lHead[cur], lTail[cur], lSz[cur] = cur, cur, 1
			iHead[cur], iTail[cur] = 0, 0
			hHead[cur], hTail[cur], hSz[cur] = 0, 0, 0
			cur = nxt
		}
	}

	resetHeavy := func(start int32) {
		for cur := start; cur != 0; {
			nxt := vNext[cur]
			comp[cur] = cur
			sz[cur] = 1
			lDegSum[cur] = 0
			hDegSum[cur] = hDeg[cur]
			vNext[cur] = 0
			hHead[cur], hTail[cur], hSz[cur] = cur, cur, 1
			iHead[cur], iTail[cur] = 0, 0
			lHead[cur], lTail[cur], lSz[cur] = 0, 0, 0
			cur = nxt
		}
	}

	t := readInt(in)
	for ; t > 0; t-- {
		n := readInt(in)
		m := readInt(in)
		q := readInt(in)

		ex = grow32(ex, m)
		ey = grow32(ey, m)
		deg = grow32(deg, n+1)
		clear(deg)

		if m > 0 {
			htSz := 8
			for htSz < m*2 {
				htSz <<= 1
			}
			edgeKeys = grow64(edgeKeys, htSz)
			clear(edgeKeys)
			edgeMask = uint64(htSz - 1)
		}

		for i := 0; i < m; i++ {
			u := int32(readInt(in))
			v := int32(readInt(in))
			ex[i], ey[i] = u, v
			deg[u]++
			deg[v]++

			a, b := u, v
			if a > b {
				a, b = b, a
			}
			k := (uint64(a) << 20) | uint64(b)
			h := (k ^ seed) * 0x9e3779b97f4a7c15
			idx := (h ^ (h >> 32)) & edgeMask
			for edgeKeys[idx] != 0 {
				idx = (idx + 1) & edgeMask
			}
			edgeKeys[idx] = k
		}

		hid = grow32(hid, n+1)
		H := 0
		for i := 1; i <= n; i++ {
			if deg[i] > heavyThresh {
				hid[i] = int32(H)
				H++
			} else {
				hid[i] = -1
			}
		}
		W = (H + 63) / 64
		bigThresh := int32(max(16, W/2))
		inThresh := int32(W)

		hDeg = grow32(hDeg, n+1)
		clear(hDeg)
		if W > 0 {
			for i := 0; i < m; i++ {
				u, v := ex[i], ey[i]
				if hid[v] != -1 {
					hDeg[u]++
				}
				if hid[u] != -1 {
					hDeg[v]++
				}
			}
		}

		// Partitioned Light-only CSR: [Heavy neighbors | Light neighbors]
		adjStart = grow32(adjStart, n+2)
		adjStart[0], adjStart[1] = 0, 0
		for i := 1; i <= n; i++ {
			if hid[i] == -1 {
				adjStart[i+1] = adjStart[i] + deg[i]
			} else {
				adjStart[i+1] = adjStart[i]
			}
		}
		adjTo = grow32(adjTo, int(adjStart[n+1]))

		iHead = grow32(iHead, n+1) // temporary hCur
		lHead = grow32(lHead, n+1) // temporary lCur
		for i := 1; i <= n; i++ {
			iHead[i] = adjStart[i]
			lHead[i] = adjStart[i] + hDeg[i]
		}

		if W > 0 {
			heavyAdjStatic = grow64(heavyAdjStatic, H*W)
			clear(heavyAdjStatic)
			adjPool.reset(W)
			inPool.reset(W)
			adjID = grow32(adjID, n+1)
			inID = grow32(inID, n+1)
		}

		for i := 0; i < m; i++ {
			u, v := ex[i], ey[i]
			hu, hv := hid[u], hid[v]
			if hu == -1 {
				if hv != -1 {
					adjTo[iHead[u]] = v
					iHead[u]++
				} else {
					adjTo[lHead[u]] = v
					lHead[u]++
				}
			}
			if hv == -1 {
				if hu != -1 {
					adjTo[iHead[v]] = u
					iHead[v]++
				} else {
					adjTo[lHead[v]] = u
					lHead[v]++
				}
			}
			if hu != -1 && hv != -1 {
				heavyAdjStatic[int(hu)*W+int(hv>>6)] |= 1 << (hv & 63)
				heavyAdjStatic[int(hv)*W+int(hu>>6)] |= 1 << (hu & 63)
			}
		}

		comp = grow32(comp, n+1)
		sz = grow32(sz, n+1)
		lDegSum = grow32(lDegSum, n+1)
		hDegSum = grow32(hDegSum, n+1)
		vNext = grow32(vNext, n+1)
		iTail = grow32(iTail, n+1)
		lTail = grow32(lTail, n+1)
		lSz = grow32(lSz, n+1)
		hHead = grow32(hHead, n+1)
		hTail = grow32(hTail, n+1)
		hSz = grow32(hSz, n+1)

		for i := int32(1); i <= int32(n); i++ {
			comp[i] = i
			sz[i] = 1
			vNext[i] = 0
			hDegSum[i] = hDeg[i]
			if deg[i] == 0 {
				lDegSum[i] = 0
				iHead[i], iTail[i] = i, i
				lHead[i], lTail[i], lSz[i] = 0, 0, 0
				hHead[i], hTail[i], hSz[i] = 0, 0, 0
			} else if hid[i] != -1 {
				lDegSum[i] = 0
				iHead[i], iTail[i] = 0, 0
				lHead[i], lTail[i], lSz[i] = 0, 0, 0
				hHead[i], hTail[i], hSz[i] = i, i, 1
			} else {
				lDegSum[i] = deg[i] - hDeg[i]
				iHead[i], iTail[i] = 0, 0
				lHead[i], lTail[i], lSz[i] = i, i, 1
				hHead[i], hTail[i], hSz[i] = 0, 0, 0
			}
			if W > 0 {
				adjID[i] = -1
				inID[i] = -1
			}
		}

		numComps := int32(n)
		for ; q > 0; q-- {
			u := int32(readInt(in))
			v := int32(readInt(in))
			ra, rb := comp[u], comp[v]

			if ra != rb {
				if sz[ra] > sz[rb] {
					ra, rb = rb, ra
				}

				reactive := false
				if (lSz[ra] > 0 || hSz[ra] > 0) && (lSz[rb] > 0 || hSz[rb] > 0) {
					if sz[ra] == 1 && sz[rb] == 1 {
						if hid[ra] != -1 && hid[rb] != -1 {
							ha, hb := hid[ra], hid[rb]
							reactive = (heavyAdjStatic[int(ha)*W+int(hb>>6)]>>(hb&63))&1 != 0
						} else {
							reactive = hasEdge(ra, rb)
						}
					} else {
						// Part 1: Heavy(ra) vs Any(rb)
						if hSz[ra] > 0 && hDegSum[rb] > 0 {
							if adjID[rb] != -1 {
								bsB := adjPool.words(adjID[rb])
								if inID[ra] != -1 {
									inA := inPool.words(inID[ra])
									for k := 0; k < W; k++ {
										if inA[k]&bsB[k] != 0 {
											reactive = true
											break
										}
									}
								} else {
									for x := hHead[ra]; x != 0; x = vNext[x] {
										hx := hid[x]
										if (bsB[hx>>6]>>(hx&63))&1 != 0 {
											reactive = true
											break
										}
									}
								}
							} else {
								if hSz[rb] > 0 {
									for x := hHead[ra]; x != 0; x = vNext[x] {
										off := int(hid[x]) * W
										for y := hHead[rb]; y != 0; y = vNext[y] {
											hy := hid[y]
											if (heavyAdjStatic[off+int(hy>>6)]>>(hy&63))&1 != 0 {
												reactive = true
												break
											}
										}
										if reactive {
											break
										}
									}
								}
								if !reactive && lSz[rb] > 0 {
									thresh := hSz[ra] * 4
									for y := lHead[rb]; y != 0; y = vNext[y] {
										hd := hDeg[y]
										if hd == 0 {
											continue
										}
										if hd <= thresh {
											l := adjStart[y]
											for idx := l; idx < l+hd; idx++ {
												if comp[adjTo[idx]] == ra {
													reactive = true
													break
												}
											}
										} else {
											for x := hHead[ra]; x != 0; x = vNext[x] {
												if hasEdge(y, x) {
													reactive = true
													break
												}
											}
										}
										if reactive {
											break
										}
									}
								}
							}
						}

						// Part 2: Heavy(rb) vs Light(ra)
						if !reactive && hSz[rb] > 0 && lSz[ra] > 0 && hDegSum[ra] > 0 {
							if adjID[ra] != -1 {
								bsA := adjPool.words(adjID[ra])
								if inID[rb] != -1 {
									inB := inPool.words(inID[rb])
									for k := 0; k < W; k++ {
										if inB[k]&bsA[k] != 0 {
											reactive = true
											break
										}
									}
								} else {
									for y := hHead[rb]; y != 0; y = vNext[y] {
										hy := hid[y]
										if (bsA[hy>>6]>>(hy&63))&1 != 0 {
											reactive = true
											break
										}
									}
								}
							} else {
								thresh := hSz[rb] * 4
								for x := lHead[ra]; x != 0; x = vNext[x] {
									hd := hDeg[x]
									if hd == 0 {
										continue
									}
									if hd <= thresh {
										l := adjStart[x]
										for idx := l; idx < l+hd; idx++ {
											if comp[adjTo[idx]] == rb {
												reactive = true
												break
											}
										}
									} else {
										for y := hHead[rb]; y != 0; y = vNext[y] {
											if hasEdge(x, y) {
												reactive = true
												break
											}
										}
									}
									if reactive {
										break
									}
								}
							}
						}

						// Part 3: Light(ra) vs Light(rb)
						if !reactive && lDegSum[ra] > 0 && lDegSum[rb] > 0 {
							smallL, otherL := ra, rb
							if lDegSum[rb] < lDegSum[ra] {
								smallL, otherL = rb, ra
							}
							thresh := lSz[otherL] * 4
							for x := lHead[smallL]; x != 0; x = vNext[x] {
								l := adjStart[x] + hDeg[x]
								r := adjStart[x+1]
								dx := r - l
								if dx == 0 {
									continue
								}
								if dx <= thresh {
									for idx := l; idx < r; idx++ {
										if comp[adjTo[idx]] == otherL {
											reactive = true
											break
										}
									}
								} else {
									for y := lHead[otherL]; y != 0; y = vNext[y] {
										if hasEdge(x, y) {
											reactive = true
											break
										}
									}
								}
								if reactive {
									break
								}
							}
						}
					}
				}

				if reactive {
					sza, szb := sz[ra], sz[rb]
					ia, la, ha := iHead[ra], lHead[ra], hHead[ra]
					ib, lb, hb := iHead[rb], lHead[rb], hHead[rb]

					if W > 0 {
						if adjID[ra] != -1 {
							adjPool.freeID(adjID[ra])
							adjID[ra] = -1
						}
						if adjID[rb] != -1 {
							adjPool.freeID(adjID[rb])
							adjID[rb] = -1
						}
						if inID[ra] != -1 {
							inPool.freeID(inID[ra])
							inID[ra] = -1
						}
						if inID[rb] != -1 {
							inPool.freeID(inID[rb])
							inID[rb] = -1
						}
					}

					if sza > 1 {
						resetIso(ia)
						resetLight(la)
						resetHeavy(ha)
					}
					if szb > 1 {
						resetIso(ib)
						resetLight(lb)
						resetHeavy(hb)
					}
					numComps += sza + szb - 2
				} else {
					newSz := sz[ra] + sz[rb]
					newHDeg := hDegSum[ra] + hDegSum[rb]
					newHSz := hSz[ra] + hSz[rb]

					if W > 0 {
						if newSz >= bigThresh && newHDeg > 0 {
							if adjID[rb] != -1 {
								if adjID[ra] != -1 {
									bsA := adjPool.words(adjID[ra])
									bsB := adjPool.words(adjID[rb])
									for k := 0; k < W; k++ {
										bsB[k] |= bsA[k]
									}
									adjPool.freeID(adjID[ra])
									adjID[ra] = -1
								} else if hDegSum[ra] > 0 {
									addCompToAdjBS(ra, rb)
								}
							} else if adjID[ra] != -1 {
								adjID[rb] = adjID[ra]
								adjID[ra] = -1
							} else {
								adjID[rb] = adjPool.alloc()
								if hDegSum[rb] > 0 {
									addCompToAdjBS(rb, rb)
								}
								if hDegSum[ra] > 0 {
									addCompToAdjBS(ra, rb)
								}
							}
						}

						if newHSz > inThresh {
							if inID[rb] != -1 {
								if inID[ra] != -1 {
									inA := inPool.words(inID[ra])
									inB := inPool.words(inID[rb])
									for k := 0; k < W; k++ {
										inB[k] |= inA[k]
									}
									inPool.freeID(inID[ra])
									inID[ra] = -1
								} else if hSz[ra] > 0 {
									addCompToInBS(ra, rb)
								}
							} else if inID[ra] != -1 {
								inID[rb] = inID[ra]
								inID[ra] = -1
								if hSz[rb] > 0 {
									addCompToInBS(rb, rb)
								}
							} else {
								inID[rb] = inPool.alloc()
								if hSz[rb] > 0 {
									addCompToInBS(rb, rb)
								}
								if hSz[ra] > 0 {
									addCompToInBS(ra, rb)
								}
							}
						}
					}

					for cur := iHead[ra]; cur != 0; cur = vNext[cur] {
						comp[cur] = rb
					}
					for cur := lHead[ra]; cur != 0; cur = vNext[cur] {
						comp[cur] = rb
					}
					for cur := hHead[ra]; cur != 0; cur = vNext[cur] {
						comp[cur] = rb
					}

					if iHead[ra] != 0 {
						if iHead[rb] != 0 {
							vNext[iTail[rb]] = iHead[ra]
							iTail[rb] = iTail[ra]
						} else {
							iHead[rb], iTail[rb] = iHead[ra], iTail[ra]
						}
					}
					if lSz[ra] > 0 {
						if lSz[rb] > 0 {
							vNext[lTail[rb]] = lHead[ra]
							lTail[rb] = lTail[ra]
						} else {
							lHead[rb], lTail[rb] = lHead[ra], lTail[ra]
						}
						lSz[rb] += lSz[ra]
					}
					if hSz[ra] > 0 {
						if hSz[rb] > 0 {
							vNext[hTail[rb]] = hHead[ra]
							hTail[rb] = hTail[ra]
						} else {
							hHead[rb], hTail[rb] = hHead[ra], hTail[ra]
						}
						hSz[rb] += hSz[ra]
					}

					sz[rb] = newSz
					lDegSum[rb] += lDegSum[ra]
					hDegSum[rb] = newHDeg
					numComps--
				}
			}

			b := strconv.AppendInt(numBuf[:0], int64(numComps), 10)
			b = append(b, '\n')
			out.Write(b)
		}
	}
}
