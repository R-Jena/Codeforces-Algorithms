/*
	{
	    "problem_name": "Koshary II",
	    "category": "Math / Constructive Algorithms",
	    "time_complexity": "O(1) -> Constant-time closed-form range validation per test case.",
	    "space_complexity": "O(1) -> Zero dynamic allocations with 64 KB raw I/O buffers.",
	    "formula_used": "No adjacent equal steps exist iff max(c_1, c_2, c_3) <= ceil(k/2). Every integer sum in [L, R] is achievable where L = k + floor(k/2) (alternating 1,2) and R = 2k + floor((k+1)/2) (alternating 3,2)."
	}
*/
#include <cstdint>
#include <cstdio>

namespace {

char inBuf[1 << 16];
size_t inPos = 0, inLen = 0;

char outBuf[1 << 16];
size_t outPos = 0;

inline int64_t readInt() {
    while (true) {
        if (inPos >= inLen) {
            inLen = fread(inBuf, 1, sizeof(inBuf), stdin);
            inPos = 0;
            if (inLen == 0) return 0;
        }
        if (inBuf[inPos] >= '0' && inBuf[inPos] <= '9') break;
        ++inPos;
    }
    int64_t x = 0;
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

inline void writeAns(bool ok) {
    if (outPos > sizeof(outBuf) - 8) {
        fwrite(outBuf, 1, outPos, stdout);
        outPos = 0;
    }
    if (ok) {
        outBuf[outPos++] = 'Y';
        outBuf[outPos++] = 'E';
        outBuf[outPos++] = 'S';
        outBuf[outPos++] = '\n';
    } else {
        outBuf[outPos++] = 'N';
        outBuf[outPos++] = 'O';
        outBuf[outPos++] = '\n';
    }
}

}  // namespace

int main() {
    int64_t t = readInt();
    while (t--) {
        int64_t x = readInt();
        int64_t k = readInt();
        int64_t lo = k + (k >> 1);
        int64_t hi = (k << 1) + ((k + 1) >> 1);
        writeAns(x >= lo && x <= hi);
    }
    if (outPos > 0) fwrite(outBuf, 1, outPos, stdout);
    return 0;
}
