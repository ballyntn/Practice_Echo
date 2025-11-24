Simple Echo v4 playground backed by PostgreSQL and pgx for experimenting with user CRUD handlers.

### Prerequisites
- Go 1.20+
- PostgreSQL running locally (default conn string: `postgresql://postgres:1234@localhost:5432/db_first?sslmode=disable`)
- `git` for cloning

### Getting Started
1. Clone the repo and install modules:
   ```bash
   git clone https://github.com/<your-org>/echo2.git
   cd echo2
   go mod download
   ```
2. Adjust the connection string in `config/database.go` if your Postgres instance differs.
3. Run the server:
   ```bash
   go run main.go
   ```
   The API listens on `:3000`.

### API Surface
- `GET /` – Health check text response.
- `POST /users` – Creates a user (validation only, persistence placeholder).
- Additional CRUD handlers (`GetAllUsers`, etc.) exist in `main.go` but are currently commented out until the repository layer is completed.

### Development Notes
- Database bootstrapping in `main.go` seeds a sample `test` table for quick demos.
- Repository and service packages (`models/`, `service/`) are scaffolds for a proper data layer; expand them when ready to persist users via pgx.

### Next Steps
- Implement `models.UserRepository.CreateUser`.
- Finish `repositories/user_repository.go` with concrete pgx queries.
- Wire the CRUD Echo routes once the repository persists data correctly.

