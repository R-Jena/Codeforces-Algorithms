/*
	{
	    "problem_name": "Magnetic",
	    "category": "Trees / Shortest Paths / Greedy",
	    "time_complexity": "O(N) -> Static int32 CSR construction with 2 BFS passes when dist(a,b) is even, 3 BFS passes when odd.",
	    "space_complexity": "O(N) -> Zero-allocation static int32 arrays (~7.2 MB BSS) with in-place array reuse and 64 KB raw I/O buffers.",
	    "formula_used": "1-indexed distances (0 = unvisited) for memclr resets. Even dist(a,b): min_{deg(x)!=2} max(dA, dB) - 1. Odd dist(a,b): min over deg(x)==1 of max(dA, dB) - 1 and deg(x)>=3 of min(max(dA + 2*mLA - 1, dB), max(dB + 2*mLB - 1, dA)) - 1."
	}
*/
package main

import (
	"os"
	"runtime/debug"
	"strconv"
)

const maxN = 200005

var (
	head     [maxN]int32
	adj      [2 * maxN]int32
	distA    [maxN]int32
	distB    [maxN]int32
	nearLeaf [maxN]int32
	minLeafA [maxN]int32
	ordA     [maxN]int32
	q        [maxN]int32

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
		if b := inBuf[inPos]; b >= '0' && b <= '9' {
			break
		}
		inPos++
	}
	var res int32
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
		res = res*10 + int32(b-'0')
		inPos++
	}
}

func main() {
	debug.SetGCPercent(-1)
	out := outBuf[:0]

	t := readInt()
	for ; t > 0; t-- {
		n := readInt()
		a := readInt()
		b := readInt()

		clear(head[1 : n+2])
		for i := int32(0); i < n-1; i++ {
			u := readInt()
			v := readInt()
			distA[i] = u
			distB[i] = v
			head[u+1]++
			head[v+1]++
		}

		for i := int32(2); i <= n+1; i++ {
			head[i] += head[i-1]
		}

		copy(q[1:n+1], head[1:n+1])
		for i := int32(0); i < n-1; i++ {
			u := distA[i]
			v := distB[i]
			adj[q[u]] = v
			q[u]++
			adj[q[v]] = u
			q[v]++
		}

		clear(distA[1 : n+1])
		distA[a] = 1
		ordA[0] = a
		tail := int32(1)
		for i := int32(0); i < tail; i++ {
			u := ordA[i]
			d := distA[u] + 1
			end := head[u+1]
			for e := head[u]; e < end; e++ {
				v := adj[e]
				if distA[v] == 0 {
					distA[v] = d
					minLeafA[v] = u
					ordA[tail] = v
					tail++
				}
			}
		}

		ans := int32(1 << 30)
		clear(distB[1 : n+1])

		if distA[b]&1 == 1 {
			distB[b] = 1
			q[0] = b
			if head[b+1]-head[b] != 2 {
				ans = distA[b]
			}
			tail = 1
			for i := int32(0); i < tail; i++ {
				u := q[i]
				d := distB[u] + 1
				end := head[u+1]
				for e := head[u]; e < end; e++ {
					v := adj[e]
					if distB[v] == 0 {
						distB[v] = d
						q[tail] = v
						tail++
						if head[v+1]-head[v] != 2 {
							c := distA[v]
							if d > c {
								c = d
							}
							if c < ans {
								ans = c
							}
						}
					}
				}
			}
		} else {
			clear(nearLeaf[1 : n+1])
			tail = 0
			for i := int32(1); i <= n; i++ {
				if head[i+1]-head[i] == 1 {
					nearLeaf[i] = 1
					q[tail] = i
					tail++
				}
			}
			for i := int32(0); i < tail; i++ {
				u := q[i]
				d := nearLeaf[u] + 1
				end := head[u+1]
				for e := head[u]; e < end; e++ {
					v := adj[e]
					if nearLeaf[v] == 0 {
						nearLeaf[v] = d
						q[tail] = v
						tail++
					}
				}
			}

			minLeafA[a] = nearLeaf[a]
			for i := int32(1); i < n; i++ {
				v := ordA[i]
				x := minLeafA[minLeafA[v]]
				if nl := nearLeaf[v]; nl < x {
					x = nl
				}
				minLeafA[v] = x
			}

			distB[b] = 1
			q[0] = b
			if degB := head[b+1] - head[b]; degB == 1 {
				ans = distA[b]
			} else if degB >= 3 {
				da := distA[b]
				cA := da + 2*minLeafA[b] - 1
				cB := 2 * nearLeaf[b]
				if da > cB {
					cB = da
				}
				if cA < ans {
					ans = cA
				}
				if cB < ans {
					ans = cB
				}
			}
			tail = 1
			for i := int32(0); i < tail; i++ {
				u := q[i]
				d := distB[u] + 1
				mlu := nearLeaf[u]
				end := head[u+1]
				for e := head[u]; e < end; e++ {
					v := adj[e]
					if distB[v] == 0 {
						distB[v] = d
						mlv := nearLeaf[v]
						if mlu < mlv {
							mlv = mlu
							nearLeaf[v] = mlv
						}
						q[tail] = v
						tail++
						if degV := head[v+1] - head[v]; degV == 1 {
							c := distA[v]
							if d > c {
								c = d
							}
							if c < ans {
								ans = c
							}
						} else if degV >= 3 {
							da := distA[v]
							cA := da + 2*minLeafA[v] - 1
							if d > cA {
								cA = d
							}
							cB := d + 2*mlv - 1
							if da > cB {
								cB = da
							}
							if cA < ans {
								ans = cA
							}
							if cB < ans {
								ans = cB
							}
						}
					}
				}
			}
		}

		out = strconv.AppendInt(out, int64(ans-1), 10)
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
