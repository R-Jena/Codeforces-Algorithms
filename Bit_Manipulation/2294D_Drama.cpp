/*
	{
	    "problem_name": "Drama",
	    "category": "Bit Manipulation / Bitmask DP / Greedy",
	    "time_complexity": "O(N + B * 2^B) -> Linear frequency counting over [0, 127] with 6-bit SWAR maximal-mask pruning and subset DP per pivot bit.",
	    "space_complexity": "O(2^B) -> Stack-resident 128-entry frequency table, 64-byte DP array, and 64 KB raw I/O buffers.",
	    "formula_used": "b_i = P_i - S_i is non-decreasing, so max positive indices = n - min |A| with OR(A) > OR(B). Pivot on highest differing bit p in U: place all M_p = {x : bit p in x} in A, then minimally cover req = (U & ~OR(M_p)) >> (p + 1) from remaining elements."
	}
*/
#include <cstdint>
#include <cstdio>

namespace {

char inBuf[1 << 16];
size_t inPos = 0, inLen = 0;

char outBuf[1 << 16];
size_t outPos = 0;

inline int readInt() {
    while (true) {
        if (inPos >= inLen) {
            inLen = fread(inBuf, 1, sizeof(inBuf), stdin);
            inPos = 0;
            if (inLen == 0) return 0;
        }
        if (inBuf[inPos] >= '0' && inBuf[inPos] <= '9') break;
        ++inPos;
    }
    int x = 0;
    while (true) {
        if (inPos >= inLen) {
            inLen = fread(inBuf, 1, sizeof(inBuf), stdin);
            inPos = 0;
            if (inLen == 0) return x;
        }
        char c = inBuf[inPos];
        if (c < '0' || c > '9') return x;
        x = x * 10 + (c - '0');
        ++inPos;
    }
}

inline void writeInt(int x) {
    if (outPos > sizeof(outBuf) - 16) {
        fwrite(outBuf, 1, outPos, stdout);
        outPos = 0;
    }
    if (x == 0) {
        outBuf[outPos++] = '0';
        outBuf[outPos++] = '\n';
        return;
    }
    char tmp[12];
    int len = 0;
    while (x > 0) {
        tmp[len++] = char('0' + (x % 10));
        x /= 10;
    }
    while (len > 0) outBuf[outPos++] = tmp[--len];
    outBuf[outPos++] = '\n';
}

inline void solve() {
    int n = readInt();
    int cnt[128] = {0};
    int U = 0;

    for (int i = 0; i < n; ++i) {
        int x = readInt();
        ++cnt[x];
        U |= x;
    }

    int min_k = n;
    for (int p = 6; p >= 0; --p) {
        if (!((U >> p) & 1)) continue;

        int c_p = 0;
        int o_p = 0;
        int bit = 1 << p;
        for (int v = bit; v < 128; ++v) {
            if ((v & bit) && cnt[v]) {
                c_p += cnt[v];
                o_p |= v;
            }
        }

        if (c_p >= min_k) continue;

        int req = (U & ~o_p) >> (p + 1);
        if (req == 0) {
            min_k = c_p;
            if (min_k == 1) break;
            continue;
        }

        if (c_p + 1 >= min_k) continue;

        uint64_t has = 0;
        for (int v = 1; v < 128; ++v) {
            if (!(v & bit) && cnt[v]) {
                has |= 1ULL << ((v >> (p + 1)) & req);
            }
        }
        has &= ~1ULL;

        if ((has >> req) & 1ULL) {
            min_k = c_p + 1;
            continue;
        }

        if (c_p + 2 >= min_k) continue;

        uint64_t sup = has;
        sup |= (sup & 0xAAAAAAAAAAAAAAAAULL) >> 1;
        sup |= (sup & 0xCCCCCCCCCCCCCCCCULL) >> 2;
        sup |= (sup & 0xF0F0F0F0F0F0F0F0ULL) >> 4;
        sup |= (sup & 0xFF00FF00FF00FF00ULL) >> 8;
        sup |= (sup & 0xFFFF0000FFFF0000ULL) >> 16;
        sup |= (sup & 0xFFFFFFFF00000000ULL) >> 32;

        uint64_t dom = ((sup & 0xAAAAAAAAAAAAAAAAULL) >> 1)
                     | ((sup & 0xCCCCCCCCCCCCCCCCULL) >> 2)
                     | ((sup & 0xF0F0F0F0F0F0F0F0ULL) >> 4)
                     | ((sup & 0xFF00FF00FF00FF00ULL) >> 8)
                     | ((sup & 0xFFFF0000FFFF0000ULL) >> 16)
                     | ((sup & 0xFFFFFFFF00000000ULL) >> 32);
        has &= ~dom;

        uint8_t dp[64];
        for (int s = req; s > 0; s = (s - 1) & req) dp[s] = 7;
        dp[0] = 0;

        while (has) {
            int m = __builtin_ctzll(has);
            has &= has - 1;
            for (int s = req; ; s = (s - 1) & req) {
                uint8_t cand = dp[s] + 1;
                if (cand < dp[s | m]) dp[s | m] = cand;
                if (s == 0) break;
            }
            if (dp[req] == 2) break;
        }

        if (c_p + dp[req] < min_k) {
            min_k = c_p + dp[req];
        }
    }

    writeInt(n - min_k);
}

}  // namespace

int main() {
    int t = readInt();
    while (t--) solve();
    if (outPos > 0) fwrite(outBuf, 1, outPos, stdout);
    return 0;
}
