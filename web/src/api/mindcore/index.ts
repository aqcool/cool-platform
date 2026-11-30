// MindCore 服务 API 导出
// v1: 对应后端 api/mindcore/v1 的新版 API (REST)
export * from './v1';

// MindCore 只导出 AI 中台运行资产 API。
// session.ts 对接 trpc-agent-go 会话管理，不再维护 MindCore 自有消息历史表。
