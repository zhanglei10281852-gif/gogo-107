# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

全部落在一条直线上的点集本来是没有三角化的，现在却被当成成功。tessera mesh -kind line -n 5 返回退出码 0，表格里 triangles 0、used vertices 0、mesh area 0、delaunay yes，而 verify 那一行写的是 the mesh has no triangles，euler characteristic 是 1，consistent 那一行写的是 the euler characteristic is 1, want 2 —— 一份自相矛盾的报告被当成正常输出打了出来，脚本按退出码判断会以为一切正常。接着 quality -kind line -n 5 退出码 1，错误是 an empty mesh has no shape to summarise，这句话把问题指向了质量统计，可真正的问题是那五个点根本共线；voronoi 同样报 a diagram needs a mesh with triangles。三角化本来应当在一开始就说清楚这件事。请修复共线点集被静默接受的问题，让三角化以错误报出并说明这些点落在一条直线上，同时保持点数不足、坐标非有限、重复点这三种既有校验，以及正常点集的三角形数、面积、Delaunay 性质与验证不变，并保证全量测试通过。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gogo-107
- 仓库地址：https://github.com/zhanglei10281852-gif/gogo-107.git
- parent SHA：8fe4d22c5ee44a6e5f86f93c320bdc34e0445c05

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gogo-107.git bug-repro
cd bug-repro
git checkout --detach 8fe4d22c5ee44a6e5f86f93c320bdc34e0445c05
go test ./internal/delaunay -run "^TestTriangulateReportsCollinearPoints$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/delaunay -run "^TestTriangulateReportsCollinearPoints$" -count=1 -v
=== RUN   TestTriangulateReportsCollinearPoints
    collinear_input_test.go:19: Triangulate accepted 5 collinear points and returned a mesh with 0 triangle(s)
--- FAIL: TestTriangulateReportsCollinearPoints (0.00s)
FAIL
FAIL	Tessera/internal/delaunay	0.003s
FAIL

```

stderr：

```text
warning: internal/delaunay/collinear_input_test.go has type 100755, expected 100644
warning: internal/delaunay/collinear_input_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/delaunay -run "^TestTriangulateReportsCollinearPoints$" -count=1 -v
=== RUN   TestTriangulateReportsCollinearPoints
    collinear_input_test.go:19: Triangulate accepted 5 collinear points and returned a mesh with 0 triangle(s)
--- FAIL: TestTriangulateReportsCollinearPoints (0.01s)
FAIL
FAIL	Tessera/internal/delaunay	0.120s
FAIL

```

stderr：

```text
warning: internal/delaunay/collinear_input_test.go has type 100755, expected 100644
warning: internal/delaunay/collinear_input_test.go has type 100755, expected 100644

```

## 通过条件

对全部共线的点集调用三角化时返回非 nil 错误且不返回网格，错误说明这些点落在一条直线上；mesh -kind line -n 5 退出码回到 1 并打出该错误而不是一张自相矛盾的表；quality 与 voronoi 在同一输入上给出的是同一个原因而不是空网格的下游症状；点数少于三、坐标非有限、重复点仍分别报错；网格与凸包面积一致、空外接圆性质、Verify 的五类检查、Euler 特征为二、同一输入两次三角化结果一致等既有行为不回归；定向测试、全量 go test ./... -count=1 与 go build ./... && go vet ./... 全部通过；校准与远端复跑均在 golang:1.22 linux/amd64 单架构完成。
