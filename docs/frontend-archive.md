# 前端原型归档

## 归档范围

本次归档记录 AIOps CMDB 前端原型的设计和实现情况。

原型目标：
- 基于 `docs/frontend-design.md` 生成一个可运行的前端界面。
- 先展示 AIOps CMDB 的核心产品气质，而不是完整业务功能。
- 重点体现总览、资产图谱、告警、AI 诊断和本地模型状态。

## 使用的 Skill

### ui-ux-pro-max

用途：
- 生成 AIOps CMDB 前端的视觉和交互方向。
- 选择暗色科技风控制台风格。
- 规划信息架构、核心页面、图表类型、响应式策略和可访问性要求。

本次采用的设计建议：
- 产品形态：Real-Time / Operations Dashboard
- 视觉风格：OLED Dark Mode
- 重点体验：高密度数据、关系图谱、AI 诊断、实时告警
- 图表建议：Streaming Area Chart、Line Chart with Highlights、Network Graph、Bullet Chart
- UX 要求：清晰 loading、可访问图标、移动端无横向滚动、图表提供文本/表格替代

### karpathy-guidelines

用途：
- 控制实现范围，避免过度设计。
- 只先完成可预览的 MVP 前端原型。
- 不引入后端、真实接口、复杂状态管理和图数据库连接。

采用原则：
- 简洁优先
- 精准修改
- 目标驱动执行
- 先做可验证原型

## 技术栈

### 前端框架

- React 18
- TypeScript
- Vite

### UI 和图标

- CSS 原生样式
- lucide-react 图标库

暂未引入：
- Tailwind CSS
- shadcn/ui
- React Flow
- ECharts / Recharts
- TanStack Table
- TanStack Query

原因：
- 当前阶段是第一版静态可视化原型。
- 先用最小依赖完成视觉方向验证。
- 后续进入真实交互和数据接入时，再逐步引入这些库。

### 工程工具

- npm
- TypeScript compiler
- Vite dev server
- Playwright CLI 截图验证

## 已生成文件

核心前端文件：
- `index.html`
- `package.json`
- `package-lock.json`
- `tsconfig.json`
- `vite.config.ts`
- `src/main.tsx`
- `src/App.tsx`
- `src/styles.css`

文档文件：
- `docs/frontend-design.md`
- `docs/frontend-archive.md`

仓库维护文件：
- `.gitignore`

## 页面内容

当前原型是单页控制台，包含：

### 左侧导航

- 总览
- 资产图谱
- 告警中心
- AI 诊断
- 知识库
- 变更记录
- 模型设置

### 模型状态卡片

展示：
- 本地模型：QwQ-32B / vLLM
- OpenAI-compatible 地址：`http://localhost:8000/v1`
- 在线状态
- 首 token 延迟示例

### 总览 KPI

展示：
- 活跃告警
- 受影响应用
- 资产健康度
- AI 已分析事件

### 资产关系图谱

展示模拟关系：
- `api.shop.com`
- `edge-gateway`
- `order-service`
- `payment-service`
- `db-order-prod-01`
- `redis-cart-prod`
- `node-prod-12`

图谱中突出：
- 数据库告警节点
- 应用依赖路径
- 高风险链路

### AI 诊断摘要

展示：
- 可能根因
- 影响范围
- 建议动作
- 生成故障报告入口

### 活跃告警

展示模拟告警：
- MySQL CPU 高
- 支付 API P95 延迟突增
- Redis 连接数接近阈值

### 异常趋势

展示模拟折线图：
- 告警趋势
- 异常点高亮
- AI 标记说明

### 运维状态卡片

展示：
- 知识命中
- 最近变更
- 资产覆盖
- 告警闭环率

## 视觉风格

设计方向：
- 暗色背景
- 青绿色主色
- 紫色 AI 强调
- 红/黄/绿状态表达
- 细线边框
- 克制发光
- 数据密度高但保持可读

重要约束：
- 不使用 emoji 作为结构图标。
- 图标统一使用 lucide-react。
- 卡片圆角控制在 8px。
- 移动端不出现横向滚动。
- 不做营销落地页，第一屏就是实际控制台。

## 响应式处理

桌面端：
- 左侧固定导航。
- 中间为 Dashboard 主内容。
- 图谱和 AI 诊断并排。
- 告警和趋势图并排。

中等屏幕：
- 导航折叠为图标宽度。
- KPI 变成两列。
- 图谱和 AI 面板上下排列。

移动端：
- 顶部横向滑动导航。
- 搜索、刷新、诊断按钮垂直排列。
- KPI 单列展示。
- 告警行变成紧凑布局。

## 验证记录

已执行：

```bash
npm run check
npm run build
```

结果：
- TypeScript 检查通过。
- Vite 生产构建通过。

截图验证：
- 使用 Playwright CLI 截取桌面尺寸。
- 使用 Playwright CLI 截取移动尺寸。
- 修复过移动端导航按钮被压缩成大横块的问题。

当前预览地址：

```text
http://localhost:5173/
```

启动命令：

```bash
npm run dev
```

## 当前限制

当前还是静态前端原型，尚未实现：
- 路由切换
- 后端 API 调用
- 真实告警数据
- 真实资产关系图谱
- vLLM/QwQ-32B 实际调用
- 登录权限
- 表格筛选排序
- 图谱拖拽缩放
- 模型配置保存

## 下一步建议

第一阶段继续完善前端闭环：
- 加入页面路由。
- 拆分组件结构。
- 增加模型设置页。
- 增加告警详情页。
- 增加 AI 诊断工作台。
- 用 React Flow 替换当前静态图谱。

第二阶段接入数据：
- 定义 mock API。
- 接入真实后端接口。
- 接入 vLLM OpenAI-compatible API。
- 将 AI 诊断结果固定成结构化 JSON。

第三阶段增强 AIOps 能力：
- 告警上下文组装。
- 资产依赖影响面分析。
- SOP/故障案例检索。
- AI 诊断证据链展示。
- 一键生成故障报告。
