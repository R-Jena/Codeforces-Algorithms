/*
{
    "problem_name": "Soft Memories",
    "category": "Greedy / Sortings / Math",
    "time_complexity": "O(M log M) -> Single sort + O(log M) power-of-two evaluation.",
    "space_complexity": "O(M) -> Flat static arrays (~2.4 MB), ZERO heap allocation.",
    "formula_used": "For n = 2^r (r >= 2): (2*a[m] + sum_{j=1}^{r-2} suffix_sum(2^j)) - pref[n/2] - (n - 1)*k"
}
*/
#include <cstdio>
#include <algorithm>

using namespace std;

const int MAXM = 200005;
int a[MAXM];
long long pref[MAXM];

// Raw 64KB buffer Fast I/O (handles negative numbers & bypasses cin overhead)
static char buf[1 << 16];
static int buf_pos = 0, buf_len = 0;

inline char next_char() {
    if (buf_pos == buf_len) {
        buf_len = (int)fread(buf, 1, sizeof(buf), stdin);
        buf_pos = 0;
        if (buf_len == 0) return 0;
    }
    return buf[buf_pos++];
}

inline bool read_int(int &out) {
    char c = next_char();
    while (c && c <= ' ') c = next_char();
    if (!c) return false;
    bool neg = false;
    if (c == '-') {
        neg = true;
        c = next_char();
    }
    int val = 0;
    while (c > ' ') {
        val = val * 10 + (c - '0');
        c = next_char();
    }
    out = neg ? -val : val;
    return true;
}

void solve() {
    int m, k_int;
    read_int(m);
    read_int(k_int);
    long long k = k_int;

    for (int i = 1; i <= m; i++) {
        read_int(a[i]);
    }

    sort(a + 1, a + m + 1);

    pref[0] = 0;
    for (int i = 1; i <= m; i++) {
        pref[i] = pref[i - 1] + a[i];
    }

    // n = 1 (r = 0) gives 0 comparisons -> score 0
    long long ans = 0;

    // n = 2 (r = 1)
    if (m >= 2) {
        long long cur = (long long)a[m] - a[1] - k;
        if (cur > ans) ans = cur;
    }

    // n = 2^r for r >= 2
    long long pos_sum = 2LL * a[m];
    for (int n = 4; n <= m; n <<= 1) {
        if (n >= 8) {
            pos_sum += pref[m] - pref[m - (n >> 2)];
        }
        long long cur = pos_sum - pref[n >> 1] - (long long)(n - 1) * k;
        if (cur > ans) ans = cur;
    }

    printf("%lld\n", ans);
}

int main() {
    int t;
    if (read_int(t)) {
        while (t--) {
            solve();
        }
    }
    return 0;
}
