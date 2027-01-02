export default {
  batchImageGuide: {
    title: 'Batch Image Generation',
    description: 'Submit multiple prompts in one job and download the generated images when complete'
  },
  // Home Page
  home: {
    viewOnGithub: 'View on GitHub',
    viewDocs: 'View Documentation',
    docs: 'Docs',
    switchToLight: 'Switch to Light Mode',
    switchToDark: 'Switch to Dark Mode',
    dashboard: 'Dashboard',
    login: 'Login',
    getStarted: 'Get Started',
    goToDashboard: 'Go to Dashboard',
    tools: {
      open: 'Open a product',
      home: 'Home',
      api: 'API & usage',
      media: 'Media & creation',
      account: 'Billing & account',
      management: 'Administration',
      scienceSite: 'Website',
      overview: 'Overview',
      newTab: 'Open in new tab',
      download: 'Download desktop app',
      loading: 'Loading website…',
      delayed: 'If the website is blank, switch to the overview or open it in a new tab.',
      unavailable: 'This site cannot display the website inline. Open it in a new tab.',
      retry: 'Reload',
    },
    flow: {
      navigation: 'Routing',
      title: 'How a model request travels',
      instructions: 'Choose a tool and a model to see how requests and responses pass through the gateway.',
      direction: 'Data flow direction',
      request: 'Send request',
      response: 'Return response',
      tools: 'Tools and apps',
      models: 'Models',
      requestPath: '{tool} → {gateway} → {model}',
      responsePath: '{model} → {gateway} → {tool}',
    },
    orbit: {
      orbitLabel: 'Earth and orbiting AI models',
      dragGlobe: 'Drag to rotate the Earth',
      globeKeyboard: 'Earth. Rotate with arrow keys. Press Space to pause or resume.',
      skip: 'Skip to content',
      docs: 'Docs',
      models: 'Models',
      productNav: 'Products',
      myKeys: 'My keys',
      gatewayLabel: 'AI MODEL GATEWAY',
      heroFirst: 'One API.',
      heroSecond: 'Many models.',
      heroDescription: 'Use one API key across Codex, Claude Code and ZeroWall Science.',
      viewModels: 'View models',
      creativeStudio: 'Ciyuan Creative Studio',
      creativeCategory: 'AI media workspace',
      creativeSummary: 'Create storyboard images, turn them into video and add narration or music on the same canvas.',
      createImages: 'Images',
      createVideo: 'Video',
      createAudio: 'Audio',
      enterStudio: 'Open studio',
      studio: 'Ciyuan PPT',
      pptCategory: 'AI presentations',
      pptSummary: 'Start with a topic or outline, generate slides, refine each layout and export an editable PPTX.',
      pptOutline: 'Outlines',
      pptLayout: 'Layouts',
      pptExport: 'PPTX export',
      enterPpt: 'Create slides',
      science: 'ZeroWall Science',
      scienceCategory: 'AI workspace for medicine and life sciences',
      scienceSummary: 'Read papers, analyze data locally or remotely, and turn results into figures and reports in one project.',
      readPapers: 'Papers',
      analyzeData: 'Data analysis',
      makeFigures: 'Figures',
      visitScience: 'Visit ZeroWall Science',
      coding: 'Coding',
      codingCategory: 'Coding and research tools',
      codingSummary: 'Write code, debug issues and analyze data in the tools you already use. Create a key and select “Use Key” to see available client settings.',
      claudeCode: 'Claude Code',
      codex: 'Codex',
      examples: 'Example request',
      codexExample: 'Add tests for the login endpoint, including the case where a token expires.',
      claudeExample: 'Find what slows down the homepage and suggest how to fix and verify it.',
      scienceExample: 'Plot the experimental results by group and label each sample size.',
      enterCoding: 'Go to API keys',
      getKey: 'Get API key',
      products: 'Products and capabilities',
      quickTitle: 'Make your first request.',
      quickDescription: 'Create an API key, then set SUB2API_KEY in Bash or zsh. Run this example to list the models available to the key.',
    },
    landing: {
      brand: 'Sub2API',
      navigation: 'Homepage navigation',
      footerNavigation: 'Footer navigation',
      skip: 'Skip to main content',
      gatewayLabel: 'AI model gateway',
      heroFirst: 'One API.',
      heroSecond: 'Multiple models.',
      heroDescription: 'Access GPT, Claude, Gemini and more with one API key for chat, image, video and music requests.',
      getKey: 'Get an API key',
      quickstart: 'Quickstart',
      media: 'Media',
      studio: 'Ciyuan Studio',
      developerDocs: 'API docs',
      capabilitiesLabel: 'Gateway capabilities',
      capabilitiesTitle: 'From model access to content creation',
      visualExample: 'Sample usage',
      cards: {
        models: { title: 'Unified model access', description: 'Call your authorized models with one key. Connect existing SDKs or tools such as Claude Code and Codex.' },
        media: { title: 'Images, video and music', description: 'Find models and endpoints for generation, editing and reference-based workflows.' },
        usage: { title: 'Usage and costs', description: 'Review request logs, token consumption and billing details for each call.' },
      },
      quickTitle: 'Make your first request',
      quickDescription: 'Create a key and set it as the SUB2API_KEY environment variable in Bash. Run this command to see which models your key can access.',
      copy: 'Copy',
      copied: 'Copied',
      scienceTitle: 'From research question to presentation',
      scienceDescription: 'An AI research workspace for medicine and life sciences. Bring papers, datasets, analysis tools and run records together so you can follow the evidence as you work.',
      scienceVisit: 'Explore the research workspace',
      scienceImageAlt: 'ZeroWall Science workspace with tools for microscopy, pathology slides, molecular structures and other research tasks',
      scienceImageCaption: 'ZeroWall Science research tools',
      scienceFeatures: {
        agent: { title: 'Research agent', description: 'Break down research questions and track tasks and outputs.' },
        singleCell: { title: 'Virtual knockout', description: 'Explore gene perturbations using public data and develop hypotheses.' },
        medical: { title: 'Medical research', description: 'Work with GEO, NHANES and research imaging tools.' },
        reproduction: { title: 'Paper reproduction', description: 'Organize methods, parameters and run records to verify results.' },
        presentation: { title: 'Editable PPTX', description: 'Turn findings into a presentation you can keep editing.' },
      },
    },
    // User-focused value proposition
    heroSubtitle: 'One Key, All AI Models',
    heroDescription: 'No need to manage multiple subscriptions. Access Claude, GPT, Gemini and more with a single API key',
    tags: {
      subscriptionToApi: 'Subscription to API',
      stickySession: 'Session Persistence',
      realtimeBilling: 'Pay As You Go'
    },
    // Pain points section
    painPoints: {
      title: 'Sound Familiar?',
      items: {
        expensive: {
          title: 'High Subscription Costs',
          desc: 'Paying for multiple AI subscriptions that add up every month'
        },
        complex: {
          title: 'Account Chaos',
          desc: 'Managing scattered accounts and API keys across different platforms'
        },
        unstable: {
          title: 'Service Interruptions',
          desc: 'Single accounts hitting rate limits and disrupting your workflow'
        },
        noControl: {
          title: 'No Usage Control',
          desc: "Can't track where your money goes or limit team member usage"
        }
      }
    },
    // Solutions section
    solutions: {
      title: 'We Solve These Problems',
      subtitle: 'Three simple steps to stress-free AI access'
    },
    features: {
      unifiedGateway: 'One-Click Access',
      unifiedGatewayDesc: 'Get a single API key to call all connected AI models. No separate applications needed.',
      multiAccount: 'Always Reliable',
      multiAccountDesc: 'Smart routing across multiple upstream accounts with automatic failover. Say goodbye to errors.',
      balanceQuota: 'Pay What You Use',
      balanceQuotaDesc: 'Usage-based billing with quota limits. Full visibility into team consumption.'
    },
    // Comparison section
    comparison: {
      title: 'Why Choose Us?',
      headers: {
        feature: 'Comparison',
        official: 'Official Subscriptions',
        us: 'Our Platform'
      },
      items: {
        pricing: {
          feature: 'Pricing',
          official: 'Fixed monthly fee, pay even if unused',
          us: 'Pay only for what you use'
        },
        models: {
          feature: 'Model Selection',
          official: 'Single provider only',
          us: 'Switch between models freely'
        },
        management: {
          feature: 'Account Management',
          official: 'Manage each service separately',
          us: 'Unified key, one dashboard'
        },
        stability: {
          feature: 'Stability',
          official: 'Single account rate limits',
          us: 'Multi-account pool, auto-failover'
        },
        control: {
          feature: 'Usage Control',
          official: 'Not available',
          us: 'Quotas & detailed analytics'
        }
      }
    },
    providers: {
      title: 'Supported AI Models',
      description: 'One API, Multiple Choices',
      supported: 'Supported',
      soon: 'Soon',
      claude: 'Claude',
      gemini: 'Gemini',
      antigravity: 'Antigravity',
      more: 'More'
    },
    // CTA section
    cta: {
      title: 'Ready to Get Started?',
      description: 'Sign up now and get free trial credits to experience seamless AI access',
      button: 'Sign Up Free'
    },
    footer: {
      allRightsReserved: 'All rights reserved.'
    }
  },

  // Key Usage Query Page
  keyUsage: {
    title: 'API Key Usage',
    subtitle: 'Enter your API Key to view real-time spending and usage status',
    placeholder: 'sk-ant-mirror-xxxxxxxxxxxx',
    query: 'Query',
    querying: 'Querying...',
    privacyNote: 'Your Key is processed locally in the browser and will not be stored',
    dateRange: 'Date Range:',
    dateRangeToday: 'Today',
    dateRange7d: '7 Days',
    dateRange30d: '30 Days',
    dateRange90d: '90 Days',
    dateRangeCustom: 'Custom',
    apply: 'Apply',
    used: 'Used',
    detailInfo: 'Detail Information',
    tokenStats: 'Token Statistics',
    dailyDetail: 'Daily Detail',
    modelStats: 'Model Usage Statistics',
    // Table headers
    date: 'Date',
    model: 'Model',
    requests: 'Requests',
    inputTokens: 'Input Tokens',
    outputTokens: 'Output Tokens',
    cacheCreationTokens: 'Cache Creation',
    cacheReadTokens: 'Cache Read',
    cacheWriteTokens: 'Cache Write',
    totalTokens: 'Total Tokens',
    cost: 'Cost',
    // Status
    quotaMode: 'Key Quota Mode',
    walletBalance: 'Wallet Balance',
    // Ring card titles
    totalQuota: 'Total Quota',
    limit5h: '5-Hour Limit',
    limitDaily: 'Daily Limit',
    limit7d: '7-Day Limit',
    limitWeekly: 'Weekly Limit',
    limitMonthly: 'Monthly Limit',
    // Detail rows
    remainingQuota: 'Remaining Quota',
    expiresAt: 'Expires At',
    todayExpires: '(expires today)',
    daysLeft: '({days} days)',
    usedQuota: 'Used Quota',
    resetNow: 'Resetting soon',
    subscriptionType: 'Subscription Type',
    billingType: 'Billing Type',
    subscriptionExpires: 'Subscription Expires',
    // Usage stat cells
    todayRequests: 'Today Requests',
    todayInputTokens: 'Today Input',
    todayOutputTokens: 'Today Output',
    todayTokens: 'Today Tokens',
    todayCacheCreation: 'Today Cache Creation',
    todayCacheRead: 'Today Cache Read',
    todayCost: 'Today Cost',
    rpmTpm: 'RPM / TPM',
    totalRequests: 'Total Requests',
    totalInputTokens: 'Total Input',
    totalOutputTokens: 'Total Output',
    totalTokensLabel: 'Total Tokens',
    totalCacheCreation: 'Total Cache Creation',
    totalCacheRead: 'Total Cache Read',
    totalCost: 'Total Cost',
    avgDuration: 'Avg Duration',
    // Messages
    enterApiKey: 'Please enter an API Key',
    querySuccess: 'Query successful',
    queryFailed: 'Query failed',
    queryFailedRetry: 'Query failed, please try again later',
    noDailyUsage: 'No daily usage data',
  },

  // Setup Wizard
  setup: {
    title: 'Sub2API Setup',
    description: 'Configure your Sub2API instance',
    database: {
      title: 'Database Configuration',
      description: 'Connect to your PostgreSQL database',
      host: 'Host',
      port: 'Port',
      username: 'Username',
      password: 'Password',
      databaseName: 'Database Name',
      sslMode: 'SSL Mode',
      passwordPlaceholder: 'Password',
      ssl: {
        disable: 'Disable',
        require: 'Require',
        verifyCa: 'Verify CA',
        verifyFull: 'Verify Full'
      }
    },
    redis: {
      title: 'Redis Configuration',
      description: 'Connect to your Redis server',
      host: 'Host',
      port: 'Port',
      username: 'Username (optional)',
      password: 'Password (optional)',
      database: 'Database',
      usernamePlaceholder: 'Leave empty for default user',
      passwordPlaceholder: 'Password',
      enableTls: 'Enable TLS',
      enableTlsHint: 'Use TLS when connecting to Redis (public CA certs)'
    },
    admin: {
      title: 'Admin Account',
      description: 'Create your administrator account',
      email: 'Email',
      password: 'Password',
      confirmPassword: 'Confirm Password',
      passwordPlaceholder: 'Min 8 characters',
      confirmPasswordPlaceholder: 'Confirm password',
      passwordMismatch: 'Passwords do not match'
    },
    ready: {
      title: 'Ready to Install',
      description: 'Review your configuration and complete setup',
      database: 'Database',
      redis: 'Redis',
      adminEmail: 'Admin Email'
    },
    status: {
      testing: 'Testing...',
      success: 'Connection Successful',
      testConnection: 'Test Connection',
      installing: 'Installing...',
      completeInstallation: 'Complete Installation',
      completed: 'Installation completed!',
      redirecting: 'Redirecting to login page...',
      restarting: 'Service is restarting, please wait...',
      timeout: 'Service restart is taking longer than expected. Please refresh the page manually.'
    }
  },

  // Common
}
