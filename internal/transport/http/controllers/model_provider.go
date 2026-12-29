package controllers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/services"
	"github.com/nagare-agent/nagare/v2/internal/transport/http/utils"
	"github.com/nagare-agent/nagare/v2/pkgs/dtos/rest"
)

type ModelProviderController struct {
	modelProviderService *services.ModelProviderService
}

func (m *ModelProviderController) Add(ctx fiber.Ctx) error {
	request, err := utils.ParseBody[rest.AddModelProviderRequest](ctx)
	if err != nil {
		return err
	}

	response, err := m.modelProviderService.AddModelProvider(ctx.Context(), request)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusCreated)
}

func (m *ModelProviderController) Get(ctx fiber.Ctx) error {
	response, err := m.modelProviderService.GetModelProvider(ctx.Context(), &rest.GetModelProviderRequest{
		ID: ctx.Params("id"),
	})
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusOK)
}

func (m *ModelProviderController) List(ctx fiber.Ctx) error {
	response, err := m.modelProviderService.ListModelProviders(ctx.Context())
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusOK)
}

func (m *ModelProviderController) Update(ctx fiber.Ctx) error {
	request, err := utils.ParseBody[rest.UpdateModelProviderRequest](ctx)
	if err != nil {
		return err
	}
	request.ID = ctx.Params("id")

	response, err := m.modelProviderService.UpdateModelProvider(ctx.Context(), request)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusOK)
}

func (m *ModelProviderController) Delete(ctx fiber.Ctx) error {
	response, err := m.modelProviderService.DeleteModelProvider(ctx.Context(), &rest.DeleteModelProviderRequest{
		ID: ctx.Params("id"),
	})
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusOK)
}

func (m *ModelProviderController) GetModels(ctx fiber.Ctx) error {
	response, err := m.modelProviderService.GetModels(ctx.Context(), &rest.GetModelsRequest{
		ID: ctx.Params("id"),
	})
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusOK)
}

// @Injectable
func NewModelProviderController(modelProviderService *services.ModelProviderService) *ModelProviderController {
	return &ModelProviderController{modelProviderService: modelProviderService}
}
