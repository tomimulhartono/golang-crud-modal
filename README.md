# golang-crud-modal

Golang CRUD using Bootstrap 5 modals, `fetch`, and MySQL on the standard library `net/http` router.

## Run

```sh
go mod tidy
DATABASE_DSN="root:@tcp(localhost:3306)/golang" go run ./cmd/server
```

Open http://localhost:8000.

## Table

```sql
CREATE TABLE mahasiswa (
  id         BIGINT AUTO_INCREMENT PRIMARY KEY,
  fullname   VARCHAR(255) NOT NULL,
  gender     CHAR(1)      NOT NULL,
  birthplace VARCHAR(255) NOT NULL,
  birthdate  DATE         NOT NULL,
  address    TEXT         NOT NULL
);
```
