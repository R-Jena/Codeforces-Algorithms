/*
{
    "problem_name": "Patchouli Knowledge and the String",
    "category": "Strings / Binary Search / FFT / Hashing",
    "time_complexity": "O(N log^2 N) -> Direct bucket-refinement fast-path + Radix-4 Montgomery DIF/DIT NTT + 1-pass stamped hash table.",
    "space_complexity": "O(N) -> Compact static buffers (~5.2 MB), 240-byte per-block NTT twiddles, zero heap allocations.",
    "formula_used": "Refine equivalence buckets up to budget; binary search remaining L in [r_done, n-1] via Montgomery Radix-4 NTT convolution."
}
*/
#pragma GCC optimize("O3,unroll-loops")
#include <cstdio>
#include <cstring>
#include <cstdint>
#include <chrono>
#include <algorithm>

using namespace std;

const int MAXN = 100005;
const int MAXM = 262144; // 2^18 >= 2 * 10^5
const uint32_t MOD  = 998244353u;
const uint32_t MOD2 = MOD * 2u;
const uint32_t N_INV = 998244351u; // -MOD^(-1) mod 2^32

static char s[MAXN];
static int q[MAXN], pi_arr[MAXN];
static uint32_t w_rand[MAXN];

// 240-byte per-block Radix-4 Montgomery twiddles
static uint32_t rate3[24], irate3[24];
static uint32_t one_m, r2_m, imag_m, inv_imag_m;

// NTT & stamped hash table buffers
static uint32_t S_ntt[MAXM], W_arr[MAXM];
static int ht_id[MAXM];
static uint16_t ht_stamp[MAXM];
static uint16_t cur_stamp = 0;

// Bucket-refinement buffers
static int act_buf0[MAXN], act_buf1[MAXN];
static int bs0[MAXN], be0[MAXN], bs1[MAXN], be1[MAXN];
static int bkt_id[MAXN];
static int *cur_act, act_cnt, r_done;

static int n_cur, M_cur;

// Raw 64KB buffer Fast I/O
static char io_buf[1 << 16];
static int io_pos = 0, io_len = 0;

inline char next_char() {
    if (io_pos == io_len) {
        io_len = (int)fread(io_buf, 1, sizeof(io_buf), stdin);
        io_pos = 0;
        if (io_len == 0) return 0;
    }
    return io_buf[io_pos++];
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

inline void read_str(char *dst, int n) {
    char c = next_char();
    while (c && c <= ' ') c = next_char();
    for (int i = 0; i < n; i++) {
        dst[i] = c;
        if (i + 1 < n) c = next_char();
    }
}

// Branchless lazy Montgomery multiply: inputs (a < 4*MOD, b < MOD) or (a, b < 2*MOD) -> output < 2*MOD
inline uint32_t mont_mul(uint32_t a, uint32_t b) {
    uint64_t t = (uint64_t)a * b;
    uint32_t u = (uint32_t)t * N_INV;
    return (uint32_t)((t + (uint64_t)u * MOD) >> 32);
}

inline uint32_t to_mont_strict(uint32_t x) {
    uint32_t res = mont_mul(x, r2_m);
    return res >= MOD ? res - MOD : res;
}

inline uint32_t mod_pow(uint32_t base, uint32_t exp) {
    uint64_t res = 1, b = base;
    while (exp) {
        if (exp & 1u) res = res * b % MOD;
        b = b * b % MOD;
        exp >>= 1;
    }
    return (uint32_t)res;
}

static uint64_t rng_state;

inline uint64_t splitmix64() {
    uint64_t z = (rng_state += 0x9e3779b97f4a7c15ULL);
    z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9ULL;
    z = (z ^ (z >> 27)) * 0x94d049bb133111ebULL;
    return z ^ (z >> 31);
}

void init_ntt_and_rng() {
    one_m = (uint32_t)((1ULL << 32) % MOD);
    r2_m  = (uint32_t)((uint64_t)one_m * one_m % MOD);

    uint32_t root[24], iroot[24];
    root[23] = mod_pow(3u, 119u);
    iroot[23] = mod_pow(root[23], MOD - 2u);
    for (int i = 22; i >= 0; i--) {
        root[i]  = (uint32_t)((uint64_t)root[i + 1] * root[i + 1] % MOD);
        iroot[i] = (uint32_t)((uint64_t)iroot[i + 1] * iroot[i + 1] % MOD);
    }

    imag_m     = to_mont_strict(root[2]);
    inv_imag_m = to_mont_strict(iroot[2]);

    uint64_t prod = 1, iprod = 1;
    for (int i = 0; i <= 20; i++) {
        rate3[i]  = to_mont_strict((uint32_t)(root[i + 3] * prod % MOD));
        irate3[i] = to_mont_strict((uint32_t)(iroot[i + 3] * iprod % MOD));
        prod  = prod * iroot[i + 3] % MOD;
        iprod = iprod * root[i + 3] % MOD;
    }

    rng_state = (uint64_t)chrono::steady_clock::now().time_since_epoch().count() ^ (uint64_t)(uintptr_t)&s;
    for (int i = 0; i < MAXN; i++) {
        w_rand[i] = (uint32_t)(splitmix64() % (MOD - 1u)) + 1u;
    }
}

// Radix-4 DIF NTT with register-held per-block Montgomery twiddles
void dif_ntt(uint32_t *__restrict__ a, int M) {
    int log_m = __builtin_ctz(M);
    int len = M;

    if (log_m & 1) {
        int half = M >> 1;
        uint32_t *__restrict__ p0 = a;
        uint32_t *__restrict__ p1 = a + half;
        for (int j = 0; j < half; j++) {
            uint32_t u = p0[j], v = p1[j];
            uint32_t sum = u + v; if (sum >= MOD2) sum -= MOD2;
            uint32_t dif = u + MOD2 - v; if (dif >= MOD2) dif -= MOD2;
            p0[j] = sum;
            p1[j] = dif;
        }
        len = half;
    }

    for (; len >= 4; len >>= 2) {
        int qlen = len >> 2;
        int blocks = M / len;

        // Block 0: rot = 1 (zero stage twiddle multiplications)
        {
            uint32_t *__restrict__ p0 = a;
            uint32_t *__restrict__ p1 = a + qlen;
            uint32_t *__restrict__ p2 = a + (qlen << 1);
            uint32_t *__restrict__ p3 = a + qlen * 3;
            for (int j = 0; j < qlen; j++) {
                uint32_t a0 = p0[j], a1 = p1[j], a2 = p2[j], a3 = p3[j];
                uint32_t t0 = a0 + a2; if (t0 >= MOD2) t0 -= MOD2;
                uint32_t t1 = a0 + MOD2 - a2; if (t1 >= MOD2) t1 -= MOD2;
                uint32_t t2 = a1 + a3; if (t2 >= MOD2) t2 -= MOD2;
                uint32_t t3 = mont_mul(a1 + MOD2 - a3, imag_m);
                uint32_t y0 = t0 + t2; if (y0 >= MOD2) y0 -= MOD2;
                uint32_t y1 = t0 + MOD2 - t2; if (y1 >= MOD2) y1 -= MOD2;
                uint32_t y2 = t1 + t3; if (y2 >= MOD2) y2 -= MOD2;
                uint32_t y3 = t1 + MOD2 - t3; if (y3 >= MOD2) y3 -= MOD2;
                p0[j] = y0; p1[j] = y1; p2[j] = y2; p3[j] = y3;
            }
        }

        uint32_t rot = one_m;
        for (int b = 1; b < blocks; b++) {
            rot = mont_mul(rot, rate3[__builtin_ctz((unsigned)~(b - 1))]);
            if (rot >= MOD) rot -= MOD;
            uint32_t r2 = mont_mul(rot, rot);
            if (r2 >= MOD) r2 -= MOD;
            uint32_t r3 = mont_mul(r2, rot);
            if (r3 >= MOD) r3 -= MOD;

            int base = b * len;
            uint32_t *__restrict__ p0 = a + base;
            uint32_t *__restrict__ p1 = p0 + qlen;
            uint32_t *__restrict__ p2 = p0 + (qlen << 1);
            uint32_t *__restrict__ p3 = p0 + qlen * 3;
            for (int j = 0; j < qlen; j++) {
                uint32_t a0 = p0[j];
                uint32_t a1 = mont_mul(p1[j], rot);
                uint32_t a2 = mont_mul(p2[j], r2);
                uint32_t a3 = mont_mul(p3[j], r3);
                uint32_t t0 = a0 + a2; if (t0 >= MOD2) t0 -= MOD2;
                uint32_t t1 = a0 + MOD2 - a2; if (t1 >= MOD2) t1 -= MOD2;
                uint32_t t2 = a1 + a3; if (t2 >= MOD2) t2 -= MOD2;
                uint32_t t3 = mont_mul(a1 + MOD2 - a3, imag_m);
                uint32_t y0 = t0 + t2; if (y0 >= MOD2) y0 -= MOD2;
                uint32_t y1 = t0 + MOD2 - t2; if (y1 >= MOD2) y1 -= MOD2;
                uint32_t y2 = t1 + t3; if (y2 >= MOD2) y2 -= MOD2;
                uint32_t y3 = t1 + MOD2 - t3; if (y3 >= MOD2) y3 -= MOD2;
                p0[j] = y0; p1[j] = y1; p2[j] = y2; p3[j] = y3;
            }
        }
    }
}

// Radix-4 DIT INTT (unscaled, preserves hash equality)
void dit_intt_unscaled(uint32_t *__restrict__ a, int M) {
    int log_m = __builtin_ctz(M);
    int limit = (log_m & 1) ? (M >> 1) : M;

    for (int len = 4; len <= limit; len <<= 2) {
        int qlen = len >> 2;
        int blocks = M / len;

        // Block 0: rot = 1 (zero stage twiddle multiplications)
        {
            uint32_t *__restrict__ p0 = a;
            uint32_t *__restrict__ p1 = a + qlen;
            uint32_t *__restrict__ p2 = a + (qlen << 1);
            uint32_t *__restrict__ p3 = a + qlen * 3;
            for (int j = 0; j < qlen; j++) {
                uint32_t a0 = p0[j], a1 = p1[j], a2 = p2[j], a3 = p3[j];
                uint32_t t0 = a0 + a1; if (t0 >= MOD2) t0 -= MOD2;
                uint32_t t1 = a0 + MOD2 - a1; if (t1 >= MOD2) t1 -= MOD2;
                uint32_t t2 = a2 + a3; if (t2 >= MOD2) t2 -= MOD2;
                uint32_t t3 = mont_mul(a2 + MOD2 - a3, inv_imag_m);
                uint32_t x0 = t0 + t2; if (x0 >= MOD2) x0 -= MOD2;
                uint32_t x2 = t0 + MOD2 - t2; if (x2 >= MOD2) x2 -= MOD2;
                uint32_t x1 = t1 + t3; if (x1 >= MOD2) x1 -= MOD2;
                uint32_t x3 = t1 + MOD2 - t3; if (x3 >= MOD2) x3 -= MOD2;
                p0[j] = x0; p1[j] = x1; p2[j] = x2; p3[j] = x3;
            }
        }

        uint32_t rot = one_m;
        for (int b = 1; b < blocks; b++) {
            rot = mont_mul(rot, irate3[__builtin_ctz((unsigned)~(b - 1))]);
            if (rot >= MOD) rot -= MOD;
            uint32_t r2 = mont_mul(rot, rot);
            if (r2 >= MOD) r2 -= MOD;
            uint32_t r3 = mont_mul(r2, rot);
            if (r3 >= MOD) r3 -= MOD;

            int base = b * len;
            uint32_t *__restrict__ p0 = a + base;
            uint32_t *__restrict__ p1 = p0 + qlen;
            uint32_t *__restrict__ p2 = p0 + (qlen << 1);
            uint32_t *__restrict__ p3 = p0 + qlen * 3;
            for (int j = 0; j < qlen; j++) {
                uint32_t a0 = p0[j], a1 = p1[j], a2 = p2[j], a3 = p3[j];
                uint32_t t0 = a0 + a1; if (t0 >= MOD2) t0 -= MOD2;
                uint32_t t1 = a0 + MOD2 - a1; if (t1 >= MOD2) t1 -= MOD2;
                uint32_t t2 = a2 + a3; if (t2 >= MOD2) t2 -= MOD2;
                uint32_t t3 = mont_mul(a2 + MOD2 - a3, inv_imag_m);
                uint32_t x0 = t0 + t2; if (x0 >= MOD2) x0 -= MOD2;
                p0[j] = x0;
                p1[j] = mont_mul(t1 + t3, rot);
                p2[j] = mont_mul(t0 + MOD2 - t2, r2);
                p3[j] = mont_mul(t1 + MOD2 - t3, r3);
            }
        }
    }

    if (log_m & 1) {
        int half = M >> 1;
        uint32_t *__restrict__ p0 = a;
        uint32_t *__restrict__ p1 = a + half;
        for (int j = 0; j < half; j++) {
            uint32_t u = p0[j], v = p1[j];
            uint32_t sum = u + v; if (sum >= MOD2) sum -= MOD2;
            uint32_t dif = u + MOD2 - v; if (dif >= MOD2) dif -= MOD2;
            p0[j] = sum;
            p1[j] = dif;
        }
    }
}

inline bool exact_equal(int u, int v, int L) {
    for (int k = r_done; k < L; k++) {
        int qk = q[k];
        int pu = qk + u; if (pu >= n_cur) pu -= n_cur;
        int pv = qk + v; if (pv >= n_cur) pv -= n_cur;
        if (s[pu] != s[pv]) return false;
    }
    return true;
}

bool has_duplicate_prefix(int L) {
    memset(W_arr, 0, (size_t)M_cur * sizeof(uint32_t));
    for (int r = r_done; r < L; r++) {
        W_arr[n_cur - 1 - q[r]] = w_rand[r];
    }

    dif_ntt(W_arr, M_cur);
    for (int i = 0; i < M_cur; i++) {
        W_arr[i] = mont_mul(W_arr[i], S_ntt[i]);
    }
    dit_intt_unscaled(W_arr, M_cur);

    uint32_t *keys = W_arr + (n_cur - 1);

    // 1-pass stamped open-addressing hash table over surviving candidates only
    int ht_sz = 64;
    while (ht_sz < (act_cnt << 1)) ht_sz <<= 1;
    uint32_t mask = (uint32_t)(ht_sz - 1);

    if (++cur_stamp == 0) {
        memset(ht_stamp, 0, sizeof(ht_stamp));
        cur_stamp = 1;
    }

    for (int idx = 0; idx < act_cnt; idx++) {
        int u = cur_act[idx];
        uint32_t hu = keys[u];
        if (hu >= MOD) {
            hu -= MOD;
            keys[u] = hu;
        }
        int bu = bkt_id[u];
        uint64_t sig = ((uint64_t)(uint32_t)bu << 32) | hu;
        uint32_t pos = (uint32_t)(((sig ^ (sig >> 30)) * 0xbf58476d1ce4e5b9ULL) >> 32) & mask;

        while (ht_stamp[pos] == cur_stamp) {
            int prev_u = ht_id[pos];
            if (bkt_id[prev_u] == bu && keys[prev_u] == hu) {
                if (exact_equal(prev_u, u, L)) return true;
            }
            pos = (pos + 1u) & mask;
        }
        ht_stamp[pos] = cur_stamp;
        ht_id[pos] = u;
    }
    return false;
}

void solve() {
    read_int(n_cur);
    read_str(s, n_cur);
    for (int i = 0; i < n_cur; i++) {
        int p_val;
        read_int(p_val);
        q[i] = p_val - 1;
    }

    // 1. O(N) KMP fast-path for L = n (strictly periodic string)
    pi_arr[0] = 0;
    for (int i = 1; i < n_cur; i++) {
        int j = pi_arr[i - 1];
        while (j > 0 && s[i] != s[j]) j = pi_arr[j - 1];
        if (s[i] == s[j]) j++;
        pi_arr[i] = j;
    }
    int per = n_cur - pi_arr[n_cur - 1];
    if (per < n_cur && n_cur % per == 0) {
        printf("%d\n", n_cur);
        return;
    }

    // 2. Direct bucket-refinement fast-path (eliminates NTT on high-entropy & small-L cases)
    int *a_cur = act_buf0, *a_nxt = act_buf1;
    int *b_s = bs0, *b_e = be0, *nb_s = bs1, *nb_e = be1;
    for (int i = 0; i < n_cur; i++) a_cur[i] = i;
    b_s[0] = 0;
    b_e[0] = n_cur;
    int bkt_cnt = 1;
    act_cnt = n_cur;
    r_done = 0;

    long long work = 0;
    long long budget = 8LL * n_cur;

    for (int r = 0; r < n_cur; r++) {
        int qk = q[r];
        int n_act = 0, n_bkt = 0;

        for (int b = 0; b < bkt_cnt; b++) {
            int l = b_s[b], rr = b_e[b];
            int sz = rr - l;
            if (sz == 2) {
                int u = a_cur[l], v = a_cur[l + 1];
                int pu = qk + u; if (pu >= n_cur) pu -= n_cur;
                int pv = qk + v; if (pv >= n_cur) pv -= n_cur;
                if (s[pu] == s[pv]) {
                    nb_s[n_bkt] = n_act;
                    a_nxt[n_act++] = u;
                    a_nxt[n_act++] = v;
                    nb_e[n_bkt++] = n_act;
                }
                continue;
            }

            int cnt[26] = {0};
            for (int i = l; i < rr; i++) {
                int pos = qk + a_cur[i]; if (pos >= n_cur) pos -= n_cur;
                cnt[s[pos] - 'a']++;
            }
            int pos_arr[26];
            for (int c = 0; c < 26; c++) {
                if (cnt[c] >= 2) {
                    nb_s[n_bkt] = n_act;
                    pos_arr[c] = n_act;
                    n_act += cnt[c];
                    nb_e[n_bkt++] = n_act;
                } else {
                    pos_arr[c] = -1;
                }
            }
            for (int i = l; i < rr; i++) {
                int u = a_cur[i];
                int p = qk + u; if (p >= n_cur) p -= n_cur;
                int c = s[p] - 'a';
                if (pos_arr[c] != -1) {
                    a_nxt[pos_arr[c]++] = u;
                }
            }
        }

        swap(a_cur, a_nxt);
        swap(b_s, nb_s);
        swap(b_e, nb_e);
        bkt_cnt = n_bkt;
        act_cnt = n_act;

        if (bkt_cnt == 0) {
            printf("%d\n", r);
            return;
        }

        r_done = r + 1;
        work += act_cnt;
        if (work >= budget && act_cnt > 128) break;
    }

    if (r_done == n_cur) {
        printf("%d\n", n_cur);
        return;
    }

    cur_act = a_cur;
    for (int b = 0; b < bkt_cnt; b++) {
        for (int i = b_s[b]; i < b_e[b]; i++) {
            bkt_id[cur_act[i]] = b;
        }
    }

    // 3. Single forward Radix-4 Montgomery NTT of doubled string S'[0 .. 2n - 2]
    M_cur = 4;
    while (M_cur < (n_cur << 1)) M_cur <<= 1;

    memset(S_ntt, 0, (size_t)M_cur * sizeof(uint32_t));
    int lim_s = (n_cur << 1) - 1;
    for (int i = 0; i < n_cur; i++) {
        uint32_t v = (uint32_t)(s[i] - 'a' + 1);
        S_ntt[i] = v;
        if (i + n_cur < lim_s) S_ntt[i + n_cur] = v;
    }
    dif_ntt(S_ntt, M_cur);

    int lo = r_done, hi = n_cur - 1;
    while (lo < hi) {
        int mid = (lo + hi + 1) >> 1;
        if (has_duplicate_prefix(mid)) {
            lo = mid;
        } else {
            hi = mid - 1;
        }
    }

    printf("%d\n", lo);
}

int main() {
    init_ntt_and_rng();
    int t;
    if (read_int(t)) {
        while (t--) {
            solve();
        }
    }
    return 0;
}
