package promocode_postgres

import (
	"context"
	"errors"
	"fmt"
	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"promocode/internal/core/config"
	"promocode/internal/core/domain"
)

type Promocode struct {
	db *pgxpool.Pool
}

func NewPromocodePostgres(db *pgxpool.Pool) *Promocode {
	return &Promocode{db: db}
}

func (r *Promocode) Create(ctx context.Context, p *domain.Promocode) (*domain.Promocode, error) {
	query, args, err := config.Psql.
		Insert("promocodes").
		Columns("code", "discount_percent", "activation_limit", "expires_at").
		Values(p.Code, p.DiscountPercent, p.ActivationLimit, p.ExpiresAt).
		Suffix("RETURNING id, created_at, updated_at, activation_count").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	err = r.db.QueryRow(ctx, query, args...).Scan(
		&p.ID,
		&p.CreatedAt,
		&p.UpdatedAt,
		&p.ActivationCount,
	)
	if err != nil {
		return nil, fmt.Errorf("create promocode: %w", err)
	}

	return p, nil
}

func (r *Promocode) GetAll(ctx context.Context) ([]*domain.Promocode, error) {
	query, args, err := config.Psql.
		Select(
			"id",
			"code",
			"discount_percent",
			"activation_limit",
			"activation_count",
			"expires_at",
			"created_at",
			"updated_at",
		).
		From("promocodes").
		OrderBy("id ASC").
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query promocodes: %w", err)
	}
	defer rows.Close()

	items, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[domain.Promocode])
	if err != nil {
		return nil, fmt.Errorf("collect rows: %w", err)
	}

	return items, nil
}

func (r *Promocode) GetById(ctx context.Context, id int) (*domain.Promocode, error) {
	query, args, err := config.Psql.
		Select(
			"id",
			"code",
			"discount_percent",
			"activation_limit",
			"activation_count",
			"expires_at",
			"created_at",
			"updated_at",
		).
		From("promocodes").
		Where(sq.Eq{"id": id}).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	p, err := pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByName[domain.Promocode])
	if err != nil {
		return nil, fmt.Errorf("collect row: %w", err)
	}

	return p, nil
}

func (r *Promocode) Activate(ctx context.Context, code string, email string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	updateQuery, updateArgs, err := config.Psql.
		Update("promocodes").
		Set("activation_count", sq.Expr("activation_count + 1")).
		Where(sq.Eq{"code": code}).
		Where("activation_count < activation_limit").
		Where("expires_at > NOW()").
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return err
	}

	var promocodeID int
	err = tx.QueryRow(ctx, updateQuery, updateArgs...).Scan(&promocodeID)
	if err != nil {
		return errors.New("promocode not found, expired or limit reached")
	}

	// Вставляем активацию
	insertQuery, insertArgs, err := config.Psql.
		Insert("promocode_activations").
		Columns("promocode_id", "email").
		Values(promocodeID, email).
		ToSql()
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, insertQuery, insertArgs...)
	if err != nil {
		// откатываем счетчик если UNIQUE сработал
		rollbackQuery := `
			UPDATE promocodes 
			SET activation_count = activation_count - 1 
			WHERE id = $1
		`
		_, _ = tx.Exec(ctx, rollbackQuery, promocodeID)

		return errors.New("already activated")
	}

	return tx.Commit(ctx)
}
