# 应用级布局规则

这套规则回答一个窗口怎么排，而不是某一屏怎么拼。页面在 `pages.go` 声明自己的 `form`；
宽度、居中、边距和最小窗口下的让位顺序都从 `internal/ui/design` 取。
窗口的外壳由 `internal/ui/shell` 一次画完：一条顶栏 + 舞台，屏不画边框，也不画第二道栏。

口径来源：`internal/ui/design/scale.go`、`internal/ui/shell/`；决定见
[ADR 0013](adr/0013-ui-organization.md)。`form` 今天只是声明元数据，舞台还不按它排版（#251）。

> **数值是参考，不是契约。** 本文的宽、高、断点、窗口尺寸是当前实现的参考；实现以
> `internal/ui/design` 的语义令牌与布局关系（cap / min / `Grow` / `Split` / `Scroll`）为准，
> 代码可以不等文档。外壳的决定见 [ADR 0014](adr/0014-one-band-shell.md)：一道顶栏 + 舞台，
> 没有轨道 / 子导航通栏 / 面包屑 / 状态行。每个有多个页面的区域在页面头下用 `kit.PageTabs`
> 切换，文档没有 tab；文档的状态在纸面题注里。

## 1. 三种骨架

| 骨架 | 用途 | 结构 |
|---|---|---|
| Paper `formPaper` | 笔记、统计、阅读、插件页 | `Scroll` → `Column(FillWidth, AlignItems Center, Padding)` → `Column(MaxWidth measure)` |
| Workspace `formWorkspace` | 文档（写 / 分栏 / 读） | 纸面（居中 measure）+ 可选面板：纸面与面板按份额分舞台（`ui.SplitPercent`，默认纸面 75%）；纸面的份额仍装得下 `PaperWidth + 2*Gutter` 时面板是列，否则浮在纸上（`ui.Overlay`）。中线可拖、双击复位，份额写进设置；文档里没有笔记列 |
| Split `formSplit` | 主从页（忆·类型） | 左侧 `NotesColumnWidth` 列 + 可拖中线 + 右侧正文（`ui.Split` / `SplitPercent`） |

列表类页面（笔记、标签、资产、模板、摘录树、读队列、忆队列、卡片表、设置）是 Paper 骨架换一个
measure（§2 的 `ListWidth` / `BrowseWidth` / `SettingsWidth`）。复习与阅读会话不是页面骨架：
它们全屏接管，结构见 §4。

全屏接管（`takingOver`：复习、阅读会话）与无库的欢迎页**不画外壳**，只保留会话自己的会话栏；
设置区没有库也画外壳——它是 app 的页，不是库的页（`App.framed`，`internal/ui/view.go:63`）。

空态、卡片、进度和总结都在同一个 measure 上，不再各自漂移。

## 2. 宽度与高度的参考

下面的数值是 `internal/ui/design/scale.go` 的当前取值，作为参考；它们是 cap、最小值和令牌，
不是固定列宽。页面列一律 `Grow(1)` + `MaxWidth(cap)`，分栏用 `ui.Split` / `SplitPercent`：

| 常量 | 值 | 用途 |
|---|---:|---|
| `FrameHeight` | 52 | 顶栏 |
| `BarHeight` | 44 | 格式条（文档面） |
| `BreakpointNarrow` / `BreakpointSmall` | 980 / 760 | 区域 tab 换成区域菜单 / 纸面与评分收紧（面板不随断点，见 §3） |
| `PaperWidth` | 760 | 笔记纸面、阅读、插件页 |
| `Gutter` / `GutterNarrow` | 48 / 20 | 纸面左右边距；读写两态在 ≤760 都取 `GutterNarrow`（那时块沟槽已改为段上一行，左边距不再给它让位） |
| `ReadingWidth` | 760 | 整篇阅读与分栏右侧 |
| `ReviewWidth` | 680 | 复习卡、会话栏与它自己的状态行 |
| `SummaryWidth` | 520 | 复习完成总结卡 |
| `ListWidth` | 860 | 行式列表页：笔记、搜索、标签、模板、摘录树、读队列、忆队列、历史 |
| `BrowseWidth` | 1080 | 表与两栏页：卡片表、资产、断链 |
| `SettingsWidth` | 660 | 设置八页、预设页、复习范围对话框 |
| `MessageWidth` | 520 | 库错误页与空态的短句 |
| `WelcomeWidth` | 640 | 欢迎页的卡（只此一处） |
| `NotesColumnWidth` | 260 | 主从页的左侧列（现在的用处是忆·类型 `ui.Split` 的初始宽；文档面已没有笔记列） |
| `FilterPaneWidth` | 200 | 卡片表左筛选栏 |
| `DisplayNarrow` | 30 | ≤760 的页面标题（`TypeDisplay 34` 降一档） |

文档面板的份额（默认 75%，范围 30–90%）是用户的偏好，存在 `settings.json` 的 `panel_share`，
不是 `design` 的常量；浮层在窄舞台上的最小宽 288 是屏幕自己的下限。屏内不得再写 `const width`。
需要新宽度时先加语义常量，再只在一个骨架里使用。
`About` 的 360 是独立小窗口的尺寸，不是页面 measure，留在窗口装配处。

## 3. 外壳（一道顶栏）

```text
┌──────────────────────────────────────────────────────────────┐
│ ◇ Remit     今日  写  读  忆  统计  设置      [搜索 ⌘K] [⋯]   │ 52  FrameHeight
├──────────────────────────────────────────────────────────────┤
│ 页面头（H1 + 本页动作）                                       │
│ 页内 tab（本区域的页面；≤980 仍在这一行，放不下时横向滚动）     │
│ 1,204 字 · 14 段 · 6 张卡 · 已保存 · #方法论 · 第 7 段         │ 文档面：纸面题注
│                                                              │
│                    舞台：纸面 / 列表 / 表格                   │ Grow(1)
│                                                              │
└──────────────────────────────────────────────────────────────┘
```

- **顶栏** 52：左是品牌（回到今日），中是区域 tab（`ui.TabsBase`，整条一个 tab stop，计数是徽章）；
  窗口 ≤980 或区域多于六个时中区换成 `ui.PopoverMenuButton`，菜单里是全部区域与计数。
  右是搜索（命令面板）与 `⋯`：导入 / 导出 / 设置 / 插件页 / `toolbar.overflow` 与 `note.overflow`。
- **页内 tab**：每个有多个页面的区域在 H1 下画一条 `kit.PageTabs`（包 `ui.TabsBase` + 计数 +
  强调色下划线），与页面同一 measure、同一条左边线；`ui.ScrollHorizontal` 让放不下的 tab
  横向滚动，不换行、不把窗口撑宽。今日没有子页，不画；文档是「写」的详情态，不画。
  点击仍经 `setSub`，返回栈、深链接、插件 `when` 的 `area` / `sub` 不变。
- **文档题注**：标题下、正文上的一行 `TypeCaption`——字数、段数、卡片数、阅读位置、标签、已保存。
  它随纸面 measure 换行，不再有窗口底部的状态行。
- **文档面板**：纸面与大纲 / 反链表按份额分栏，默认 75% 给纸面；中线可拖、双击复位，
  份额记忆在偏好里。份额装不下纸面 measure 时面板改为右缘浮层。

折叠规则（断点见 §2）：

1. 窗口 ≤980：区域 tab 换成区域菜单，标签进 `.Tooltip`；页内 tab 照旧在自己的 measure 内。
   文档面板成不成列不随断点，由纸面份额与舞台宽度算出（`panelFits`）。
2. 窗口 ≤760：纸面边距 `Gutter 48 → GutterNarrow 20`，页面标题 `TypeDisplay 34 →
   DisplayNarrow 30`（读写两态一样）；写作态的块沟槽从纸面左侧的 48 改到段落上方一行
   （`compactBlockRow`），复习四档评分排成 `ui.Grid` 两列。
3. 720×520：以上全部生效，顶栏尾部进 `⋯`；每个区域的页内 tab 在自己的 measure 里横向滚动；
   整窗不得横向滚动（`TestNoHorizontalScrollAt720`）。

## 4. 复习与会话

- 会话栏（Review / Reading、Scope、阅读等待数）在 `ReviewWidth` 内居中。
- 复习状态栏（剩余、进度、键位）也在 `ReviewWidth` 内居中。
- 完成总结卡 `MaxWidth(SummaryWidth)` + `AlignSelf(Center)`；不得再以
  `ReviewWidth` 的左边为起点。
- 卡面、评分、总结共用同一水平轴；垂直方向由可用空间 `Center()`，窄窗口只
  收紧外边距，不改变轴心。
- 会话不画外壳；`Esc` 退出，焦点回到进入处的控件。

## 5. 最小窗口 720×520

当前的让位顺序（参考；不是验收条件）：

1. 顶栏尾部动作进 `⋯`；区域 tab 换成区域菜单；品牌与搜索保留。
2. 页内 tab 在自己的 measure 内横向滚动，不换行、不加第二行。
3. 文档面板的份额放不下纸面 measure 时成 `ui.Overlay`（720 与 1024 都是这一档）；S05 的笔记列表
   自成一页，文档里没有笔记列。
4. 纸面：读写两态边距 48 → 20、标题降一档；measure 不缩。
5. 编辑器纸面的块沟槽改到段落上方一行（`compactBlockRow`），菜单高度按行下余量收，
   不越出窗口底部。
6. 复习四档评分排成两列，四档仍都在窗内且可点；再窄时才由组件自身换行。
7. 浏览表宽于窗口时由页面自身滚动，不让整窗出现横向滚动。

## 6. 组件映射

| 需要 | 组件 |
|---|---|
| 区域导航、计数、窄窗菜单 | `ui.TabsBase` + `Badge`（窄窗 `ui.PopoverMenuButton`） |
| 窗口动作行、overflow | 顶栏 `ui.Row` + 图标按钮 / `ui.Menu` |
| 页内导航 | `kit.PageTabs`（`ui.TabsBase` + `Badge` + `ui.ScrollHorizontal`） |
| 视图 / 队列切换 | `ui.SegmentedBase`（自定义紧凑外观） |
| 文档纸面与面板 | `ui.SplitPercent`（可拖、`SplitReset` 双击复位）+ 份额偏好；窄舞台 `ui.Overlay` |
| 文档题注（字数 / 段数 / 卡片 / 保存） | `Row` + `Text`（`TypeCaption`），在纸面内 |
| 主从页 | `ui.Split` / `SplitPercent`（忆·类型） |
| 页面滚动 | `ui.Scroll` |
| 纸面 / 表单 measure | `Column.MaxWidth` + `AlignItems(Center)` |
| 浮层 | `ui.DialogBase` / `Modal` / `Popover` / `Overlay` |

## 7. 现状与保留例外

已由一道顶栏与 design 收口：

- 一条 52 的顶栏（brand + 区域 tab + 搜索 / ⋯）+ 舞台；轨道、面包屑、子导航通栏、状态行都已删除。
- 每个区域的页面在页面头下用 `kit.PageTabs` 切换；文档与今日不画页内 tab。
- 文档的状态（字数 / 段数 / 卡片 / 保存态 / 标签 / 阅读位置）在纸面题注里，随保存更新。
- 文档面板与纸面按份额分栏（`ui.SplitPercent`）：默认 75% 给纸面，中线可拖、双击复位，
  份额写进 `settings.json`；纸面份额装不下 measure 时面板成右缘浮层。
- 七个页面宽度来源散落在各屏；现在统一到 `design`（§2）。
- 复习完成总结曾在 680 列内左对齐，视觉中心偏左约 84 DIP；现在是 `SummaryWidth` 居中
  （`TestSummaryCardIsCentered`）。
- 浏览页宽窗口下曾贴左；现在在 `BrowseWidth` 内居中。

保留例外：

- `About` 是独立 360×… 小窗，不是主窗口页面。
- 表格单元格编辑是内容能力缺口（#218），不是布局问题。
- 1024 的文档面是纸面 + 浮层：纸面保住 760 的 measure，面板是窗口右缘的 `ui.Overlay`；
  默认 75% 份额下约 1142 以上面板才是列（`TestPaperKeepsItsMeasureAt1024`、
  `TestPanelBecomesAnOverlayAt1024`、`TestPanelTakesAColumnOnAWideWindow`、
  `TestThePanelIsAProportionalSplit`）。
- 评分在 ≤760 是两列，不是四档一行。

## 8. 验收

- `TestAreaTabsChooseAnArea`、`TestAreaTabsCarryCounts`、`TestAreaTabsSitInTheMiddle`、
  `TestAreaMenuWhenTheBarCannotHoldThem`、`TestPluginTitleReplacesTheAreaTabs`：区域栏的键盘、
  计数、居中与窄窗菜单。
- `TestPageTabsSwitchWithinTheArea`、`TestRecallPageTabsSwitchWithinTheArea`：
  写与忆的页面在页内切换，`Esc` 回到离开时的页。
- `TestPageTabsStayWithinTheMeasure`、`TestRecallPageTabsStayWithinTheMeasure`、
  `TestAreaPageTabsStayWithinTheMeasure`、`TestRecallDrawsNoSubnavBand`：
  页内 tab 在 measure 内、只有一行，最小窗横向滚动；没有任何通栏。
- `TestPageTabsKeepTheAreaOnReload`、`TestAreaPageTabsGoBack`、`TestEveryAreaDrawsItsOwnPageTabs`：
  重新取数或返回后仍停在离开时的页，整窗只有页面自己的一行。
- `TestDocumentHasNoPageTabs`、`TestDocumentIsNotAPageTab`：文档不是页内的一页。
- `TestTheDocumentCaptionCarriesItsStatus`、`TestTheDocumentCaptionFollowsTheDocument`、
  `TestNoStatusBandAnywhere`：文档状态在纸面题注并随输入更新，没有窗口状态行。
- `TestThePanelIsAProportionalSplit`、`TestPaperKeepsItsMeasureAt1024`、
  `TestPanelBecomesAnOverlayAt1024`、`TestPanelTakesAColumnOnAWideWindow`：
  纸面 + 面板的份额分栏、双击复位、份额记忆与成列门槛。
- `TestGutterMovesAboveTheParagraphAt760`、`TestNarrowWindowDropsThePanel`：≤760 的纸面与浮层。
- `TestAppBarAtMinimumSize`、`TestOverflowMenuDrawsTheToolbarAndNoteSlots`：顶栏 52 与 720×520
  的 overflow。
- `TestSummaryCardIsCentered`：完成总结中心与窗口中心的误差 ≤ 1 DIP，1024×720 与 720×520 各跑一次。
- `TestNoHorizontalScrollAt720`、`TestMinimumSizeControls`、`TestChineseAtTheMinimumSize`：最小窗
  的整窗约束。
