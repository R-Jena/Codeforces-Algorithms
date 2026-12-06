/*
{
    "problem_name": "Picnic for Two",
    "category": "Math / Number Theory",
    "time_complexity": "O(log l) per test case -> Three Euclidean GCD calls.",
    "space_complexity": "O(1) -> Fixed 64KB static fread buffer, zero heap allocation.",
    "formula_used": "ans = l / lcm(gcd(l, a), gcd(l, b))"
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

inline long long fast_gcd(long long x, long long y) {
    while (y) {
        long long r = x % y;
        x = y;
        y = r;
    }
    return x;
}

void solve() {
    long long l, a, b;
    read_ll(l);
    read_ll(a);
    read_ll(b);

    long long ga = fast_gcd(l, a);
    long long gb = fast_gcd(l, b);
    long long L = (ga / fast_gcd(ga, gb)) * gb;

    printf("%lld\n", l / L);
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
