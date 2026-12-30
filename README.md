# DSA

[![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![CI](https://img.shields.io/github/actions/workflow/status/0xff-dev/introductionToAlgorithms/ci.yml?logo=github&logoColor=white&label=)](https://github.com/0xff-dev/introductionToAlgorithms/actions/workflows/ci.yml)

算法与数据结构练习，持续更新。

## 基础

- [经典算法](algorithm/README.md)
- [数据结构](datastructure/README.md)

## 练习

- [书籍习题](exercises/README.md)
- [LeetCode](leetcode/README.md)

## 测试

在仓库根目录运行。

```sh
make test
make test-algorithm
make test-datastructure
make test-exercises
make test-leetcode
make test-leetcode RANGE=1-500
```

也可以直接运行 `go test ./...`。
