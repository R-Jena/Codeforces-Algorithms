# Codeforces-Algorithms

[Read in English](https://github.com/R-Jena/Codeforces-Algorithms/blob/main/README.md)

---
> **स्टेट-स्पेस ऑप्टिमाइज़ेशन, एडवांस्ड डेटा स्ट्रक्चर इंजीनियरिंग, और कंप्यूटेशनल एफिशिएंसी (computational efficiency) के लिए स्वतंत्र रूप से डिज़ाइन किया गया एक एल्गोरिथम इंफ्रास्ट्रक्चर।**

इस रिपॉजिटरी को बिल्कुल शुरुआत (scratch) से तैयार किया गया है, जो कठोर प्रॉब्लम-सॉल्विंग का एक व्यवस्थित संग्रह (archive) है। इसके हर एल्गोरिथम मॉड्यूल को विशेष रूप से न्यूनतम मेमोरी (auxiliary space) और सर्वोत्तम टाइम कॉम्प्लेक्सिटी (time complexity) सुनिश्चित करने के लिए लिखा गया है, जो Codeforces प्लेटफॉर्म से निरंतर डिप्लॉयमेंट को दर्शाता है।

---

## एग्जीक्यूशन स्टैक (Execution Stack)

समाधानों को उनके आर्किटेक्चरल विशेषताओं के आधार पर तीन रनटाइम एन्वायरनमेंट में लागू किया गया है:

- **`C++`** (C++17) &mdash; डायरेक्ट मेमोरी कंट्रोल, पॉइंटर अरिथमेटिक, और सुनिश्चित एग्जीक्यूशन परफॉरमेंस।
- **`Golang`** (Go 1.22) &mdash; स्टैटिक टाइपिंग, स्पष्ट मेमोरी एलोकेशन, और एग्जीक्यूशन लेटेंसी को कम करने के लिए कस्टम स्टैंडर्ड I/O ऑप्टिमाइज़ेशन।

---

## आर्किटेक्चर और वर्गीकरण (Architecture & Taxonomy)

यह रिपॉजिटरी स्वायत्त (autonomous) रूप से मेन्टेन की जाती है और इसे पूरी तरह से एल्गोरिथम के प्रकारों (taxonomy) के अनुसार व्यवस्थित किया गया है। हर एक स्वतंत्र मॉड्यूल में आमतौर पर शामिल हैं:
- रॉ (raw) सोर्स कोड इम्प्लीमेंटेशन।
- प्रॉब्लम कंस्ट्रेंट्स (constraints) और एज-केस (edge-case) डेफिनेशन्स।
- एग्जीक्यूशन मेट्रिक्स (टाइम और स्पेस कॉम्प्लेक्सिटी, जो रियल-टाइम में सिंक होते हैं)।

---

### ऑटोमेशन, टेस्टिंग और CI/CD (Python)

इस रिपॉजिटरी के सभी कॉम्पिटिटिव प्रोग्रामिंग सॉल्यूशंस केवल **C++** और **Go** में लिखे गए हैं। रिपॉजिटरी के लैंग्वेज ब्रेकडाउन में **Python** केवल इसलिए दिखाई देता है क्योंकि इसका उपयोग आंतरिक टेस्टिंग, वेरिफिकेशन और CI/CD इंफ्रास्ट्रक्चर के लिए किया गया है:

- **`scripts/tester.py`**: C++ और Go सॉल्यूशंस के लिए ऑटोमेटेड कंपाइलेशन और टेस्ट-केस वेरिफिकेशन रनर।
- **`scripts/benchmarker.py`**: एग्जीक्यूशन टाइम और मेमोरी प्रोफाइलिंग स्क्रिप्ट, जो परिणाम `benchmarks/results.json` में लॉग करती है।
- **`scripts/indexer.py`**: सॉल्यूशन डायरेक्टरीज़ से मेटाडेटा हेडर पार्स करके `index/index.json` और `index/README.md` को ऑटो-जेनरेट करती है।
- **`scripts/cleaner.py`**: लोकल और CI वर्कस्पेस से बिल्ड आर्टिफैक्ट्स और टेम्परेरी बाइनरी फाइलें साफ करती है।
- **`.github/workflows/ci.yml` और `requirements.txt`**: हर पुश और पुल रिक्वेस्ट पर Python टूलिंग के ज़रिए कंटीन्यूअस इंटीग्रेशन (CI) चेक चलाती है।

---

### स्निपेट्स (Snippets)

**फ़ास्ट I/O: बाइट-लेवल इंटीजर पार्सिंग:**
-   **फॉर्मूला:** डायरेक्ट बफर बाइट अरिथमेटिक `res = (res * 10) + (char - '0')` के ज़रिए स्टैंडर्ड लाइब्रेरी रिफ्लेक्शन को बायपास करना।
```go
// बड़े I/O ऑपरेशन्स के लिए यूनिवर्सल बाइट-लेवल पार्सर; O(1) स्पेस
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

**बाइनरी सर्च (Binary Search) &mdash; मोनोटोनिक प्रेडिकेट ऑप्टिमाइज़ेशन:**
-   **फॉर्मूला:** एक बूलियन (boolean) प्रेडिकेट फंक्शन के ऊपर मोनोटोनिक स्टेट रिडक्शन `low = mid + 1` या `high = mid - 1` के ज़रिए इष्टतम (optimal) बाउंड्रीज़ को रिज़ॉल्व करता है।
```cpp
// उत्तर खोजने (binary search on answer) के लिए यूनिवर्सल टेम्पलेट; टाइम: O(log(MAX_VAL) * O(check))
long long binarySearchTarget(long long low, long long high) {
    long long optimal_ans = high; // या 'low', यह इस बात पर निर्भर करता है कि हम minimize कर रहे हैं या maximize
    
    while (low <= high) {
        // इंटीजर ओवरफ्लो (integer overflow) से बचने के लिए सुरक्षित मिडपॉइंट कैलकुलेशन
        long long mid = low + (high - low) / 2;
        
        // check(mid) वैलिडेट करता है कि क्या 'mid' टारगेट कंस्ट्रेंट्स को पूरा करता है
        if (check(mid)) {
            optimal_ans = mid;
            high = mid - 1; // (minimization के लिए) अधिक टाइट/छोटा बाउंड खोजने का प्रयास करें
        } else {
            low = mid + 1;  // कंस्ट्रेंट्स पूरे नहीं हुए, बाउंड को रिलैक्स करें (वैल्यू बढ़ाएं)
        }
    }
    return optimal_ans;
}
```

**बिट मैनिपुलेशन (Bit Manipulation) &mdash; प्रीफिक्स XOR और पावर-ऑफ-टू कैस्केड:**
-   **फॉर्मूला:** मॉड्यूलो-4 आवर्तिता (`n`, `1`, `n + 1`, `0`) के ज़रिए `O(1)` में प्रीफिक्स XOR निकालता है और `x ^= (1 << j) | (1 << (j + 1))` से `2^j` को टॉप-डाउन टॉगल करके टारगेट बिट्स को लॉक करता है।
```go
// O(1) में प्रीफिक्स XOR [1..n] की गणना और पावर-ऑफ-टू कैस्केड से टारगेट बिट्स लॉक करना; टाइम: O(log N), स्पेस: O(1)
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

**गेम थ्योरी: पैरिटी स्टेट इवैल्यूएशन:**
-   **फॉर्मूला:** सीक्वेंस कॉन्फ़िगरेशन के बजाय कंपोनेंट ऑब्जेक्ट पैरिटी के माध्यम से टर्मिनल स्टेट्स को सिमेट्रिक रूप से निर्धारित करता है।
```go
// O(N) टाइम और O(1) स्पेस में ज़ीरो-सम (zero-sum) टर्मिनल स्थितियों का मूल्यांकन
func evaluateGameState(odds, evens int) bool {
    // इनवैरिएंट स्टेट बाउंड्रीज़ के आधार पर टर्मिनल हारने की स्थिति निर्धारित करें
    if (evens == 0 && odds == 3) || (evens == 1 && odds == 1) {
        return false // प्लेयर 2 जीत सुनिश्चित करता है
    }
    return true // प्लेयर 1 जीत सुनिश्चित करता है
}
```

**ग्राफ्स (Graphs) &mdash; टोपोलॉजिकल सॉर्ट और साइकिल डिटेक्शन (Kahn's Algorithm):**
-   **फॉर्मूला:** FIFO क्यू के माध्यम से शून्य इन-डिग्री (`indeg[v] == 0`) वाले वर्टिसेस को हटाता है; ट्रैवर्सल के बाद जिन वर्टिसेस की `indeg[v] > 0` बचती है, वे किसी डायरेक्टेड साइकिल का हिस्सा होते हैं या उस पर निर्भर करते हैं।
```go
// DAG ऑर्डरिंग और साइकिल डिटेक्शन के लिए Kahn's टोपोलॉजिकल पीलिंग; टाइम: O(V + E), स्पेस: O(V + E)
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

	// उन वर्टिसेस की संख्या लौटाता है जो डायरेक्टेड साइकिल्स के अंदर या उनसे जुड़े हुए हैं
	return n - processed
}
```

**ग्रीडी (Greedy) &mdash; मिन/मैक्स स्टेट कोलैप्स:**
-   **फॉर्मूला:** एक्सपोनेंशियल (exponential) स्टेट-स्पेस ट्रीज़ को लीनियर बाउंड्स ट्रैकिंग `s_new ∈ {a_i, s + a_i, 2s + a_i}` में कोलैप्स करता है।
```go
// भविष्य के मैक्सिमम का मूल्यांकन करने के लिए एक्सट्रीम बाउंड्स को ग्रीडी तरीके से ट्रैक करना; O(N) टाइम, O(1) स्पेस
func collapseStateSpace(a []int64) int64 {
    ans, minS, maxS := a[0], a[0], a[0]
    for i := 1; i < len(a); i++ {
        val := a[i]
        // संभावित नए एलिमेंट्स के खिलाफ वर्तमान एक्सट्रीम्स का परीक्षण
        e1, e2, e3 := val-minS, val-maxS, val
        e4, e5 := val+minS, val+maxS
        ans = max(ans, max(e1, max(e2, max(e3, max(e4, e5)))))
        
        // नई प्रीफिक्स बाउंड्रीज़ जनरेट करें
        s1, s2, s3 := val, minS+val, 2*minS+val
        s4, s5 := maxS+val, 2*maxS+val
        minS = min(s1, min(s2, min(s3, min(s4, s5))))
        maxS = max(s1, max(s2, max(s3, max(s4, s5))))
    }
    return ans
}
```

**टू पॉइंटर्स (Two Pointers) &mdash; सिमेट्रिक क्रॉस-मैचिंग:**
-   **फॉर्मूला:** सिमेट्रिक इंडेक्स वैलिडेशन `p[left] == right && p[right] == left` के ज़रिए मिसप्लेस्ड पर्म्यूटेशन बाउंड्रीज़ को रिज़ॉल्व करता है।
```go
// इनवर्ड (inward) पॉइंटर्स के ज़रिए सिंगल-ऑपरेशन ऐरे रिवर्सल को वैलिडेट करना; O(N) टाइम, O(1) स्पेस
func isValidReversal(p []int) bool {
    left, right := 1, len(p)-1 // बाउंड्स के अंदर 1-बेस्ड लॉजिक मानते हुए
    for left < right {
        for left < right && p[left] == left { left++ }
        for left < right && p[right] == right { right-- }
        if left >= right { return true }
        
        // सुनिश्चित करें कि बाउंड्री एलिमेंट्स स्ट्रिक्टली क्रॉस-मैच करते हैं
        if p[left] != right || p[right] != left {
            return false
        }
        left++
        right--
    }
    return true
}
```

**गणित (Math): मॉड्यूलो अरिथमेटिक और स्टेट रिडक्शन:**
-   **फॉर्मूला:** `(y + i) % (x + i) ≡ (y - x) % (x + i)` (O(1) स्पेस कन्वर्जेंस के लिए ब्लॉक एक्यूमुलेशन का उपयोग करके)।
```go
// अर्ली टर्मिनेशन बाउंड्स के साथ मॉड्यूलो अरिथमेटिक; O(1) ऑक्ज़ीलियरी स्पेस
func computeModuloState(x, y, k int64) int64 {
    d := y - x
    var ans, i int64 = 0, 0
    for i = 0; i < k && x+i <= d; i++ {
        ans += d % (x + i)
    }
    if k > i {
        ans += (k - i) * d // O(1) ब्लॉक एक्यूमुलेशन
    }
    return ans
}
```

**सेगमेंट ट्रीज़ (Segment Trees) &mdash; इटरेटिव बॉटम-अप मोनॉइड कंपोज़िशन:**
-   **फॉर्मूला:** लीव्स को `[n..2n-1]` पर मैप करके `tree[p >> 1] = merge(tree[p], tree[p ^ 1])` द्वारा एसोसिएटिव (नॉन-कम्यूटेटिव सहित) मोनॉइड्स को कम्बाइन करता है और बिना रिकर्शन के `O(log N)` में `[l, r)` क्वेरी रिज़ॉल्व करता है।
```go
// एसोसिएटिव मोनॉइड्स के लिए इटरेटिव 2*N बॉटम-अप सेगमेंट ट्री; टाइम: O(log N), स्पेस: O(N)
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

**मैट्रिसेस (Matrices) &mdash; कंस्ट्रक्टिव बाउंड्री इवैल्यूएशन:**
-   **फॉर्मूला:** थ्रेशोल्ड वैल्यूज़ `boundary_val = min(row_idx, col_idx) + 1` के आधार पर मैट्रिक्स इनवैरिएंट्स को रिज़ॉल्व करता है।
```go
// डायमेंशनल थ्रेशोल्ड्स के आधार पर मैट्रिक्स इनवैरिएंट्स का निर्माण; O(N^2) टाइम, O(1) स्पेस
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

**प्रीफिक्स सम (Prefix Sum): मॉड्यूलो स्टेट ट्रैकिंग:**
-   **फॉर्मूला:** प्रीफिक्स सम के मॉड्यूलर इक्विवेलेंस को ट्रैक करके वैलिड सबऐरे (subarray) बाउंड्रीज़ को रिज़ॉल्व करता है: `Prefix[r] % k == Prefix[l-1] % k`।
```go
// कंस्ट्रेंड सबऐरे एग्रीगेशन के लिए प्रीफिक्स सम मॉड्यूलर स्टेट्स को ट्रैक करना; O(N) टाइम, O(K) स्पेस
func countValidPrefixStates(nums []int, k int, delay int) int64 {
    prefix := make([]int, len(nums)+1)
    for i := 1; i <= len(nums); i++ {
        // k मॉड के साथ कंटीन्यूअस रनिंग प्रीफिक्स सम (नेगेटिव वैल्यूज को ग्रेसफुली हैंडल करते हुए)
        prefix[i] = ((prefix[i-1] + nums[i-1]) % k + k) % k
    }
    
    stateCount := make([]int, k)
    var validSubarrays int64 = 0
    
    // लेंथ कंस्ट्रेंट्स (जैसे, length > k) लागू करने के लिए डिलेड स्लाइडिंग विंडो
    for r := delay; r <= len(nums); r++ {
        stateCount[prefix[r-delay]]++
        validSubarrays += int64(stateCount[prefix[r]])
    }
    
    return validSubarrays
}
```

**सॉर्टिंग: फ्रीक्वेंसी कॉम्बिनेटरिक्स:**
-   **फॉर्मूला:** सीक्वेंशियली सॉर्टेड इक्विवेलेंस क्लासेज के लिए, कुल एक जैसे पेयर्स (identical pairs) $\sum \frac{c \times (c - 1)}{2}$ के बराबर होते हैं जहाँ $c$ फ्रीक्वेंसी है।
```go
// O(N log N) सॉर्टिंग के बाद एक जैसे पेयर कॉम्बिनेशन्स की गणना; O(1) ऑक्ज़ीलियरी स्पेस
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

**स्टैक्स (Stacks): मोनोटोनिक स्टेट कैंसिलेशन:**
-   **फॉर्मूला:** `while (stack ∩ violation_condition) { stack.pop() } stack.push(state)`
```go
// मोनोटोनिक स्टैक के माध्यम से सीक्वेंस स्टेट म्यूटेशन्स को रिज़ॉल्व करना; O(N) टाइम, O(N) स्पेस
func processMonotonicState(sequence []int) []int {
    stack := make([]int, 0, len(sequence))
    for _, val := range sequence {
        for len(stack) > 0 && stack[len(stack)-1] > val {
            stack = stack[:len(stack)-1] // नियम तोड़ने वाले स्टेट को पॉप करें
        }
        stack = append(stack, val)
    }
    return stack
}
```

**स्ट्रिंग्स (Strings): इनवैरिएंट विंडो स्कैन:**
-   **फॉर्मूला:** लोकल स्टेट इवैल्यूएशन `(W_k = '000' ∨ W_k = '111') ∨ (W_k = '010' ∨ W_k = '101')`।
```go
// स्टेट इनवैरिएंट्स के लिए लोकलाइज़्ड विंडोज़ का स्कैन; O(N) टाइम, O(1) स्पेस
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

**ट्रीज़ (Trees) &mdash; स्टैटिक फॉरवर्ड स्टार ट्रैवर्सल (Static Forward Star Traversal):**
-   **फॉर्मूला:** डायनेमिक हीप एलोकेशन (`std::vector`) को बायपास करके L1 कैश लोकैलिटी को अधिकतम करने के लिए फ्लैट ऐरेज़ `to[++edge_cnt] = v; nxt[edge_cnt] = head[u]; head[u] = edge_cnt;` का उपयोग।
```cpp
// std::vector ओवरहेड को बायपास करते हुए अल्ट्रा-लो लेटेंसी स्टैटिक ग्राफ ट्रैवर्सल; O(N) टाइम, O(N) स्पेस
const int MAXN = 200005;
int head[MAXN], to[MAXN << 1], nxt[MAXN << 1], edge_cnt = 0;

// O(1) इन-प्लेस (in-place) एज (edge) एडिशन
inline void add_edge(int u, int v) {
    to[++edge_cnt] = v;
    nxt[edge_cnt] = head[u];
    head[u] = edge_cnt;
}

// कैश-फ्रेंडली (cache-friendly) फ्लैट ऐरे DFS ट्रैवर्सल
void dfs(int u, int p) {
    for (int e = head[u]; e; e = nxt[e]) {
        int v = to[e];
        if (v != p) {
            // चाइल्ड नोड 'v' को प्रोसेस करें
            dfs(v, u);
        }
    }
}
```

---

## इंजीनियरिंग स्टैंडर्ड्स (Engineering Standards)

सभी मॉड्यूल्स को सिस्टम-लेवल सीमाओं (constraints) को ध्यान में रखकर इंजीनियर किया गया है:
- **टाइम कॉम्प्लेक्सिटी:** न्यूनतम एसिम्प्टोटिक अपर बाउंड्स (asymptotic upper bounds) के लिए ऑप्टिमाइज़ किया गया है।
- **स्पेस कॉम्प्लेक्सिटी:** इन-प्लेस (in-place) मॉडिफिकेशन्स और ज़ीरो-ओवरहेड ऑक्ज़ीलियरी स्पेस एलोकेशन पर विशेष ज़ोर।
- **वर्गीकरण (Taxonomy):** एल्गोरिथम पद्धति (methodology) द्वारा पूरी तरह से अलग और व्यापक कवरेज।

---

## ऑटोमेशन पाइपलाइन (Automation Pipeline)

यह इंफ्रास्ट्रक्चर मैन्युअल इंडेक्सिंग के बिना काम करता है। समाधानों को मास्टर प्लेटफॉर्म पर सफल वैलिडेशन के बाद ऑटोमेटेड CI/CD वर्कफ़्लोज़ के ज़रिए रियल-टाइम में इंटीग्रेट, कम्पाइल और पुश किया जाता है। हमारा कस्टम टेस्ट, लिंटिंग (linting), और बेयर-मेटल बेंचमार्किंग आर्किटेक्चर GitHub Actions के माध्यम से पूरी तरह से निर्बाध काम करता है।

---

## कंप्यूटेशनल पैराडाइम्स और माइक्रो-ऑप्टिमाइज़ेशन्स

स्टैंडर्ड एसिम्प्टोटिक लिमिट्स का पालन करने के अलावा, यह रिपॉजिटरी रनटाइम ओवरहेड (जैसे गार्बेज कलेक्शन और हीप एलोकेशन लेटेंसी) को कम करने के लिए विशेष एग्जीक्यूशन कंस्ट्रेंट्स लागू करती है:

- **स्टेट-स्पेस प्रूनिंग (State-Space Pruning):** एग्जीक्यूशन से पहले डुप्लीकेट रिकर्सिव ब्रांचेस और ओवरलैपिंग सबप्रॉब्लम्स को गणितीय रूप से समाप्त करना।
- **इन-प्लेस म्यूटेबिलिटी (In-Place Mutability):** पॉइंटर मैनिपुलेशन, साइक्लिक स्वैपिंग और बिटवाइज़ स्टेट शिफ्ट्स के ज़रिए ऑक्ज़ीलियरी ट्रैकिंग स्ट्रक्चर्स को कम करना।
- **रनटाइम-एग्नोस्टिक अरिथमेटिक:** टाइप-कन्वर्जन लेटेंसी से बचने के लिए डायरेक्ट ASCII मेमोरी एक्सेस और बिट-लेवल ऑपरेशन्स का उपयोग।

---

## लोकल एग्जीक्यूशन (Local Execution)

इम्प्लीमेंटेशन्स को लोकली बेंचमार्क करने के लिए, इन स्टैंडर्ड एग्जीक्यूशन प्रोटोकॉल्स का उपयोग करें:

**C++**
```bash
g++ -O3 -std=c++17 filename.cpp -o executable
./executable
```

**Golang**
```bash
go run filename.go
```

**ऑटोमेशन (`Makefile`)**
```bash
make test
make benchmark
make index
make push msg="commit message"
```

---

## फॉल्ट टॉलरेंस (Fault Tolerance)

इन मॉड्यूल्स को एक्स्ट्रा बॉयलरप्लेट (boilerplate) हटाकर पूरी तरह से आइसोलेटेड एल्गोरिथम फ़ंक्शन्स के रूप में डिज़ाइन किया गया है। लोकल एग्जीक्यूशन के दौरान कुछ अपेक्षित (expected) इंटीग्रेशन फॉल्ट्स आ सकते हैं। उन्हें ओवरराइड करने के लिए निम्नलिखित प्रोटोकॉल्स का पालन करें:

- **मिसिंग एंट्री पॉइंट (Execution Halt):** कोर मॉड्यूल्स में ड्राइवर कोड नहीं होता। लोकल कम्पाइलेशन से पहले आपको लॉजिक को एक स्टैंडर्ड `main()` फंक्शन के अंदर मैन्युअल रूप से इंस्टेंटिएट करना होगा।
- **मेमोरी विसंगतियां और सेगमेंटेशन फॉल्ट्स:** लोकल टेस्टिंग के दौरान अनइनीशियलाइज़्ड पॉइंटर्स, आउट-ऑफ़-बाउंड्स एक्सेस, या स्टैक स्मैशिंग का पता लगाने के लिए GCC मेमोरी सैनिटाइज़ेशन लागू करें:
  ```bash
  g++ -O3 -Wall -Wextra -fsanitize=address filename.cpp -o debug_exec
  ./debug_exec
  ```
- **पैकेज Main और एंट्री पॉइंट:** कोर मॉड्यूल्स को फंक्शनल पैकेजेज में व्यवस्थित किया गया है। `go run` के ज़रिए आइसोलेटेड एग्जीक्यूशन के लिए, सुनिश्चित करें कि फ़ाइल में `package main` और एक `main()` एंट्री पॉइंट परिभाषित हो जो स्टैंडर्ड I/O को हैंडल कर सके।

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
