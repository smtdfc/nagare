package repositories

import (
	"context"

	"github.com/nagare-agent/nagare/v2/internal/datastore/database/models"
	"github.com/uptrace/bun"
)

type KVRepository struct {
	db *bun.DB
}

func (m *KVRepository) Get(ctx context.Context, scope string, keys []string) (map[string]string, error) {
	var rows []models.KV
	query := m.db.NewSelect().Model(&rows).Where("scope = ?", scope)
	if len(keys) > 0 {
		query = query.Where(`"key" IN (?)`, bun.List(keys))
	}
	if err := query.Scan(ctx); err != nil {
		return nil, err
	}

	values := make(map[string]string, len(rows))
	for _, row := range rows {
		values[row.Key] = row.Value
	}
	return values, nil
}

func (m *KVRepository) Update(ctx context.Context, scope string, values map[string]string) error {
	if len(values) == 0 {
		return nil
	}

	return m.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		for key, value := range values {
			row := &models.KV{
				Scope: scope,
				Key:   key,
				Value: value,
			}
			_, err := tx.NewInsert().Model(row).
				On("CONFLICT (scope, key) DO UPDATE SET value = EXCLUDED.value, updated_at = CURRENT_TIMESTAMP").
				Exec(ctx)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (m *KVRepository) Delete(ctx context.Context, scope string, keys []string) error {
	if len(keys) == 0 {
		return nil
	}

	_, err := m.db.NewDelete().Model((*models.KV)(nil)).
		Where("scope = ?", scope).
		Where(`"key" IN (?)`, bun.List(keys)).
		Exec(ctx)
	return err
}

// @Injectable
func NewKVRepository(db *bun.DB) *KVRepository {
	return &KVRepository{db: db}
}
