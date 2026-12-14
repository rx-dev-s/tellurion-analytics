# TASKS 归档 — tellurion-analytics（2026-12）

> **本文件是 `docs/TASKS.md` 的按月历史归档，进 git、不删除**。收录范围 = 2026-12 已收口（✅）条目与跨仓登记映射，**逐字搬入、不改写**；后续月份另起 `tasks-archive-YYYY-MM.md`。
>
> **检索方式**：按任务 ID `grep -n "<ID>" docs/archive/tasks-archive-2026-12.md`；按 commit `grep -n "<sha>" docs/archive/tasks-archive-2026-12.md`；索引表在本节下方。

## 检索索引

| ID | 标题 | 收口日期 | commit / 正文所记哈希 | 证据链接 |
|---|---|---|---|---|
| X-ANALYTICS-REGIME-ROUTE-MISSING-KEY | regime 标签缺键 panic（core 台账登记，归属本仓） | 2026-12-01 | `ff0846b`（本环境克隆 = PR #2 `dd83686`） | [原文](#X-ANALYTICS-REGIME-ROUTE-MISSING-KEY)；`internal/analysis/regime_labels_test.go` |

---

## 2026-12-15 跨仓登记（`TASKS-SWEEP`）

<a id="X-ANALYTICS-REGIME-ROUTE-MISSING-KEY"></a>
### X-ANALYTICS-REGIME-ROUTE-MISSING-KEY · regime 标签缺键 panic（core 台账登记，归属本仓）✅ 2026-12-01（不另立新单）

> 来源：`tellurion:docs/TASKS.md` §六 `X-ANALYTICS-REGIME-ROUTE-MISSING-KEY`（DD-10 下游核查，归属本仓）。
>
> **结论：该 ID 在本仓不适用为新的施工单。** 缺陷已于 2026-12-01 随 `ANALYTICS-V2-W4-REGIME-STUDY` 的缺陷修复收口（见 `docs/TASKS.md` 该条「缺陷修复」段，commit `ff0846b`），按「完成即归档」规则不在活跃层另起未做项。下列六字段是把该 ID 映射回既有收口条目，**不是新需求**。

- **① 目标**：OOS 路由遇到「标签不在切片定义 `Labels` 内」时**显式失败并点名**，不得 `nil[t]` 越界 panic，也不得静默回落到基线参数包。
- **② 上下文**：`internal/analysis/regime_study.go` 的 `regimeOOS`（路由取键）与 `StudyRegimes` 入口校验；冻结口径见 `tellurion-docs:docs/design/v2-0-implementation-design.md` §1 `I-V08.P5`（`E-V08-3`），本单不消费 contracts 包（只用本仓内部 `RegimeStudyInput` / `RegimeLabels` 形状）。DD-10 修复 core 趋势斜率反序后 `bull`/`bear` 首次可达，暴露该假设。
- **③ 要求**：入口与路由两处都校验标签集合；错误信息点名缺失标签与可选集合（`(declared labels: …)`，字典序）；失败时不产出半份报告、不返回选中包；正控三值齐全必须正常出结果。
- **④ 约束与非目标**：**不回退默认包**（回退会把「参数包缺失」伪装成「用了别的口径」）；不 import core、不替 core 造路由；不改 core 的准入与标签来源。
- **⑤ 验收**：`go test ./internal/analysis -run 'TestRegimeStudyUnknownLabelFails|TestRegimeOOSRoutingGuard|TestRegimeStudyThreeRegimes' -count=1 -v` 三条全 PASS（2026-12-15 本环境实跑通过）；破坏验证三条（还原无检查取键 ⇒ panic 复现 / 改回退基线 ⇒ 假结论红 / `declaredLabelSet` 返回空 ⇒ 错误信息判据红）已在原收口时真做真还原。
- **⑥ 边界**：只改本仓路由与错误语义；regime 标签归 core，参数包选择口径不变。
