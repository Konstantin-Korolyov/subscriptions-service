package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Konstantin-Korolyov/subscriptions-service/internal/model"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, sub *model.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error)
	Update(ctx context.Context, sub *model.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter map[string]interface{}) ([]model.Subscription, error)
	GetTotalCost(ctx context.Context, userID *uuid.UUID, serviceName *string, startDate, endDate time.Time) (int, error)
}

type subscriptionRepo struct {
	db *sqlx.DB
}

func NewSubscriptionRepository(db *sqlx.DB) SubscriptionRepository {
	return &subscriptionRepo{db: db}
}

func (r *subscriptionRepo) Create(ctx context.Context, sub *model.Subscription) error {
	sub.ID = uuid.New()
	sub.CreatedAt = time.Now()
	sub.UpdatedAt = sub.CreatedAt
	query := `
		INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.ExecContext(ctx, query,
		sub.ID, sub.ServiceName, sub.Price, sub.UserID,
		sub.StartDate, sub.EndDate, sub.CreatedAt, sub.UpdatedAt)
	return err
}

func (r *subscriptionRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	var sub model.Subscription
	query := `SELECT * FROM subscriptions WHERE id = $1`
	err := r.db.GetContext(ctx, &sub, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &sub, err
}

func (r *subscriptionRepo) Update(ctx context.Context, sub *model.Subscription) error {
	sub.UpdatedAt = time.Now()
	query := `
		UPDATE subscriptions
		SET service_name = $1, price = $2, user_id = $3, start_date = $4, end_date = $5, updated_at = $6
		WHERE id = $7
	`
	_, err := r.db.ExecContext(ctx, query,
		sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate, sub.UpdatedAt, sub.ID)
	return err
}

func (r *subscriptionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *subscriptionRepo) List(ctx context.Context, filter map[string]interface{}) ([]model.Subscription, error) {
	// Для простоты сделаем без фильтрации, вернём все записи.
	// Можно расширить позже.
	var subs []model.Subscription
	query := `SELECT * FROM subscriptions ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &subs, query)
	return subs, err
}

func (r *subscriptionRepo) GetTotalCost(ctx context.Context, userID *uuid.UUID, serviceName *string, startDate, endDate time.Time) (int, error) {
	// Рассчитываем сумму стоимости подписок, активных в заданном интервале.
	// Подписка считается активной в месяце, если start_date <= последний день месяца и (end_date IS NULL OR end_date >= первый день месяца).
	// Упростим: подписка активна в месяце, если её период пересекается с интервалом [startDate, endDate].
	// startDate и endDate заданы как первый день месяца (например '2025-07-01' для июля).
	// Тогда условие: start_date <= endDate AND (end_date IS NULL OR end_date >= startDate).
	// Суммируем price за каждый месяц? Но подписка может длиться несколько месяцев. Нужно суммировать стоимость за каждый месяц отдельно.
	// В задании: "подсчет суммарной стоимости всех подписок за выбранный период". Вероятно, нужно суммировать стоимость подписок, которые действовали в этом периоде,
	// причём каждая подписка учитывается один раз (если она действовала хотя бы один день в периоде, то её полная стоимость?).
	// Но логичнее: если подписка стоила 400 руб/мес и действовала 3 месяца, то за период, например, июль-август, её вклад = 400*2 = 800 руб.
	// Поэтому нужна более сложная логика: нужно для каждой подписки определить количество месяцев пересечения с интервалом и умножить на price.
	// Это можно сделать на уровне SQL, используя generate_series или расчёт в коде.
	// Для упрощения (в тестовом задании) можно просто просуммировать price всех подписок, которые были активны в любой момент периода.
	// Но тогда результат будет не корректен для подписок длительностью более месяца. Уточним: стоимость подписки — месячная, значит и считать надо помесячно.
	// Реализуем корректный расчёт через SQL с generate_series.

	// Параметры: userID опционально, serviceName опционально.
	// Формируем базовый запрос с CTE, который генерирует все месяцы в интервале и джойнит подписки, пересекающиеся с каждым месяцем.
	// Затем суммируем price.
	query := `
		WITH months AS (
			SELECT generate_series($1::date, $2::date, '1 month'::interval)::date AS month_start
		),
		active_subs AS (
			SELECT s.price, m.month_start
			FROM subscriptions s
			CROSS JOIN months m
			WHERE s.start_date <= (m.month_start + interval '1 month' - interval '1 day')::date
			  AND (s.end_date IS NULL OR s.end_date >= m.month_start)
			  AND ($3::uuid IS NULL OR s.user_id = $3)
			  AND ($4::text IS NULL OR s.service_name = $4)
		)
		SELECT COALESCE(SUM(price), 0) FROM active_subs
	`
	var total int
	err := r.db.GetContext(ctx, &total, query, startDate, endDate, userID, serviceName)
	return total, err
}
