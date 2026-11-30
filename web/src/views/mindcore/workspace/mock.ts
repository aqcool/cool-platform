export const documents = [
  {
    id: 1,
    title: '产品功能规格说明书 (PRD) 模板',
    date: '2025/01/20',
    preview:
      '这是一个标准的产品功能规格说明书模板，包含了产品概述、用户角色、功能需求、非功能需求等核心章节...',
    content: `
      <p><strong>版本：</strong>V1.0 | <strong>最后更新：</strong>2025/01/20 | <strong>作者：</strong>产品团队</p>
      
      <h2>一. 产品概述</h2>
      <p>本项目旨在构建一个智能化的文档管理系统，通过AI技术提升文档的检索、分类和生成效率。</p>
      
      <h3>1.1 背景111111111111111</h3>
      <p>随着企业文档数量的激增，传统的文档管理方式已无法满足高效办公的需求。</p>
      
      <img src="https://images.unsplash.com/photo-1497215728101-856f4ea42174?ixlib=rb-1.2.1&ixid=MnwxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8&auto=format&fit=crop&w=1470&q=80" alt="Office" width="100%">

      <h3>1.2 目标</h3>
      <ul>
        <li><p>实现文档的自动分类与标签提取</p></li>
        <li><p>提供基于自然语言的智能搜索</p></li>
        <li><p>支持多人实时协作编辑</p></li>
      </ul>

      <h2>二. 用户角色22222222</h2>
      <table>
        <tbody>
          <tr>
            <th colspan="1" rowspan="1"><p>角色</p></th>
            <th colspan="1" rowspan="1"><p>描述</p></th>
            <th colspan="1" rowspan="1"><p>权限</p></th>
          </tr>
          <tr>
            <td colspan="1" rowspan="1"><p>普通用户</p></td>
            <td colspan="1" rowspan="1"><p>系统的主要使用者</p></td>
            <td colspan="1" rowspan="1"><p>创建、编辑、查看文档</p></td>
          </tr>
          <tr>
            <td colspan="1" rowspan="1"><p>管理员</p></td>
            <td colspan="1" rowspan="1"><p>系统维护者</p></td>
            <td colspan="1" rowspan="1"><p>用户管理、系统配置</p></td>
          </tr>
        </tbody>
      </table>

      <h2>三. 功能需求333333333333</h2>
      <h3>3.1 文档编辑444444444444</h3>
      <ul data-type="taskList">
        <li data-checked="true"><label><input type="checkbox" checked="checked"><span></span></label><div><p>支持 Markdown 语法</p></div></li>
        <li data-checked="true"><label><input type="checkbox" checked="checked"><span></span></label><div><p>支持富文本编辑</p></div></li>
        <li data-checked="false"><label><input type="checkbox"><span></span></label><div><p>支持实时协作 (开发中)</p></div></li>
      </ul>

      <h3>3.2 代码示例555555555555555</h3>
      <pre><code class="language-typescript">interface Document {
  id: string;
  title: string;
  content: string;
  author: User;
  createdAt: Date;
}</code></pre>
      
      <h2>四. 附录</h2>
      <blockquote>
        <p>注意：本文档仅供内部参考，严禁外传。</p>
      </blockquote>
    `,
  },
  {
    id: 2,
    title: '系统技术架构设计方案',
    date: '2025/01/22',
    preview:
      '本文档详细阐述了系统的技术架构设计，包括前端技术栈、后端微服务架构、数据库设计以及部署方案...',
    content: `
      <h1>系统技术架构设计方案</h1>
      <p><strong>版本：</strong>V1.0 | <strong>最后更新：</strong>2025/01/22 | <strong>作者：</strong>架构组</p>
      
      <h2>1. 总体架构</h2>
      <p>本系统采用前后端分离的架构模式，前端基于 Vue 3 + TypeScript，后端采用 Spring Cloud 微服务架构。</p>
      
      <h2>2. 技术选型</h2>
      <h3>2.1 前端技术栈</h3>
      <ul>
        <li><p>框架：Vue 3.x</p></li>
        <li><p>构建工具：Vite</p></li>
        <li><p>UI 组件库：Naive UI</p></li>
        <li><p>状态管理：Pinia</p></li>
      </ul>

      <h3>2.2 后端技术栈</h3>
      <ul>
        <li><p>核心框架：Spring Boot 3.x</p></li>
        <li><p>微服务：Spring Cloud Alibaba</p></li>
        <li><p>数据库：MySQL 8.0, Redis 7.0</p></li>
      </ul>

      <h2>3. 数据库设计</h2>
      <pre><code class="language-sql">CREATE TABLE users (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  username VARCHAR(50) NOT NULL,
  email VARCHAR(100),
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);</code></pre>

      <h2>4. 部署方案</h2>
      <p>采用 Docker 容器化部署，通过 K8s 进行编排管理。</p>
    `,
  },
  {
    id: 3,
    title: '项目启动会会议纪要',
    date: '2025/01/25',
    preview:
      '记录了项目启动会议的主要内容，包括项目背景介绍、团队成员分工、里程碑计划以及下一阶段的行动项...',
    content: `
      <h1>项目启动会会议纪要</h1>
      <p><strong>时间：</strong>2025/01/25 10:00 | <strong>地点：</strong>会议室 A | <strong>记录人：</strong>行政部</p>
      
      <h2>1. 会议主题</h2>
      <p>智能文档管理系统项目启动</p>
      
      <h2>2. 参会人员</h2>
      <p>产品经理、项目经理、技术负责人、UI 设计师、开发团队全员</p>
      
      <h2>3. 会议内容</h2>
      <h3>3.1 项目背景</h3>
      <p>明确了项目的商业价值和核心目标，强调了智能化功能的重要性。</p>
      
      <h3>3.2 团队分工</h3>
      <table>
        <tbody>
          <tr>
            <th><p>角色</p></th>
            <th><p>负责人</p></th>
            <th><p>职责</p></th>
          </tr>
          <tr>
            <td><p>项目经理</p></td>
            <td><p>张三</p></td>
            <td><p>整体进度把控</p></td>
          </tr>
          <tr>
            <td><p>技术负责人</p></td>
            <td><p>李四</p></td>
            <td><p>技术架构与难点攻关</p></td>
          </tr>
        </tbody>
      </table>

      <h2>4. 下一步计划</h2>
      <ul data-type="taskList">
        <li data-checked="false"><label><input type="checkbox"><span></span></label><div><p>完成需求评审 (截止: 2025/01/28)</p></div></li>
        <li data-checked="false"><label><input type="checkbox"><span></span></label><div><p>完成UI设计初稿 (截止: 2025/01/30)</p></div></li>
        <li data-checked="false"><label><input type="checkbox"><span></span></label><div><p>搭建开发环境 (截止: 2025/01/26)</p></div></li>
      </ul>
    `,
  },
];
