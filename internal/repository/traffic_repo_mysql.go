package repository

import "context"

type MySQLTrafficRepo struct {
	db *DB
}

func NewMySQLTrafficRepo(db *DB) *MySQLTrafficRepo {
	return &MySQLTrafficRepo{db: db}
}

func (r *MySQLTrafficRepo) AddTraffic(
	ctx context.Context,
	email string,
	bytes int64,
) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO traffic_usage (email, bytes) VALUES (?, ?)`,
		email, bytes,
	)
	return err
}

func (r *MySQLTrafficRepo) GetUsedTraffic(
	ctx context.Context,
	email string,
) (int64, error) {
	var total int64
	err := r.db.QueryRowContext(ctx,
		`SELECT IFNULL(SUM(bytes), 0) FROM traffic_usage WHERE email = ?`,
		email,
	).Scan(&total)
	return total, err
}

func (r *MySQLTrafficRepo) GetTrafficLimit(
	ctx context.Context,
	email string,
) (int64, error) {
	var limit int64
	err := r.db.QueryRowContext(ctx,
		`SELECT traffic_limit FROM users WHERE email = ?`,
		email,
	).Scan(&limit)
	return limit, err
}
