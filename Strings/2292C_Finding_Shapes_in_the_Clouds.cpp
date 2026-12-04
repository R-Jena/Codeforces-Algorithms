/*
{
    "problem_name": "Finding Shapes in the Clouds",
    "category": "Strings / Greedy / Math",
    "time_complexity": "O(N) -> Single streaming pass over raw input buffer.",
    "space_complexity": "O(1) -> Zero string storage, fixed 64KB static fread buffer.",
    "formula_used": "Invariant t[k] = s[k] ^ (k & 1) is preserved on remaining elements; clearable iff (n % 2 == 0) and exists i with s[i] == s[i+1]."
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

inline bool read_int(int &out) {
    char c = next_char();
    while (c && c <= ' ') c = next_char();
    if (!c) return false;
    int val = 0;
    while (c > ' ') {
        val = val * 10 + (c - '0');
        c = next_char();
    }
    out = val;
    return true;
}

void solve() {
    int n;
    read_int(n);

    char c = next_char();
    while (c && c <= ' ') c = next_char();

    char prev = 0;
    bool has_adj = false;
    for (int i = 0; i < n; i++) {
        if (c == prev) has_adj = true;
        prev = c;
        if (i + 1 < n) c = next_char();
    }

    if ((n & 1) == 0 && has_adj) {
        puts("YES");
    } else {
        puts("NO");
    }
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
