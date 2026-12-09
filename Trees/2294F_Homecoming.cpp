/*
{
    "problem_name": "Homecoming",
    "category": "Trees / DP / Centroid Decomposition",
    "time_complexity": "O(N' * K log N') -> Monochromatic contraction + exact 2-state pruning + leaf fast-path + SIMD-friendly DFS knapsack.",
    "space_complexity": "O(N + max_pruned_NK) -> Tightly packed dynamic arenas and compact uint16/uint8 local metadata.",
    "formula_used": "Contract c[u]==c[v] components; prune centroid BFS whenever min(rev_cost[v], branch_cost[v]) > k; shrink DFS budget lim strictly per depth."
}
*/
#include <cstdio>
#include <cstring>
#include <cstdint>
#include <vector>
#include <algorithm>

using namespace std;

const int MAXN = 200005;

// Original edges & reusable Forward Star graph
int eu[MAXN], ev[MAXN];
int head[MAXN], to[MAXN << 1], nxt[MAXN << 1], edge_cnt;
char label_str[MAXN];

// Contracted tree metadata
int cid[MAXN], c_wt[MAXN];
char c_char[MAXN];
uint8_t removed_node[MAXN];

// Centroid & pruned local tree metadata
int comp_nodes[MAXN], comp_parent[MAXN], sub_sz[MAXN], max_child[MAXN];
int child_start[MAXN], child_end[MAXN], child_to[MAXN];
uint8_t child_fw[MAXN];
int loc_wt[MAXN], loc_path_wt[MAXN], dpL_off[MAXN];
uint16_t loc_rev[MAXN], loc_branch[MAXN], dpL_len[MAXN];
int loc_depth[MAXN];

// Tightly packed reusable arenas (avoids 42 MB upfront static BSS penalty)
vector<int> dpL_arena;
vector<int> stack_arena;

int cur_k, global_ans;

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
    for (int i = 1; i <= n; i++) {
        dst[i] = c;
        if (i < n) c = next_char();
    }
}

inline void add_edge(int u, int v) {
    to[edge_cnt] = v;
    nxt[edge_cnt] = head[u];
    head[u] = edge_cnt++;
}

inline int dir_cost_char(char a, char b) {
    int d = (int)a - (int)b;
    return d < 0 ? d + 26 : d;
}

void dfsL(int u, int cur_off, int lim) {
    int *__restrict__ cur = stack_arena.data() + cur_off;
    if (dpL_len[u] > 0) {
        memcpy(dpL_arena.data() + dpL_off[u], cur, (size_t)dpL_len[u] * sizeof(int));
    }

    int nxt_off = cur_off + lim + 1;
    for (int i = child_start[u]; i < child_end[u]; i++) {
        int v = child_to[i];
        int w = child_fw[i];

        // Leaf fast-path: zero stack frame, zero nxt_dp memcpy
        if (child_start[v] == child_end[v]) {
            if (dpL_len[v] > 0) {
                memcpy(dpL_arena.data() + dpL_off[v], cur, (size_t)dpL_len[v] * sizeof(int));
            }
            if (lim >= w) {
                int add_w = loc_wt[v];
                for (int c = lim; c >= w; c--) {
                    int val = cur[c - w] + add_w;
                    if (val > cur[c]) cur[c] = val;
                }
            }
            continue;
        }

        int v_lim = lim - w;
        if (loc_rev[v] <= cur_k) {
            int need = cur_k - (int)loc_rev[v];
            if (need > v_lim) v_lim = need;
        }
        if (v_lim < 0) continue;

        int *__restrict__ nxt_dp = stack_arena.data() + nxt_off;
        memcpy(nxt_dp, cur, (size_t)(v_lim + 1) * sizeof(int));
        dfsL(v, nxt_off, v_lim);

        if (lim >= w) {
            int add_w = loc_wt[v];
            int cnt = lim - w;
            for (int c = 0; c <= cnt; c++) {
                int val = nxt_dp[c] + add_w;
                if (val > cur[c + w]) cur[c + w] = val;
            }
        }
    }
}

void dfsR(int u, int cur_off, int lim) {
    int *__restrict__ cur = stack_arena.data() + cur_off;
    int nxt_off = cur_off + lim + 1;

    for (int i = child_end[u] - 1; i >= child_start[u]; i--) {
        int v = child_to[i];
        int w = child_fw[i];

        // Leaf fast-path: evaluate directly against cur, then 0-1 knapsack merge
        if (child_start[v] == child_end[v]) {
            if (dpL_len[v] > 0) {
                int rem = cur_k - (int)loc_rev[v];
                const int *__restrict__ L = dpL_arena.data() + dpL_off[v];
                int best_extra = 0;
                for (int c1 = 0; c1 <= rem; c1++) {
                    int val = L[c1] + cur[rem - c1];
                    if (val > best_extra) best_extra = val;
                }
                int total = loc_path_wt[v] + best_extra;
                if (total > global_ans) global_ans = total;
            }
            if (lim >= w) {
                int add_w = loc_wt[v];
                for (int c = lim; c >= w; c--) {
                    int val = cur[c - w] + add_w;
                    if (val > cur[c]) cur[c] = val;
                }
            }
            continue;
        }

        int v_lim = lim - w;
        if (loc_rev[v] <= cur_k) {
            int need = cur_k - (int)loc_rev[v];
            if (need > v_lim) v_lim = need;
        }
        if (v_lim < 0) continue;

        int *__restrict__ nxt_dp = stack_arena.data() + nxt_off;
        memcpy(nxt_dp, cur, (size_t)(v_lim + 1) * sizeof(int));
        dfsR(v, nxt_off, v_lim);

        if (lim >= w) {
            int add_w = loc_wt[v];
            int cnt = lim - w;
            for (int c = 0; c <= cnt; c++) {
                int val = nxt_dp[c] + add_w;
                if (val > cur[c + w]) cur[c + w] = val;
            }
        }
    }

    if (dpL_len[u] > 0) {
        int rem = cur_k - (int)loc_rev[u];
        const int *__restrict__ L = dpL_arena.data() + dpL_off[u];
        int best_extra = 0;
        for (int c1 = 0; c1 <= rem; c1++) {
            int val = L[c1] + cur[rem - c1];
            if (val > best_extra) best_extra = val;
        }
        int total = loc_path_wt[u] + best_extra;
        if (total > global_ans) global_ans = total;
    }
}

void decompose(int entry) {
    // 1. Iterative BFS to find component weight, size, and centroid
    int qh = 0, qt = 0;
    comp_nodes[qt++] = entry;
    comp_parent[entry] = -1;
    int total_wt = c_wt[entry];

    while (qh < qt) {
        int u = comp_nodes[qh++];
        for (int e = head[u]; e != -1; e = nxt[e]) {
            int v = to[e];
            if (!removed_node[v] && v != comp_parent[u]) {
                comp_parent[v] = u;
                comp_nodes[qt++] = v;
                total_wt += c_wt[v];
            }
        }
    }

    if (total_wt <= global_ans) return;

    int comp_sz = qt;
    for (int i = comp_sz - 1; i >= 0; i--) {
        int u = comp_nodes[i];
        sub_sz[u] = 1;
        max_child[u] = 0;
    }
    for (int i = comp_sz - 1; i >= 1; i--) {
        int u = comp_nodes[i];
        int p = comp_parent[u];
        sub_sz[p] += sub_sz[u];
        if (sub_sz[u] > max_child[p]) max_child[p] = sub_sz[u];
    }

    int cen = entry;
    int best_bal = comp_sz;
    for (int i = 0; i < comp_sz; i++) {
        int u = comp_nodes[i];
        int bal = comp_sz - sub_sz[u];
        if (max_child[u] > bal) bal = max_child[u];
        if (bal < best_bal) {
            best_bal = bal;
            cen = u;
        }
    }

    // 2. Build pruned local tree rooted at cen using exact 2-state path cost bound
    qh = 0;
    qt = 0;
    comp_nodes[qt++] = cen;
    comp_parent[cen] = -1;
    loc_wt[0] = c_wt[cen];
    loc_path_wt[0] = c_wt[cen];
    loc_rev[0] = 0;
    loc_branch[0] = (uint16_t)(cur_k + 1);
    loc_depth[0] = 0;

    int pruned_wt = c_wt[cen];
    int max_d = 0;
    int ch_ptr = 0;
    int dpL_total = cur_k + 1;
    dpL_off[0] = 0;
    dpL_len[0] = (uint16_t)(cur_k + 1);

    while (qh < qt) {
        int u_lid = qh;
        int u = comp_nodes[qh++];
        char cu = c_char[u];
        int u_rev = loc_rev[u_lid];
        int u_base = u_rev < (int)loc_branch[u_lid] ? u_rev : (int)loc_branch[u_lid];
        int u_d = loc_depth[u_lid];

        child_start[u_lid] = ch_ptr;
        for (int e = head[u]; e != -1; e = nxt[e]) {
            int v = to[e];
            if (removed_node[v] || v == comp_parent[u]) continue;

            int wf = dir_cost_char(cu, c_char[v]);
            int wr = dir_cost_char(c_char[v], cu);
            int n_rev = u_rev + wr;
            int n_branch = u_base + wf;
            if (n_rev > cur_k && n_branch > cur_k) continue;

            int v_lid = qt++;
            comp_parent[v] = u;
            comp_nodes[v_lid] = v;
            loc_wt[v_lid] = c_wt[v];
            loc_path_wt[v_lid] = loc_path_wt[u_lid] + c_wt[v];
            loc_rev[v_lid] = (n_rev > cur_k) ? (uint16_t)(cur_k + 1) : (uint16_t)n_rev;
            loc_branch[v_lid] = (n_branch > cur_k) ? (uint16_t)(cur_k + 1) : (uint16_t)n_branch;
            loc_depth[v_lid] = u_d + 1;
            if (u_d + 1 > max_d) max_d = u_d + 1;

            if (n_rev <= cur_k) {
                int len = cur_k - n_rev + 1;
                dpL_off[v_lid] = dpL_total;
                dpL_len[v_lid] = (uint16_t)len;
                dpL_total += len;
            } else {
                dpL_len[v_lid] = 0;
            }

            pruned_wt += c_wt[v];
            child_to[ch_ptr] = v_lid;
            child_fw[ch_ptr] = (uint8_t)wf;
            ch_ptr++;
        }
        child_end[u_lid] = ch_ptr;
    }

    // 3. Run dual-order DFS knapsack only if pruned neighborhood can beat global_ans
    if (pruned_wt > global_ans) {
        if ((int)dpL_arena.size() < dpL_total) {
            dpL_arena.resize(dpL_total);
        }
        long long need_stack = (long long)(max_d + 1) * (cur_k + 1) - (long long)max_d * (max_d + 1) / 2 + 16;
        if ((long long)stack_arena.size() < need_stack) {
            stack_arena.resize((size_t)need_stack);
        }

        memset(stack_arena.data(), 0, (size_t)(cur_k + 1) * sizeof(int));
        dfsL(0, 0, cur_k);

        memset(stack_arena.data(), 0, (size_t)(cur_k + 1) * sizeof(int));
        dfsR(0, 0, cur_k);
    }

    // 4. Remove centroid and recurse on remaining subcomponents
    removed_node[cen] = 1;
    for (int e = head[cen]; e != -1; e = nxt[e]) {
        int v = to[e];
        if (!removed_node[v]) {
            decompose(v);
        }
    }
}

void solve() {
    int n, k;
    read_int(n);
    read_int(k);
    read_str(label_str, n);

    // 1. Add only monochromatic edges first for O(N) component contraction
    edge_cnt = 0;
    for (int i = 1; i <= n; i++) {
        head[i] = -1;
        cid[i] = -1;
    }
    for (int i = 0; i < n - 1; i++) {
        read_int(eu[i]);
        read_int(ev[i]);
        if (label_str[eu[i]] == label_str[ev[i]]) {
            add_edge(eu[i], ev[i]);
            add_edge(ev[i], eu[i]);
        }
    }

    int num_comp = 0;
    global_ans = 1;
    for (int i = 1; i <= n; i++) {
        if (cid[i] != -1) continue;
        int qh = 0, qt = 0;
        comp_nodes[qt++] = i;
        cid[i] = num_comp;
        while (qh < qt) {
            int u = comp_nodes[qh++];
            for (int e = head[u]; e != -1; e = nxt[e]) {
                int v = to[e];
                if (cid[v] == -1) {
                    cid[v] = num_comp;
                    comp_nodes[qt++] = v;
                }
            }
        }
        c_wt[num_comp] = qt;
        c_char[num_comp] = label_str[i];
        if (qt > global_ans) global_ans = qt;
        num_comp++;
    }

    if (k == 0 || num_comp == 1) {
        printf("%d\n", global_ans);
        return;
    }

    // 2. Rebuild Forward Star graph on contracted supernodes [0..num_comp-1]
    edge_cnt = 0;
    for (int i = 0; i < num_comp; i++) {
        head[i] = -1;
        removed_node[i] = 0;
    }
    for (int i = 0; i < n - 1; i++) {
        int u = cid[eu[i]];
        int v = cid[ev[i]];
        if (u != v) {
            add_edge(u, v);
            add_edge(v, u);
        }
    }

    cur_k = k;
    decompose(0);
    printf("%d\n", global_ans);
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
