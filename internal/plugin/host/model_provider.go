package host

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/domains"
	ipcContract "github.com/nagare-agent/nagare/v2/internal/transport/ipc/contract"
	contracts "github.com/nagare-agent/nagare/v2/pkgs/plugin/contracts"
)

func (h *PluginHost) handleGetModelProviders(connection ipcContract.Connection, event ipcContract.Event) {
	if _, ok := h.requireScope(connection, domains.ModelProviderFeature); !ok {
		h.sendEvent(connection, contracts.GetModelProvidersFailedEvent, &contracts.GetModelProvidersFailedEventPayload{Cause: "plugin not supported this feature"}, event.RequestID)
		return
	}

	providers, err := h.modelProviderMgr.ListProviders(context.Background())
	if err != nil {
		if h.logger != nil {
			h.logger.Warn("list model providers for plugin failed", "connection_id", connection.ID(), "err", err)
		}
		h.sendEvent(connection, contracts.GetModelProvidersFailedEvent, &contracts.GetModelProvidersFailedEventPayload{Cause: err.Error()}, event.RequestID)
		return
	}

	providerMap := make(map[string]string, len(providers))
	for _, provider := range providers {
		providerMap[provider.ID] = provider.Name
	}

	h.sendEvent(connection, contracts.GetModelProvidersSuccessEvent, &contracts.GetModelProvidersSuccessEventPayload{
		List: providerMap,
	}, event.RequestID)
}
