/*
	{
	    "problem_name": "Subsegment Inversion",
	    "category": "Bit Manipulation / Hashing / Meet-in-the-Middle",
	    "time_complexity": "O(N * M) -> Three-regime dispatch: exact parity-pruned LUT for small M, SWAR 64-bit bitset XOR for small N, and 4x-unrolled 64-bit XOR hashing with in-place American Flag Sort and L2-resident probing.",
	    "space_complexity": "O(N + M) -> <= 4.3 MB peak across all regimes: <= 512 KB LUT (small M), <= 640 KB packed bitsets (small N), or in-place sorted 64-bit hashes with <= 207 KB weights and <= 512 KB versioned probe table.",
	    "formula_used": "Map s_i to t_i[k] = s_i[k-1] ^ s_i[k] (s_i[0]=s_i[m+1]=0), reducing single-subsegment inversion to Hamming distance 2. Every t_i has even parity; small M uses sum_{odd u} (S_u^2 - Q_u) / 4, small N uses exact word XOR popcount, and general (N, M) radix-partitions H(t_i) ^ W[p] by top B bits."
	}
*/
#include <algorithm>
#include <chrono>
#include <cstddef>
#include <cstdint>
#include <cstdio>
#include <cstring>
#include <utility>
#include <vector>

namespace {

char inBuf[1 << 16];
size_t inPos = 0, inLen = 0;

inline char nextChar() {
    if (inPos >= inLen) {
        inLen = fread(inBuf, 1, sizeof(inBuf), stdin);
        inPos = 0;
        if (inLen == 0) return 0;
    }
    return inBuf[inPos++];
}

inline int readInt() {
    char c = nextChar();
    while (c && (c < '0' || c > '9')) c = nextChar();
    int x = 0;
    while (c >= '0' && c <= '9') {
        x = x * 10 + (c - '0');
        c = nextChar();
    }
    return x;
}

inline uint64_t splitmix64(uint64_t& x) {
    uint64_t z = (x += 0x9e3779b97f4a7c15ULL);
    z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9ULL;
    z = (z ^ (z >> 27)) * 0x94d049bb133111ebULL;
    return z ^ (z >> 31);
}

inline uint32_t readBinMask(int m) {
    char c = nextChar();
    while (c != '0' && c != '1') c = nextChar();
    uint32_t mask = uint32_t(c & 1);
    int rem = m - 1;
    while (rem > 0) {
        if (inPos >= inLen) {
            inLen = fread(inBuf, 1, sizeof(inBuf), stdin);
            inPos = 0;
            if (inLen == 0) break;
        }
        int avail = int(inLen - inPos);
        int take = rem < avail ? rem : avail;
        const char* p = inBuf + inPos;
        for (int k = 0; k < take; ++k) {
            mask = (mask << 1) | uint32_t(p[k] & 1);
        }
        inPos += size_t(take);
        rem -= take;
    }
    return mask ^ (mask << 1);
}

inline void readBinBitset(int m, uint64_t* row) {
    char c = nextChar();
    while (c != '0' && c != '1') c = nextChar();
    uint32_t prev = uint32_t(c & 1);
    uint64_t acc = uint64_t(prev);
    int accBits = 1;
    int wIdx = 0;

    int rem = m - 1;
    while (rem > 0) {
        if (inPos >= inLen) {
            inLen = fread(inBuf, 1, sizeof(inBuf), stdin);
            inPos = 0;
            if (inLen == 0) break;
        }
        int avail = int(inLen - inPos);
        int take = rem < avail ? rem : avail;
        const char* p = inBuf + inPos;
        int k = 0;

        while (k < take && (accBits & 7)) {
            uint32_t b = uint32_t(p[k++] & 1);
            acc |= uint64_t(b ^ prev) << accBits;
            prev = b;
            if (++accBits == 64) {
                row[wIdx++] = acc;
                acc = 0;
                accBits = 0;
            }
        }
        for (; k + 8 <= take; k += 8) {
            uint64_t v;
            std::memcpy(&v, p + k, 8);
            uint32_t sb = uint32_t(((v & 0x0101010101010101ULL) * 0x0102040810204080ULL) >> 56);
            uint32_t tb = (sb ^ ((sb << 1) | prev)) & 0xFFu;
            prev = sb >> 7;
            acc |= uint64_t(tb) << accBits;
            accBits += 8;
            if (accBits == 64) {
                row[wIdx++] = acc;
                acc = 0;
                accBits = 0;
            }
        }
        for (; k < take; ++k) {
            uint32_t b = uint32_t(p[k] & 1);
            acc |= uint64_t(b ^ prev) << accBits;
            prev = b;
            if (++accBits == 64) {
                row[wIdx++] = acc;
                acc = 0;
                accBits = 0;
            }
        }
        inPos += size_t(take);
        rem -= take;
    }

    acc |= uint64_t(prev) << accBits;
    row[wIdx] = acc;
}

inline uint64_t readBinHash(int m, const uint64_t* w) {
    char c = nextChar();
    while (c != '0' && c != '1') c = nextChar();

    uint64_t h = 0;
    char prev = '0';
    h ^= w[0] & -uint64_t(c != prev);
    prev = c;

    int rem = m - 1;
    int j = 1;
    while (rem > 0) {
        if (inPos >= inLen) {
            inLen = fread(inBuf, 1, sizeof(inBuf), stdin);
            inPos = 0;
            if (inLen == 0) break;
        }
        int avail = int(inLen - inPos);
        int take = rem < avail ? rem : avail;
        const char* p = inBuf + inPos;
        int k = 0;
        for (; k + 3 < take; k += 4, j += 4) {
            char c0 = p[k], c1 = p[k + 1], c2 = p[k + 2], c3 = p[k + 3];
            h ^= w[j] & -uint64_t(c0 != prev);
            h ^= w[j + 1] & -uint64_t(c1 != c0);
            h ^= w[j + 2] & -uint64_t(c2 != c1);
            h ^= w[j + 3] & -uint64_t(c3 != c2);
            prev = c3;
        }
        for (; k < take; ++k, ++j) {
            char cur = p[k];
            h ^= w[j] & -uint64_t(cur != prev);
            prev = cur;
        }
        inPos += size_t(take);
        rem -= take;
    }

    h ^= w[m] & -uint64_t(prev == '1');
    return h;
}

struct Slot {
    uint64_t k;
    uint32_t v;
    uint32_t ver;
};

}  // namespace

int main() {
    int n = readInt();
    int m = readInt();
    if (n <= 1) {
        puts("0");
        return 0;
    }

    int L = m + 1;

    if (m <= 16 && (1u << L) <= uint32_t(n) * 4u) {
        uint32_t lim = 1u << L;
        std::vector<uint32_t> cnt(lim, 0);
        for (int i = 0; i < n; ++i) ++cnt[readBinMask(m)];

        uint64_t ans4 = 0;
        for (uint32_t u = 0; u < lim; ++u) {
            if (!__builtin_parity(u)) continue;
            uint64_t s = 0, q = 0;
            for (int p = 0; p < L; ++p) {
                uint64_t c = cnt[u ^ (1u << p)];
                s += c;
                q += c * c;
            }
            ans4 += s * s - q;
        }
        printf("%llu\n", (unsigned long long)(ans4 >> 2));
        return 0;
    }

    if (n <= 192) {
        int words = (L + 63) >> 6;
        std::vector<uint64_t> bits(size_t(n) * size_t(words), 0);
        for (int i = 0; i < n; ++i) {
            readBinBitset(m, bits.data() + size_t(i) * size_t(words));
        }

        uint64_t ans = 0;
        for (int i = 0; i < n; ++i) {
            const uint64_t* a = bits.data() + size_t(i) * size_t(words);
            for (int j = i + 1; j < n; ++j) {
                const uint64_t* b = bits.data() + size_t(j) * size_t(words);
                int diff = 0;
                for (int w = 0; w < words; ++w) {
                    uint64_t x = a[w] ^ b[w];
                    if (x) {
                        diff += __builtin_popcountll(x);
                        if (diff > 2) break;
                    }
                }
                if (diff == 2) ++ans;
            }
        }
        printf("%llu\n", (unsigned long long)ans);
        return 0;
    }

    uint64_t seed = uint64_t(std::chrono::steady_clock::now().time_since_epoch().count());
    seed ^= uint64_t(reinterpret_cast<uintptr_t>(&seed));

    std::vector<uint64_t> W(L);
    for (int j = 0; j < L; ++j) W[j] = splitmix64(seed);

    std::vector<uint64_t> rawH(n);
    for (int i = 0; i < n; ++i) rawH[i] = readBinHash(m, W.data());

    uint64_t estPairs = uint64_t(n) * uint64_t(L);
    int B = 0;
    while (B < 9 && (estPairs >> B) > 10000ULL) ++B;

    uint64_t ans2 = 0;

    if (B == 0) {
        std::sort(rawH.begin(), rawH.end());
        std::vector<uint32_t> pC(n);
        size_t k = 0;
        for (int i = 0; i < n;) {
            int j = i + 1;
            while (j < n && rawH[j] == rawH[i]) ++j;
            rawH[k] = rawH[i];
            pC[k] = uint32_t(j - i);
            ++k;
            i = j;
        }
        if (k <= 1) {
            puts("0");
            return 0;
        }

        size_t cap = 16;
        while (cap < k * size_t(L) * 2 + 16) cap <<= 1;
        size_t mask = cap - 1;
        std::vector<Slot> tab(cap, {0, 0, 0});

        for (size_t i = 0; i < k; ++i) {
            uint64_t a = rawH[i];
            uint32_t c = pC[i];
            for (int j = 0; j < L; ++j) {
                uint64_t key = a ^ W[j];
                size_t idx = size_t(key) & mask;
                while (true) {
                    if (tab[idx].ver == 0) {
                        tab[idx] = {key, c, 1};
                        break;
                    }
                    if (tab[idx].k == key) {
                        ans2 += uint64_t(tab[idx].v) * c;
                        tab[idx].v += c;
                        break;
                    }
                    idx = (idx + 1) & mask;
                }
            }
        }
    } else {
        int numB = 1 << B;
        int shift = 64 - B;

        uint32_t cntH[512] = {0}, cntW[512] = {0};
        for (int i = 0; i < n; ++i) ++cntH[rawH[i] >> shift];
        for (int j = 0; j < L; ++j) ++cntW[W[j] >> shift];

        uint32_t offH[513], curH[512], endH[512];
        uint32_t offW[513], curW[512], endW[512];
        offH[0] = offW[0] = 0;
        for (int b = 0; b < numB; ++b) {
            curH[b] = offH[b];
            offH[b + 1] = offH[b] + cntH[b];
            endH[b] = offH[b + 1];

            curW[b] = offW[b];
            offW[b + 1] = offW[b] + cntW[b];
            endW[b] = offW[b + 1];
        }

        for (int b = 0; b < numB; ++b) {
            while (curH[b] < endH[b]) {
                uint64_t v = rawH[curH[b]];
                int dst = int(v >> shift);
                if (dst == b) {
                    ++curH[b];
                } else {
                    std::swap(rawH[curH[b]], rawH[curH[dst]++]);
                }
            }
            while (curW[b] < endW[b]) {
                uint64_t v = W[curW[b]];
                int dst = int(v >> shift);
                if (dst == b) {
                    ++curW[b];
                } else {
                    std::swap(W[curW[b]], W[curW[dst]++]);
                }
            }
        }

        std::vector<uint32_t> pC(n);
        uint32_t writePos = 0;
        int neH[512], neW[512];
        int neHCnt = 0, neWCnt = 0;

        for (int b = 0; b < numB; ++b) {
            uint32_t s = offH[b], e = endH[b];
            uint32_t ns = writePos;
            if (s < e) {
                std::sort(rawH.data() + s, rawH.data() + e);
                uint64_t prev = rawH[s];
                uint32_t c = 1;
                for (uint32_t i = s + 1; i < e; ++i) {
                    if (rawH[i] == prev) {
                        ++c;
                    } else {
                        rawH[writePos] = prev;
                        pC[writePos] = c;
                        ++writePos;
                        prev = rawH[i];
                        c = 1;
                    }
                }
                rawH[writePos] = prev;
                pC[writePos] = c;
                ++writePos;
                neH[neHCnt++] = b;
            }
            offH[b] = ns;
            endH[b] = writePos;
            cntH[b] = writePos - ns;
            if (cntW[b] > 0) neW[neWCnt++] = b;
        }

        if (writePos <= 1) {
            puts("0");
            return 0;
        }

        size_t maxBucket = 0;
        for (int t = 0; t < numB; ++t) {
            size_t sz = 0;
            if (neHCnt <= neWCnt) {
                for (int idx = 0; idx < neHCnt; ++idx) {
                    int bh = neH[idx];
                    sz += size_t(cntH[bh]) * size_t(cntW[bh ^ t]);
                }
            } else {
                for (int idx = 0; idx < neWCnt; ++idx) {
                    int bw = neW[idx];
                    sz += size_t(cntH[bw ^ t]) * size_t(cntW[bw]);
                }
            }
            if (sz > maxBucket) maxBucket = sz;
        }

        size_t cap = 16;
        while (cap < maxBucket * 2 + 16) cap <<= 1;
        size_t mask = cap - 1;
        std::vector<Slot> tab(cap, {0, 0, 0});

        const uint64_t* hPtr = rawH.data();
        const uint32_t* cPtr = pC.data();
        const uint64_t* wPtr = W.data();
        Slot* tPtr = tab.data();

        for (int t = 0; t < numB; ++t) {
            uint32_t curVer = uint32_t(t + 1);
            if (neHCnt <= neWCnt) {
                for (int bi = 0; bi < neHCnt; ++bi) {
                    int bh = neH[bi];
                    int bw = bh ^ t;
                    if (cntW[bw] == 0) continue;
                    uint32_t hS = offH[bh], hE = endH[bh];
                    uint32_t wS = offW[bw], wE = endW[bw];
                    for (uint32_t i = hS; i < hE; ++i) {
                        uint64_t a = hPtr[i];
                        uint32_t c = cPtr[i];
                        for (uint32_t j = wS; j < wE; ++j) {
                            uint64_t key = a ^ wPtr[j];
                            size_t idx = size_t(key) & mask;
                            while (true) {
                                if (tPtr[idx].ver != curVer) {
                                    tPtr[idx] = {key, c, curVer};
                                    break;
                                }
                                if (tPtr[idx].k == key) {
                                    ans2 += uint64_t(tPtr[idx].v) * c;
                                    tPtr[idx].v += c;
                                    break;
                                }
                                idx = (idx + 1) & mask;
                            }
                        }
                    }
                }
            } else {
                for (int bi = 0; bi < neWCnt; ++bi) {
                    int bw = neW[bi];
                    int bh = bw ^ t;
                    if (cntH[bh] == 0) continue;
                    uint32_t hS = offH[bh], hE = endH[bh];
                    uint32_t wS = offW[bw], wE = endW[bw];
                    for (uint32_t i = hS; i < hE; ++i) {
                        uint64_t a = hPtr[i];
                        uint32_t c = cPtr[i];
                        for (uint32_t j = wS; j < wE; ++j) {
                            uint64_t key = a ^ wPtr[j];
                            size_t idx = size_t(key) & mask;
                            while (true) {
                                if (tPtr[idx].ver != curVer) {
                                    tPtr[idx] = {key, c, curVer};
                                    break;
                                }
                                if (tPtr[idx].k == key) {
                                    ans2 += uint64_t(tPtr[idx].v) * c;
                                    tPtr[idx].v += c;
                                    break;
                                }
                                idx = (idx + 1) & mask;
                            }
                        }
                    }
                }
            }
        }
    }

    printf("%llu\n", (unsigned long long)(ans2 >> 1));
    return 0;
}
