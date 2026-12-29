# 经典算法

| 主题 | 实现 | 复杂度与适用条件 |
| --- | --- | --- |
| 排序 | [冒泡](sort/bubble_sort.go)、[插入](sort/insert_sort.go) | 最坏时间 O(n²)，原地排序 |
| 排序 | [快排](sort/quick_sort.go)、[归并](sort/merge_sort.go)、[堆排序](sort/heap_sort.go) | 快排平均 O(n log n)，最坏 O(n²)。归并和堆排序最坏 O(n log n) |
| 排序 | [计数](sort/count_sort.go)、[基数](sort/radix.go) | 计数 O(n+k)，适合值域较小的非负整数，返回排序副本。基数按字节排序，支持有符号整数 |
| 字符串 | [朴素匹配、Rabin–Karp、KMP](stringmatch/string_match.go) | 朴素 O(nm)，KMP O(n+m)，Rabin–Karp 的滚动哈希为 O(n+m)，命中后比较原串，最坏 O(nm)。均返回全部匹配的字节下标 |
| 图 | [Bellman–Ford 和 Dijkstra](graph/shortest_path.go) | Bellman–Ford O(VE)，允许负边。此处的 Dijkstra O(V²+E)，要求边权非负 |
| 图 | [Kruskal 和 Prim](graph/minimum_spanning_tree.go)、[迷宫 BFS](graph/maze.go) | 最小生成树示例使用无向加权图。网格 BFS 使用四方向、单位步长 |
| 动态规划 | [零钱兑换、LCS、矩阵链乘法、钢条切割](dp/README.md) | 记下子问题的定义、初始状态和转移顺序 |
| 回溯 | [N 皇后](backtracking/n_queens.go)、[子集枚举](backtracking/subsets.go) | N 皇后逐行放置并剪枝。子集枚举有指数级搜索空间 |

## 待补

- [ ] 二分查找及边界查找
- [ ] 通用图 BFS、DFS
- [ ] 拓扑排序
- [ ] 贪心常用例子
