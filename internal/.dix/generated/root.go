//go:build !dix
// +build !dix

package generated

import (
	pkg30 "github.com/nagare-agent/nagare/v2/internal/agent"
	pkg18 "github.com/nagare-agent/nagare/v2/internal/auth"
	pkg1 "github.com/nagare-agent/nagare/v2/internal/configuration"
	pkg13 "github.com/nagare-agent/nagare/v2/internal/conversation"
	pkg24 "github.com/nagare-agent/nagare/v2/internal/cronjob"
	pkg7 "github.com/nagare-agent/nagare/v2/internal/datastore/database"
	pkg8 "github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	pkg2 "github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	pkg34 "github.com/nagare-agent/nagare/v2/internal/entrypoint"
	pkg14 "github.com/nagare-agent/nagare/v2/internal/eventbus"
	pkg15 "github.com/nagare-agent/nagare/v2/internal/hil"
	pkg5 "github.com/nagare-agent/nagare/v2/internal/logger"
	pkg25 "github.com/nagare-agent/nagare/v2/internal/mcp"
	pkg31 "github.com/nagare-agent/nagare/v2/internal/memory"
	pkg9 "github.com/nagare-agent/nagare/v2/internal/modelprovider"
	pkg23 "github.com/nagare-agent/nagare/v2/internal/notification"
	pkg33 "github.com/nagare-agent/nagare/v2/internal/plugin/host"
	pkg22 "github.com/nagare-agent/nagare/v2/internal/plugin/manager"
	pkg20 "github.com/nagare-agent/nagare/v2/internal/plugin/resource"
	pkg21 "github.com/nagare-agent/nagare/v2/internal/plugin/settings"
	pkg3 "github.com/nagare-agent/nagare/v2/internal/queues"
	pkg16 "github.com/nagare-agent/nagare/v2/internal/resource"
	pkg17 "github.com/nagare-agent/nagare/v2/internal/security"
	pkg12 "github.com/nagare-agent/nagare/v2/internal/settings"
	pkg19 "github.com/nagare-agent/nagare/v2/internal/tool"
	pkg29 "github.com/nagare-agent/nagare/v2/internal/transport"
	pkg4 "github.com/nagare-agent/nagare/v2/internal/transport/http"
	pkg11 "github.com/nagare-agent/nagare/v2/internal/transport/http/controllers"
	pkg6 "github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	pkg27 "github.com/nagare-agent/nagare/v2/internal/transport/http/middlewares"
	pkg26 "github.com/nagare-agent/nagare/v2/internal/transport/http/routes"
	pkg10 "github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	pkg32 "github.com/nagare-agent/nagare/v2/internal/transport/ipc"
	pkg28 "github.com/nagare-agent/nagare/v2/internal/transport/websocket"
)

func Root() (*pkg34.Entrypoint, error) {
	Configuration0 := pkg1.Load()
	DataDirInitializer0 := pkg2.NewDataDirInitializer(Configuration0)
	ConversationMessageQueue0 := pkg3.NewConversationMessageQueue()
	App0 := pkg4.ProvideFiberApp(Configuration0)
	Logger0 := pkg5.LoggerProvider()
	ModelProviderMapper0 := pkg6.NewModelProviderMapper()
	DataPaths0, err := pkg2.GetDataPaths(DataDirInitializer0)
	if err != nil {
		return nil, err
	}
	DB0, err := pkg7.InitDatabase(DataPaths0)
	if err != nil {
		return nil, err
	}
	ModelProviderRepository0 := pkg8.NewModelProviderRepository(DB0)
	Manager0 := pkg9.NewModelProviderManager(Logger0, ModelProviderRepository0)
	ModelProviderService0 := pkg10.NewModelProviderService(ModelProviderMapper0, Manager0)
	ModelProviderController0 := pkg11.NewModelProviderController(ModelProviderService0)
	SessionMapper0 := pkg6.NewSessionMapper()
	SessionRepository0 := pkg8.NewSessionRepository(DB0)
	MessageRepository0 := pkg8.NewMessageRepository(DB0)
	PluginRepository0 := pkg8.NewPluginRepository(DB0)
	ChannelRepository0 := pkg8.NewChannelRepository(DB0)
	KVRepository0 := pkg8.NewKVRepository(DB0)
	SettingManager0 := pkg12.NewSettingManager(Logger0, KVRepository0, Manager0)
	SessionManager0 := pkg13.NewSessionManager(Logger0, SessionRepository0, MessageRepository0, PluginRepository0, ChannelRepository0, Manager0, SettingManager0)
	ConversationManager0 := pkg13.NewConversationManager(Logger0, MessageRepository0, SessionManager0)
	EventBus0 := pkg14.ProvideEventBus()
	PluginMessageQueue0 := pkg3.NewPluginMessageQueue()
	Manager1 := pkg15.NewManager(Logger0, EventBus0, ConversationMessageQueue0, PluginMessageQueue0, SessionRepository0, ChannelRepository0)
	ResourceRepository0 := pkg8.NewResourceRepository(DB0)
	Manager2 := pkg16.NewManager(ResourceRepository0, DataPaths0, Logger0)
	InvocationRepository0 := pkg8.NewInvocationRepository(DB0)
	InvocationRegistry0 := pkg13.NewInvocationRegistry(InvocationRepository0, Logger0)
	SessionService0 := pkg10.NewSessionService(SessionMapper0, SessionManager0, ConversationManager0, EventBus0, SettingManager0, Manager1, Manager2, InvocationRegistry0)
	SessionController0 := pkg11.NewSessionController(SessionService0)
	SettingMapper0 := pkg6.NewSettingMapper()
	SettingService0 := pkg10.NewSettingService(SettingMapper0, SettingManager0)
	SettingController0 := pkg11.NewSettingController(SettingService0)
	KeyManager0 := pkg17.NewKeyManager(Configuration0)
	AuthenticationManager0, err := pkg18.NewAuthenticationManager(KeyManager0, Logger0)
	if err != nil {
		return nil, err
	}
	AuthService0 := pkg10.NewAuthService(AuthenticationManager0)
	AuthController0 := pkg11.NewAuthController(AuthService0)
	Manager3 := pkg19.NewToolManager()
	Manager4 := pkg20.NewPluginResourceManager(Manager3, EventBus0, Logger0)
	Manager5 := pkg21.NewManager(PluginRepository0, EventBus0, Logger0)
	PluginManager0 := pkg22.NewPluginManager(PluginRepository0, Manager4, Manager5, Logger0)
	PluginMapper0 := pkg6.NewPluginMapper()
	PluginService0 := pkg10.NewPluginService(PluginManager0, Manager5, PluginMapper0)
	PluginController0 := pkg11.NewPluginController(PluginService0, Logger0)
	CronJobRepository0 := pkg8.NewCronJobRepository(DB0)
	NotificationRepository0 := pkg8.NewNotificationRepository(DB0)
	Manager6 := pkg23.NewManager(NotificationRepository0, Logger0)
	Manager7 := pkg24.NewCronJobManager(Logger0, CronJobRepository0, Manager6)
	CronJobMapper0 := pkg6.NewCronJobMapper()
	CronJobService0 := pkg10.NewCronJobService(Manager7, CronJobMapper0)
	CronJobController0 := pkg11.NewCronJobController(CronJobService0)
	ChannelMapper0 := pkg6.NewChannelMapper()
	ChannelService0 := pkg10.NewChannelService(SessionManager0, ChannelMapper0)
	ChannelController0 := pkg11.NewChannelController(ChannelService0)
	McpServerRepository0 := pkg8.NewMcpServerRepository(DB0)
	Manager8 := pkg25.NewManager(Logger0, McpServerRepository0, Manager3)
	McpServerMapper0 := pkg6.NewMcpServerMapper()
	McpService0 := pkg10.NewMcpService(Manager8, McpServerMapper0, Logger0)
	McpController0 := pkg11.NewMcpController(McpService0)
	TokenUsageRepository0 := pkg8.NewTokenUsageRepository(DB0)
	UsageMapper0 := pkg6.NewUsageMapper()
	UsageService0 := pkg10.NewUsageService(TokenUsageRepository0, SessionRepository0, UsageMapper0, Logger0)
	UsageController0 := pkg11.NewUsageController(UsageService0)
	NotificationMapper0 := pkg6.NewNotificationMapper()
	NotificationService0 := pkg10.NewNotificationService(NotificationRepository0, NotificationMapper0, Logger0)
	NotificationController0 := pkg11.NewNotificationController(NotificationService0)
	StatusService0 := pkg10.NewStatusService(Logger0)
	StatusController0 := pkg11.NewStatusController(StatusService0)
	ResourceMapper0 := pkg6.NewResourceMapper()
	ResourceService0 := pkg10.NewResourceService(Manager2, ResourceMapper0, Logger0)
	ResourceController0 := pkg11.NewResourceController(ResourceService0)
	RouteInitializer0 := pkg26.NewRouterInitializer(ModelProviderController0, SessionController0, SettingController0, AuthController0, PluginController0, CronJobController0, ChannelController0, McpController0, UsageController0, NotificationController0, StatusController0, ResourceController0)
	AuthMiddleware0 := pkg27.NewAuthMiddleware(AuthenticationManager0)
	Server0 := pkg4.NewServer(App0, Configuration0, Logger0, RouteInitializer0, AuthMiddleware0)
	Melody0 := pkg28.ProvideMelodyInstance(Server0, AuthMiddleware0, Logger0)
	ConversationHandler0 := pkg28.NewConversationHandler(SessionManager0, Logger0)
	Coordinator0 := pkg28.NewWebsocketCoordinator(Melody0, ConversationHandler0, Logger0)
	WebsocketWorker0 := pkg28.NewWebsocketWorker(ConversationMessageQueue0, Coordinator0, Logger0)
	Gateway0 := pkg29.NewGateway(Server0, Coordinator0)
	Pool0 := pkg30.NewAgentPool(Configuration0, Logger0)
	Notifier0 := pkg24.NewCronJobNotifier(Logger0, MessageRepository0, ConversationMessageQueue0)
	Manager9 := pkg31.NewManager(MessageRepository0, SessionRepository0)
	Worker0 := pkg13.NewWorker(Logger0, EventBus0, InvocationRegistry0, Pool0, Manager0, SessionManager0, ConversationManager0, ConversationMessageQueue0, PluginMessageQueue0, Manager3, Manager1, Manager7, Notifier0, TokenUsageRepository0, Manager9, Manager6, Manager2)
	Worker1 := pkg24.NewCronJobWorker(Logger0, Manager7, EventBus0, Manager6)
	IPCHost0 := pkg32.NewIPCHost(Configuration0, Logger0)
	PluginHost0 := pkg33.NewPluginHost(PluginManager0, Manager4, SessionManager0, Manager0, Manager1, EventBus0, PluginMessageQueue0, Logger0, Manager6)
	Entrypoint0 := pkg34.Run(DataDirInitializer0, WebsocketWorker0, DB0, Logger0, Gateway0, Worker0, Worker1, IPCHost0, PluginHost0, PluginManager0, Manager8, InvocationRegistry0)
	return Entrypoint0, nil
}
