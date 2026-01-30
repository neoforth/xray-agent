package repository

import "context"

type User struct {
	Email        string
	UUID         string
	Status       string
	TrafficLimit int64
}

type UserRepository interface {
	LoadAllUsers(ctx context.Context) (map[string]User, error)
}

type MySQLUserRepo struct {
	db *DB
}

func NewMySQLUserRepo(db *DB) *MySQLUserRepo {
	return &MySQLUserRepo{db}
}

func (r *MySQLUserRepo) LoadAllUsers(ctx context.Context) (map[string]User, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT email, uuid, status, traffic_limit FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string]User{}
	for rows.Next() {
		var u User
		_ = rows.Scan(&u.Email, &u.UUID, &u.Status, &u.TrafficLimit)
		out[u.Email] = u
	}
	return out, nil
}
