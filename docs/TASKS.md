---
status: active
last-verified: 2026-12-16
verified-by: 2026-12-16 台账瘦身（docs-governance，只改文档）：把 6 个已收口施工单分节（2026-11-30 v2.0 门禁、W3 / W4 / W5、2026-11-13 五角审查档 4/5、`## 二、V3.0 M3 施工单`）连同其 22 条 ✅ 条目**逐字**移入 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md) 并补 22 行检索索引（每条带 `<a id="task-<ID>">` 锚）；活跃层只剩 `K7` ⏸ 一条；分区由「一 / 二 / 三」改为「一 / 二」（跨仓指针表顺次上移，无外部引用该编号）。此前：2026-12-16 `TASKS-SUSPEND-MERGE` 台账处置（只改文档）：`K7`（`RegisterBenchmark` 零生产调用）挂起时间戳更新至 2026-12-16（主任决定继续挂起，不关闭），原文与重开条件保留。此前：2026-12-15 `TASKS-SWEEP` 台账巡视（只改文档）：为 core 台账 `X-ANALYTICS-REGIME-ROUTE-MISSING-KEY` 补六字段映射，判定「本仓不另立新单」——缺陷已于 2026-12-01 随 `ANALYTICS-V2-W4-REGIME-STUDY` 缺陷修复收口（commit `ff0846b`），本环境复跑 `TestRegimeStudyUnknownLabelFails` / `TestRegimeOOSRoutingGuard` / `TestRegimeStudyThreeRegimes` 3 条全 PASS；未改业务代码；此前：2026-12-15 `SKILL-REPORT-SCHEMA`（`I-V40.P4` / `E-V40-2` analytics 腿）台账登记：契约与证据 2026-12-04 已在树上（`internal/analysis/skill_report.go` + `reports/v2/E-V40-2/`），本轮复核 `TestSkillReportSchema`（22 子用例）/ 两道 `TestV2Evidence` / `go build` / `go vet` / `gofmt -l .` / 全量 `go test -count=1 -p 1` 全绿（无 `ANALYTICS_TEST_DSN`，真库腿按设计 SKIP）；上游 `tellurion-agent:docs/TASKS.md` 条目仍 ⏸，待其对齐 `Output` 声明后自行重开；此前：2026-12-08 M4 全面收口轮（`ANA-MIGRATION-REPLAY-ORDER` 修复：三条 analysis_type 快照改 NOT VALID + 链尾 VALIDATE，非空库重放由红转绿、新增 `TestPGAnalysisTypeCheckIsValidated` 并做删 VALIDATE 破坏验证；本仓 `-race` 全绿）；此前：2026-12-08 V3 M3 收口 Phase 0 `ANA-V3-M3-P0B-ANALYSIS-TYPE-CHECK`（analysis_type CHECK 补全、进程内护栏 + 真库落行腿、破坏验证）；2026-12-01 v2.0 W3 `ANALYTICS-V2-W3-WFA-SUMMARY`（`I-V27.P5/P6` / `E-V27-3`）收口 ✅（commit `e69679b`：`wfa_summary.go` 由逐折记录重算 OOS 分布/CI/参数漂移/失效折；`wfa_diff.go` 把差异分成「折窗口变了」与「折结果变了」并给好在哪/差在哪，`RollForwardWFARecords` + `VerifyRollingRecompute` 逐折 hash 比对；产物 `reports/v2/E-V27-3/wfa.md`，本次 7 折/完成 5/不可用 2/5 笔，rolling 7/7 一致，三条破坏验证真做真还原）；2026-12-01 v2.0 W3 `ANALYTICS-V2-W3-WFA-RECORD`（`I-V27.P4` / `E-V27-2` analytics 腿）收口 ✅（commit `b7f6934`：`internal/analysis/wfa_record.go` 消费折叠计划，逐折落请求/回执/指标/交易/快照身份/折 hash，`VerifyWFARecords` 四层比对任一不符即 `ErrWFARecordMismatch`；产物 `reports/v2/E-V27-2/{wfa.md,metrics.json,mutation.log}`，6 折 / 完成 4 / 不可用 2 / 4 笔交易，三条破坏验证真做真还原）；2026-12-01 v2.0 W4 `ANALYTICS-V2-W4-CALIBRATION`（`E-V06-2`）收口 ✅（commit `475be84`：独立 data 实例取真实 1d/qfq 快照，`process_calibration.go` 消费 kit GBM/OU + 诊断，三问报告落 `reports/v2/E-V06-2/calibration.md`；身份 404 / `data_version_registered=false` 时不复用、不声称重放；三条破坏验证真做真还原）；2026-12-01 v2.0 W4 `ANALYTICS-V2-W4-REGIME-STUDY` 缺陷修复（连带 core DD-10）：`regime_study.go` 的 OOS 路由对未登记标签不再 `nil[t]` 越界 panic，改为显式失败并点名可选集合（commit `ff0846b`）；`TestRegimeStudyUnknownLabelFails` / `TestRegimeOOSRoutingGuard` / 正控 `TestRegimeStudyThreeRegimes` 全绿，三条破坏验证真做真还原；2026-12-01 v2.0 W4 `ANALYTICS-V2-W4-GARCH`（`I-V14.P2`）收口 ✅（commit `c684fec`：kit `v0.6.0` 的 `statistics/process` 接上 GARCH/GJR 的 MLE + 条件波动生成 + `EvaluateGARCHFacts`；`E-V14-1` 新增 GARCH/GJR 两行并重录；`TestGARCH` 7 条全绿、stress 包 95.3%、garch.go 97.4%；三条破坏验证真做真还原）；**已知外因红**：并发提交 `3cf0c77`（`I-V23.P4`）新增 `reports/v2/E-V23-2` 但未同步 `analyticsEvidenceIDs`，`go test ./internal/analysis` 的 `TestV2Evidence` 因此红（不属本条改动）；此前：2026-12-01 v2.0 W4 analytics 侧收口（`I-V14.P1/P3/P4/P5` `072de0f`、`I-V14.P6` `4606b35`、`I-V08.P5`+`I-V38.P3` `1c03105`；新证据 `E-V14-1/2/3`、`E-V08-3`、`E-V38-1`，收口跑全量 `go test ./...` 全绿；`I-V14.P2` 与 `E-V06-2` 挂起待 kit `I-V06.P1`）；此前：2026-11-30 K7 重开条件复核（不成立：RegisterBenchmark 生产调用方仍为 0，只有定义/测试/core 冻结守卫注释）+ 「动态选包 ADR」引用口径订正（目标 §9 已为「未起草·判定不起草」，不再写「待裁决」）；此前：2026-11-30 ANALYTICS-V2-P1C-ROLLING-CORRELATION ✅（commit `4e4eaee`：扩既有 `POST /api/analysis/correlation` 加滚动判定，响应 `rolling[]`/`max_corr`/`pass`/`method_version`=rolling-pearson.v1，样本不足新增 `409 insufficient_sample`；api-schema / ARCHITECTURE / dataflow 三件同步；analysis 包 81.1%、新增语句 100%，破坏验证真做真还原）；此前：2026-11-30 ODR-075 D3 落账（P1c 滚动相关性判定归本仓：`ANALYTICS-V2-P1C-ROLLING-CORRELATION` ⛔→⬜，扩既有 `POST /api/analysis/correlation` 加滚动窗口/阈值/`pass`/`method_version`，`pass` 仅作机器证据、决定权归门禁记录；Block Bootstrap 不立项——仅启动动态路由时触发，ADR 未立）；此前：2026-11-13 档 4/档 5 两单收口 ✅——`ANALYTICS-CI-GATES`：CI 起 `postgres:16` service + `pg_isready`，注入 `ANALYTICS_TEST_DSN`（临时库 `tellurion_analytics_test`，非部署库），库侧 **9 条**用例由 SKIP 转 PASS（带 DSN 112 PASS/1 SKIP，无 DSN 103 PASS/10 SKIP；余 1 条需 `ORCHESTRATION_TEST_DSN` 按设计 skip），迁移走内嵌 `Migrate`（CI 不另设迁移步），`-p 1` 避免 `Migrate` DDL 与并发事务真 deadlock（40P01 实测）；覆盖率门 **72%** = 隔离 PG 实测 **77.1%** 取整 77 - 5，如实边界：单文件最大影响 4.6 点（`sensitivity_test.go` ⇒ 72.5%），5 点余量防累计漂移、删到破坏编译的测试文件则 CI 步 EXIT=1 红；`AN-SERVICE-PROBE-NAME`：`SERVICE.md:80/:100` 与 `docs/runbook.md:236` 现状陈述改 `/healthz`，活跃文档 0 处把现状探针写成 `/health`。此前：2026-11-13 五角审查档 4 立单（只立单不施工）——新立 `ANALYTICS-CI-GATES`；档 5 新立 `AN-SERVICE-PROBE-NAME`；此前：2026-11-12 挂起任务处置批次（主任指令）——K7 维持 ⏸（零写者未变）；§一 补归档挂起腿指针（ANALYTICS-METRIC-DRIFT 真实 run artifact 腿，ADR-039 T2 前置）。此前： 2026-11-12 `X-DEP-BUMP-CONSUMERS` 回补 `govulncheck` 门（首轮 `19a2246` 只升 pin 未加门，本次补 CI 步并真做降版破坏验证）；W7 两单收口：`AN-GRACEFUL-SHUTDOWN` ✅（`signal.NotifyContext` + 10s 有界 drain + 两条真 listener 用例与真破坏验证）、`AN-REPORT-CONFLICT-409` ✅（`classify` 增 `409 report_conflict` + api-schema §2/§3 词表与幂等语义 + 用例与真破坏验证），原文与施工记录均移入归档；2026-11-11 全面审查 W7 台账立单（A5 授权）——新立 2 条六字段单，证据坐标引 ODR-072 / ODR-069（`tellurion-docs:docs/archive/odr/`）；W5-F6 原派的 `AN-READYZ-PROBE` 经实测证伪撤销（analytics compose 已是 HTTP `/healthz`，弱探针实属 strategy，见 ODR-072 订正注记）。此前 2026-11-11 `ANALYTICS-METRIC-DRIFT` ✅（跨仓 ADR-039 §3 D4-T2 量测前置：`testdata/core-run-metrics.golden.json`（`kind=synthetic_nav`，core 权威实现产出）+ `TestComputedMetrics_NoDriftAgainstCoreGolden` 三指标对拍 + 阈值边界用例；破坏验证真做真还原；真实 run artifact 腿 ⏸ 见归档重开条件）；QT-43 收口 ✅（2026-11-10：⑤ 三条判据逐条点名用例 + 真库/真 core 腿均已成立；剩余项逐条定性为 ⑥ 边界外或不可逆历史数据——token 跨仓分发、Migration 059 存量回填、R2 owner 已裁；SVC-AN-G3 维持 ⛔）；R1 偏差①收口（2026-11-10：core K4 按裁决 ⑲ 落地 404 `run_not_found` / 409 `run_result_incomplete` / 409 `run_result_failed` 三态码，本仓 `ResultReader` 按契约 code 映射、未知 409 fail-closed；3 条新用例 + 一条破坏验证真做真还原）；`SVC-AN-G3` ⛔ 前置复核（2026-11-10：core 非测试 Go 对 analytics 零命中，且 `SVC-CORE-AN-RETIRE` 结论为「保留并冻结」+ K7 生产写者为 0 ⇒ 无消费者，维持 ⛔）；QT-43 真 core 进程 + 真 PG invalid 行端到端实跑（2026-11-10：core 持久读面 200 `status=invalid` → 本仓 409 `run_result_invalid` + reasons 原样透传，反向对照 404 / 503 各一条，库与进程已清）；QT-43 复核（未落项与 2026-10-26 一字不差）；SVC-ORCH-G1 调用方腿（`SensitivityQueue` 携带 service token、`ANALYTICS_ORCHESTRATION_TOKEN` 接线，2026-11-09）；SVC-AN-G1/G2/G4 真库腿补齐（便携 PostgreSQL 16.2 @ 55432：/readyz 200→503→200、迁移重放、全套 -count=1 绿）；**2026-11-10 主任裁决 A（ADR-0005）**：本仓定位独立只读分析服务/参考实现，core `metrics`/`reporting` 不迁移（保留冻结），`SVC-AN-G3` 关闭、K7 挂起
---

# TASKS — tellurion-analytics 未完成项

> **归档说明（2026-11-11；2026-12-16 续）**：本文件已瘦身为「只装未做的事」。2026-11-10 及以前已收口（✅）的任务原文、施工记录、验收输出与破坏验证，已逐字移入 [`docs/archive/tasks-archive-2026-11.md`](archive/tasks-archive-2026-11.md)；2026-12 收口的条目（v2.0 W3 / W4 / W5 施工单、V3.0 M3 / M4 施工单等 22 条）在 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)。两个归档文件顶部各有「检索索引」表。检索：`grep -n "<任务ID或commit>" docs/archive/tasks-archive-2026-*.md`。
>
> 状态：`⬜ 待做` / `🔶 进行中` / `⛔ 阻塞（有未解除前置）` / `⏸ 挂起（外部依赖或已裁决暂不实施；**不计入开放项**，重开须另立单并满足该条「重开条件」）` / `✅ 完成（附日期，随即移入归档）`

## 一、未做 / 挂起 / 外部依赖

> 本节 = 本轮（2026-11-11）台账重整后剩下的挂起项（`K7`）。全面审查 W7 新立的 2 单（`AN-GRACEFUL-SHUTDOWN` / `AN-REPORT-CONFLICT-409`）已全部 ✅（2026-11-12，原文与施工记录见归档）；此前已收口 / 已关闭单的正文与施工记录全部在归档文件里。
>
> **归档挂起腿指针（2026-11-12 补）**：`ANALYTICS-METRIC-DRIFT` ✅ 但其**真实 run artifact 腿 ⏸**（合成夹具已落，真实 artifact 对拍是 ADR-039 T2 的前置）——重开条件见归档条目，本节不镜像正文。

### K7 · `RegisterBenchmark` 零生产调用 [P2] ⏸

- **① 目标**：为「基准登记」这个能力找到真实写消费者，或明确它长期不接。
- **② 上下文**：`SVC-AN-G3` 经 2026-11-10 主任裁决 A（`docs/adr/0005-独立只读参考实现-core不迁移.md`）关闭——本仓定位为独立只读分析服务 / 参考实现，core 不迁移 `metrics` / `reporting`，`SVC-CORE-AN-RETIRE` 结论为「保留并冻结」。因此 `RegisterBenchmark` 至今**没有生产调用方**，登记不伪造消费者。
- **③ 要求**：若重开——先有确定的写入方（core 报告面 / UI / 编排），再补真实调用腿与对拍，最后才把它从挂起转开放。
- **④ 约束与非目标**：不为「消灭零调用」造内部消费者；不因此重启 `SVC-AN-G3`。
- **⑤ 验收**：出现真实调用方且有一条端到端用例。
- **⑥ 边界**：本仓端点；消费者归属由立单时确定。
- **重开条件**：出现基准写消费者时**另立单**。
- **最近复核（2026-11-30）：不成立**。全仓 `RegisterBenchmark` 的命中只有三类——**定义**（`internal/analysis/store.go:18` 接口、`pgstore.go:213` 实现）、**测试**（`api_test.go` / `e2e_test.go` / `pgstore_test.go`）、**core 冻结守卫的注释**（`tellurion:internal/repoguard/analytics_impl_freeze_test.go:7` 明写「生产零调用」）；**生产调用方仍为 0**。没有任何仓新开「基准写入」需求 ⇒ 维持 ⏸。
- **最近复核（2026-12-16）：仍不成立**。主任 2026-12-16 决定继续挂起，不关闭（重开条件不变：出现基准写消费者时另立单）。

> **跨仓登记指针（2026-12-15 补）**：core 台账 `X-ANALYTICS-REGIME-ROUTE-MISSING-KEY` 归属本仓，**不另立新施工单**——缺陷已于 2026-12-01 随 `ANALYTICS-V2-W4-REGIME-STUDY` 的缺陷修复收口（commit `ff0846b`，本条见上）。六字段映射、验收与复跑结果见 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)「2026-12-15 跨仓登记」节。

## 二、跨仓指针（不在本仓，勿双写）

| 事项 | 去哪 |
|---|---|
| core 侧指标/报告实现（保留冻结）与退役结论 | `tellurion:docs/TASKS.md` |
| 编排侧调用与 token | `tellurion-orchestration:docs/TASKS.md` |

## 维护本文件

- **新增单**：写全六字段；六字段里必须显式引用**冻结契约的路径与节号**（契约仓的包路径、设计文档的节号），不许写"参考相关实现"。
- **派工前先证伪前提**：读码核对工单写的前提；不符就停下回报 + 给拆法，不硬做、不扩范围。
- **跨仓引用写 `repo:path`**（如 `tellurion:docs/TASKS.md`），不做可点击相对链接。
- **顺序纪律**：同一波次内撞同一批文件的单按单号串行，一单一 commit。
