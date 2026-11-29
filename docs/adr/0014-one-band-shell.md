# ADR 0014 — 一道顶栏：居中、弹性、可加

- **Status:** accepted
- **Date:** 2026-11-29
- **Amends:** ADR 0010（六个区域、会话层与 `mode` 派生保留；外壳形态、宽度与焦点顺序以本文为准）
- **Related:** ADR 0013（页面表与落点不动）、#212、#249、`docs/specs/ui.md`、`docs/ui-layout-rules.md`

## 背景

ADR 0010 把窗口定成四件套：轨道 240 + 顶栏 60 + 子导航 44 + 状态行 30。这套骨架把「位置」说了四遍——
轨道上的当前项、面包屑、子导航 tab、页面标题——而窗口最稀缺的一维是宽度：

- 默认窗口 1024×720，轨道吃掉 240（23.4%），舞台只剩 784×616。纸面的 760 仍装得下，但它被挤在轨道右边：纸面的中心比窗口中心右移 120；面板要 1144 的舞台才成列，于是 1024 只能浮层，1200/1280 的笔记本也一样。最小窗 720 时舞台 656，纸面压到 656，正文只剩 616。
- 设置区域 8 个 tab（写 6、忆 6）压在一条 44px 的通栏上，其中多数一天点不到一次；子导航在文档页又整条消失，高度忽有忽无。
- 状态行只在文档页出现，却按整窗通栏画一行 11px 的字。
- 轨道装的是菜单（六个动词 + 插件页分组），而真正要反复选的数据——笔记、卡片、摘录——在别的页面里。Anki 的主窗口只有一行工具入口（Decks / Add / Browse / Stats），没有常驻轨道、面包屑或状态行；它的侧栏只出现在 Browse 自己的窗口里，装牌组树、标签、保存的搜索——**被筛选的数据**，并且可收起。
- 页面被迫知道外壳的几何：`internal/ui/screens/recall/cards.go` 自己从窗口宽里减去 `RailWidth` / `RailCollapsed`，再算表格与筛选栏。加一个外壳，所有补偿它的页面都要跟着改。

2026-11-29 的评审确认方向：**保留一道顶栏，不要轨道**；中区导航要**居中**，整体用**弹性布局**，以后加区域、加页面不改骨架。

## 决定

### 一道栏

窗口只有一层常驻外壳：一条 52 DIP 的顶栏。轨道、子导航通栏、面包屑、状态行都不再存在。

```text
┌──────────────────────────────────────────────────────────────────────┐
│ ◇ Remit        今日 22   写 8   读 3   忆 19   统计   设置      ⌘K  ⋯ │ 52
├──────────────────────────────────────────────────────────────────────┤
│           舞台：每页按自己的 measure 居中（纸面 760 / 列表 860 /      │
│           设置 660 / 表格 1080），页面头、页内 tab 与内容同一条轴线   │
└──────────────────────────────────────────────────────────────────────┘
```

阅读会话与复习会话仍全屏接管，不画顶栏；浮层仍不是区域、不是落点。

### 三区弹性

顶栏是一条 `ui.Toolbar`（尾部控件自动进溢出菜单），里面三区：

| 区 | 内容 | 布局 |
|---|---|---|
| 左 | 品牌方标 + `Remit`，点击回今日 | `Grow(1)`、`Basis(0)`，内容靠左 |
| 中 | 六个区域，带计数徽章；以后加的区域、插件页入口也在这里 | `Shrink(1)`、`MinWidth(0)`，按内容宽，**组内居中**（`Justify(Center)`） |
| 右 | 搜索（`⌘K`）+ `⋯`（插件页、导入、设置等全局动作） | `Grow(1)`、`Basis(0)`，内容靠右 |

左右两区同权吸收剩余空间（`Grow(1)`、`Basis(0)`），中区只按内容宽、放不下时才收缩（`Shrink(1)`、`MinWidth(0)`），所以放得下时 tab 组在窗口里精确居中；加一个区域只让中区变宽，左右两区各让一半，视觉重心不动。中区是一个横向 `ui.ScrollHorizontal`（两侧与底部的滚动条隐藏）：内容窄于中区时 tab 组居中，超出时横向滚动，键盘聚焦的 tab 自动滚进视野；不换行、不压窄控件、不为顶栏新增断点。

区域项仍由 `ui.TabsBase` 提供键盘（整条一个 tab stop，←→ / Home / End），项的内容是「标签 + `ui.Badge`」，宽度由内容决定，**不写每项宽度的常量**。选中态沿用设计语言的 Mark 浅底 + 强调色字，下划线只在中区这条轨道内，不横贯窗口。

### 页内导航

子页不是第二道栏。只有当一个区域有多个页面时，页面在 H1 之下、动作行的下一行画一条 `kit.PageTabs`（包 `ui.TabsBase`）：

- 与页面同一 measure、同一条左边线；不画通栏底、不画横贯窗口的 hairline。
- 今日没有子页，不画；文档是「写」的详情态，不画。
- 忆（队列 / 卡片 / 类型 / 预设 / 历史 / 断链）、写（列表 / 搜索 / 标签 / 资产 / 模板 / 摘录树）、读（队列 / 归档）、统计（总览 / 热力 / 预测）、设置（8 页）都在这条线上。放不下时由 `kit.PageTabs` 内的横向 `ui.ScrollHorizontal` 滚动，不换行。
- 点击仍经 `setSub`，返回栈、深链接、插件 `when` 的 `area` / `sub` 不变。

### 居中与 measure

每个页面在自己的 measure 里居中：纸面 760、列表 860、设置 660、表格 1080、复习卡 680；左右留 `Gutter`（≤`BreakpointSmall` 取 `GutterNarrow`）。页面头（H1 + 本页动作）、页内 tab、内容、空态与卡片共用这一条 measure，不再各自漂移。默认 1024 窗口下纸面保持 760 的列、在窗口里居中（正文 664）；最小窗 720 下正文从 616 回到 680。

### 插件页与状态

- 插件页从轨道底部移进 `⋯` 的「插件页」分组，并进命令面板；深链接与 `pluginPlace` 不变。`contributes.pages` 没有页面时整组不建。
- 文档的字数 / 段数 / 卡片数 / 已保存 / 当前标签 / 第 N 段回到纸面题注（标题下或编辑器脚注），不再占 30px 通栏。

### 不改

六个区域、`place{area, sub, plugin}`、`⌘1…⌘6`、会话层、浮层、深链接、插件契约与库格式都不动。这是一次外壳重排，不是路由或数据模型改判。

## 弹性规则

加东西时只改数据，不改骨架：

- **加区域**：`areaID` 加一个值、页面表加记录、`shell.Item` 列表加一行。顶栏读这个 slice，中区自动居中/滚动；不新增宽度常量、不新增断点。区域的计数值同样由数据给出，0 不画徽章。
- **加页面**：`pages.go` 加一条记录；页内 tab 由 `pagesOf(area)` 派生，顶栏不动。
- **加插件页**：只改 `contributes.pages`；`⋯` 的分组、命令面板与深链接自动有它，外壳不动。
- **加动作**：页面自己的动作画在页面头的动作位，与内容同 measure；只有跨页面的全局动作（搜索、插件页、导入）进顶栏右侧。
- 页面不再从 `c.Size()` 里减任何外壳宽度（删掉 `screens/recall/cards.go` 里两处 `RailWidth` / `RailCollapsed` 的补偿）；顶栏只影响高度，由舞台的 `Grow(1)` 承担。

## 理由

- **宽度是默认窗口的稀缺资源。** 去掉轨道，纸面在窗口里居中（中心回到 512）；面板成列的窗口门槛从 1384 降到 1144，1280 的笔记本从浮层变成真正的列；最小窗的正文从 616 到 680（+10.4%）。高度上，文档页从 784×630 变为 1024×668；子页从 784×616 变为 1024×668（页内 tab 在内容里，约 32px，仍略高于今天的 616）。
- **一道栏只做一件事。** 区域切换是位置，页内 tab 是视图，页面动作是动作；三者各归其位，不再互相重复。
- **居中不是装饰。** 纸面是窗口的视觉轴；导航在它正上方居中，眼睛不必每次从左边一列重新找起。左右两区同权吸收空间，加区域时重心不漂。
- **弹性是加东西的成本。** ADR 0013 之前加一页要碰八张表；现在是一张页面记录，但加一个区域还要改轨道宽度、折叠与焦点顺序。顶栏中区从 slice 派生，以后只加记录。
- **与 Anki 的差别是对齐的。** Anki 的主窗口也是一行入口 + 内容；它的侧栏留给筛选数据，而且只属于 Browse。Remit 的「筛选数据」是页内的笔记列表、卡片表、摘录树，不是全局菜单。

## 后果

- `internal/ui/design`：`FrameHeight 60 → 52`；删 `RailWidth`、`RailCollapsed`、`SubnavHeight`、`StatusbarHeight`；`BreakpointNarrow` 留在仍需要它的页面规则里（如卡片表的筛选栏），不再由外壳读。
- `internal/ui/shell`：删 `rail.go`、`subnav.go`、`status.go`；`shell.go` 缩成「顶栏 + 舞台」，`topbar.go` 重写成三区；`Deps` 去掉 `Crumbs` / `OnCrumb` / `Status`，`State` 去掉 `Folded`；`Areas` / `Pages` 保留为数据入口。
- `internal/ui`：`stageWidth` 返回窗口宽（或删除）；`view.go` 的 shell 依赖与 `window.go` 的文档动作随切片刻；`pages.go` 的页面记录不变。
- `internal/ui/kit`：新增 `PageTabs`（tab + 计数 + 下划线动效，内部用 `ui.TabsBase`；注释列明查过哪些组件）。
- 焦点顺序变为：顶栏 → 页内 tab → 舞台（文档依次是编辑器 / 沟槽 / 面板）→ 浮层；状态行不再存在。
- 文档更新：`docs/ui-layout-rules.md` §2/§3、`docs/specs/ui.md` §1/§2/§4、`docs/specs/ui-inventory.md` 的 Shell 行；ADR 0010 的 Status 追加本文。
- 测试：轨道相关测试随轨道删除或改判——
  - `TestPaperKeepsItsMeasureAt1024` 保留：760 的列在任何外壳下都不缩。
  - 新增 `TestThePaperIsCenteredInTheWindowAt1024`（纸面中心 = 窗口中心 512）、`TestThePanelTakesAColumnAt1200`（1200 的窗口面板是列，不是浮层）、`TestThePaperWidensAt720`（正文 616 → 680）。
  - `TestRailCollapsesBelow980` → `TestAreaSwitcherCentersItsItems`：中区组在 1024 与 1440 都居中，加第 7 项后仍居中。
  - 新增 `TestAreaSwitcherRevealsTheChosenArea`：喂 12 个区域到 720 的窗口，按 End 后选中的 tab 仍在中区框内（横向滚动而不是裁掉）。
  - `TestRailCountsMatchTheQueues` → `TestAreaSwitcherCarriesTheQueues`：计数仍等于两个队列。
  - `TestTheRailKeepsItsWidth` 删除；`TestNoHorizontalScrollAt720` 保留，顶栏与页内 tab 都不得把窗口撑宽。
  - 新增 `TestPageTabsSwitchWithinTheArea`（忆：队列 → 卡片，落点变化、返回可回）、`TestPageTabsStayWithinTheMeasure`（tab 的框不宽于页面 measure）、`TestDocumentHasNoPageTabs`（沿用文档无子导航的既有断言）。

## 实施切片

每片一个 PR，squash 合并；先读 `.agents/skills/mygo-usage` / `mygo-components`，再动手。

| 片 | 内容 | 验收 |
|---|---|---|
| **S1 外壳** | 顶栏 52、三区；删轨道 / 面包屑 / 状态行；`stageWidth` 与 `recall/cards.go` 的外壳补偿删掉；页面拿到舞台宽 | `TestThePaperIsCenteredInTheWindowAt1024`、`TestThePanelTakesAColumnAt1200`、`TestAreaSwitcherCentersItsItems`、`TestAreaSwitcherRevealsTheChosenArea`、`TestAreaSwitcherCarriesTheQueues`、`TestNoHorizontalScrollAt720` |
| **S2 页内 tab** | `kit.PageTabs`；忆 / 写 / 读 / 统计 / 设置各自画在 H1 下；删 `subnav.go` | `TestPageTabsSwitchWithinTheArea`、`TestPageTabsStayWithinTheMeasure`、`TestDocumentHasNoPageTabs` |
| **S3 设置目录** | 8 页用页内 tab；宽窗可换成内容里的左目录（同一 measure），窄窗回退 tab | 8 页在两档尺寸都点到；切换不丢落点 |
| **S4 插件页入口** | `⋯` 的「插件页」分组 + 命令面板条目；删除轨道分组 | 一个 `contributes.pages` 的夹具在 `⋯` 与 `⌘K` 里都能到达，深链接仍落到同一落点 |
| **S5 文档状态** | 字数 / 段数 / 卡片 / 保存态进纸面题注；删状态行与 `StatusbarHeight` | 文档页保存后题注更新；1024 下纸面仍 760 |

## 不做什么

- 不做「外壳密度」偏好开关：两套壳就是两套测试与两倍维护；文档与全屏会话已经提供专注态。
- 不把导航只塞进 `⌘K`：导航仍要看得见，palette 只是加速。
- 不在顶栏再加第二行、不在页面内容上方再画通栏：需要第二个视图就画页内 tab。
- 不保留轨道作为回退入口；插件页、设置等低频去处由 `⋯` 与 palette 承担。

## 取代

- 取代 ADR 0010 的「骨架因此是导航轨 240 + 顶栏 60 + 子导航 44 + 状态行 30」、子导航与轨道分组、以及以轨道为先的焦点顺序；六个区域、会话不占区域、路由是一个落点、`mode` 派生与深链接口径保留。
- ADR 0013 的页面表、`place` 与按需拆屏不受影响；加页面仍是一条记录。
- `docs/specs/ui.md` §1 的四件套宽度与 §2 的「插件页 = 一条轨道项」、§4 的折叠数值由本文取代；S1 落地时同步改写。
- `docs/ui-layout-rules.md` §2 的宽度表与 §3 的「外壳四件」由本文取代；S1 落地时同步改写。
