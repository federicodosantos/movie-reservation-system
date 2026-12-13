include .env

run-app:
	go run cmd/main.go

run-seed:
	go run cmd/seed/main.go

migration-file:
	@migrate create -ext sql -dir db/migration -seq create_roles_table
	@migrate create -ext sql -dir db/migration -seq create_users_table
	@migrate create -ext sql -dir db/migration -seq create_genres_table
	@migrate create -ext sql -dir db/migration -seq create_movies_table
	@migrate create -ext sql -dir db/migration -seq create_teaters_table
	@migrate create -ext sql -dir db/migration -seq create_seats_table
	@migrate create -ext sql -dir db/migration -seq create_show_times_table
	@migrate create -ext sql -dir db/migration -seq create_transactions_table
	@migrate create -ext sql -dir db/migration -seq create_booked_seats_table
	@migrate create -ext sql -dir db/migration -seq create_sessions_table

migrate-up:
	@migrate -path db/migration -database "postgres://${DB_USERNAME}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable" up

migrate-down:
	@migrate -path db/migration -database "postgres://${DB_USERNAME}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable" down
