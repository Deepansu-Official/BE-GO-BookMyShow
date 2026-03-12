run:
	go run cmd/bookmyshow/main.go

MIGRATIONS_DIR = database/migrations

# Creates a new go migration
# Usage: make new-migration NAME=migration_name
new-migration:
ifndef NAME
	$(error Usage: make new-migration NAME=your_migration_name)
endif
	goose -dir $(MIGRATIONS_DIR) create $(NAME) go

# Prints status of all migrations
# Usage: make migrate-status
migrate-status:
	go run cmd/migrate/main.go status

# Applies all migrations
# Usage: make migrate-up 
migrate-up:
	go run cmd/migrate/main.go up

# Applies migrations upto a particular version
# Usage: make migrate-up-to version=20260311072340 
migrate-up-to:
	go run cmd/migrate/main.go up-to $(version)

# Rolls back the single latest migration
# Usage: make migrate-down 
migrate-down:
	go run cmd/migrate/main.go down

# Rolls back down to a particular version
# Usage: make migrate-down-to version=20260311072340 
migrate-down-to:
	go run cmd/migrate/main.go down-to $(version)

# !Warning : Use carefully 
# Rolls back all migrations
# Usage: make migrate-reset 
migrate-reset:
	go run cmd/migrate/main.go reset
	