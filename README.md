## 🏧🦫 GoBank 🦫🏧

APP developed by Marcelo Schneider Dalcin


### Technologies
- Golang
- Gin
- PostgreSQL
- Docker
- gRPC
- Kubernetes
- AWS
- Check go.mod for more...
- Special thanks to the whole Golang Community

### Prerequisites

*   [Go](https://golang.org/doc/install) (version 1.24 or higher)
*   [Docker](https://docs.docker.com/get-docker/)
*   [Make](https://www.gnu.org/software/make/)
*   [WSL](https://docs.microsoft.com/en-us/windows/wsl/install) (if on Windows)

### How to Install

**Create a `app.env` file** in the root of the project with the following content, replacing the placeholders:

- POSTGRES_USER= (here put a user)
- POSTGRES_PASSWORD= (here put a password)
- DB_URL=postgres://user:password@localhost:5432/go_bank?sslmode=disable
- SERVER_ADDRESS=0.0.0.0:8080
- DB_DRIVER=postgres

- Run with makefile!
