/*
{
    "problem_name": "Reverse Partition",
    "category": "Binary Search / Combinatorics / Prefix Sum",
    "time_complexity": "O((N + Q) log N) -> Bit-packed 64-bit sorted half-prefixes with lazy factorials and buffered I/O.",
    "space_complexity": "O(N) -> In-place half-diff reuse and 8-byte packed keys (~2.8 MB peak), zero heap allocations.",
    "formula_used": "D[k] = sum_{j=1..k}(a[j] - a[n+1-j]) satisfies D[k] = D[n-k]; pack valid |D[k]| <= 1e9 into uint64_t ((D[k]+1e9)<<20 | k) and binary search [l, n/2]."
}
*/
#include <cstdio>
#include <cstdint>
#include <algorithm>

using namespace std;

const int MAXN = 200005;
const int MOD = 1000000007;
const long long OFF = 1000000000LL;

int fact[MAXN], invFact[MAXN], fact_lim = 0;
int zp[MAXN / 2 + 5];
uint64_t arr[MAXN / 2 + 5];

char ibuf[1 << 16], obuf[1 << 16];
int ipos = 0, ilen = 0, opos = 0;

inline char nextChar() {
    if (ipos == ilen) {
        ilen = (int)fread(ibuf, 1, sizeof(ibuf), stdin);
        ipos = 0;
        if (!ilen) return 0;
    }
    return ibuf[ipos++];
}

inline int readInt() {
    char c = nextChar();
    while (c <= ' ') c = nextChar();
    int neg = 0;
    if (c == '-') { neg = 1; c = nextChar(); }
    int x = 0;
    while (c > ' ') { x = x * 10 + (c - '0'); c = nextChar(); }
    return neg ? -x : x;
}

inline void flushOut() {
    if (opos) { fwrite(obuf, 1, opos, stdout); opos = 0; }
}

inline void writeInt(int x) {
    if (opos > (int)sizeof(obuf) - 16) flushOut();
    if (x == 0) { obuf[opos++] = '0'; obuf[opos++] = '\n'; return; }
    char tmp[12];
    int len = 0;
    while (x) { tmp[len++] = (char)('0' + x % 10); x /= 10; }
    while (len) obuf[opos++] = tmp[--len];
    obuf[opos++] = '\n';
}

long long modPow(long long base, long long exp) {
    long long res = 1;
    while (exp) {
        if (exp & 1) res = res * base % MOD;
        base = base * base % MOD;
        exp >>= 1;
    }
    return res;
}

void ensureFact(int n) {
    if (n <= fact_lim) return;
    if (fact_lim == 0) fact[0] = invFact[0] = 1;
    for (int i = fact_lim + 1; i <= n; i++) {
        fact[i] = (int)(1LL * fact[i - 1] * i % MOD);
    }
    invFact[n] = (int)modPow(fact[n], MOD - 2);
    for (int i = n; i > fact_lim + 1; i--) {
        invFact[i - 1] = (int)(1LL * invFact[i] * i % MOD);
    }
    fact_lim = n;
}

void solve() {
    int n = readInt(), m = readInt(), q = readInt();
    int h = n >> 1;

    for (int j = 1; j <= h; j++) zp[j] = readInt();
    if (n & 1) readInt();
    for (int j = h; j >= 1; j--) zp[j] -= readInt();

    if (m == 1) {
        while (q--) { readInt(); readInt(); writeInt(1); }
        return;
    }

    long long pref = 0;
    int sz = 0, total_zeros = 0;
    zp[0] = 0;
    for (int k = 1; k <= h; k++) {
        pref += zp[k];
        int is_z = (pref == 0);
        if (is_z) total_zeros += (2 * k == n) ? 1 : 2;
        zp[k] = zp[k - 1] + is_z;
        if (pref >= -OFF && pref <= OFF) {
            arr[sz++] = ((uint64_t)(uint32_t)(pref + OFF) << 20) | (uint32_t)k;
        }
    }
    sort(arr, arr + sz);

    int r = m - 1;
    if (r >= 2 && r < n - 1) ensureFact(n - 1);
    long long invR = (r >= 2 && r < n - 1) ? invFact[r] : 1;
    bool even = ((n & 1) == 0);

    while (q--) {
        int i = readInt(), v = readInt();
        int K;
        if (v == 0 || (i << 1) == n + 1) {
            K = total_zeros;
        } else {
            int l = (i <= h) ? i : (n + 1 - i);
            uint64_t key_hi = (uint64_t)(uint32_t)((i <= h ? -v : v) + 1000000000) << 20;
            uint64_t lo_key = key_hi | (uint32_t)l;
            uint64_t hi_key = key_hi | (uint32_t)(h + 1);

            uint64_t *it1 = lower_bound(arr, arr + sz, lo_key);
            int wcnt = 0;
            if (it1 != arr + sz && *it1 < hi_key) {
                uint64_t *it2 = lower_bound(it1, arr + sz, hi_key);
                int cnt = (int)(it2 - it1);
                wcnt = (cnt << 1) - ((even && (int)(*(it2 - 1) & 0xFFFFF) == h) ? 1 : 0);
            }
            K = (zp[l - 1] << 1) + wcnt;
        }

        if (K < r) {
            writeInt(0);
        } else if (K == r) {
            writeInt(1);
        } else if (r == 1) {
            writeInt(K);
        } else {
            writeInt((int)(1LL * fact[K] * invR % MOD * invFact[K - r] % MOD));
        }
    }
}

int main() {
    int t = readInt();
    while (t--) solve();
    flushOut();
    return 0;
}
