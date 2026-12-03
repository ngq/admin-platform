package router

import (
	"github.com/google/wire"
	"github.com/ngq/admin-platform/internal/module/audit"
	"github.com/ngq/admin-platform/internal/module/iam"
	"github.com/ngq/admin-platform/internal/module/setup"
	"github.com/ngq/admin-platform/internal/module/system"
)

// ProviderSet 汇总全部业务域 ProviderSet 与路由注册器。
var ProviderSet = wire.NewSet(
	iam.ProviderSet,
	system.ProviderSet,
	audit.ProviderSet,
	setup.ProviderSet,
	NewIAMRoutes,
	NewSystemRoutes,
	NewAuditRoutes,
	NewSetupRoutes,
	NewRouteRegistry,
)
