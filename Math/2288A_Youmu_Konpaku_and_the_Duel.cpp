/*
{
    "problem_name": "Youmu Konpaku and the Duel",
    "category": "Math / Greedy",
    "time_complexity": "O(1) per test case -> Closed-form quadratic root inversion.",
    "space_complexity": "O(1) -> Pure register arithmetic with 64KB static fread buffer.",
    "formula_used": "max_damage(m) = floor((m + 1) * (m + 2) / 6); find minimal m with (m + 1) * (m + 2) >= 6 * x."
}
*/
#include <cstdio>
#include <cmath>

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
    long long x;
    read_ll(x);

    long long target = 6LL * x;
    long long m = (long long)((sqrt(24.0 * (double)x + 1.0) - 3.0) * 0.5);
    if (m < 1) m = 1;

    while ((m + 1) * (m + 2) < target) m++;
    while (m > 1 && m * (m + 1) >= target) m--;

    printf("%lld\n", m);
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
