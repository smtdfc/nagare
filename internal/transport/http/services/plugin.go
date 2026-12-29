package services

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	pluginManager "github.com/nagare-agent/nagare/v2/internal/plugin/manager"
	pluginsettings "github.com/nagare-agent/nagare/v2/internal/plugin/settings"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/mappers"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

func signatureWarning(status string) string {
	switch status {
	case domains.SignatureStatusUnsigned:
		return "This plugin is not signed. Only install plugins from a source you trust."
	case domains.SignatureStatusUnverified:
		return "This plugin has a signature, but no trusted public key was found. Add the publisher's public key to the trusted folder and reinstall."
	default:
		return ""
	}
}

type PluginService struct {
	pluginMgr   *pluginManager.PluginManager
	settingsMgr *pluginsettings.Manager
	mapper      *mappers.PluginMapper
}

func (s *PluginService) List(ctx context.Context) (*rest.ListPluginsResponse, error) {
	entities, err := s.pluginMgr.List(ctx)
	if err != nil {
		return nil, err
	}

	return &rest.ListPluginsResponse{Plugins: s.mapper.ToDtoList(entities)}, nil
}

func (s *PluginService) Install(ctx context.Context, archivePath, signaturePath string) (*rest.InstallPluginResponse, error) {
	entity, err := s.pluginMgr.InstallWithSignature(ctx, archivePath, signaturePath)
	if err != nil {
		return nil, err
	}

	return &rest.InstallPluginResponse{
		Plugin:  s.mapper.ToDto(entity),
		Warning: signatureWarning(entity.SignatureStatus),
	}, nil
}

func (s *PluginService) InstallLocal(ctx context.Context, path string) (*rest.InstallLocalPluginResponse, error) {
	entity, err := s.pluginMgr.Install(ctx, path)
	if err != nil {
		return nil, err
	}

	return &rest.InstallLocalPluginResponse{
		Plugin:  s.mapper.ToDto(entity),
		Warning: signatureWarning(entity.SignatureStatus),
	}, nil
}

func (s *PluginService) Update(ctx context.Context, archivePath, signaturePath string) (*rest.UpdatePluginResponse, error) {
	entity, err := s.pluginMgr.UpdateWithSignature(ctx, archivePath, signaturePath)
	if err != nil {
		return nil, err
	}

	return &rest.UpdatePluginResponse{
		Plugin:  s.mapper.ToDto(entity),
		Warning: signatureWarning(entity.SignatureStatus),
	}, nil
}

func (s *PluginService) UpdateLocal(ctx context.Context, path string) (*rest.UpdateLocalPluginResponse, error) {
	entity, err := s.pluginMgr.Update(ctx, path)
	if err != nil {
		return nil, err
	}

	return &rest.UpdateLocalPluginResponse{
		Plugin:  s.mapper.ToDto(entity),
		Warning: signatureWarning(entity.SignatureStatus),
	}, nil
}

func (s *PluginService) Uninstall(ctx context.Context, id string) error {
	return s.pluginMgr.Uninstall(ctx, id)
}

func (s *PluginService) Activate(ctx context.Context, id string) error {
	return s.pluginMgr.Activate(ctx, id)
}

func (s *PluginService) Deactivate(ctx context.Context, id string) error {
	return s.pluginMgr.Deactivate(ctx, id)
}

func (s *PluginService) Status(ctx context.Context, id string) (*rest.GetPluginStatusResponse, error) {
	status, err := s.pluginMgr.GetPluginStatus(ctx, id)
	if err != nil {
		return nil, err
	}

	return &rest.GetPluginStatusResponse{
		Status: &rest.PluginStatus{
			PID:         status.PID,
			PackageName: status.PackageName,
			Name:        status.Name,
			Version:     status.Version,
			CPUPercent:  status.CPUPercent,
			MemoryUsage: status.MemoryUsage,
		},
	}, nil
}

func (s *PluginService) GetSettings(ctx context.Context, id string) (*rest.GetPluginSettingsResponse, error) {
	settings, err := s.settingsMgr.GetSettings(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.mapper.ToSettingsDto(settings), nil
}

func (s *PluginService) UpdateSettings(
	ctx context.Context,
	id string,
	req *rest.UpdatePluginSettingsRequest,
) (*rest.UpdatePluginSettingsResponse, error) {
	result, err := s.settingsMgr.UpdateSettings(ctx, id, s.mapper.ToSettingsUpdate(req))
	if err != nil {
		return nil, err
	}
	return &rest.UpdatePluginSettingsResponse{
		Settings:        s.mapper.ToSettingsDto(result.Settings),
		RestartRequired: result.RestartRequired,
	}, nil
}

// @Injectable
func NewPluginService(
	pluginMgr *pluginManager.PluginManager,
	settingsMgr *pluginsettings.Manager,
	mapper *mappers.PluginMapper,
) *PluginService {
	return &PluginService{pluginMgr: pluginMgr, settingsMgr: settingsMgr, mapper: mapper}
}
