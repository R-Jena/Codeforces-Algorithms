# Algorithmic Repository Index

Automated problem index categorized by algorithmic taxonomy.

## Binary Search

| Problem | Category | Time | Space | Formula/Notes |
|---|---|---|---|---|
| [Reverse Partition](../Binary_Search/2285D_Reverse_Partition.cpp) | Binary Search / Combinatorics / Prefix Sum | O((N + Q) log N) -> Bit-packed 64-bit sorted half-prefixes with lazy factorials and buffered I/O. | O(N) -> In-place half-diff reuse and 8-byte packed keys (~2.8 MB peak), zero heap allocations. | D[k] = sum_{j=1..k}(a[j] - a[n+1-j]) satisfies D[k] = D[n-k]; pack valid \|D[k]\| <= 1e9 into uint64_t ((D[k]+1e9)<<20 \| k) and binary search [l, n/2]. |
| [Lakeside Trail (Easy Version)](../Binary_Search/2290G1_Lakeside_Trail_Easy.cpp) | Binary Search / Math | O(N^2 log(10^9)) -> Global bounding over circular distances inside BS. | O(N) -> Array storage only, zero DP matrix overhead. | req_h[i] = max_{j}(h[j] - dist(i, j) * S) |
| [Lakeside Trail (Hard Version)](../Binary_Search/2290G2_Lakeside_Trail_Hard.cpp) | Binary Search / Dynamic Programming | O(N log(MAX_H)) -> Binary Search with O(N) circular DP propagation. | O(N) -> Flat static arrays, ZERO dynamic allocation. | req[curr] = max(req[curr], req[neighbor] - S) via 2-pass zero-modulo propagation |

## Bit Manipulation

| Problem | Category | Time | Space | Formula/Notes |
|---|---|---|---|---|
| [Big XOR Prblm](../Bit_Manipulation/2283C_Big_XOR_Prblm.go) | Bit Manipulation / Constructive Algorithms | O(N) -> O(log N) bitmask construction + O(N) output. | O(1) -> Zero slice allocations, decisions packed into a single bitmask. | Target bits [1..p+1] = 1 (m >= 2k = 2^(p+2) - 2); greedily toggle 2^j from j = p down to 0 whenever bit (j + 1) of XOR is 0. |
| [Divisibility and XOR](../Bit_Manipulation/2293B_Divisibility_and_XOR.go) | Bit Manipulation / Constructive Algorithms | O(N) per test case | O(1) auxiliary | Exists iff k <= n + 1; output [1, 3, 6, 12, ..., 3 * 2^(n-1)] of length n + 1 with telescoping XOR = 2^n. |
| [Subsegment Inversion](../Bit_Manipulation/2293E_Subsegment_Inversion.cpp) | Bit Manipulation / Hashing / Meet-in-the-Middle | O(N * M) -> Three-regime dispatch: exact parity-pruned LUT for small M, SWAR 64-bit bitset XOR for small N, and 4x-unrolled 64-bit XOR hashing with in-place American Flag Sort and L2-resident probing. | O(N + M) -> <= 4.3 MB peak across all regimes: <= 512 KB LUT (small M), <= 640 KB packed bitsets (small N), or in-place sorted 64-bit hashes with <= 207 KB weights and <= 512 KB versioned probe table. | Map s_i to t_i[k] = s_i[k-1] ^ s_i[k] (s_i[0]=s_i[m+1]=0), reducing single-subsegment inversion to Hamming distance 2. Every t_i has even parity; small M uses sum_{odd u} (S_u^2 - Q_u) / 4, small N uses exact word XOR popcount, and general (N, M) radix-partitions H(t_i) ^ W[p] by top B bits. |
| [Drama](../Bit_Manipulation/2294D_Drama.cpp) | Bit Manipulation / Bitmask DP / Greedy | O(N + B * 2^B) -> Linear frequency counting over [0, 127] with 6-bit SWAR maximal-mask pruning and subset DP per pivot bit. | O(2^B) -> Stack-resident 128-entry frequency table, 64-byte DP array, and 64 KB raw I/O buffers. | b_i = P_i - S_i is non-decreasing, so max positive indices = n - min \|A\| with OR(A) > OR(B). Pivot on highest differing bit p in U: place all M_p = {x : bit p in x} in A, then minimally cover req = (U & ~OR(M_p)) >> (p + 1) from remaining elements. |

## Game Theory

| Problem | Category | Time | Space | Formula/Notes |
|---|---|---|---|---|
| [Hey It's Me Souvlakity](../Game_Theory/2261A_Souvlakity.go) | Game Theory | O(N) | O(1) | Binary string ownership range evaluation; score = lastIndex('1') - firstIndex('1') for count >= 3, with base states for count <= 2 |
| [I Know About a Million Things](../Game_Theory/2261C_I_Know_About_a_Million_Things.go) | Game Theory | O(N) -> Pure byte-level custom parser. Zero reflection overhead. | O(1) -> Absolute bare-metal. Slices bypassed entirely. | Parity state-space reduction; terminal losing states: (evens == 0 && odds == 3) \|\| (evens == 1 && odds == 1) |
| [MEX Game](../Game_Theory/2271B_MEX_Game.cpp) | Game Theory / Math | O(N) -> Single frequency pass. | O(N) -> Frequency array storage. | Find smallest M where count[M] < 2k. Alice wins iff count[M] == 2k - 1. |
| [Marisa Kirisame and the Game (Easy Version)](../Game_Theory/2287E1_Marisa_Kirisame_and_the_Game_Easy.go) | Game Theory / DP / Sortings | O(N * M) worst-case -> Decoupled monotonic threshold DP with active-range shrinking and O(1) top-dominance fast-path. | O(N + M) -> Pre-allocated static int32 arrays (~240 KB), in-place DP updates, zero GC overhead. | g[c][i] = max(f[c-1][i], f[c][i+1]); f[c][i] = min(g[c-1][i], dec(g[c][i], j0)); A wins iff f(A,B)[1]==1, B wins iff g(B,A)[1]==1. |
| [Marisa Kirisame and the Game (Hard Version)](../Game_Theory/2287E2_Marisa_Kirisame_and_the_Game_Hard.go) | Game Theory (primary) / Suffix DP over value-groups / Sparse Table / Sortings | O((N + M) log(N + M)) -> descending sort + O(1)-amortised suffix DP with O(log) sparse-table exit jumps per frame. | O(N + M) -> static int32 slabs (groups, prefix walk, 18-level sparse tables, frame memo), zero GC churn. | Equal top block of size c => 'frame': walk x = sum(own - opp) over value-groups (desc); mover wins on x >= c, loses on x <= -(c+1). At a tied group landing on x == c-1 (mover decides) or x == -c (opponent decides), the decider may cash out into a nested frame of size r in [1, min(p,q)] with the other player moving. |
| [Alice, Bob and Stones](../Game_Theory/2290E_Alice_Bob_Stones.cpp) | Game Theory / Math | O(N) -> Single pass parity calculation. | O(1) -> Zero memory allocation overhead. | Game is fixed-length. Moves parity depends only on piles where i % (k + 1) == 1. |
| [Unexpected Precipitation](../Game_Theory/2292D_Unexpected_Precipitation.go) | Game Theory / DP | O(N) -> Single backward minimax pass per test case. | O(N) -> Single pre-allocated int64 diff array (~1.6 MB), zero heap allocations. | dpS = max(diff[i] + dpS, dpA); dpA = min(-diff[i] + dpA, dpS) with diff[i] = x[i] - y[i] |

## Graphs

| Problem | Category | Time | Space | Formula/Notes |
|---|---|---|---|---|
| [Mooclear Reactor 3](../Graphs/2285F_Mooclear_Reactor_3.go) | Graphs / DSU / Data Structures | O((N + M) + Q * (B + M/(64*B))) -> Heavy-Light (B=96) with lazy bitsets, partitioned Light-only CSR, and symmetric Heavy checks. | O(N + M) -> Reused flat int32 CSR/DSU arrays and bounded lazy bitset pools (~15 MB peak, zero GC pointer scans). | Partition Light CSR into [Heavy \| Light] neighbors; allocate adjHeavy bitset only for sz >= max(16, W/2) with hDegSum > 0, and inHeavy only for hSz > W. |
| [Pink-Black](../Graphs/2292F_Pink_Black.go) | Graphs / DSU / Topological Sort | O(N + M) -> Single-pass DSU + Kahn's in-degree peeling on 2N-state graph. | O(N + M) -> Pre-allocated flat int32 arrays (~4.5 MB), zero GC overhead. | Split vertex v into (v, pink) and (v, black); component has alternating closed walk iff state graph has a cycle (indeg > 0 after peeling). |

## Greedy

| Problem | Category | Time | Space | Formula/Notes |
|---|---|---|---|---|
| [101](../Greedy/2259C_101.cpp) | Greedy / Constructive Algorithms | O(N) -> Single pass from left and right. | O(1) -> In-place modification of array. | Find leftmost possible 1 and rightmost possible 1, make everything between them 0. |
| [Floor of MEX (Easy Version)](../Greedy/2262A1_Floor_of_MEX_Easy.go) | Greedy / Constructive Algorithms | O(N) -> Constructive maximal subset using difference array. | O(N) -> Single difference array allocation. | diff[a_k * k]++, diff[min(n, (a_k+1)*k)]--; Maximal subset bypasses forbidden ranges |
| [K Is Important](../Greedy/2268A_K_Is_Important.go) | Greedy / Math | O(N) -> Pure mathematical reduction of the state space. | O(N) -> Array storage, O(1) auxiliary space. | ops = min(k-1, n-k+1); score = sum(max(pairs)) + sum(middle_removals_if_any) |
| [Prefix](../Greedy/2274B_Prefix.go) | Math / Greedy | O(N) -> State space collapse to tracking min/max prefix sums | O(1) -> Bare-metal constant space | s_new ∈ {a_i, s + a_i, 2s + a_i}; track only min_s and max_s |
| [Reimu Hakurei and the Youkai](../Greedy/2288C_Reimu_Hakurei_and_the_Youkai.cpp) | Greedy / Sorting / Math | O(N log N) -> Single sort + linear bound evaluation. | O(N) -> Flat static array, ZERO dynamic allocation. | h_i = (a_i - 1) / x + 1; ans = max(0, max_{1 <= i <= n-1}(h_i - i)) |
| [Problem from Chebarkul](../Greedy/2289B_Problem_from_Chebarkul.cpp) | Greedy / Sliding Window / Implementation | O(N) -> Single streaming pass. | O(1) -> ZERO array storage, pure register variables. | Window size W = n - k + 1; position i is invariant iff a[i .. i+W-1] are all equal. |
| [Letters Down](../Greedy/2290D_Letters_Down.cpp) | Greedy / Strings | O(N) -> Single pass with interval marking. | O(1) -> 26-element boolean array for the alphabet. | Total unique alphabet adjacent edges required to bridge all differing pairs. |
| [Grapefruit Juice](../Greedy/2292B_Grapefruit_Juice.go) | Greedy / Sortings | O(N log N) -> Generic pdqsort + early-break k-batch scan (O(N) fast-path for k == 1 or k == n). | O(N) -> Static int32 array (~800 KB), zero heap allocations, GC disabled. | Sort a ascending; greedily replace consecutive k-batches with juice while batch_sum < p. |
| [Soft Memories](../Greedy/2292G_Soft_Memories.cpp) | Greedy / Sortings / Math | O(M log M) -> Single sort + O(log M) power-of-two evaluation. | O(M) -> Flat static arrays (~2.4 MB), ZERO heap allocation. | For n = 2^r (r >= 2): (2*a[m] + sum_{j=1}^{r-2} suffix_sum(2^j)) - pref[n/2] - (n - 1)*k |

## Math

| Problem | Category | Time | Space | Formula/Notes |
|---|---|---|---|---|
| [Monocarp and Projects](../Math/2260B_Monocarp_and_Projects.go) | Math | O(min(k, y - x)) | O(1) | (y + i) % (x + i) == (y - x) % (x + i); early termination with remaining * (y - x) when x + i > y - x |
| [GCD Treasury](../Math/2267C_GCD_Treasury.cpp) | Math / Greedy / Number Theory | O(sqrt(X) + N * k) -> Factorize X only, then sweep array for each prime factor. | O(N) -> Array storage only. | max over all prime factors 'p' of x: sum of all a_i where a_i % p == 0 |
| [KiaKio](../Math/2269B_KiaKio.go) | Math | O(N) | O(N) | Sum of digit squares cycle convergence followed by combinatorics sum(c * (c - 1) / 2) over equivalence classes |
| [Robot Odd Moves](../Math/2271A_Robot_Odd_Moves.go) | Math | O(1) -> Pure mathematical parity evaluation. | O(1) -> Bare-metal constant space. | if b > a+1 { -1 } else if a%2 == b%2 { a } else { a+1 } |
| [The Projections of Paco](../Math/2274A_The_Projections_of_Paco.go) | Math | O(N) | O(1) | pos = 2 * a_i - pos; solve for initial p giving final pos = 0 |
| [In Search of Convenience](../Math/2275A_In_Search_of_Convenience.go) | Math | O(1) | O(1) | (x - x0)^2 + (y - y0)^2 = R^2; setting y = y0 simplifies to (x0 + R, y0) |
| [Perfect Sandwiches](../Math/2276A_Perfect_Sandwiches.go) | Math | O(1) -> Pure mathematical derivation, zero loops. | O(1) -> Only primitive variables used. | min(b, a - b) if a > b else -1 |
| [Numbers on the Board](../Math/2283A_Numbers_on_the_Board.go) | Math / Greedy | O(1) per test case -> Closed-form subset-sum root collapse. | O(1) -> Fixed 64KB static I/O buffers, zero heap allocations, GC disabled. | If l > 0 or r < 0: ans = r - l; else (l <= 0 <= r): ans = max(0, \|l + r\| - 1). |
| [Rhythmic String](../Math/2283B_Rhythmic_String.go) | Math / Number Theory | O(N log N + N^2) worst-case -> Compressed uint32 values with 2*val[i] pointer jump and dominated-multiple pruning. | O(N) | Compress sorted array into (val, freq); skip dominated multiples and values > maxVal/2; ans = n - best. |
| [Composite Permutation](../Math/2285A_Composite_Permutation.go) | Math / Constructive Algorithms | O(N) per test case | O(1) | No solution for n <= 3; for n >= 4, swap 1 and 4 in the identity permutation (p[1]=4, p[4]=1, p[i]=i). |
| [Max Substitution](../Math/2285C_Max_Substitution.go) | Math / Combinatorics / Sorting | O(N log N) per test case | O(N) | Sort descending; ans = 1 + sum((a[k-1] - 1)^k) mod (10^9 + 7) over the strictly decreasing prefix where a[k-1] > a[k]. |
| [Cirno and the Math Problem](../Math/2287C_Cirno_and_the_Math_Problem.go) | Math / Number Theory / DP / Bitsets | O((M^2 log M) / 64) -> Cache-blocked 2048-bit windowed Mobius DP over F2[z] with sorted CSR early-exit. | O(M * W / 64) -> ~6 MB static BSS (L3-cache resident squarefree table), zero heap allocations, GC disabled. | P_x(z) = z ^ (z * XOR_{d\|x, d squarefree} S_d(z)) mod 2; propagate single carry bit across 2048-bit degree chunks. |
| [Youmu Konpaku and the Duel](../Math/2288A_Youmu_Konpaku_and_the_Duel.cpp) | Math / Greedy | O(1) per test case -> Closed-form quadratic root inversion. | O(1) -> Pure register arithmetic with 64KB static fread buffer. | max_damage(m) = floor((m + 1) * (m + 2) / 6); find minimal m with (m + 1) * (m + 2) >= 6 * x. |
| [Problem from Dolgoderevenskoye](../Math/2289A_Problem_from_Dolgoderevenskoye.go) | Math / Number Theory / Game Theory | O(1) per test case -> Single bitwise AND check. | O(1) -> Fixed 64KB I/O buffers, zero heap allocations per query. | O == E iff v2(x) == 1 iff (x & 3) == 2; Artem wins iff (x & 3) != 2 |
| [Problem from Malinovka](../Math/2289F_Problem_from_Malinovka.cpp) | Math / Number Theory / Graphs | O(N sqrt(N) * density) -> Bit-packed L3-cache-friendly triangle listing. | O(N log N) -> Compressed uint16_t/uint32_t flat arrays (~19 MB). | x=pq*u^2, y=qr*v^2, z=rp*w^2; p=1 folded on-the-fly, p>=2 via single-fetch tag_w[] |
| [Three Piles](../Math/2290A_Three_Piles.cpp) | Math / Implementation | O(1) -> Direct arithmetic comparison. | O(1) -> Three stack integers, zero allocation. | b - a == 1 && c - b == 1 (given a <= b <= c) |
| [Value Counters](../Math/2290F_Value_Counters.cpp) | Math / Constructive Algorithms | O(N) -> Single mathematical pass to determine unique positions. | O(N) -> Flat arrays for permutation construction. | pos = b[v] + n + 1 - v; Derived from canceling out L_v in pair counts. |
| [Picnic for Two](../Math/2292A_Picnic_for_Two.cpp) | Math / Number Theory | O(log l) per test case -> Three Euclidean GCD calls. | O(1) -> Fixed 64KB static fread buffer, zero heap allocation. | ans = l / lcm(gcd(l, a), gcd(l, b)) |
| [Blush](../Math/2292E_Blush.cpp) | Math / Greedy / Convexity | O(log(max(a, x))) per test case -> At most 30 iterations, no binary search. | O(1) -> Pure register arithmetic with 64KB static fread buffer. | Split R = q*(k+1) + r into m = k+1 balanced blocks; maximize R with (a-1) + R*x >= m*(2^q - 1) + r*2^q |
| [Weight of All Permutations](../Math/2293D_Weight_of_All_Permutations.go) | Math / Combinatorics / Sorting | O(N) -> Linearity-of-expectation reduction with pass-skipping 10-bit LSD radix sort (n > 512) and zero-alloc pdqsort (n <= 512). | O(N) -> Zero-allocation static uint32 arrays (~3.6 MB max BSS, lazily faulted) with 64 KB raw I/O buffers. | weight(b) = n - sum_{k=1}^{n-1} [b_k == b_{k+1}]. By symmetry across all n! permutations, sum of weights = (n - 1)! * (n^2 - sum_v c_v * (c_v - 1)) mod 998244353. |
| [Koshary II](../Math/2294B_Koshary_II.cpp) | Math / Constructive Algorithms | O(1) -> Constant-time closed-form range validation per test case. | O(1) -> Zero dynamic allocations with 64 KB raw I/O buffers. | No adjacent equal steps exist iff max(c_1, c_2, c_3) <= ceil(k/2). Every integer sum in [L, R] is achievable where L = k + floor(k/2) (alternating 1,2) and R = 2k + floor((k+1)/2) (alternating 3,2). |

## Matrices

| Problem | Category | Time | Space | Formula/Notes |
|---|---|---|---|---|
| [Min Matrices](../Matrices/2263B_Min_Matrices.go) | Matrices | O(N^2) | O(1) | Constructive matrix filling: diagonal mins i+1 for i < x where x = 2n - k, row/col mins for >= x, and sequential filler |

## Prefix Sum

| Problem | Category | Time | Space | Formula/Notes |
|---|---|---|---|---|
| [Subarrays](../Prefix_Sum/2276C_Subarrays.go) | Prefix Sum / Math | O(N) -> Single pass with delayed mapping. | O(N) -> Array allocations for prefixes and tracking counts. | prefix_sum[r] % k == prefix_sum[l-1] % k with a sliding delayed map (delay = k) |
| [Problem from Yuzhnouralsk](../Prefix_Sum/2289D_Problem_from_Yuzhnouralsk.cpp) | Prefix Sum / Divide and Conquer / Math | O(N log N) -> Flat-array Merge Sort inversion count. | O(N) -> Two static long long arrays (~3.2 MB), ZERO heap allocation. | Op at i swaps P[i-1] and P[i]. Valid iff all P[k] >= 0; min ops = inversions(P[1..n]). |
| [Double Split Experiment](../Prefix_Sum/2294C_Double_Split_Experiment.go) | Prefix Sum / Math / Hashing | O(N) -> Single-pass prefix sum construction and divisor-filtered sweep with O(1) versioned hash table resets. | O(N) -> Zero-allocation static int32 prefix array (~800 KB) and 16384-slot open-addressing hash table (~192 KB) with 64 KB raw I/O buffers. | P_i * (S - P_j) = P_j - P_i rearranges to (P_i + 1) * (T - P_j) = T where T = S + 1. If T == 0: count pairs (i < j) with P_i == -1 or P_j == 0; else count divisor pairs via static hash table. |

## Segment Trees

| Problem | Category | Time | Space | Formula/Notes |
|---|---|---|---|---|
| [Minus 1 and Minus 2](../Segment_Trees/2293F_Minus_1_and_Minus_2.go) | Segment Trees / Data Structures / Math | O((N + Q) * (B + log(N/B))) -> 16-element L1-blocked iterative segment tree (2*M layout) with O(1) monoid composition. | O(N) -> ~3 MB total heap: residue-collapsed 48-byte nodes + 1-byte packed metadata (1.8 MB L3-resident tree) and 1.2 MB int32 array. | Since L_i and -r_i both share residue -S_i (mod 3), the 3 floor values m[0..2] collapse to a single scalar lower bound b via m[s] = b + ((-s - sum3 - b) mod 3), shrinking each parity chain from 40 B to 24 B. |

## Sorting

| Problem | Category | Time | Space | Formula/Notes |
|---|---|---|---|---|
| [Fashionable Array](../Sorting/2267B_Fashionable_Array.cpp) | Greedy / Sorting | O(N log N) -> Single pass grouping followed by custom sort. | O(N) -> Map and vector storage for elements. | Sort by occurrence rank (ascending), then by value (descending) |
| [Unrequited Love](../Sorting/2275C_Unrequited_Love.go) | Sorting | O(N log N) -> Standard sorting for frequency counting. Simple, clean, and cache-friendly. | O(N) -> Single slice allocation, no map overhead. | Triad mapping v[i] = a[i] + a[i+2] - a[i+4], sorted frequency count sum(c * (c - 1) / 2) minus overlapping distance-2 and distance-4 pairs |
| [2290C](../Sorting/2290C_Books_on_a_Shelf.cpp) | Constructive Algorithms / Greedy / Sorting | O(N log N) -> Single sort + linear 3-bucket partition. | O(N) -> Flat static arrays, ZERO dynamic allocation. | max_visible = sum(min(freq[x], 2)); arrange as [1st_copies_asc, 3rd+_copies, 2nd_copies_desc] |

## Stacks

| Problem | Category | Time | Space | Formula/Notes |
|---|---|---|---|---|
| [Did Not Go to Print](../Stacks/2275B_Did_Not_Go_to_Print.go) | Stacks | O(N) | O(N) | Monotonic stack simulation for document cancellation ('1' push, '2' pop/print, '3' print) |
| [Problem from Ust-Katav](../Stacks/2289C_Problem_from_Ust_Katav.cpp) | Stacks / Math / Monotonic Stack | O(N) -> Single-pass monotonic stack without L/R arrays. | O(N) -> Only two flat int arrays (~1.6 MB), ZERO heap allocation. | a = i - L[i], b = R[i] - i; contribution = (a == 1 \|\| b == 1) ? (a + b - 1) : 2 |

## Strings

| Problem | Category | Time | Space | Formula/Notes |
|---|---|---|---|---|
| [Replace and Compress](../Strings/2276B_Replace_and_Compress.go) | Strings | O(N) -> Single pass string scan. Zero actual compression simulations. | O(N) -> To store the string in memory, optimal for 3*10^5 constraints. | String invariance scan: total unique lengths = 1 + canIncrease (if s[i-1]==s[i]==s[i+1]) + canDecrease (if s[i-1]!=s[i]!=s[i+1]) |
| [Diverse String](../Strings/2285B_Diverse_String.go) | Strings / Greedy / Math | O(N) per test case | O(N) | diversity(s) = 1 + a*(a+1)/2 + b*(b+1)/2 where a = min(n, max(c0, c1) + k) and b = n - a. |
| [Patchouli Knowledge and the String](../Strings/2287D_Patchouli_Knowledge_and_the_String.cpp) | Strings / Binary Search / FFT / Hashing | O(N log^2 N) -> Direct bucket-refinement fast-path + Radix-4 Montgomery DIF/DIT NTT + 1-pass stamped hash table. | O(N) -> Compact static buffers (~5.2 MB), 240-byte per-block NTT twiddles, zero heap allocations. | Refine equivalence buckets up to budget; binary search remaining L in [r_done, n-1] via Montgomery Radix-4 NTT convolution. |
| [Stubborn Pen](../Strings/2290B_Stubborn_Pen.cpp) | Strings / Greedy | O(N) -> Single linear pass over stack buffer. | O(1) -> Fixed 105-byte stack char array, ZERO heap allocation. | switches = (s[0] == 'B') + count(s[i] == s[i - 1]) |
| [Finding Shapes in the Clouds](../Strings/2292C_Finding_Shapes_in_the_Clouds.cpp) | Strings / Greedy / Math | O(N) -> Single streaming pass over raw input buffer. | O(1) -> Zero string storage, fixed 64KB static fread buffer. | Invariant t[k] = s[k] ^ (k & 1) is preserved on remaining elements; clearable iff (n % 2 == 0) and exists i with s[i] == s[i+1]. |
| [Sticky Key](../Strings/2293A_Sticky_Key.go) | Strings | O(N) per test case | O(1) auxiliary | Count maximal contiguous runs of length >= 2 (indices i >= 1 where s[i] == s[i-1] and (i == 1 \|\| s[i-1] != s[i-2])). |
| [Domino String](../Strings/2294A_Domino_String.cpp) | Strings / Greedy | O(N) -> Single-pass streaming scan counting the leading character run per test case. | O(1) -> Zero dynamic allocations with streaming character reads over 64 KB raw I/O buffers. | Let k be the length of the maximal prefix with s[0..k-1] == s[0]. No character in s[0..k-1] can be preceded by a distinct character, while any suffix after index k-1 collapses inductively via s[k-1] != s[k]; minimum length is k. |

## Trees

| Problem | Category | Time | Space | Formula/Notes |
|---|---|---|---|---|
| [The Problem from Silach](../Trees/2289E_The_Problem_from_Silach.cpp) | Trees / Data Structures / Leftist Heap | O(N log N) -> Worst-case O(log N) Leftist Max-Heap merge & pop. | O(N) -> Flat static arrays, ZERO std::set / heap allocation. | x in W(L) survives match u iff x < max(W(R)) + d; eliminated x gets ans[x] = dep[x] - dep[u] |
| [Extra Road](../Trees/2290H_Extra_Road.cpp) | Trees / Greedy | O(N) -> Pure array-based DFS traversing. | O(N) -> Flat static arrays (Forward Star), ZERO dynamic allocation. | K = max(third_max_at_root, max_{x!=1}(second_max_at_x)); ans = n - K |
| [Missed Call](../Trees/2292H_Missed_Call.go) | Trees / DP / Graphs | O(N + M) -> Two linear passes with raw syscall I/O & GC disabled. | O(N + M) -> In-place uint64 bit-packing (nu\|nv overwritten by ans). | data[i] = (nu<<32)\|nv in forward pass; overwritten by nu*rnv + nv*rnu in backward pass |
| [Magnetic](../Trees/2294E_Magnetic.go) | Trees / Shortest Paths / Greedy | O(N) -> Static int32 CSR construction with 2 BFS passes when dist(a,b) is even, 3 BFS passes when odd. | O(N) -> Zero-allocation static int32 arrays (~7.2 MB BSS) with in-place array reuse and 64 KB raw I/O buffers. | 1-indexed distances (0 = unvisited) for memclr resets. Even dist(a,b): min_{deg(x)!=2} max(dA, dB) - 1. Odd dist(a,b): min over deg(x)==1 of max(dA, dB) - 1 and deg(x)>=3 of min(max(dA + 2*mLA - 1, dB), max(dB + 2*mLB - 1, dA)) - 1. |
| [Homecoming](../Trees/2294F_Homecoming.cpp) | Trees / DP / Centroid Decomposition | O(N' * K log N') -> Monochromatic contraction + exact 2-state pruning + leaf fast-path + SIMD-friendly DFS knapsack. | O(N + max_pruned_NK) -> Tightly packed dynamic arenas and compact uint16/uint8 local metadata. | Contract c[u]==c[v] components; prune centroid BFS whenever min(rev_cost[v], branch_cost[v]) > k; shrink DFS budget lim strictly per depth. |

## Two Pointers

| Problem | Category | Time | Space | Formula/Notes |
|---|---|---|---|---|
| [Rumb Needs a Hand](../Two_Pointers/2264A_Rumb_Needs_a_Hand.go) | Two Pointers | O(N) -> Single inward pass using two pointers. | O(N) -> Array storage, O(1) auxiliary space. | Symmetric matching for misplaced elements: p[left] == right && p[right] == left |
| [Turn Into a Palindrome](../Two_Pointers/2267A_Turn_Into_a_Palindrome.cpp) | Two Pointers / Strings | O(N) -> Single inward pass. | O(1) -> In-place character checking. | cost = 1 if one char is c, cost = 2 if neither is c for non-matching pairs |
| [Arithmetic Subarray](../Two_Pointers/2285E_Arithmetic_Subarray.cpp) | Two Pointers / Hashing / Math | O(N * K) -> Per-j L2-cache SoA slope table (load factor <= 0.18) with Lemire divisibility check and zero-slope/bounds pruning. | O(N + active matched triples) -> ~1.05 MB static BSS; replaces both the 20.4 MB nxt matrix and global 2-point line table. | Seed active matched triples (x -> j) into per-j table, match closest right hits (j -> y), maintain sliding window (y - head.pos + 1) - len <= k, ans = min(n, k + best_cnt). |
| [Satori Komeiji and the Metro](../Two_Pointers/2287B_Satori_Komeiji_and_the_Metro.go) | Two Pointers / Prefix Sum / Greedy | O(N) per test case | O(N) | One train stops everywhere; skip contiguous [i+1..j] on the second train to minimize max(M - P[i], P[j], M + P[i] - P[j]) via two pointers. |
| [Suitable Pairs](../Two_Pointers/2293C_Suitable_Pairs.go) | Two Pointers / Hashing | O(N) -> Single-pass streaming scan tracking the distinct-subarray left boundary and last two positions via randomized open-addressing hashing. | O(N) -> Zero-allocation static 4 MB BSS hash table (dynamically masked to O(n) per test case) with 64 KB raw I/O buffers. | Subarray (i, j) has pairwise distinct elements iff i >= M[j-1] = max_{k < j} prev[k]. Since (i, j) can contain at most one copy of a_j, only i in {last1[a_j], last2[a_j]} can qualify; count those >= max(1, M[j-1]). |

