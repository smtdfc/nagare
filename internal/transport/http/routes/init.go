package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/controllers"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/middlewares"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/utils"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type RouteInitializer struct {
	modelProviderController *controllers.ModelProviderController
	sessionController       *controllers.SessionController
	settingController       *controllers.SettingController
	authController          *controllers.AuthController
	pluginController        *controllers.PluginController
	cronJobController       *controllers.CronJobController
	channelController       *controllers.ChannelController
	mcpController           *controllers.McpController
	usageController         *controllers.UsageController
	notificationController  *controllers.NotificationController
	statusController        *controllers.StatusController
	resourceController      *controllers.ResourceController
}

func (r *RouteInitializer) Init(app *fiber.App, authMiddleware *middlewares.AuthMiddleware) {
	utils.RegisterRoute(app, rest.GET, "/health", func(c fiber.Ctx) error {
		return c.Status(200).Send([]byte("OK"))
	})

	utils.RegisterRoute(app, rest.AddModelProviderMethod, rest.AddModelProviderEndpoint, authMiddleware.Handle, r.modelProviderController.Add)
	utils.RegisterRoute(app, rest.ListModelProvidersMethod, rest.ListModelProvidersEndpoint, authMiddleware.Handle, r.modelProviderController.List)
	utils.RegisterRoute(app, rest.GetModelProviderMethod, rest.GetModelProviderEndpoint, authMiddleware.Handle, r.modelProviderController.Get)
	utils.RegisterRoute(app, rest.UpdateModelProviderMethod, rest.UpdateModelProviderEndpoint, authMiddleware.Handle, r.modelProviderController.Update)
	utils.RegisterRoute(app, rest.DeleteModelProviderMethod, rest.DeleteModelProviderEndpoint, authMiddleware.Handle, r.modelProviderController.Delete)
	utils.RegisterRoute(app, rest.GetModelsMethod, rest.GetModelsEndpoint, authMiddleware.Handle, r.modelProviderController.GetModels)

	utils.RegisterRoute(app, rest.CreateSessionMethod, rest.CreateSessionEndpoint, authMiddleware.Handle, r.sessionController.Create)
	utils.RegisterRoute(app, rest.ListSessionsMethod, rest.ListSessionsEndpoint, authMiddleware.Handle, r.sessionController.List)
	utils.RegisterRoute(app, rest.GetSessionMethod, rest.GetSessionEndpoint, authMiddleware.Handle, r.sessionController.Get)
	utils.RegisterRoute(app, rest.UpdateSessionMethod, rest.UpdateSessionEndpoint, authMiddleware.Handle, r.sessionController.Update)
	utils.RegisterRoute(app, rest.DeleteSessionMethod, rest.DeleteSessionEndpoint, authMiddleware.Handle, r.sessionController.Delete)
	utils.RegisterRoute(app, rest.GetHistoryMethod, rest.GetHistoryEndpoint, authMiddleware.Handle, r.sessionController.GetHistory)
	utils.RegisterRoute(app, rest.GetConversationSnapshotMethod, rest.GetConversationSnapshotEndpoint, authMiddleware.Handle, r.sessionController.GetSnapshot)
	utils.RegisterRoute(app, rest.SendMessageMethod, rest.SendMessageEndpoint, authMiddleware.Handle, r.sessionController.SendMessage)
	utils.RegisterRoute(app, rest.CancelInvocationMethod, rest.CancelInvocationEndpoint, authMiddleware.Handle, r.sessionController.CancelInvocation)
	utils.RegisterRoute(app, rest.RenameSessionMethod, rest.RenameSessionEndpoint, authMiddleware.Handle, r.sessionController.Rename)
	utils.RegisterRoute(app, rest.SwitchModelMethod, rest.SwitchModelEndpoint, authMiddleware.Handle, r.sessionController.SwitchModel)
	utils.RegisterRoute(app, rest.CompactSessionMethod, rest.CompactSessionEndpoint, authMiddleware.Handle, r.sessionController.Compact)
	utils.RegisterRoute(app, rest.ApproveHILMethod, rest.ApproveHILEndpoint, authMiddleware.Handle, r.sessionController.Approve)

	utils.RegisterRoute(app, rest.GetConversationSettingsMethod, rest.GetConversationSettingsEndpoint, authMiddleware.Handle, r.settingController.GetGeneral)
	utils.RegisterRoute(app, rest.UpdateConversationSettingsMethod, rest.UpdateConversationSettingsEndpoint, authMiddleware.Handle, r.settingController.UpdateGeneral)

	utils.RegisterRoute(app, rest.ListCronJobsMethod, rest.ListCronJobsEndpoint, authMiddleware.Handle, r.cronJobController.List)
	utils.RegisterRoute(app, rest.UpdateCronJobStatusMethod, rest.UpdateCronJobStatusEndpoint, authMiddleware.Handle, r.cronJobController.UpdateStatus)
	utils.RegisterRoute(app, rest.DeleteCronJobMethod, rest.DeleteCronJobEndpoint, authMiddleware.Handle, r.cronJobController.Delete)
	utils.RegisterRoute(app, rest.ListChannelsMethod, rest.ListChannelsEndpoint, authMiddleware.Handle, r.channelController.List)
	utils.RegisterRoute(app, rest.UpdateChannelMethod, rest.UpdateChannelEndpoint, authMiddleware.Handle, r.channelController.Update)
	utils.RegisterRoute(app, rest.DeleteChannelMethod, rest.DeleteChannelEndpoint, authMiddleware.Handle, r.channelController.Delete)
	utils.RegisterRoute(app, rest.ListMcpServersMethod, rest.ListMcpServersEndpoint, authMiddleware.Handle, r.mcpController.List)
	utils.RegisterRoute(app, rest.CreateMcpServerMethod, rest.CreateMcpServerEndpoint, authMiddleware.Handle, r.mcpController.Create)
	utils.RegisterRoute(app, rest.GetMcpServerMethod, rest.GetMcpServerEndpoint, authMiddleware.Handle, r.mcpController.Get)
	utils.RegisterRoute(app, rest.UpdateMcpServerMethod, rest.UpdateMcpServerEndpoint, authMiddleware.Handle, r.mcpController.Update)
	utils.RegisterRoute(app, rest.DeleteMcpServerMethod, rest.DeleteMcpServerEndpoint, authMiddleware.Handle, r.mcpController.Delete)
	utils.RegisterRoute(app, rest.ConnectMcpServerMethod, rest.ConnectMcpServerEndpoint, authMiddleware.Handle, r.mcpController.Connect)
	utils.RegisterRoute(app, rest.DisconnectMcpServerMethod, rest.DisconnectMcpServerEndpoint, authMiddleware.Handle, r.mcpController.Disconnect)
	utils.RegisterRoute(app, rest.GetMcpServerStatusMethod, rest.GetMcpServerStatusEndpoint, authMiddleware.Handle, r.mcpController.Status)
	utils.RegisterRoute(app, rest.ListMcpToolsMethod, rest.ListMcpToolsEndpoint, authMiddleware.Handle, r.mcpController.ListTools)
	utils.RegisterRoute(app, rest.RefreshMcpToolsMethod, rest.RefreshMcpToolsEndpoint, authMiddleware.Handle, r.mcpController.RefreshTools)

	utils.RegisterRoute(app, rest.GetUsageSummaryMethod, rest.GetUsageSummaryEndpoint, authMiddleware.Handle, r.usageController.Summary)
	utils.RegisterRoute(app, rest.GetSessionUsageMethod, rest.GetSessionUsageEndpoint, authMiddleware.Handle, r.usageController.SessionUsage)

	utils.RegisterRoute(app, rest.GetUnreadNotificationCountMethod, rest.GetUnreadNotificationCountEndpoint, authMiddleware.Handle, r.notificationController.UnreadCount)
	utils.RegisterRoute(app, rest.MarkAllNotificationsReadMethod, rest.MarkAllNotificationsReadEndpoint, authMiddleware.Handle, r.notificationController.MarkAllRead)
	utils.RegisterRoute(app, rest.ListNotificationsMethod, rest.ListNotificationsEndpoint, authMiddleware.Handle, r.notificationController.List)
	utils.RegisterRoute(app, rest.MarkNotificationReadMethod, rest.MarkNotificationReadEndpoint, authMiddleware.Handle, r.notificationController.MarkRead)
	utils.RegisterRoute(app, rest.DeleteNotificationMethod, rest.DeleteNotificationEndpoint, authMiddleware.Handle, r.notificationController.Delete)

	utils.RegisterRoute(app, rest.GetSystemStatusMethod, rest.GetSystemStatusEndpoint, authMiddleware.Handle, r.statusController.Get)

	utils.RegisterRoute(app, rest.UploadResourceMethod, rest.UploadResourceEndpoint, authMiddleware.Handle, r.resourceController.Upload)
	utils.RegisterRoute(app, rest.GetResourceMethod, rest.GetResourceEndpoint, authMiddleware.Handle, r.resourceController.Get)
	utils.RegisterRoute(app, rest.GetResourceContentMethod, rest.GetResourceContentEndpoint, authMiddleware.Handle, r.resourceController.Content)
	utils.RegisterRoute(app, rest.DeleteResourceMethod, rest.DeleteResourceEndpoint, authMiddleware.Handle, r.resourceController.Delete)

	utils.RegisterRoute(app, rest.VerifyAuthMethod, rest.VerifyAuthEndpoint, r.authController.Verify)

	utils.RegisterRoute(app, rest.ListPluginsMethod, rest.ListPluginsEndpoint, authMiddleware.Handle, r.pluginController.List)
	utils.RegisterRoute(app, rest.InstallPluginMethod, rest.InstallPluginEndpoint, authMiddleware.Handle, r.pluginController.Install)
	utils.RegisterRoute(app, rest.InstallLocalPluginMethod, rest.InstallLocalPluginEndpoint, authMiddleware.Handle, r.pluginController.InstallLocal)
	utils.RegisterRoute(app, rest.UpdatePluginMethod, rest.UpdatePluginEndpoint, authMiddleware.Handle, r.pluginController.Update)
	utils.RegisterRoute(app, rest.UpdateLocalPluginMethod, rest.UpdateLocalPluginEndpoint, authMiddleware.Handle, r.pluginController.UpdateLocal)
	utils.RegisterRoute(app, rest.UninstallPluginMethod, rest.UninstallPluginEndpoint, authMiddleware.Handle, r.pluginController.Uninstall)
	utils.RegisterRoute(app, rest.ActivatePluginMethod, rest.ActivatePluginEndpoint, authMiddleware.Handle, r.pluginController.Activate)
	utils.RegisterRoute(app, rest.DeactivatePluginMethod, rest.DeactivatePluginEndpoint, authMiddleware.Handle, r.pluginController.Deactivate)
	utils.RegisterRoute(app, rest.GetPluginStatusMethod, rest.GetPluginStatusEndpoint, authMiddleware.Handle, r.pluginController.Status)
	utils.RegisterRoute(app, rest.GetPluginSettingsMethod, rest.GetPluginSettingsEndpoint, authMiddleware.Handle, r.pluginController.Settings)
	utils.RegisterRoute(app, rest.UpdatePluginSettingsMethod, rest.UpdatePluginSettingsEndpoint, authMiddleware.Handle, r.pluginController.UpdateSettings)
}

// @Injectable
func NewRouterInitializer(
	modelProviderController *controllers.ModelProviderController,
	sessionController *controllers.SessionController,
	settingController *controllers.SettingController,
	authController *controllers.AuthController,
	pluginController *controllers.PluginController,
	cronJobController *controllers.CronJobController,
	channelController *controllers.ChannelController,
	mcpController *controllers.McpController,
	usageController *controllers.UsageController,
	notificationController *controllers.NotificationController,
	statusController *controllers.StatusController,
	resourceController *controllers.ResourceController,
) *RouteInitializer {
	return &RouteInitializer{
		modelProviderController: modelProviderController,
		sessionController:       sessionController,
		settingController:       settingController,
		authController:          authController,
		pluginController:        pluginController,
		cronJobController:       cronJobController,
		channelController:       channelController,
		mcpController:           mcpController,
		usageController:         usageController,
		notificationController:  notificationController,
		statusController:        statusController,
		resourceController:      resourceController,
	}
}
