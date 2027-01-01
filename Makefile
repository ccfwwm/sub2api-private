.PHONY: build build-backend build-frontend test test-backend test-frontend test-frontend-critical release-frontend test-embed test-release test-patch test-smoke check-release

PYTHON ?= python3

FRONTEND_CRITICAL_VITEST := \
	src/components/account/__tests__/OpenAIImageParamRulesEditor.spec.ts \
	src/components/admin/monitor/__tests__/MonitorProbeConfig.spec.ts \
	src/components/modelPlaza/__tests__/MediaDescription.spec.ts \
	src/components/modelPlaza/__tests__/PlazaMediaPricing.spec.ts \
	src/router/__tests__/loadRecovery.spec.ts \
	src/views/auth/__tests__/LoginView.spec.ts \
	src/views/auth/__tests__/RegisterView.spec.ts \
	src/views/__tests__/KeyUsageView.spec.ts \
	src/views/__tests__/ModelPlazaView.spec.ts \
	src/views/__tests__/ServiceBilling.spec.ts \
	src/views/admin/settings/__tests__/lazySettingsSection.spec.ts \
	src/views/user/__tests__/SubscriptionsView.spec.ts \
	src/views/user/__tests__/AvailableChannelsView.spec.ts \
	src/components/user/__tests__/useLazyPanel.spec.ts \
	src/router/__tests__/media-admin-route.spec.ts \
	src/components/media/__tests__/MediaTaskHistory.spec.ts \
	src/components/media/__tests__/MediaTaskDetail.spec.ts \
	src/views/__tests__/ImageVideoDocs.spec.ts \
	src/views/__tests__/HomeView.compact.spec.ts \
	src/components/admin/monitor/__tests__/MonitorMediaConfig.spec.ts \
	src/components/admin/monitor/__tests__/MonitorTemplateManagerDialog.requests.spec.ts \
	src/views/admin/__tests__/ChannelMonitorView.grok.spec.ts \
	src/views/admin/__tests__/MonitorFormDialog.accountSelector.spec.ts \
	src/components/common/__tests__/VersionBadge.spec.ts \
	src/components/common/__tests__/ImageDeploymentPanel.spec.ts \
	src/i18n/__tests__/localeKeyCompleteness.spec.ts \
	src/api/__tests__/client.spec.ts \
	src/api/__tests__/tokenRefresh.spec.ts \
	src/api/__tests__/keys.bulkUpdate.spec.ts \
	src/composables/__tests__/useModelWhitelist.spec.ts \
	src/components/account/__tests__/OpenAIReferralCell.spec.ts \
	src/components/account/__tests__/OpenAIReferralCell.transport.spec.ts \
	src/components/account/__tests__/OpenAIQuotaResetCell.spark_shadow.spec.ts \
	src/constants/__tests__/platforms.spec.ts \
	src/components/account/__tests__/credentialsBuilder.platformCatalog.spec.ts \
	src/components/account/__tests__/CNProviderQuotaCell.spec.ts \
	src/components/account/__tests__/CreateAccountModal.spec.ts \
	src/components/account/__tests__/EditAccountModal.spec.ts \
	src/components/account/__tests__/credentialsBuilder.spec.ts \
	src/components/account/__tests__/OpenCodeGoProtocolRulesEditor.spec.ts \
	src/components/keys/__tests__/BulkEditKeysModal.spec.ts \
	src/components/admin/user/__tests__/UserPlatformQuotaModal.spec.ts \
	src/views/user/__tests__/DashboardView.spec.ts \
	src/views/user/__tests__/UsageView.spec.ts \
	src/composables/__tests__/useBatchImageAccess.retry.spec.ts \
	src/views/user/__tests__/KeysView.spec.ts \
	src/api/__tests__/channelMonitorV2.spec.ts \
	src/views/auth/__tests__/LinuxDoCallbackView.spec.ts \
	src/views/auth/__tests__/WechatCallbackView.spec.ts \
	src/views/user/__tests__/PaymentView.spec.ts \
	src/views/user/__tests__/PaymentWindowLoading.spec.ts \
	src/views/user/__tests__/StripePaymentView.spec.ts \
	src/views/user/__tests__/ChannelStatusV1View.details.spec.ts \
	src/views/user/__tests__/PaymentResultView.spec.ts \
	src/views/user/__tests__/ChannelStatusView.mode.spec.ts \
	src/components/user/profile/__tests__/ProfileInfoCard.spec.ts \
	src/components/user/profile/__tests__/ProfileIdentityBindingsSection.spec.ts \
	src/views/admin/__tests__/SettingsView.spec.ts \
	src/features/channel-monitor-v2/__tests__/designSystem.structure.spec.ts \
	src/features/channel-monitor-v2/__tests__/monitorFormat.spec.ts \
	src/features/channel-monitor-v2/__tests__/monitorZoom.spec.ts \
	src/components/admin/channel/__tests__/PricingEntryCard.modelDefaultPrice.spec.ts

# 一键编译前后端
build: build-backend build-frontend

# 编译后端（复用 backend/Makefile）
build-backend:
	@$(MAKE) -C backend build

# 编译前端（需要已安装依赖）
build-frontend:
	@pnpm --dir frontend run build

# 运行测试（后端 + 前端）
test: test-backend test-frontend

test-backend:
	@$(MAKE) -C backend test

test-frontend:
	@pnpm --dir frontend run lint:check
	@pnpm --dir frontend run typecheck
	@$(MAKE) test-frontend-critical

test-frontend-critical:
	@pnpm --dir frontend exec vitest run $(FRONTEND_CRITICAL_VITEST)

# Release builds run the locale test and vue-tsc -b through pnpm build.
release-frontend:
	@pnpm --dir frontend run lint:check
	@pnpm --dir frontend exec vitest run $(filter-out src/i18n/__tests__/localeKeyCompleteness.spec.ts,$(FRONTEND_CRITICAL_VITEST))
	@$(MAKE) build-frontend

# Run against the same dist that goes into the production binary.
test-embed:
	@test -s backend/internal/web/dist/index.html && test -d backend/internal/web/dist/assets || (echo 'Run make build-frontend first' >&2; exit 1)
	@cd backend && go test -tags=embed ./internal/web

# Offline checks of committed release inputs, no tag creation or publication.
check-release:
	@$(PYTHON) deploy/private/release_bundle.py check

test-release:
	@$(PYTHON) -m unittest discover -s deploy/private -p 'test_*.py'
	@$(PYTHON) -m unittest discover -s deploy/new-production -p 'test_*.py'

# Developer feedback only. Release still runs the complete quality gates.
test-patch:
	@$(PYTHON) tools/test_patch.py

test-smoke: test-release
	@cd backend && go test -tags=unit ./internal/web
	@pnpm --dir frontend exec vitest run src/components/common/__tests__/ImageDeploymentPanel.spec.ts src/components/common/__tests__/VersionBadge.spec.ts src/views/__tests__/HomeView.compact.spec.ts src/api/__tests__/client.spec.ts
