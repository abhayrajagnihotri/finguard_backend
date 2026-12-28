# FinGuard

A financial transaction API with risk assessment, built with Go and Gin.

## Prerequisites

- Go 1.26+
- PostgreSQL

## Getting Started

Clone the repo and install dependencies:

```bash
git clone <repo-url>
cd finguard
go mod download
```

## Commands

| Command      |      Description              |
|       ---    |                            ---|
| `make run`   |      Start the backend server |
| `make build` |      Compile to `bin/finguard`|
| `make clean` |      Delete the `bin/` folder |

## API Endpoints

Base URL: `http://localhost:8080/api/v1`

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/transactions` | List all transactions (paginated) |
| `GET` | `/transactions/:id` | Get a transaction by ID |
| `POST` | `/transactions` | Create a new transaction |

### POST /transactions — Request Body

```json
{
  "customer_id": "cust_123",
  "amount_minor": 5000,
  "currency": "USD",
  "merchant_id": "merch_456",
  "country_code": "US",
  "payment_method": "card"
}
```

> `amount_minor` is the amount in the smallest currency unit (e.g. cents for USD).

### GET /transactions — Query Params

| Param | Type | Description |
|---|---|---|
| `customer_id` | string | Filter by customer (optional) |
| `limit` | int | Max results, 1–100 (default 20) |
| `offset` | int | Pagination offset (default 0) |
