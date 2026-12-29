package repositories

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/models"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/uptrace/bun"
)

type TokenUsageRepository struct {
	db *bun.DB
}

func (r *TokenUsageRepository) mapToModel(entity *domains.TokenUsage) *models.TokenUsage {
	return &models.TokenUsage{
		ID:               entity.ID,
		SessionID:        entity.SessionID,
		InvokeID:         entity.InvokeID,
		ProviderID:       entity.ProviderID,
		Model:            entity.Model,
		Kind:             entity.Kind,
		Status:           entity.Status,
		InputTokens:      entity.InputTokens,
		CachedTokens:     entity.CachedTokens,
		CacheWriteTokens: entity.CacheWriteTokens,
		OutputTokens:     entity.OutputTokens,
		ReasoningTokens:  entity.ReasoningTokens,
		TotalTokens:      entity.TotalTokens,
		CreatedAt:        entity.CreatedAt,
	}
}

func (r *TokenUsageRepository) CreateBatch(ctx context.Context, usages []*domains.TokenUsage) error {
	if len(usages) == 0 {
		return nil
	}

	stored := make([]*models.TokenUsage, len(usages))
	for i, usage := range usages {
		if usage.ID == "" {
			id, err := uuid.NewV7()
			if err != nil {
				return err
			}
			usage.ID = id.String()
		}
		stored[i] = r.mapToModel(usage)
	}

	_, err := r.db.NewInsert().Model(&stored).Exec(ctx)
	return err
}

var usageGroupByExprs = map[string]string{
	domains.UsageGroupByDay:      "date(tu.created_at)",
	domains.UsageGroupByModel:    "tu.model",
	domains.UsageGroupByProvider: "COALESCE(tu.provider, '')",
	domains.UsageGroupBySession:  "tu.session",
	domains.UsageGroupByKind:     "tu.kind",
}

type usageAggregateRow struct {
	Key              string `bun:"key"`
	SessionID        string `bun:"session_id"`
	SessionTitle     string `bun:"session_title"`
	ProviderID       string `bun:"provider_id"`
	ProviderName     string `bun:"provider_name"`
	Model            string `bun:"model"`
	Kind             string `bun:"kind"`
	InputTokens      int64  `bun:"input_tokens"`
	CachedTokens     int64  `bun:"cached_tokens"`
	CacheWriteTokens int64  `bun:"cache_write_tokens"`
	OutputTokens     int64  `bun:"output_tokens"`
	ReasoningTokens  int64  `bun:"reasoning_tokens"`
	TotalTokens      int64  `bun:"total_tokens"`
	Responses        int64  `bun:"responses"`
}

func (row *usageAggregateRow) toDomain() *domains.TokenUsageAggregate {
	return &domains.TokenUsageAggregate{
		Key:              row.Key,
		SessionID:        row.SessionID,
		SessionTitle:     row.SessionTitle,
		ProviderID:       row.ProviderID,
		ProviderName:     row.ProviderName,
		Model:            row.Model,
		Kind:             row.Kind,
		InputTokens:      row.InputTokens,
		CachedTokens:     row.CachedTokens,
		CacheWriteTokens: row.CacheWriteTokens,
		OutputTokens:     row.OutputTokens,
		ReasoningTokens:  row.ReasoningTokens,
		TotalTokens:      row.TotalTokens,
		Responses:        row.Responses,
	}
}

func dimExpr(groupBy, dim, column string) string {
	if groupBy == dim {
		return column
	}
	return "''"
}

func (r *TokenUsageRepository) queryAggregates(ctx context.Context, filter domains.UsageFilter, groupBy string) ([]*domains.TokenUsageAggregate, error) {
	keyExpr := "''"
	if groupBy != "" {
		keyExpr = usageGroupByExprs[groupBy]
	}

	clauses := []string{"1 = 1"}
	args := make([]any, 0, 6)
	if filter.From != nil {
		clauses = append(clauses, "tu.created_at >= ?")
		args = append(args, *filter.From)
	}
	if filter.To != nil {
		clauses = append(clauses, "tu.created_at <= ?")
		args = append(args, *filter.To)
	}
	if filter.ProviderID != "" {
		clauses = append(clauses, "tu.provider = ?")
		args = append(args, filter.ProviderID)
	}
	if filter.Model != "" {
		clauses = append(clauses, "tu.model = ?")
		args = append(args, filter.Model)
	}
	if filter.SessionID != "" {
		clauses = append(clauses, "tu.session = ?")
		args = append(args, filter.SessionID)
	}
	if filter.Kind != "" {
		clauses = append(clauses, "tu.kind = ?")
		args = append(args, filter.Kind)
	}

	sessionTitleExpr := "''"
	if groupBy == domains.UsageGroupBySession {
		sessionTitleExpr = "COALESCE(MAX(s.title), '')"
	}
	providerNameExpr := "''"
	if groupBy == domains.UsageGroupByProvider {
		providerNameExpr = "COALESCE(MAX(mp.name), '')"
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, `SELECT %s AS key,
			%s AS session_id,
			%s AS session_title,
			%s AS provider_id,
			%s AS provider_name,
			%s AS model,
			%s AS kind,
			COALESCE(SUM(tu.input_tokens), 0) AS input_tokens,
			COALESCE(SUM(tu.cached_tokens), 0) AS cached_tokens,
			COALESCE(SUM(tu.cache_write_tokens), 0) AS cache_write_tokens,
			COALESCE(SUM(tu.output_tokens), 0) AS output_tokens,
			COALESCE(SUM(tu.reasoning_tokens), 0) AS reasoning_tokens,
			COALESCE(SUM(tu.total_tokens), 0) AS total_tokens,
			COUNT(*) AS responses
		FROM token_usages tu
		LEFT JOIN sessions s ON s.id = tu.session
		LEFT JOIN model_providers mp ON mp.id = tu.provider
		WHERE %s`,
		keyExpr,
		dimExpr(groupBy, domains.UsageGroupBySession, "tu.session"),
		sessionTitleExpr,
		dimExpr(groupBy, domains.UsageGroupByProvider, "COALESCE(tu.provider, '')"),
		providerNameExpr,
		dimExpr(groupBy, domains.UsageGroupByModel, "tu.model"),
		dimExpr(groupBy, domains.UsageGroupByKind, "tu.kind"),
		strings.Join(clauses, " AND "),
	)
	if groupBy != "" {
		fmt.Fprintf(&sb, " GROUP BY %s ORDER BY key ASC", keyExpr)
	}

	var rows []*usageAggregateRow
	if err := r.db.NewRaw(sb.String(), args...).Scan(ctx, &rows); err != nil {
		return nil, err
	}

	aggregates := make([]*domains.TokenUsageAggregate, len(rows))
	for i, row := range rows {
		aggregates[i] = row.toDomain()
	}

	return aggregates, nil
}

func (r *TokenUsageRepository) Summary(ctx context.Context, filter domains.UsageFilter, groupBy string) ([]*domains.TokenUsageAggregate, error) {
	if groupBy != "" {
		if _, ok := usageGroupByExprs[groupBy]; !ok {
			return nil, fmt.Errorf("unsupported usage group_by: %s", groupBy)
		}
	}

	return r.queryAggregates(ctx, filter, groupBy)
}

func (r *TokenUsageRepository) SessionSummary(ctx context.Context, sessionID string) (*domains.SessionUsage, error) {
	filter := domains.UsageFilter{SessionID: sessionID}

	totals, err := r.queryAggregates(ctx, filter, "")
	if err != nil {
		return nil, err
	}

	breakdown, err := r.queryAggregates(ctx, filter, domains.UsageGroupByModel)
	if err != nil {
		return nil, err
	}

	summary := &domains.SessionUsage{
		SessionID: sessionID,
		Breakdown: breakdown,
	}
	if len(totals) > 0 {
		total := totals[0]
		summary.InputTokens = total.InputTokens
		summary.CachedTokens = total.CachedTokens
		summary.CacheWriteTokens = total.CacheWriteTokens
		summary.OutputTokens = total.OutputTokens
		summary.ReasoningTokens = total.ReasoningTokens
		summary.TotalTokens = total.TotalTokens
		summary.Responses = total.Responses
	}

	return summary, nil
}

// @Injectable
func NewTokenUsageRepository(db *bun.DB) *TokenUsageRepository {
	return &TokenUsageRepository{db: db}
}
