# Codeforces-Algorithms

[हिंदी में पढ़ें](https://github.com/R-Jena/Codeforces-Algorithms/blob/main/README.hi.md)

---
> **An algorithmic infrastructure, independently architected for state-space optimization, advanced data structure engineering, and computational efficiency.**

Engineered entirely from the ground up, this repository serves as a systematic archive of rigorous problem-solving. Every algorithmic module is strictly authored to enforce minimal auxiliary space and optimal asymptotic time complexities, reflecting continuous deployment from the Codeforces platform.

---

## Execution Stack

Solutions are implemented across three runtime environments based on architectural characteristics:

- **`C++`** (C++17) &mdash; Direct memory control, pointer arithmetic, and deterministic execution performance.
- **`Golang`** (Go 1.22) &mdash; Static typing, explicit memory allocation, and custom standard I/O optimization to minimize execution latency.

---

## Architecture & Taxonomy

The repository is maintained autonomously and structured strictly by algorithmic taxonomy. Each isolated module typically contains:
- The raw source code implementation.
- Problem constraints and edge-case definitions.
- Execution metrics (Time & Space complexity, synchronized in real-time).

---

### Automation, Testing & CI/CD (Python)

All competitive programming solutions in this repository are written exclusively in **C++** and **Go**. **Python** appears in the repository language breakdown solely because it powers the internal engineering, verification, and CI/CD infrastructure:

- **`scripts/tester.py`**: Automated compilation and test-case verification runner for C++ and Go solutions.
- **`scripts/benchmarker.py`**: Execution latency and memory-footprint profiling, logging structured outputs to `benchmarks/results.json`.
- **`scripts/indexer.py`**: Parses metadata headers across solution directories to auto-generate `index/index.json` and `index/README.md`.
- **`scripts/cleaner.py`**: Removes build artifacts and temporary binaries from local and CI workspaces.
- **`.github/workflows/ci.yml` & `requirements.txt`**: Orchestrates continuous integration checks using the Python tooling suite on every push and pull request.

---

### Snippets

**Fast I/O: Byte-Level Integer Parsing:**
-   **Formula:** Bypasses standard library reflection via direct buffer byte arithmetic `res = (res * 10) + (char - '0')`.
```go
// Universal byte-level parser for massive I/O operations; O(1) space
func readInt(in *bufio.Reader) int {
    var res, sign int = 0, 1
    var c byte
    for {
        c, _ = in.ReadByte()
        if c > 32 { break }
    }
    if c == '-' {
        sign = -1
        c, _ = in.ReadByte()
    }
    for {
        res = res*10 + int(c-'0')
        c, err := in.ReadByte()
        if err != nil || c <= 32 { break }
    }
    return res * sign
}
```

**Binary Search &mdash; Monotonic Predicate Optimization:**
-   **Formula:** Resolves optimal state boundaries via monotonic condition reduction `low = mid + 1` or `high = mid - 1` over a boolean predicate function.
```cpp
// Universal template for binary search on answer; Time: O(log(MAX_VAL) * O(check))
long long binarySearchTarget(long long low, long long high) {
    long long optimal_ans = high; // Or 'low', depending on whether we minimize or maximize
    
    while (low <= high) {
        // Safe midpoint calculation to prevent integer overflow
        long long mid = low + (high - low) / 2;
        
        // check(mid) validates if 'mid' satisfies the target constraints
        if (check(mid)) {
            optimal_ans = mid;
            high = mid - 1; // Try to find a tighter/smaller valid bound (for minimization)
        } else {
            low = mid + 1;  // Constraints not met, relax the bound (increase magnitude)
        }
    }
    return optimal_ans;
}
```

**Bit Manipulation &mdash; Prefix XOR & Power-of-Two Cascade:**
-   **Formula:** Resolves prefix XOR in `O(1)` via modulo-4 periodicity (`n`, `1`, `n + 1`, `0`) and locks target bits top-down by toggling `2^j` via `x ^= (1 << j) | (1 << (j + 1))`.
```go
// Computes prefix XOR [1..n] in O(1) and locks target bits top-down via power-of-two cascade; Time: O(log N), Space: O(1)
func buildXorCascadeMask(n int) int {
	var x int
	switch n & 3 {
	case 0:
		x = n
	case 1:
		x = 1
	case 2:
		x = n + 1
	default:
		x = 0
	}

	p := bits.Len(uint(n)) - 1
	mask := 0
	for j := p; j >= 0; j-- {
		if (x>>(j+1))&1 == 0 {
			mask |= 1 << j
			x ^= (1 << j) | (1 << (j + 1))
		}
	}
	return mask
}
```

**Game Theory: Parity State Evaluation:**
-   **Formula:** Determines terminal states symmetrically via component object parity rather than sequence configuration.
```go
// Evaluates zero-sum terminal conditions in O(N) time and O(1) space
func evaluateGameState(odds, evens int) bool {
    // Determine terminal loss conditions based on invariant state boundaries
    if (evens == 0 && odds == 3) || (evens == 1 && odds == 1) {
        return false // Player 2 forces a win
    }
    return true // Player 1 forces a win
}
```

**Graphs &mdash; Topological Sort & Cycle Detection (Kahn's Algorithm):**
-   **Formula:** Iteratively removes zero in-degree vertices via a FIFO queue (`indeg[v] == 0`); any vertex retaining `indeg[v] > 0` after traversal belongs to or depends on a directed cycle.
```go
// Kahn's topological peeling for DAG ordering and cycle detection; Time: O(V + E), Space: O(V + E)
func topologicalPeel(n int, adj [][]int, indeg []int) int {
	queue := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if indeg[i] == 0 {
			queue = append(queue, i)
		}
	}

	processed := 0
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		processed++
		for _, v := range adj[u] {
			indeg[v]--
			if indeg[v] == 0 {
				queue = append(queue, v)
			}
		}
	}

	// Returns count of vertices remaining inside or reachable from directed cycles
	return n - processed
}
```

**Greedy &mdash; Min/Max State Collapse:**
-   **Formula:** Collapses exponential state-space trees into linear bounds tracking `s_new ∈ {a_i, s + a_i, 2s + a_i}`.
```go
// Greedily tracks extreme bounds to evaluate future maximums; O(N) time, O(1) space
func collapseStateSpace(a []int64) int64 {
    ans, minS, maxS := a[0], a[0], a[0]
    for i := 1; i < len(a); i++ {
        val := a[i]
        // Test current extremes against possible new elements
        e1, e2, e3 := val-minS, val-maxS, val
        e4, e5 := val+minS, val+maxS
        ans = max(ans, max(e1, max(e2, max(e3, max(e4, e5)))))
        
        // Generate new prefix boundaries
        s1, s2, s3 := val, minS+val, 2*minS+val
        s4, s5 := maxS+val, 2*maxS+val
        minS = min(s1, min(s2, min(s3, min(s4, s5))))
        maxS = max(s1, max(s2, max(s3, max(s4, s5))))
    }
    return ans
}
```

**Two Pointers &mdash; Symmetric Cross-Matching:**
-   **Formula:** Resolves misplaced permutation boundaries via symmetric index validation `p[left] == right && p[right] == left`.
```go
// Validates single-operation array reversals via inward pointers; O(N) time, O(1) space
func isValidReversal(p []int) bool {
    left, right := 1, len(p)-1 // Assuming 1-based logic within bounds
    for left < right {
        for left < right && p[left] == left { left++ }
        for left < right && p[right] == right { right-- }
        if left >= right { return true }
        
        // Ensure the boundary elements strictly cross-match
        if p[left] != right || p[right] != left {
            return false
        }
        left++
        right--
    }
    return true
}
```

**Math: Modulo Arithmetic & State Reduction:**
-   **Formula:** `(y + i) % (x + i) ≡ (y - x) % (x + i)` utilizing block accumulation for O(1) space convergence.
```go
// Computes modulo arithmetic with early termination bounds; O(1) auxiliary space
func computeModuloState(x, y, k int64) int64 {
    d := y - x
    var ans, i int64 = 0, 0
    for i = 0; i < k && x+i <= d; i++ {
        ans += d % (x + i)
    }
    if k > i {
        ans += (k - i) * d // O(1) block accumulation
    }
    return ans
}
```

**Segment Trees &mdash; Iterative Bottom-Up Monoid Composition:**
-   **Formula:** Maps leaves to `[n..2n-1]` and composes associative (including non-commutative) monoids via `tree[p >> 1] = merge(tree[p], tree[p ^ 1])`, resolving `[l, r)` in `O(log N)` without recursion.
```go
// Iterative 2*N bottom-up segment tree for associative monoids; Time: O(log N), Space: O(N)
type SegTree[T any] struct {
	n     int
	tree  []T
	id    T
	merge func(a, b T) T
}

func (st *SegTree[T]) Update(idx int, val T) {
	p := st.n + idx
	st.tree[p] = val
	for p >>= 1; p >= 1; p >>= 1 {
		st.tree[p] = st.merge(st.tree[p<<1], st.tree[p<<1|1])
	}
}

func (st *SegTree[T]) Query(l, r int) T {
	resL, resR := st.id, st.id
	for l, r = l+st.n, r+st.n; l < r; l, r = l>>1, r>>1 {
		if l&1 == 1 {
			resL = st.merge(resL, st.tree[l])
			l++
		}
		if r&1 == 1 {
			r--
			resR = st.merge(st.tree[r], resR)
		}
	}
	return st.merge(resL, resR)
}
```

**Matrices: Constructive Boundary Evaluation:**
-   **Formula:** Resolves matrix invariants based on threshold values `boundary_val = min(row_idx, col_idx) + 1`.
```go
// Constructs matrix invariants based on dimensional thresholds; O(N^2) time, O(1) space
func constructMatrixBoundaries(n, k int) [][]int {
    matrix := make([][]int, n)
    threshold := 2*n - k
    for i := 0; i < n; i++ {
        matrix[i] = make([]int, n)
        for j := 0; j < n; j++ {
            minDist := i
            if j < i { minDist = j }
            if minDist+1 < threshold { 
                matrix[i][j] = minDist + 1 
            }
        }
    }
    return matrix
}
```

**Prefix Sum: Modulo State Tracking:**
-   **Formula:** Resolves valid subarray boundaries by tracking modular equivalence of prefix sums: `Prefix[r] % k == Prefix[l-1] % k`.
```go
// Tracks prefix sum modular states for constrained subarray aggregations; O(N) time, O(K) space
func countValidPrefixStates(nums []int, k int, delay int) int64 {
    prefix := make([]int, len(nums)+1)
    for i := 1; i <= len(nums); i++ {
        // Continuous running prefix sum mod k (handling negative values gracefully)
        prefix[i] = ((prefix[i-1] + nums[i-1]) % k + k) % k
    }
    
    stateCount := make([]int, k)
    var validSubarrays int64 = 0
    
    // Delayed sliding window to enforce length constraints (e.g., length > k)
    for r := delay; r <= len(nums); r++ {
        stateCount[prefix[r-delay]]++
        validSubarrays += int64(stateCount[prefix[r]])
    }
    
    return validSubarrays
}
```

**Sorting: Frequency Combinatorics:**
-   **Formula:** For sequentially sorted equivalence classes, total identical pairs equals $\sum \frac{c \times (c - 1)}{2}$ where $c$ is the frequency.
```go
// Computes identical pair combinations after O(N log N) sorting; O(1) auxiliary space
func countIdenticalPairs(sortedArray []int) int64 {
    var totalPairs int64 = 0
    n := len(sortedArray)
    for i := 0; i < n; {
        j := i
        for j < n && sortedArray[j] == sortedArray[i] {
            j++
        }
        count := int64(j - i)
        totalPairs += count * (count - 1) / 2
        i = j
    }
    return totalPairs
}
```

**Stacks: Monotonic State Cancellation:**
-   **Formula:** `while (stack ∩ violation_condition) { stack.pop() } stack.push(state)`
```go
// Resolves sequence state mutations via monotonic stack; O(N) time, O(N) space
func processMonotonicState(sequence []int) []int {
    stack := make([]int, 0, len(sequence))
    for _, val := range sequence {
        for len(stack) > 0 && stack[len(stack)-1] > val {
            stack = stack[:len(stack)-1] // Pop violating state
        }
        stack = append(stack, val)
    }
    return stack
}
```

**Strings: Invariant Window Scan:**
-   **Formula:** Local state evaluation `(W_k = '000' ∨ W_k = '111') ∨ (W_k = '010' ∨ W_k = '101')`.
```go
// Scans localized windows for state invariants; O(N) time, O(1) space
func scanInvariants(s string) (bool, bool) {
    condA, condB := false, false
    for i := 1; i < len(s)-1; i++ {
        if s[i-1] == s[i] && s[i] == s[i+1] {
            condA = true
        }
        if s[i-1] != s[i] && s[i] != s[i+1] {
            condB = true
        }
        if condA && condB {
            break
        }
    }
    return condA, condB
}
```

**Trees &mdash; Static Forward Star Traversal:**
-   **Formula:** Bypasses dynamic heap allocation (`std::vector`) to maximize L1 cache locality via contiguous flat arrays `to[++edge_cnt] = v; nxt[edge_cnt] = head[u]; head[u] = edge_cnt;`.
```cpp
// static graph traversal bypassing vector overhead; O(N) time, O(N) space
const int MAXN = 200005;
int head[MAXN], to[MAXN << 1], nxt[MAXN << 1], edge_cnt = 0;

// O(1) in-place edge addition
inline void add_edge(int u, int v) {
    to[++edge_cnt] = v;
    nxt[edge_cnt] = head[u];
    head[u] = edge_cnt;
}

// Cache-friendly flat array DFS traversal
void dfs(int u, int p) {
    for (int e = head[u]; e; e = nxt[e]) {
        int v = to[e];
        if (v != p) {
            // Process child node 'v'
            dfs(v, u);
        }
    }
}
```

---

## Engineering Standards

All modules are engineered with a strict focus on system-level constraints:
- **Time Complexity:** Optimized for minimal asymptotic upper bounds.
- **Space Complexity:** Emphasis on strictly in-place modifications and zero-overhead auxiliary space allocation.
- **Taxonomy:** Comprehensive coverage strictly isolated by algorithmic methodology.

---

## Automation Pipeline

This infrastructure relies on zero manual indexing. Solutions are integrated, compiled, and pushed in real-time upon successful boundary validation on the master platform via automated CI/CD synchronization workflows. Our custom test, linting, and bare-metal benchmarking architecture operates flawlessly through GitHub Actions.

---

## Computational Paradigms & Micro-Optimizations

Beyond adhering to standard asymptotic limits, this repository enforces execution constraints to minimize runtime overheads (e.g., runtime garbage collection overhead and heap allocation latency):

- **State-Space Pruning:** Mathematical termination of duplicate recursive branches and overlapping subproblems prior to execution.
- **In-Place Mutability:** Minimization of auxiliary tracking structures via pointer manipulation, cyclic swapping, and bitwise state shifts.
- **Runtime-Agnostic Arithmetic:** Utilizing direct ASCII memory access and bit-level operations to avoid type-conversion latency.

---

## Local Execution
To benchmark implementations locally, deploy the following standard execution protocols:

**C++**
```bash
g++ -O3 -std=c++17 filename.cpp -o executable
./executable
```

**Golang**
```bash
go run filename.go
```

**Automation (`Makefile`)**
```bash
make test
make benchmark
make index
make push msg="commit message"
```

---

## Fault Tolerance

These modules are architected as isolated algorithmic functions stripped of redundant boilerplate. Local execution may encounter expected integration faults. Deploy the following protocols to override them:

- **Missing Entry Point (Execution Halt):** Core modules omit driver code. You must manually instantiate the logic within a standard `main()` function prior to local compilation.
- **Memory Anomalies & Segmentation Faults:** To diagnose uninitialized pointers, out-of-bounds access, or stack smashing during local testing, enforce GCC memory sanitization:
  ```bash
  g++ -O3 -Wall -Wextra -fsanitize=address filename.cpp -o debug_exec
  ./debug_exec
  ```
- **Package Main & Entry Point:** Core modules are organized into functional packages. For isolated execution via `go run`, ensure the file defines `package main` and a `main()` entry point handling standard I/O.

---

<br>
<div align="right">
  <b>Rudranarayan Jena</b><br>
  <i>Founder @ Voxion Labs</i>
</div>

---
<div align="center">
  (c) 2026 Rudranarayan Jena
</div>
<p align="center">
 Codeforces &middot; Mathemactics &middot; C++ &middot; Golang
</p>
