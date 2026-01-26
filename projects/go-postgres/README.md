# Go/Postgres project

## Setup
- Start psql service (I use Homebrew -> brew services start postgresql@18), create a database (stocksdb), create a table (stocks)
    - I used a CREATE TABLE string directly in the Postgres CLI. Follow the fields listed in models/models when creating table.
- Run the server with `go run main.go` 
- Follow the endpoints in router/router.go to test functionality
    - Seed your db with some JSON with POST request to localhost:8080/api/stock. Put this **JSON** in the body

```JSON
{
    "name": "BITC",
    "price": 90000,
    "company": "Bitcoin"
}
```

## Technology explored
- gorilla/mux -> HTTP routing
- postgresql@18 -> database

## Notes
#### Convenient Postgres commands
- `psql -d {database}`
    - or put "postgres" which is a global flag. Then you can use `\c {database}` afterwards. 
- \dt -> describe tables
- \q -> quit out of psql 
- \l or \list -> list databases
