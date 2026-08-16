# restaurant-ops

`restaurant-ops` is a pure-CLI Go tool for **餐饮连锁门店经营分析** (restaurant-chain
store operations analytics). It reads daily store operations CSV and reports
total revenue, per-store revenue ranking, top-N stores, and per-store revenue
mix.

## Input format

CSV with header `store,date,revenue,orders,customers`:

```
store,date,revenue,orders,customers
beijing,2024-01-01,1200.50,80,95
shanghai,2024-01-02,2000.00,150,160
```

- `store` — store identifier (string)
- `date` — date in `2006-01-02` format
- `revenue` — floating-point revenue
- `orders` — integer order count
- `customers` — integer customer count

## Usage

```sh
# Read from a file
go run . -input example/sample.csv

# Read from stdin
cat example/sample.csv | go run .

# Print usage
go run . --help
```

Exit codes:

- `0` — success
- `2` — usage error (bad flags / no input provided)
- `1` — runtime error (unreadable file, malformed CSV, etc.)

## Packages

- `internal/parse` — CSV parsing and per-store aggregation
- `internal/metrics` — ranking, growth, total revenue
- `internal/report` — top-N ranking and revenue mix

## Build

```sh
go build -o restaurant-ops .
```

## Docker

```sh
docker build -t restaurant-ops .
docker run --rm restaurant-ops --help
```

## License

MIT — see [LICENSE](LICENSE).
