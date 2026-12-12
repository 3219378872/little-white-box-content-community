---
id: EVD-20261212-relation-transactions
layer: evidence
title: 点赞、收藏与关注的事务回归
status: active
owner: agent
updated_at: 2026-12-12
scope: [unit, integration]
observed_commit: fd4769c543344b41f81933f30aefb5713b146124
result: passed
commands:
- make test ARGS=-count=1
- >-
  go test -race -tags=integration -count=3 -p 2 -timeout=10m
  -run 'Test(ConcurrentInteractionsAdvanceSequenceOncePerChange|InteractionCommandModel.*|LikeUnlikeIntegration|FavoriteListIntegration|UserFollowCommandIsAtomicAndIdempotent|PostCommandModel.*|CommentChangeAndCountRollBackTogether|PostRevisionConflict|CreatePostIdempotency)$'
  ./app/interaction/rpc/internal/{logic,model} ./app/user/rpc/internal/model ./app/content/rpc/internal/{logic,model}
artifacts:
- app/interaction/rpc/internal/logic/interaction_integration_test.go
- app/interaction/rpc/internal/model/interaction_models_integration_test.go
- app/user/rpc/internal/model/user_follow_model_integration_test.go
coverage:
- requirements: [CORE-030, CORE-031]
  paths: [app, pkg, proto, kitex_gen, integration, deploy, scripts, go.mod, go.sum, Makefile]
---

# 关系写入的重复请求与回滚

[社区核心实现映射](../implementation/IMP-community-core.md)中的三类关系使用数据库唯一键。
在隔离的 MySQL 和 Redis 上，五个包的定向竞态测试连续三轮通过。

- 同一用户对同一帖子并发点赞和收藏，每个目标状态各发五次。无关系时取消不产生事件，
  激活、取消和再次激活后，计数快照与事件序号只随实际变化前进。
- 同一关注关系重复建立或删除，双方人数与事件数只变一次。注入事件写入失败后检查事务回滚。

此记录只覆盖关系写入。独立执行的 `make check` 在 `govulncheck` 失败，
与起始版本的 22 个报告编号一致，依赖风险仍待处理。
