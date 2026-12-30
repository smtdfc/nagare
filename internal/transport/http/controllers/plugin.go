package controllers

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/utils"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/paths"
)

type PluginController struct {
	pluginService *services.PluginService
	logger        *slog.Logger
}

func (c *PluginController) List(ctx fiber.Ctx) error {
	data, err := c.pluginService.List(ctx)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *PluginController) InstallLocal(ctx fiber.Ctx) error {
	request, err := utils.ParseBody[rest.InstallLocalPluginRequest](ctx)
	if err != nil {
		return err
	}

	data, err := c.pluginService.InstallLocal(ctx, request.Path)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *PluginController) Install(ctx fiber.Ctx) error {
	archivePath, signaturePath, cleanup, err := c.saveUploads(ctx)
	if err != nil {
		return err
	}
	defer cleanup()

	data, err := c.pluginService.Install(ctx, archivePath, signaturePath)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *PluginController) Update(ctx fiber.Ctx) error {
	archivePath, signaturePath, cleanup, err := c.saveUploads(ctx)
	if err != nil {
		return err
	}
	defer cleanup()

	data, err := c.pluginService.Update(ctx, archivePath, signaturePath)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *PluginController) UpdateLocal(ctx fiber.Ctx) error {
	request, err := utils.ParseBody[rest.UpdateLocalPluginRequest](ctx)
	if err != nil {
		return err
	}

	data, err := c.pluginService.UpdateLocal(ctx, request.Path)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *PluginController) Uninstall(ctx fiber.Ctx) error {
	if err := c.pluginService.Uninstall(ctx, ctx.Params("id")); err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, struct{}{}, fiber.StatusOK)
}

func (c *PluginController) Activate(ctx fiber.Ctx) error {
	if err := c.pluginService.Activate(ctx, ctx.Params("id")); err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, struct{}{}, fiber.StatusOK)
}

func (c *PluginController) Deactivate(ctx fiber.Ctx) error {
	if err := c.pluginService.Deactivate(ctx, ctx.Params("id")); err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, struct{}{}, fiber.StatusOK)
}

func (c *PluginController) Status(ctx fiber.Ctx) error {
	data, err := c.pluginService.Status(ctx, ctx.Params("id"))
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *PluginController) Settings(ctx fiber.Ctx) error {
	data, err := c.pluginService.GetSettings(ctx, ctx.Params("id"))
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *PluginController) UpdateSettings(ctx fiber.Ctx) error {
	request, err := utils.ParseBody[rest.UpdatePluginSettingsRequest](ctx)
	if err != nil {
		return err
	}

	data, err := c.pluginService.UpdateSettings(ctx, ctx.Params("id"), request)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *PluginController) saveUploads(ctx fiber.Ctx) (string, string, func(), error) {
	cleanup := func() {}

	archive, err := ctx.FormFile("file")
	if err != nil {
		c.logger.Error("read plugin archive from form failed", "err", err)
		return "", "", cleanup, apperrors.ErrPluginFileInvalid
	}

	if ext := strings.ToLower(filepath.Ext(archive.Filename)); ext != ".nagare_plugin" {
		return "", "", cleanup, apperrors.ErrPluginFileInvalidFormat
	}

	dir := filepath.Join(paths.UploadDir, "plugins")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", "", cleanup, apperrors.ErrInstallPluginFailed
	}

	archivePath := filepath.Join(dir, uuid.NewString()+".nagare_plugin")
	if err := ctx.SaveFile(archive, archivePath); err != nil {
		c.logger.Error("save plugin archive failed", "err", err)
		return "", "", cleanup, apperrors.ErrInstallPluginFailed
	}

	saved := []string{archivePath}
	cleanup = func() {
		for _, path := range saved {
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				c.logger.Warn("remove uploaded plugin file failed", "path", path, "err", err)
			}
		}
	}

	signaturePath := ""
	if signature, err := ctx.FormFile("signature"); err == nil {
		if ext := strings.ToLower(filepath.Ext(signature.Filename)); ext != ".sig" {
			return "", "", cleanup, apperrors.ErrPluginFileInvalidFormat
		}

		signaturePath = filepath.Join(dir, uuid.NewString()+".sig")
		if err := ctx.SaveFile(signature, signaturePath); err != nil {
			c.logger.Error("save plugin signature failed", "err", err)
			return "", "", cleanup, apperrors.ErrInstallPluginFailed
		}
		saved = append(saved, signaturePath)
	}

	return archivePath, signaturePath, cleanup, nil
}

// @Injectable
func NewPluginController(pluginService *services.PluginService, logger *logger.Logger) *PluginController {
	return &PluginController{
		pluginService: pluginService,
		logger:        logger.With("module", "plugin-controller"),
	}
}
