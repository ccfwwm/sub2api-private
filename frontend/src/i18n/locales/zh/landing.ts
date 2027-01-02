export default {
  batchImageGuide: {
    title: '图片批量生成',
    description: '一次提交多条提示词，任务完成后可统一下载图片结果'
  },
  // Home Page
  home: {
    viewOnGithub: '在 GitHub 上查看',
    viewDocs: '查看文档',
    docs: '文档',
    switchToLight: '切换到浅色模式',
    switchToDark: '切换到深色模式',
    dashboard: '控制台',
    login: '登录',
    getStarted: '立即开始',
    goToDashboard: '进入控制台',
    tools: {
      open: '打开产品',
      home: '主页',
      api: 'API 与用量',
      media: '媒体与创作',
      account: '账单与账户',
      management: '管理后台',
      scienceSite: '官网',
      overview: '简介',
      newTab: '新窗口打开',
      download: '下载桌面版',
      loading: '正在加载官网…',
      delayed: '如果官网未显示，可切换到简介或在新窗口打开。',
      unavailable: '当前站点不支持内嵌官网，可在新窗口打开。',
      retry: '重新加载',
    },
    flow: {
      navigation: '调用链路',
      title: '一次模型调用，如何往返？',
      instructions: '选择一个工具和一个模型，查看请求与响应如何经过网关。',
      direction: '数据流方向',
      request: '发送请求',
      response: '返回响应',
      tools: '工具与应用',
      models: '模型',
      requestPath: '{tool} → {gateway} → {model}',
      responsePath: '{model} → {gateway} → {tool}',
    },
    orbit: {
      orbitLabel: '地球与模型轨道',
      dragGlobe: '拖动地球以旋转',
      globeKeyboard: '地球，使用方向键旋转，空格键暂停或继续',
      skip: '跳到主要内容',
      docs: '文档',
      models: '模型列表',
      productNav: '产品',
      myKeys: '我的密钥',
      gatewayLabel: 'AI 模型网关',
      heroFirst: '一个 API，',
      heroSecond: '连接多种模型',
      heroDescription: '用一个 API Key，在 Codex、Claude Code 和 ZeroWall Science 中调用模型。',
      viewModels: '查看模型',
      creativeStudio: '词元创意坊',
      creativeCategory: 'AI 影音创作工作台',
      creativeSummary: '在同一块画布上生成分镜图片，将分镜做成视频，再为视频添加旁白和配乐。',
      createImages: '图片生成',
      createVideo: '视频创作',
      createAudio: '音频制作',
      enterStudio: '进入创意坊',
      studio: '词元PPT',
      pptCategory: 'AI 演示文稿工具',
      pptSummary: '从一个主题或一份提纲开始，生成幻灯片，逐页调整文字和版式，导出可编辑的 PPTX。',
      pptOutline: '生成提纲',
      pptLayout: '调整版式',
      pptExport: '导出 PPTX',
      enterPpt: '制作演示文稿',
      science: 'ZeroWall Science',
      scienceCategory: '医学与生命科学 AI 科研工作台',
      scienceSummary: '在同一项目中精读文献，在本地或远程分析数据，绘制科研图表并撰写报告。',
      readPapers: '文献精读',
      analyzeData: '数据分析',
      makeFigures: '科研绘图',
      visitScience: '访问官网',
      coding: 'Coding 能力',
      codingCategory: '编程与科研工具接入',
      codingSummary: '让模型在你的工作环境里写代码、排查问题、分析数据。创建密钥后，点击「使用密钥」查看可用的客户端配置。',
      claudeCode: 'Claude Code',
      codex: 'Codex',
      examples: '调用示例',
      codexExample: '为这个仓库的登录接口补充测试，覆盖令牌过期的情况。',
      claudeExample: '找出首页首屏加载慢的原因，给出修改方案和验证步骤。',
      scienceExample: '读取项目中的实验数据，生成分组对比图并标注样本量。',
      enterCoding: '前往 API 密钥',
      getKey: '获取 API Key',
      products: '产品与能力',
      quickTitle: '发出第一条请求',
      quickDescription: '创建密钥，在 Bash 或 zsh 中设置 SUB2API_KEY，再运行示例，查看这个密钥可以调用的模型。',
    },
    landing: {
      brand: '词元互联',
      navigation: '首页导航',
      footerNavigation: '页脚导航',
      skip: '跳到主要内容',
      gatewayLabel: 'AI 模型网关',
      heroFirst: '一个 API',
      heroSecond: '连接多种模型',
      heroDescription: '用一个 API Key 接入 GPT、Claude、Gemini 等模型，统一管理对话、图像、视频和音乐调用。',
      getKey: '获取 API Key',
      quickstart: '快速接入',
      media: '多媒体',
      studio: '词元PPT',
      developerDocs: '接口文档',
      capabilitiesLabel: '网关能力',
      capabilitiesTitle: '从模型调用到内容生成',
      visualExample: '用量示意',
      cards: {
        models: { title: '统一模型接入', description: '用同一个密钥调用已授权的模型。接入现有 SDK，或在 Claude Code、Codex 等工具里使用。' },
        media: { title: '图片、视频与音乐', description: '按场景查看生成、编辑和参考素材等能力，找到适合的模型与接口。' },
        usage: { title: '用量与费用', description: '查看调用记录、Token 消耗和计费明细，掌握每次请求的成本。' },
      },
      quickTitle: '发出你的第一条请求',
      quickDescription: '创建密钥后，在 Bash 终端设置 SUB2API_KEY 环境变量。运行这条命令，查看该密钥可以调用的模型。',
      copy: '复制',
      copied: '已复制',
      scienceTitle: '从研究问题到成果汇报',
      scienceDescription: '面向医学与生命科学的 AI 科研工作台。把文献、数据、分析工具和执行记录放在同一项目里，沿着证据推进研究。',
      scienceVisit: '探索科研工作台',
      scienceImageAlt: 'ZeroWall Science 科研工作台，展示显微图像、病理切片、分子结构以及其他科研工具入口',
      scienceImageCaption: 'ZeroWall Science 科研工具界面',
      scienceFeatures: {
        agent: { title: '科研 Agent', description: '拆解研究问题并追踪任务与产出。' },
        singleCell: { title: '单细胞虚拟敲除', description: '按公开数据探索基因扰动，提出研究假设。' },
        medical: { title: '医学科研', description: '使用 GEO、NHANES 和科研影像工具。' },
        reproduction: { title: '文献复现', description: '整理方法、参数和执行记录，核查结果。' },
        presentation: { title: '可编辑 PPTX', description: '将研究结果整理成可继续编辑的汇报。' },
      },
    },
    // 新增：面向用户的价值主张
    heroSubtitle: '一个密钥，畅用多个 AI 模型',
    heroDescription: '无需管理多个订阅账号，一站式接入 Claude、GPT、Gemini 等主流 AI 服务',
    tags: {
      subscriptionToApi: '订阅转 API',
      stickySession: '会话保持',
      realtimeBilling: '按量计费'
    },
    // 用户痛点区块
    painPoints: {
      title: '你是否也遇到这些问题？',
      items: {
        expensive: {
          title: '订阅费用高',
          desc: '每个 AI 服务都要单独订阅，每月支出越来越多'
        },
        complex: {
          title: '多账号难管理',
          desc: '不同平台的账号、密钥分散各处，管理起来很麻烦'
        },
        unstable: {
          title: '服务不稳定',
          desc: '单一账号容易触发限制，影响正常使用'
        },
        noControl: {
          title: '用量无法控制',
          desc: '不知道钱花在哪了，也无法限制团队成员的使用'
        }
      }
    },
    // 解决方案区块
    solutions: {
      title: '我们帮你解决',
      subtitle: '简单三步，开始省心使用 AI'
    },
    features: {
      unifiedGateway: '一键接入',
      unifiedGatewayDesc: '获取一个 API 密钥，即可调用所有已接入的 AI 模型，无需分别申请。',
      multiAccount: '稳定可靠',
      multiAccountDesc: '智能调度多个上游账号，自动切换和负载均衡，告别频繁报错。',
      balanceQuota: '用多少付多少',
      balanceQuotaDesc: '按实际使用量计费，支持设置配额上限，团队用量一目了然。'
    },
    // 优势对比
    comparison: {
      title: '为什么选择我们？',
      headers: {
        feature: '对比项',
        official: '官方订阅',
        us: '本平台'
      },
      items: {
        pricing: {
          feature: '付费方式',
          official: '固定月费，用不完也付',
          us: '按量付费，用多少付多少'
        },
        models: {
          feature: '模型选择',
          official: '单一服务商',
          us: '多模型随意切换'
        },
        management: {
          feature: '账号管理',
          official: '每个服务单独管理',
          us: '统一密钥，一站管理'
        },
        stability: {
          feature: '服务稳定性',
          official: '单账号易触发限制',
          us: '多账号池，自动切换'
        },
        control: {
          feature: '用量控制',
          official: '无法限制',
          us: '可设配额、查明细'
        }
      }
    },
    providers: {
      title: '已支持的 AI 模型',
      description: '一个 API，多种选择',
      supported: '已支持',
      soon: '即将推出',
      claude: 'Claude',
      gemini: 'Gemini',
      antigravity: 'Antigravity',
      more: '更多'
    },
    // CTA 区块
    cta: {
      title: '准备好开始了吗？',
      description: '注册即可获得免费试用额度，体验一站式 AI 服务',
      button: '免费注册'
    },
    footer: {
      allRightsReserved: '保留所有权利。'
    }
  },

  // Key Usage Query Page
  keyUsage: {
    title: 'API Key 用量查询',
    subtitle: '输入您的 API Key 以查看实时消费金额与使用状态',
    placeholder: 'sk-ant-mirror-xxxxxxxxxxxx',
    query: '查询',
    querying: '查询中...',
    privacyNote: '您的 Key 仅在浏览器本地处理，不会被存储',
    dateRange: '统计范围:',
    dateRangeToday: '今日',
    dateRange7d: '7 天',
    dateRange30d: '30 天',
    dateRange90d: '90 天',
    dateRangeCustom: '自定义',
    apply: '应用',
    used: '已使用',
    detailInfo: '详细信息',
    tokenStats: 'Token 统计',
    dailyDetail: '按日明细',
    modelStats: '模型用量统计',
    // Table headers
    date: '日期',
    model: '模型',
    requests: '请求数',
    inputTokens: '输入 Tokens',
    outputTokens: '输出 Tokens',
    cacheCreationTokens: '缓存创建',
    cacheReadTokens: '缓存读取',
    cacheWriteTokens: '缓存写入',
    totalTokens: '总 Tokens',
    cost: '费用',
    // Status
    quotaMode: 'Key 限额模式',
    walletBalance: '钱包余额',
    // Ring card titles
    totalQuota: '总额度',
    limit5h: '5 小时限额',
    limitDaily: '日限额',
    limit7d: '7 天限额',
    limitWeekly: '周限额',
    limitMonthly: '月限额',
    // Detail rows
    remainingQuota: '剩余额度',
    expiresAt: '过期时间',
    todayExpires: '(今日到期)',
    daysLeft: '({days} 天)',
    usedQuota: '已用额度',
    resetNow: '即将重置',
    subscriptionType: '订阅类型',
    billingType: '计费方式',
    subscriptionExpires: '订阅到期',
    // Usage stat cells
    todayRequests: '今日请求',
    todayInputTokens: '今日输入',
    todayOutputTokens: '今日输出',
    todayTokens: '今日 Tokens',
    todayCacheCreation: '今日缓存创建',
    todayCacheRead: '今日缓存读取',
    todayCost: '今日费用',
    rpmTpm: 'RPM / TPM',
    totalRequests: '累计请求',
    totalInputTokens: '累计输入',
    totalOutputTokens: '累计输出',
    totalTokensLabel: '累计 Tokens',
    totalCacheCreation: '累计缓存创建',
    totalCacheRead: '累计缓存读取',
    totalCost: '累计费用',
    avgDuration: '平均耗时',
    // Messages
    enterApiKey: '请输入 API Key',
    querySuccess: '查询成功',
    queryFailed: '查询失败',
    queryFailedRetry: '查询失败，请稍后重试',
    noDailyUsage: '暂无按日用量数据',
  },

  // Setup Wizard
  setup: {
    title: 'Sub2API 安装向导',
    description: '配置您的 Sub2API 实例',
    database: {
      title: '数据库配置',
      description: '连接到您的 PostgreSQL 数据库',
      host: '主机',
      port: '端口',
      username: '用户名',
      password: '密码',
      databaseName: '数据库名称',
      sslMode: 'SSL 模式',
      passwordPlaceholder: '密码',
      ssl: {
        disable: '禁用',
        require: '要求',
        verifyCa: '验证 CA',
        verifyFull: '完全验证'
      }
    },
    redis: {
      title: 'Redis 配置',
      description: '连接到您的 Redis 服务器',
      host: '主机',
      port: '端口',
      username: '用户名（可选）',
      password: '密码（可选）',
      database: '数据库',
      usernamePlaceholder: '默认用户留空',
      passwordPlaceholder: '密码',
      enableTls: '启用 TLS',
      enableTlsHint: '连接 Redis 时使用 TLS（公共 CA 证书）'
    },
    admin: {
      title: '管理员账户',
      description: '创建您的管理员账户',
      email: '邮箱',
      password: '密码',
      confirmPassword: '确认密码',
      passwordPlaceholder: '至少 8 个字符',
      confirmPasswordPlaceholder: '确认密码',
      passwordMismatch: '密码不匹配'
    },
    ready: {
      title: '准备安装',
      description: '检查您的配置并完成安装',
      database: '数据库',
      redis: 'Redis',
      adminEmail: '管理员邮箱'
    },
    status: {
      testing: '测试中...',
      success: '连接成功',
      testConnection: '测试连接',
      installing: '安装中...',
      completeInstallation: '完成安装',
      completed: '安装完成！',
      redirecting: '正在跳转到登录页面...',
      restarting: '服务正在重启，请稍候...',
      timeout: '服务重启时间超出预期，请手动刷新页面。'
    }
  },

  // Common
}
