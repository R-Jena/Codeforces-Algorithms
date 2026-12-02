/*
{
    "problem_name": "Blush",
    "category": "Math / Greedy / Convexity",
    "time_complexity": "O(log(max(a, x))) per test case -> At most 30 iterations, no binary search.",
    "space_complexity": "O(1) -> Pure register arithmetic with 64KB static fread buffer.",
    "formula_used": "Split R = q*(k+1) + r into m = k+1 balanced blocks; maximize R with (a-1) + R*x >= m*(2^q - 1) + r*2^q"
}
*/
#include <cstdio>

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

inline bool read_ll(long long &out) {
    char c = next_char();
    while (c && c <= ' ') c = next_char();
    if (!c) return false;
    long long val = 0;
    while (c > ' ') {
        val = val * 10 + (c - '0');
        c = next_char();
    }
    out = val;
    return true;
}

void solve() {
    long long a, x, k;
    read_ll(a);
    read_ll(x);
    read_ll(k);

    long long m = k + 1;
    long long q = 1;
    long long margin = (a - 1) + m * (x - 1); // Always >= 0 since a >= 1 and x >= 1

    while (true) {
        long long step_cost = (1LL << q) - x;
        if (step_cost <= 0 || margin / m >= step_cost) {
            margin -= m * step_cost;
            q++;
        } else {
            break;
        }
    }

    long long r = margin / ((1LL << q) - x);
    long long rounds = q * m + r;
    long long ans = a + rounds * x;

    printf("%lld\n", ans);
}

int main() {
    long long t;
    if (read_ll(t)) {
        while (t--) {
            solve();
        }
    }
    return 0;
}
