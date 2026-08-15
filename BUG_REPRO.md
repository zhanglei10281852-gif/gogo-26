# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

区域扩张后会从全球范围坍缩成反经线附近的窄带，请帮我修复。

对 [-180,180] 全经度框做很小扩张，或普通/跨反经线框扩张后总跨度达到 360° 时，BoundingBox 会回绕为 west>east 的小区域，导致区域告警漏掉内部火情。期望达到全球覆盖后稳定表示为 [-180,180]；未达到时继续保持普通框和跨线框语义。修复后保证 go test ./... 全绿。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gogo-26
- 仓库地址：https://github.com/zhanglei10281852-gif/gogo-26.git
- parent SHA：39098a924b0c040e9fcc474d3402ac7f3427e241

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gogo-26.git bug-repro
cd bug-repro
git checkout --detach 39098a924b0c040e9fcc474d3402ac7f3427e241
go test ./geo ./alert -run "^(TestBoundingBoxExpandSaturatesFullLongitude|TestGlobalExpandedRegionRoutesIncident)$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./geo ./alert -run "^(TestBoundingBoxExpandSaturatesFullLongitude|TestGlobalExpandedRegionRoutesIncident)$" -count=1 -v
=== RUN   TestBoundingBoxExpandSaturatesFullLongitude
=== RUN   TestBoundingBoxExpandSaturatesFullLongitude/global_box_with_small_expansion
    bounding_box_expand_public_test.go:42: longitude interval = [179,-179], want [-180,180]
=== RUN   TestBoundingBoxExpandSaturatesFullLongitude/ordinary_box_expands_beyond_360_degrees
    bounding_box_expand_public_test.go:42: longitude interval = [179,-179], want [-180,180]
=== RUN   TestBoundingBoxExpandSaturatesFullLongitude/dateline_crossing_box_expands_beyond_360_degrees
    bounding_box_expand_public_test.go:42: longitude interval = [-1.0000000000000284,1.0000000000000284], want [-180,180]
--- FAIL: TestBoundingBoxExpandSaturatesFullLongitude (0.00s)
    --- FAIL: TestBoundingBoxExpandSaturatesFullLongitude/global_box_with_small_expansion (0.00s)
    --- FAIL: TestBoundingBoxExpandSaturatesFullLongitude/ordinary_box_expands_beyond_360_degrees (0.00s)
    --- FAIL: TestBoundingBoxExpandSaturatesFullLongitude/dateline_crossing_box_expands_beyond_360_degrees (0.00s)
FAIL
FAIL	firescope/geo	0.003s
=== RUN   TestGlobalExpandedRegionRoutesIncident
    region_expand_public_test.go:67: global expanded region routed 0 alerts, want 1; expanded box: {South:-35.00000000000001 West:-175 North:35.00000000000001 East:-165}
--- FAIL: TestGlobalExpandedRegionRoutesIncident (0.00s)
FAIL
FAIL	firescope/alert	0.003s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./geo ./alert -run "^(TestBoundingBoxExpandSaturatesFullLongitude|TestGlobalExpandedRegionRoutesIncident)$" -count=1 -v
=== RUN   TestBoundingBoxExpandSaturatesFullLongitude
=== RUN   TestBoundingBoxExpandSaturatesFullLongitude/global_box_with_small_expansion
    bounding_box_expand_public_test.go:42: longitude interval = [179,-179], want [-180,180]
=== RUN   TestBoundingBoxExpandSaturatesFullLongitude/ordinary_box_expands_beyond_360_degrees
    bounding_box_expand_public_test.go:42: longitude interval = [179,-179], want [-180,180]
=== RUN   TestBoundingBoxExpandSaturatesFullLongitude/dateline_crossing_box_expands_beyond_360_degrees
    bounding_box_expand_public_test.go:42: longitude interval = [-1.0000000000000284,1.0000000000000284], want [-180,180]
--- FAIL: TestBoundingBoxExpandSaturatesFullLongitude (0.02s)
    --- FAIL: TestBoundingBoxExpandSaturatesFullLongitude/global_box_with_small_expansion (0.01s)
    --- FAIL: TestBoundingBoxExpandSaturatesFullLongitude/ordinary_box_expands_beyond_360_degrees (0.00s)
    --- FAIL: TestBoundingBoxExpandSaturatesFullLongitude/dateline_crossing_box_expands_beyond_360_degrees (0.00s)
FAIL
FAIL	firescope/geo	0.136s
=== RUN   TestGlobalExpandedRegionRoutesIncident
    region_expand_public_test.go:67: global expanded region routed 0 alerts, want 1; expanded box: {South:-35.00000000000001 West:-175 North:35.00000000000001 East:-165}
--- FAIL: TestGlobalExpandedRegionRoutesIncident (0.02s)
FAIL
FAIL	firescope/alert	0.147s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

全球框小幅扩张、普通框和跨线框扩张饱和均覆盖全部经度；未饱和行为不回归；区域告警可匹配内部事件；双架构定向/全量/build/vet 通过。
