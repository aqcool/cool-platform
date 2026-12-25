import archiveRefineLogo from '@/assets/brands/archive-refine.png';
import smartCatalogLogo from '@/assets/brands/smart-catalog.svg';
import archiveReviewLogo from '@/assets/brands/archive-review.svg';
import mindcoreLogo from '../../../../packages/shared/src/assets/brands/mindcore.svg';
import polarisLogo from '../../../../packages/shared/src/assets/brands/polaris.svg';

export type ProductSlug =
  | 'polaris-iam'
  | 'mindcore'
  | 'smart-catalog'
  | 'archive-refine'
  | 'archive-review';

export interface ProductSpec {
  title: string;
  description: string;
}

export interface ProductOutcome {
  value: string;
  label: string;
}

export interface ProductInfo {
  slug: ProductSlug;
  logo: string;
  name: string;
  shortName: string;
  line: 'cloud' | 'archive';
  lineLabel: string;
  tag: string;
  headlineLead: string;
  headlineAccent: string;
  summary: string;
  description: string;
  delivery: string;
  liveUrl?: string;
  liveLabel?: string;
  docSlug: string;
  badges: string[];
  outcomes: ProductOutcome[];
  features: ProductSpec[];
  scenarios: ProductSpec[];
}

export interface ProductLine {
  id: 'cloud' | 'archive';
  title: string;
  subtitle: string;
  slugs: ProductSlug[];
}

export const PRODUCT_LINES: ProductLine[] = [
  {
    id: 'archive',
    title: '档案数字化加工',
    subtitle: '涵盖影像精修、自动著录与开放审核三道核心工序，适配单机、局域网与涉密内网环境。',
    slugs: ['archive-refine', 'smart-catalog', 'archive-review'],
  },
  {
    id: 'cloud',
    title: '档案数字底座',
    subtitle: '整合多模态馆藏知识库、档案智能体编排与馆内统一身份认证，构建安全可控的数字底座。',
    slugs: ['mindcore', 'polaris-iam'],
  },
];

export const PRODUCTS: Record<ProductSlug, ProductInfo> = {
  'polaris-iam': {
    slug: 'polaris-iam',
    logo: polarisLogo,
    name: '统一身份认证',
    shortName: '统一身份认证',
    line: 'cloud',
    lineLabel: '档案数字底座',
    tag: '统一身份与权限',
    headlineLead: '一套账号体系，',
    headlineAccent: '统一管控馆内系统与人员权限。',
    summary: '面向档案馆与档案业务系统的统一身份认证平台，支持 OIDC / SAML 2.0 单点登录、分级授权与全量审计。',
    description:
      '档案馆内部通常并行运行数字化加工、开放审核、馆藏知识库与综合管理等多套系统。统一身份认证提供统一的登录门户、角色权限同步与访问审计，工作人员登录一次即可按权限进入各档案业务系统，人员调岗或外包项目结束时即时回收凭证。',
    delivery: '支持 Docker / K8s 容器化部署',
    docSlug: 'polaris-oidc',
    badges: ['单点登录 SSO', 'Passkey 无密登录', 'SCIM 组织同步', '操作审计日志'],
    outcomes: [
      { value: '单点登录', label: '基于 OIDC / SAML 2.0 打通馆内各档案业务系统' },
      { value: '即时回收', label: '人员调岗或外包项目结束，一键吊销全部会话与令牌' },
      { value: '操作审计', label: '完整记录登录与权限变更日志，支持按时间与账号回溯' },
    ],
    features: [
      {
        title: '馆内多系统单点登录',
        description:
          '完整支持 OIDC 与 SAML 2.0，直接对接智脑中台、开放审核系统及馆内既有档案管理系统，统一登录入口。',
      },
      {
        title: '组织与项目权限联动',
        description:
          '通过 SCIM 2.0 同步部门、岗位与外包加工人员名单，入场按角色自动授权，调岗或离场即时吊销全部凭证。',
      },
      {
        title: '档案安全与合规审计',
        description:
          '提供多因素验证、无密 Passkey 与全量操作审计日志，支持按时间、账号与应用回溯访问记录，满足等保及保密检查要求。',
      },
    ],
    scenarios: [
      {
        title: '数字档案馆多系统统一入口',
        description: '将分散建设的档案管理、智能编研、开放审核与查档系统收拢到同一身份体系，统一管控账号安全。',
      },
      {
        title: '外包数字化加工与跨馆协同',
        description: '按租户与项目组隔离外包团队及协作单位权限，项目验收后一键切断临时访问通道，不留残留账号。',
      },
    ],
  },
  mindcore: {
    slug: 'mindcore',
    logo: mindcoreLogo,
    name: '智脑中台',
    shortName: '智脑中台',
    line: 'cloud',
    lineLabel: '档案数字底座',
    tag: '智能体编排 · 多模态知识库',
    headlineLead: '面向档案行业的',
    headlineAccent: '智能体编排与多模态知识库。',
    summary: '统一接入文书、影像、图纸与音视频等多模态馆藏，支持可视化档案智能体编排与原文溯源检索。',
    description:
      '面向档案行业的多模态知识库与智能体编排平台。支持将馆藏全文、历史扫描件、照片及音视频资料构建为可溯源知识库，并通过可视化工作流编排查档利用、专题编研与合规核验等档案业务智能体。',
    delivery: '支持容器化部署 · 与统一身份认证账号互通',
    docSlug: 'mindcore-api',
    badges: ['多模态馆藏知识库', '档案智能体编排', '多模型调度', '按全宗权限隔离'],
    outcomes: [
      { value: '多模态入库', label: '统一解析文书、扫描影像、照片与音视频馆藏' },
      { value: '档号溯源', label: '检索结果直达具体档号、页码与原文片段' },
      { value: '智能体编排', label: '可视化编排查档利用、专题编研与审校工作流' },
    ],
    features: [
      {
        title: '多模态档案知识库',
        description:
          '统一解析 PDF、OFD、扫描影像、照片与音视频资料，建立结构化语义索引，检索结果精准回溯档号与原页。',
      },
      {
        title: '档案智能体可视化编排',
        description:
          '通过拖拽节点串联意图路由、多模态检索、模型推理与馆内业务接口，快速搭建查档辅助、专题编研等专用智能体。',
      },
      {
        title: '按全宗与密级隔离管控',
        description:
          '结合统一身份认证权限体系，按全宗、部门与密级控制馆藏知识的访问范围。',
      },
    ],
    scenarios: [
      {
        title: '馆藏多模态查档与利用服务',
        description: '面向馆内工作人员与查档窗口，跨全宗快速检索文书、影像及历史资料，并附带原文出处供核验。',
      },
      {
        title: '档案专题编研与业务流程编排',
        description: '通过智能体工作流自动汇总同主题历史卷宗、提取时间线与要点，辅助完成编研初稿与业务审校。',
      },
    ],
  },
  'smart-catalog': {
    slug: 'smart-catalog',
    logo: smartCatalogLogo,
    name: '智能著录',
    shortName: '智能著录',
    line: 'archive',
    lineLabel: '档案数字化加工',
    tag: 'AI 智能著录',
    headlineLead: '复杂版式与历史档案，',
    headlineAccent: '批量自动提取著录条目。',
    summary: '自动识别并回填题名、文号、责任者与日期等字段，支持多人分批领取与质检复核。',
    description:
      '针对存量档案人工逐页录入慢、招工难的问题，系统自动识别扫描影像并抽取标准著录字段，复核员只需核对与微调，即可导出标准目录。',
    delivery: 'Windows 安装包交付 · 支持单机与局域网部署',
    docSlug: 'smart-catalog-deploy',
    badges: ['本地模型推理', '字段自动抽取', '多人协同复核', '自定义著录模板'],
    outcomes: [
      { value: '本地推理', label: 'TensorRT / CUDA 本地加速识别，支持大批量连续处理' },
      { value: '模板抽取', label: '按自定义字段规则自动回填题名、文号、责任者与日期' },
      { value: '多人复核', label: '按卷按件分配质检任务，修改与审核状态全程留痕' },
    ],
    features: [
      {
        title: '自动识别与模板回填',
        description:
          '支持复杂版式公文、竖排老档案与手写印章页面，按字段规则自动抽取题名、文号、责任者与日期。',
      },
      {
        title: '多人协同质检复核',
        description:
          '支持按卷或按件分配任务，复核员对照原图快速修改并提交下一件，减少反复翻页核对。',
      },
      {
        title: '本地模型独立部署',
        description:
          '推理模型内置于本地服务端，单机或局域网服务器即可独立运行。',
      },
    ],
    scenarios: [
      {
        title: '档案馆存量数字化项目',
        description: '面向数万至数百万页存量卷宗，缩短著录工期并控制人工录入差错率。',
      },
      {
        title: '大型加工车间流水线作业',
        description: '支持服务端集中排队推理与多客户端并行质检，保障大规模批次按期交付。',
      },
    ],
  },
  'archive-refine': {
    slug: 'archive-refine',
    logo: archiveRefineLogo,
    name: '智能修图',
    shortName: '智能修图',
    line: 'archive',
    lineLabel: '档案数字化加工',
    tag: '高速批量修图',
    headlineLead: '泛黄歪斜的扫描影像，',
    headlineAccent: '整卷自动精修，达标交付。',
    summary: '后台批量完成纠偏、裁边、去黑边与去底灰，前端双图对照抽检微调，减少人工逐页修图工作量。',
    description:
      '针对档案扫描后常见的倾斜、装订黑边、纸张泛黄与底灰问题，系统采用服务端批量处理与客户端人工质检分离架构，保留正文笔锋与红章原色，输出符合验收规范的标准影像。',
    delivery: 'Windows 安装包交付 · 支持服务端批量处理',
    docSlug: 'archive-refine-pipeline',
    badges: ['自动纠偏裁边', '去黑边去底灰', '整卷并发跑批', '双图质检微调'],
    outcomes: [
      { value: 'GPU 批处理', label: '服务端自动完成纠偏、裁边、去黑边与去底灰' },
      { value: '双图质检', label: '原图与编辑图同屏对照，保留正文笔锋与红章' },
      { value: '目录保真', label: '支持整卷按原目录结构批量输出，无需人工重新归档' },
    ],
    features: [
      {
        title: '自动纠偏与智能裁边',
        description:
          '检测页面倾斜角度与装订阴影，自动校直并裁除黑边，避免误裁正文、页码与装订线内文字。',
      },
      {
        title: '服务端并发批处理',
        description:
          '整卷导入后由服务端 GPU 后台连续处理，支持按目录结构原样输出，替代逐页手动修图。',
      },
      {
        title: '原图/编辑图对照质检',
        description:
          '质检员只需针对少数破损或特殊页面手动微调，常用参数可保存并复用到同类案卷。',
      },
    ],
    scenarios: [
      {
        title: '历史泛黄纸质档案数字化',
        description: '清理泛黄底色与透字干扰，提升扫描件清晰度与后续 OCR 识别准确率。',
      },
      {
        title: '档案数字化加工服务商',
        description: '在扫描与质检环节之间引入自动精修流水线，降低人工修图成本并稳定交付质量。',
      },
    ],
  },
  'archive-review': {
    slug: 'archive-review',
    logo: archiveReviewLogo,
    name: '档案开放审核系统',
    shortName: '开放审核',
    line: 'archive',
    lineLabel: '档案数字化加工',
    tag: '开放鉴定 · 涉密筛查',
    headlineLead: '到期馆藏开放审核，',
    headlineAccent: '风险初筛、三级审批、规范出表。',
    summary: '依据 DA/T 107—2026 规范设计，自动定位涉密与个人隐私风险，支持三级人工审核与规范报告导出。',
    description:
      '面对满 25 年到期档案开放鉴定任务，纯人工逐页翻阅耗时长且尺度难统一。系统结合 19 类控制规则、敏感词库与本地语义模型自动定位风险证据，辅助审核员完成初审、复审、终审并生成规范报告。',
    delivery: '支持 Windows 与信创 Linux 部署',
    docSlug: 'archive-review-guide',
    badges: ['19 类控制规则', '三级审批流转', '原文风险定位', 'DA/T 107 报告导出'],
    outcomes: [
      { value: '19 类规则', label: '依据 DA/T 107—2026 规范，自动定位涉密与个人隐私' },
      { value: '三级审批', label: '内置初审、复审、终审流程，支持导出离线复核包回填' },
      { value: '一键出表', label: '自动生成开放审核报告、审批表与明细表 Word / Excel' },
    ],
    features: [
      {
        title: '涉密与个人隐私定位标引',
        description:
          '自动识别档案原文中的国家秘密标识、身份证号、个人隐私及敏感历史表述，并附带法规判定依据。',
      },
      {
        title: '标准三级人工审批流转',
        description:
          '内置人工审核、人工复审与人工终审流程，支持导出离线复核包并回填结论，全程保留签批记录。',
      },
      {
        title: '规范审核材料一键导出',
        description:
          '按 DA/T 107—2026 规范自动汇总生成开放审核报告、工作表、审批表与延期开放请示（Word / Excel）。',
      },
    ],
    scenarios: [
      {
        title: '各级档案馆到期档案开放鉴定',
        description: '面向满 25 年拟开放全宗，批量完成智能风险初筛、三级审核与规范归档材料输出。',
      },
      {
        title: '政府机关与企事业单位移交前自查',
        description: '在档案移交进馆或对外提供利用前筛查个人隐私与控制项，降低错放风险。',
      },
    ],
  },
};

export interface DocArticle {
  slug: string;
  group: string;
  title: string;
  lead: string;
  sections: Array<{
    heading: string;
    paragraphs?: string[];
    bullets?: string[];
    code?: string;
    table?: { headers: string[]; rows: string[][] };
  }>;
}

export const DOC_ARTICLES: DocArticle[] = [
  {
    slug: 'polaris-oidc',
    group: '统一身份认证',
    title: 'OIDC 单点登录接入指南',
    lead: '统一身份认证平台完整实现 OIDC Discovery、Authorization Code + PKCE、服务端 302 静默单点登录与 Back-Channel Logout。',
    sections: [
      {
        heading: '标准协议端点',
        table: {
          headers: ['用途', '端点 URL'],
          rows: [
            ['OIDC Discovery', 'https://idp.example.local/.well-known/openid-configuration'],
            ['JWKS 公钥集', 'https://idp.example.local/.well-known/jwks.json'],
            ['授权端点（302）', 'https://idp.example.local/oauth/authorize'],
            ['令牌端点', 'https://idp.example.local/oauth/token'],
          ],
        },
      },
      {
        heading: '使用授权码换取令牌',
        paragraphs: [
          '当浏览器携带有效的 cool_idp_session Cookie 访问 /oauth/authorize 时，第一方内置应用或已授权应用将由服务端直接返回 HTTP 302 跳回业务回调地址。',
        ],
        code: `curl -X POST https://idp.example.local/oauth/token \\
  -H "Content-Type: application/json" \\
  -d '{
    "grant_type": "authorization_code",
    "client_id": "YOUR_CLIENT_ID",
    "code": "AUTHORIZATION_CODE",
    "code_verifier": "PKCE_CODE_VERIFIER",
    "redirect_uri": "https://app.example.com/auth/callback"
  }'`,
      },
    ],
  },
  {
    slug: 'polaris-enterprise',
    group: '统一身份认证',
    title: 'SAML 2.0 与 SCIM 2.0 集成',
    lead: '支持将档案管理系统及馆内既有业务系统接入 SAML 2.0 IdP，并通过 SCIM 2.0 自动同步人员与组织变更。',
    sections: [
      {
        heading: '获取 SAML 2.0 IdP 元数据',
        code: `curl -s https://idp.example.local/saml/metadata`,
      },
      {
        heading: 'SCIM 2.0 端点验证',
        paragraphs: ['在控制台「组织架构 → SCIM 同步」生成 Bearer Token 后，即可对接上游身份源。'],
        code: `curl -H "Authorization: Bearer <SCIM_BEARER_TOKEN>" \\
  "https://idp.example.local/scim/v2/Users"`,
      },
    ],
  },
  {
    slug: 'mindcore-api',
    group: '智脑中台',
    title: '智能体与流式工作流 API',
    lead: '智脑中台复用统一身份认证签发的访问令牌，提供流式 SSE 智能体对话与工作流执行接口。',
    sections: [
      {
        heading: '流式对话接口示例',
        code: `curl -N -X POST https://ai.example.local/v1/agent/chat \\
  -H "Authorization: Bearer <ACCESS_TOKEN>" \\
  -H "Content-Type: application/json" \\
  -d '{
    "agent_id": "agent_default",
    "query": "汇总全宗 001 中 1970—1980 年水利工程相关档案要点",
    "stream": true
  }'`,
      },
      {
        heading: '部署说明',
        bullets: [
          '支持 Docker / K8s 容器化部署，内置向量检索与多模态解析服务。',
          '上游模型凭证加密托管，支持按租户与部门独立隔离配置。',
        ],
      },
    ],
  },
  {
    slug: 'smart-catalog-deploy',
    group: '档案数字化加工',
    title: '智能著录运行环境与部署',
    lead: '智能著录采用服务端与客户端分离架构，支持 Windows 单机或局域网部署。',
    sections: [
      {
        heading: '运行库目录结构（runtime/）',
        code: `runtime/
├── onnxruntime.dll
├── onnxruntime_providers_tensorrt.dll
├── pdfium.dll
├── models/
│   ├── ocr/
│   └── llm/
└── mistral/
    └── smartcatalog-inference.exe`,
      },
      {
        heading: '作业流程',
        bullets: [
          '服务端导入扫描批次后自动排队执行识别与条目抽取。',
          '复核员通过客户端按额度逐件领取、框选纠偏并审核入库。',
        ],
      },
    ],
  },
  {
    slug: 'archive-refine-pipeline',
    group: '档案数字化加工',
    title: '智能修图批处理管线',
    lead: '服务端高并发自动修图与客户端人工精修复核分离，适用于大规模历史档案扫描加工。',
    sections: [
      {
        heading: '标准图像精修步骤',
        bullets: [
          '自动纠偏：精准检测页面倾斜角度并校直。',
          '智能裁边与去黑边：自动识别装订阴影与多余边框并裁切。',
          '去底灰增强：清理泛黄背景，保留清晰笔锋与红章原色。',
        ],
      },
    ],
  },
  {
    slug: 'archive-review-guide',
    group: '档案数字化加工',
    title: '档案开放审核系统 · 审核与脱敏指南',
    lead: '面向各级档案馆的开放鉴定平台，覆盖风险初筛、三级审批、局部脱敏与规范报告导出。',
    sections: [
      {
        heading: '标准开放鉴定流程',
        bullets: [
          '批次导入：支持对接馆藏目录与 PDF/OFD/TIFF 影像，自动触发涉密与隐私筛查。',
          '风险研判：按高/中/低风险分级高亮疑似敏感片段，支持自定义地区与行业敏感词库。',
          '三级审批与脱敏：完成初审、复审、终审意见签批，对“脱敏后开放”档案自动生成遮盖副本。',
        ],
      },
    ],
  },
];

export const FAQ_ITEMS = [
  {
    q: '各项产品是否支持按需单独采购与部署？',
    a: '支持。档案数字化加工（智能修图、智能著录、档案开放审核系统）与档案数字底座（智脑中台、统一身份认证）均按单品独立授权和交付，可按项目实际需要组合选用。',
  },
  {
    q: '能否部署在单位自有服务器或完全断网的内网环境？',
    a: '可以。全线产品均支持私有化部署；其中智能修图、智能著录与档案开放审核系统专为物理隔离内网设计，模型与服务全部本地运行，不依赖公网。',
  },
  {
    q: '从确认合作到完成部署通常需要多久？',
    a: '标准版单机或容器部署通常在半天内完成；如涉及对接馆内现有档案管理系统或定制著录模板，由研发与交付工程师直接协助联调。',
  },
  {
    q: '如何预约演示或申请试用？',
    a: '统一身份认证与智脑中台支持直接进入线上控制台体验；档案加工与审核软件欢迎预约产品演示，可申请试用版本。',
  },
];
