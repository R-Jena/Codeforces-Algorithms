/*
	{
	    "problem_name": "Domino String",
	    "category": "Strings / Greedy",
	    "time_complexity": "O(N) -> Single-pass streaming scan counting the leading character run per test case.",
	    "space_complexity": "O(1) -> Zero dynamic allocations with streaming character reads over 64 KB raw I/O buffers.",
	    "formula_used": "Let k be the length of the maximal prefix with s[0..k-1] == s[0]. No character in s[0..k-1] can be preceded by a distinct character, while any suffix after index k-1 collapses inductively via s[k-1] != s[k]; minimum length is k."
	}
*/
#include <cstddef>
#include <cstdio>

namespace {

char inBuf[1 << 16];
size_t inPos = 0, inLen = 0;

char outBuf[1 << 16];
size_t outPos = 0;

inline char nextChar() {
    if (inPos >= inLen) {
        inLen = fread(inBuf, 1, sizeof(inBuf), stdin);
        inPos = 0;
        if (inLen == 0) return 0;
    }
    return inBuf[inPos++];
}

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

inline char readAlpha() {
    char c = nextChar();
    while (c && c <= ' ') c = nextChar();
    return c;
}

inline void writeInt(int x) {
    if (outPos > sizeof(outBuf) - 16) {
        fwrite(outBuf, 1, outPos, stdout);
        outPos = 0;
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

}  // namespace

int main() {
    int t = readInt();
    while (t--) {
        int n = readInt();
        char first = readAlpha();
        int ans = 1;
        bool inPrefix = true;
        for (int i = 1; i < n; ++i) {
            char c = nextChar();
            if (inPrefix && c == first) {
                ++ans;
            } else {
                inPrefix = false;
            }
        }
        writeInt(ans);
    }
    if (outPos > 0) fwrite(outBuf, 1, outPos, stdout);
    return 0;
}
