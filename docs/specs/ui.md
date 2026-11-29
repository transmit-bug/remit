# UI · 区域、页面与落点

现行口径。页面表在 `internal/ui/pages.go`，落点在 `internal/ui/area.go`，版面常量与折叠在
[`docs/ui-layout-rules.md`](../ui-layout-rules.md)，逐面组件在 [`ui-inventory.md`](ui-inventory.md)，
决定见 [ADR 0010](../adr/0010-app-shell-and-areas.md) 与 [ADR 0013](../adr/0013-ui-organization.md)。

## 1. 一个窗口，六个区域

一级是六个区域——**今日 / 写 / 读 / 忆 / 统计 / 设置**——加轨道底部一组插件页。区域回答
「做哪一类事」，页面回答「这一类里的哪一面」。

```text
rail 240（≤980 收成 64） | topbar 60 | subnav 44 | stage | status 30
```

阅读会话与复习会话全屏接管，不占区域、不进导航；`Esc` 退回进入处的控件。浮层（菜单、对话框、
命令面板）不是区域，也不是落点。

> 外壳形态另有 ADR 0014 的一道上栏（52 DIP，无轨道 / 子导航 / 状态行）；S1 尚未落地，本文按
> 当前代码写四件套，S1 落地时同步改写 §1、§2 与 §4。

## 2. 页面表

每页在 `pages.go` 声明一次：区域、子页 ID、稳定名（链接与插件契约拼写它）、标签、骨架、视图、
加载、是否详情。子导航、面包屑、轨道落点与链接落点都读这条记录。

| 区域 | 页面（稳定名） |
|---|---|
| 今日 | 无子页：区域本身就是今日队列 |
| 写 | 文档 `notes`（详情态，不进子导航）、列表 `list`、搜索 `search`、标签 `tags`、资产 `assets`、模板 `templates`、摘录树 `tree` |
| 读 | 队列 `queue`、归档 `archive` |
| 忆 | 队列 `queue`、卡片 `cards`、类型 `types`、预设 `presets`、历史 `history`、断链 `relink` |
| 统计 | 总览 `overview`、热力 `heatmap`、预测 `forecast` |
| 设置 | 外观 `appearance`、复习 `review`、预算 `budget`、快捷键 `keys`、插件 `plugins`、Agent `agent`、更新 `update`、关于 `about` |
| 插件 | 插件声明的页；一页一条轨道项，没有页面时整组不建 |

- 文档是「写」区的详情态：从列表进入、由面包屑或返回离开，子导航不列它。
- 今日没有子页，舞台拿回子导航的 44。
- 插件页把插件页本身记进落点（§3），所以两个插件页是两个地方。

## 3. 落点与返回

路由记的是 `place{area, sub, plugin}`：

- `pageAt` 解析页面；区域没有该页时回落到区域第一页。
- `setPlace` 是唯一写入点；`goTo` / `setArea` 都把解析后的落点交给它。
- 返回栈按落点工作：从插件页 B 返回到插件页 A，不是「最后一次进入的插件页」。
- `overlay` 不是路由字段；浮层各有自己的开关。

深链是 `remit://`：`today`、`read`、`recall`、`queue`、`note/{id}`、`card/{id}`、`search?q=`。
`read` / `recall` / `today` / `queue` 不接受路径或查询；未知目标拒绝。窗口入口是
`ShowToday` / `ShowRead` / `ShowRecall` / `ShowNote` / `ShowCard` / `Search` 与 `land`。

键盘：`⌘1…⌘6` 选六个区域；`Esc` 是一条阶梯——先退会话，再退页面，最后回区域第一页。

## 4. 宽度与折叠

宽度、断点、边距都从 `internal/ui/design` 取，页面不写自己的 `const width`。规则的全文与最小窗
的让位顺序在 [`docs/ui-layout-rules.md`](../ui-layout-rules.md)：轨道 240 / 64、顶栏 60、子导航
44、状态行 30；`BreakpointNarrow 980`、`BreakpointSmall 760`；最小窗 720×520 不出现横向滚动。

`form` 记页面声明的骨架（paper / workspace / split），今天它是声明元数据，舞台还不按它排版；
版面仍由页面视图决定（#251）。

## 5. 状态与写入

UI 是即时模式：状态在 app 的结构体里，`View` 读快照并返回。处理器在 UI 线程改状态、写 store，
然后重取快照；帧不碰 store，也不调用插件。列表与搜索是查询，不是把全库读进内存再过滤。

## 6. 组件优先

每个 UI 需求先问「哪个官方 MyGo 组件承载这个含义」；查不到才在 `internal/ui/kit` 包一层，并写下
查过哪些组件、为什么都不是这个含义。组件以 `go.mod` 的 MyGo 为准，不在这里写版本号；逐面映射
与验收测试见 [`ui-inventory.md`](ui-inventory.md)。

## 7. 今日

今日把读、摘、忆合成一张队列：顺序与截断由预算决定（`presets.budget`），超出预算的行带徽章。
口径见 [`GLOSSARY.md`](../../GLOSSARY.md) 的 Today 与 `internal/core/queue/today.go`。

## 8. 验收

- `TestEveryPageIsDeclaredOnce`：页面表没有重复或漏页。
- `TestThePageNamesAreTheContract`：稳定名改了就红。
- `TestEveryPageIsOneClickAway`：每个区域的行在两档尺寸下都能点到自己的页，区域的第一个词能带回该区。
- `TestEveryPageDrawsAtBothSizes`：1024×720 与 720×520 都画得出。
- `TestNoHorizontalScrollAt720`、`TestMinimumSizeControls`：最小窗的整窗约束。
