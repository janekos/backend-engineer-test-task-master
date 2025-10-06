## Ticket scoring service for a helpdesk system (homework)

### Description
Solution with two services for aggregating, calculating and serving ticket scores for a helpdesk system. The purpose of creating two services was to avoid big calculations during runtime and instead do them in a separate job service.

### Job service
Simple service that has one job which aggregates all ticket scores daily and stores them in a database. 

### RPC service
Service that implements 4 RPC methods intended for retrieving aggregated ticket scores in varying date ranges

### How to run
Put your database file in the root directory and name it `database.db`.
Or update .env file with your database connection string.

#### Local Development
```bash
cd job_service
go run main.go

cd rpc_service
go run main.go
```

#### Docker Compose
```bash
docker-compose up --build
```

### Deployment
Possible deployment considerations would be to use a container orchestration tool like Kubernetes or Docker Swarm. The job service doesn't need to be scaled horizontally, but the RPC service could be scaled horizontally to handle more requests.