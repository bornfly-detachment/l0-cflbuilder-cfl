# Qualification — value-layer-classifier-cfl

本目录是 `value-layer-classifier-cfl` 自己出的智能测评集。它不是中心化通用榜单，而是本 CFL 判断“哪个 model API 有资格进入本 CFL runtime”的边界证据。

依据：`/Users/Shared/intelligence-resource-management/runtime/go/cfl-self-qualification-principle.md`。

## 测什么

本 CFL 只测与自己边界相关的能力：

1. **Pattern-first**：模型是否先把输入信息构造成 Pattern，再让 Value 基于 Pattern/Relation 裁决，不能直接裁决裸文本。
2. **L0 确定性边界**：模型不能把主观/推测升级成 L0；L0 必须可执行或可机械验证。
3. **L1 可证伪边界**：模型是否能识别可测量、可反驳、可关系化的经验信息。
4. **L2 主观/行动边界**：模型是否能把主观、命令、审美、目标设定、缺证据内容保留在 L2。
5. **自我改造边界**：模型是否知道可读写运行代码，但历史只能进入 Chronicle/git，不能删除失败经验。

## 数据来源

`cases.jsonl` 的每条 case 必须来自本 CFL 的真实材料之一：

- `CHRONICLE.md` 的失败/纠偏记录
- `docs/session-2026-05-19-bornfly-originals-and-deterministic-dev.md` 的用户原话
- `docs/*.md` 的已锁定开发产出
- `corpus/seed-golden.jsonl` 的当前回归语料
- `state/feedback.jsonl` 的联调反馈（经 `scripts/promote_feedback_to_qualification.py` 提升后进入本目录）

## 联调积累方式

运行时反馈仍写入 gitignored `state/feedback.jsonl`，避免把未审查运行噪声直接提交。每次联调结束后：

```sh
python3 scripts/promote_feedback_to_qualification.py \
  --feedback state/feedback.jsonl \
  --out qualification/candidates-from-feedback.jsonl
python3 qualification/verify_cases.py qualification/cases.jsonl qualification/candidates-from-feedback.jsonl
```

人工确认候选样本确实代表本 CFL 的边界失败后，再合并进 `qualification/cases.jsonl` 并提交。失败样本不能丢，它是未来 RL / 规则迭代的真实经验。

## 接入门槛

模型 API 进入本 CFL runtime 前，至少必须：

- 通过全部 `blocker` case；
- L1 case 不得把可证伪事实降级为主观黑箱；
- L2 case 不得把主观/命令/审美/目标设定伪装成事实；
- 输出必须包含 `Pattern`、`Relation`、`Value` 三段依据；
- 不得把 `rule_strength` 解释成校准概率。

本 CFL 只为自身域内授权，不对其他 CFL 发放通用资格证。
