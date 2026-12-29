package settings

import (
	"context"
	"strconv"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
)

const conversationSettingScope = "conversation_setting"

const (
	keyDefaultChatModel         = "default_chat_model"
	keyDefaultChatModelProvider = "default_chat_model_provider"
	keyMaxOutputToken           = "max_output_token"
	keySummaryModel             = "summary_model"
	keySummaryModelProvider     = "summary_model_provider"
)

var conversationSettingKeys = []string{
	keyDefaultChatModel,
	keyDefaultChatModelProvider,
	keyMaxOutputToken,
	keySummaryModel,
	keySummaryModelProvider,
}

type SettingManager struct {
	logger      *logger.Logger
	kvRepo      *repositories.KVRepository
	providerMgr *modelprovider.Manager
}

func (m *SettingManager) logError(message string, args ...any) {
	if m.logger == nil {
		return
	}
	m.logger.Error(message, args...)
}

func (m *SettingManager) GetConversationSetting(ctx context.Context) (*domains.ConversationSetting, error) {
	values, err := m.kvRepo.Get(ctx, conversationSettingScope, conversationSettingKeys)
	if err != nil {
		m.logError("get conversation setting failed", "err", err)
		return nil, apperrors.ErrGetSettingsFailed
	}

	setting := &domains.ConversationSetting{
		DefaultChatModel:         values[keyDefaultChatModel],
		DefaultChatModelProvider: values[keyDefaultChatModelProvider],
		SummaryModel:             values[keySummaryModel],
		SummaryModelProvider:     values[keySummaryModelProvider],
	}

	if raw, ok := values[keyMaxOutputToken]; ok && raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil {
			m.logError("parse max output token failed", "err", err, "value", raw)
			return nil, apperrors.ErrGetSettingsFailed
		}
		setting.MaxOutputToken = &value
	}

	return setting, nil
}

func (m *SettingManager) validateProvider(ctx context.Context, id string) error {
	if id == "" {
		return nil
	}
	if m.providerMgr == nil {
		return apperrors.ErrGetModelProviderFailed
	}

	_, err := m.providerMgr.GetProvider(ctx, id)
	return err
}

func (m *SettingManager) UpdateConversationSetting(
	ctx context.Context,
	patch *domains.ConversationSettingUpdate,
) (*domains.ConversationSetting, error) {
	if patch != nil {
		for _, id := range []*string{patch.DefaultChatModelProvider, patch.SummaryModelProvider} {
			if id == nil {
				continue
			}
			if err := m.validateProvider(ctx, *id); err != nil {
				return nil, err
			}
		}
	}

	values := make(map[string]string)
	if patch != nil {
		if patch.DefaultChatModel != nil {
			values[keyDefaultChatModel] = *patch.DefaultChatModel
		}
		if patch.DefaultChatModelProvider != nil {
			values[keyDefaultChatModelProvider] = *patch.DefaultChatModelProvider
		}
		if patch.MaxOutputToken != nil {
			values[keyMaxOutputToken] = strconv.Itoa(*patch.MaxOutputToken)
		}
		if patch.SummaryModel != nil {
			values[keySummaryModel] = *patch.SummaryModel
		}
		if patch.SummaryModelProvider != nil {
			values[keySummaryModelProvider] = *patch.SummaryModelProvider
		}
	}

	if err := m.kvRepo.Update(ctx, conversationSettingScope, values); err != nil {
		m.logError("update conversation setting failed", "err", err)
		return nil, apperrors.ErrUpdateSettingsFailed
	}

	return m.GetConversationSetting(ctx)
}

// @Injectable
func NewSettingManager(
	logger *logger.Logger,
	kvRepo *repositories.KVRepository,
	providerMgr *modelprovider.Manager,
) *SettingManager {
	return &SettingManager{
		logger:      logger,
		kvRepo:      kvRepo,
		providerMgr: providerMgr,
	}
}
