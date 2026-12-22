/*
{
    "problem_name": "Arithmetic Subarray",
    "category": "Two Pointers / Hashing / Math",
    "time_complexity": "O(N * K) -> Per-j L2-cache SoA slope table (load factor <= 0.18) with Lemire divisibility check and zero-slope/bounds pruning.",
    "space_complexity": "O(N + active matched triples) -> ~1.05 MB static BSS; replaces both the 20.4 MB nxt matrix and global 2-point line table.",
    "formula_used": "Seed active matched triples (x -> j) into per-j table, match closest right hits (j -> y), maintain sliding window (y - head.pos + 1) - len <= k, ans = min(n, k + best_cnt)."
}
*/
#include <cstdio>
#include <cstdint>
#include <algorithm>
#include <vector>
#include <chrono>

using namespace std;

const int MAXN = 200005;
const int MAXK = 1505;
const int MAXH = 8192;

struct InEdge { int32_t d, cid, nxt, slot; };
struct Chain  { int32_t head, tail, len; };
struct Node   { int32_t pos, nxt; };

static int32_t a[MAXN];
static uint64_t inv_mul[MAXK];

static int32_t ht_key[MAXH];
static uint32_t ht_val[MAXH];   // bit 31: incoming chain, bit 30: matched on right
static uint32_t ht_stamp[MAXH];
static uint32_t cur_stamp = 0, hseed = 0;

static int32_t b_head[MAXK];
static vector<InEdge> ev;
static vector<int32_t> fev;
static vector<Chain> cv;
static vector<int32_t> fcv;
static vector<Node> nv;
static vector<int32_t> fnv;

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
    while (c && c <= ' ') c = nextChar();
    if (!c) return 0;
    int x = 0;
    while (c > ' ') { x = x * 10 + (c - '0'); c = nextChar(); }
    return x;
}

inline void flushOut() {
    if (opos) { fwrite(obuf, 1, opos, stdout); opos = 0; }
}

inline void writeInt(int x) {
    if (opos > (int)sizeof(obuf) - 16) flushOut();
    char tmp[12];
    int len = 0;
    do { tmp[len++] = (char)('0' + x % 10); x /= 10; } while (x);
    while (len) obuf[opos++] = tmp[--len];
    obuf[opos++] = '\n';
}

inline uint32_t hashSlope(int32_t d, uint32_t mask) {
    uint32_t h = ((uint32_t)d ^ hseed) * 0x9e3779b1u;
    return (h ^ (h >> 16)) & mask;
}

void initTables() {
    inv_mul[1] = 1;
    for (int s = 2; s < MAXK; s++) inv_mul[s] = (~0ULL) / (uint64_t)s + 1ULL;
    hseed = (uint32_t)chrono::steady_clock::now().time_since_epoch().count() ^ (uint32_t)(uintptr_t)&a;
}

inline int32_t allocNode(int32_t pos) {
    if (!fnv.empty()) {
        int32_t id = fnv.back(); fnv.pop_back();
        nv[id] = {pos, -1};
        return id;
    }
    int32_t id = (int32_t)nv.size();
    nv.push_back({pos, -1});
    return id;
}

inline int32_t allocChain(int32_t head, int32_t tail, int32_t len) {
    if (!fcv.empty()) {
        int32_t id = fcv.back(); fcv.pop_back();
        cv[id] = {head, tail, len};
        return id;
    }
    int32_t id = (int32_t)cv.size();
    cv.push_back({head, tail, len});
    return id;
}

inline void freeChain(int32_t cid) {
    for (int32_t cur = cv[cid].head; cur != -1; ) {
        int32_t nx = nv[cur].nxt;
        fnv.push_back(cur);
        cur = nx;
    }
    fcv.push_back(cid);
}

inline void pushEdge(int32_t b, int32_t d, int32_t cid) {
    int32_t id;
    if (!fev.empty()) {
        id = fev.back(); fev.pop_back();
        ev[id] = {d, cid, b_head[b], 0};
    } else {
        id = (int32_t)ev.size();
        ev.push_back({d, cid, b_head[b], 0});
    }
    b_head[b] = id;
}

void solve() {
    int n = readInt(), k = readInt();
    int32_t min_a = 1000000001, max_a = 0;
    for (int i = 0; i < n; i++) {
        int32_t v = readInt();
        a[i] = v;
        if (v < min_a) min_a = v;
        if (v > max_a) max_a = v;
    }
    if (k + 2 >= n || min_a == max_a) { writeInt(n); return; }

    int stride = k + 1, ring_sz = k + 2;
    fill(b_head, b_head + ring_sz, -1);
    ev.clear(); fev.clear();
    cv.clear(); fcv.clear();
    nv.clear(); fnv.clear();

    uint32_t ht_sz = 16;
    while (ht_sz < (uint32_t)(stride << 2)) ht_sz <<= 1;
    uint32_t mask = ht_sz - 1;

    int best_cnt = 2;
    int32_t ring_idx = 1;

    for (int j = 1; j < n - 1; j++) {
        if (++cur_stamp == 0) {
            fill(ht_stamp, ht_stamp + MAXH, 0u);
            cur_stamp = 1;
        }
        uint32_t st = cur_stamp;
        int32_t aj = a[j];
        int32_t hi_d = max_a - aj, lo_d = min_a - aj;
        bool seen_zero_l = false;

        // 1. Seed incoming active chains ending at (x -> j)
        int32_t in_list = b_head[ring_idx];
        b_head[ring_idx] = -1;
        for (int32_t e = in_list; e != -1; e = ev[e].nxt) {
            int32_t d = ev[e].d;
            if (d == 0) seen_zero_l = true;
            uint32_t pos = hashSlope(d, mask);
            while (ht_stamp[pos] == st) pos = (pos + 1u) & mask;
            ht_stamp[pos] = st;
            ht_key[pos] = d;
            ht_val[pos] = (uint32_t)ev[e].cid | 0x80000000u;
            ev[e].slot = (int32_t)pos;
        }

        // 2. Left scan: closest left hit x = j - s per integer slope d
        int limL = j < stride ? j : stride;
        const int32_t *pl = a + j;
        {
            int32_t d = aj - pl[-1];
            if (d == 0) {
                if (!seen_zero_l) {
                    seen_zero_l = true;
                    uint32_t pos = hashSlope(0, mask);
                    while (ht_stamp[pos] == st) pos = (pos + 1u) & mask;
                    ht_stamp[pos] = st; ht_key[pos] = 0; ht_val[pos] = 1u;
                }
            } else if (d <= hi_d && d >= lo_d) {
                uint32_t pos = hashSlope(d, mask);
                while (ht_stamp[pos] == st) {
                    if (ht_key[pos] == d) goto s1l_done;
                    pos = (pos + 1u) & mask;
                }
                ht_stamp[pos] = st; ht_key[pos] = d; ht_val[pos] = 1u;
            }
            s1l_done:;
        }
        for (int s = 2; s <= limL; s++) {
            int32_t diff = aj - pl[-s];
            if (diff == 0) {
                if (!seen_zero_l) {
                    seen_zero_l = true;
                    uint32_t pos = hashSlope(0, mask);
                    while (ht_stamp[pos] == st) pos = (pos + 1u) & mask;
                    ht_stamp[pos] = st; ht_key[pos] = 0; ht_val[pos] = (uint32_t)s;
                }
                continue;
            }
            uint32_t u = (uint32_t)(diff < 0 ? -diff : diff);
            uint64_t cm = inv_mul[s];
            if (u * cm < cm) {
                int32_t d = diff / s;
                if (d <= hi_d && d >= lo_d) {
                    uint32_t pos = hashSlope(d, mask);
                    while (ht_stamp[pos] == st) {
                        if (ht_key[pos] == d) goto left_done;
                        pos = (pos + 1u) & mask;
                    }
                    ht_stamp[pos] = st; ht_key[pos] = d; ht_val[pos] = (uint32_t)s;
                }
            }
            left_done:;
        }

        // 3. Right scan: match closest right hit y = j + s against per-j table
        int limR = (n - 1 - j) < stride ? (n - 1 - j) : stride;
        bool seen_zero_r = false;
        auto matchR = [&](int32_t d, int s) {
            uint32_t pos = hashSlope(d, mask);
            while (ht_stamp[pos] == st) {
                if (ht_key[pos] == d) {
                    uint32_t val = ht_val[pos];
                    if ((val & 0x40000000u) == 0) {
                        ht_val[pos] = val | 0x40000000u;
                        int y = j + s;
                        int32_t cid;
                        if (val & 0x80000000u) {
                            cid = (int32_t)(val & 0x3FFFFFFFu);
                            Chain &ch = cv[cid];
                            int32_t nid = allocNode(y);
                            nv[ch.tail].nxt = nid; ch.tail = nid; ch.len++;
                            while ((y - nv[ch.head].pos + 1) - ch.len > k) {
                                int32_t old = ch.head; ch.head = nv[old].nxt;
                                fnv.push_back(old); ch.len--;
                            }
                            if (ch.len > best_cnt) best_cnt = ch.len;
                        } else {
                            int x = j - (int)val;
                            int32_t n2 = allocNode(j), n3 = allocNode(y);
                            nv[n2].nxt = n3;
                            if ((y - x + 1) - 3 <= k) {
                                int32_t n1 = allocNode(x); nv[n1].nxt = n2;
                                cid = allocChain(n1, n3, 3);
                                if (best_cnt < 3) best_cnt = 3;
                            } else {
                                cid = allocChain(n2, n3, 2);
                            }
                        }
                        if (y < n - 1) {
                            int32_t yb = ring_idx + s;
                            if (yb >= ring_sz) yb -= ring_sz;
                            pushEdge(yb, d, cid);
                        } else {
                            freeChain(cid);
                        }
                    }
                    break;
                }
                pos = (pos + 1u) & mask;
            }
        };

        {
            int32_t d = pl[1] - aj;
            if (d == 0) { seen_zero_r = true; matchR(0, 1); }
            else if (d <= hi_d && d >= lo_d) matchR(d, 1);
        }
        for (int s = 2; s <= limR; s++) {
            int32_t diff = pl[s] - aj;
            if (diff == 0) {
                if (!seen_zero_r) { seen_zero_r = true; matchR(0, s); }
                continue;
            }
            uint32_t u = (uint32_t)(diff < 0 ? -diff : diff);
            uint64_t cm = inv_mul[s];
            if (u * cm < cm) {
                int32_t d = diff / s;
                if (d <= hi_d && d >= lo_d) matchR(d, s);
            }
        }

        // 4. Recycle unextended incoming chains
        for (int32_t e = in_list; e != -1; ) {
            int32_t nxt_e = ev[e].nxt;
            if ((ht_val[ev[e].slot] & 0x40000000u) == 0) freeChain(ev[e].cid);
            fev.push_back(e);
            e = nxt_e;
        }

        if (++ring_idx == ring_sz) ring_idx = 0;
    }

    int ans = best_cnt + k;
    if (ans > n) ans = n;
    writeInt(ans);
}

int main() {
    initTables();
    int t = readInt();
    while (t--) solve();
    flushOut();
    return 0;
}
