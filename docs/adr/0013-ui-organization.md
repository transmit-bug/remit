# ADR 0013 — UI 组织：一条页面记录、一个落点、按需拆屏

- **Status:** accepted
- **Date:** 2026-11-29
- **Supersedes:** ADR 0004（screen packages）、ADR 0009（where the screens live）
- **Amends:** ADR 0010（六个区域不变；路由字段与文件清单以本文为准）
- **Related:** #249–#253、ADR 0010

## 背景

26 个页面标识散在八张 switch 表里：加一页要改多处，枚举有而表里没有的页没有名字、没有标签、点不到。四个 helper 各返回表里一个字段的副本，插件页还共用一个落点——返回时落到「最后一次进入的插件页」，而不是进入处。

屏包被要求每个重写的屏都拆成 `State` / `Deps` / `View`，但装配层的一段视图也是合法的页面；规则比代码严，例外只能悄悄存在（`screens/recall/presets.go` 读 store）。ADR 0009 的文件清单已经漂了，因为它缓存的是一份目录结构。

## 决定

**一条页面记录。** `internal/ui/pages.go` 的页面表声明每页一次：区域、子页 ID、稳定名、标签、骨架、视图、加载、是否详情。路由、子导航、面包屑、轨道落点与链接落点都读它；加一页是一条记录加一个视图。

**一个落点。** `place{area, sub, plugin}` 是路由记下的地址；`pageAt` 解析页面（区域没有该页时回落到区域第一页），`setPlace` 是唯一写入点，返回栈按落点工作。插件页把插件页本身记进落点，所以两个插件页是两个落点。`overlay` 不是路由字段——浮层各有自己的状态。

**屏包按需拆。** 页面的视图可以是装配层的一个函数，也可以是 `internal/ui/screens/<name>` 的 `State` / `Deps` / `View`；只有当一个页面被重写、且边界能独立测试时才拆包。屏包 import `design`、`kit` 与 `internal/core` 的模型；写经 `Deps` 回装配层，不直接写 store；host 没交的读可以读 store，但要把它记成例外。

**页面骨架是声明。** `form` 记 paper / workspace / split；今天舞台还不按它排版，版面仍由页面视图决定（#251）。宽度与折叠规则在 `docs/ui-layout-rules.md`。

**深链是 `remit://`。** `today` / `read` / `recall` / `queue` / `note/{id}` / `card/{id}` / `search?q=`；`ShowToday` / `ShowRead` / `ShowRecall` / `land` 是入口，没有 hash 路由。

## 后果

- 加一页只改一条记录与一个视图；`pages_test.go` 守住声明一次、名字是契约、每页一键可达、两档尺寸都画得出。
- 屏包是选择，不是强制；装配层的小页不必为了形状造包。
- ADR 0004 / 0009 成为历史；ADR 0010 的六个区域继续，路由字段与文件清单以本文和代码为准。
