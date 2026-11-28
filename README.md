<div align="center">

<img src="docs/screenshots/banner.png" alt="golang-crud-modal" width="100%">

### Student records CRUD in Go, with Bootstrap 5 modals and no page reloads

The table, the add form and the edit form are all rendered by Go `html/template`.<br>
The browser swaps them in with `fetch`, so every create, update and delete happens inside a modal.

![Go](https://img.shields.io/badge/Go_1.27-00ADD8?style=flat-square&logo=go&logoColor=white)
![net/http](https://img.shields.io/badge/router-net%2Fhttp_(stdlib)-00ADD8?style=flat-square)
![MySQL](https://img.shields.io/badge/MySQL-4479A1?style=flat-square&logo=mysql&logoColor=white)
![Bootstrap](https://img.shields.io/badge/Bootstrap_5.3-7952B3?style=flat-square&logo=bootstrap&logoColor=white)
![Dependencies](https://img.shields.io/badge/dependencies-1_(mysql_driver)-22c55e?style=flat-square)

</div>

---

## 📸 Screenshots

<img src="docs/screenshots/list.png" alt="Student list" width="100%">

<img src="docs/screenshots/modals.png" alt="Add and edit modals" width="100%">

<sub>Screenshots use demo data.</sub>

## ✨ Highlights

- 🪶 **Standard library only.** Routing uses Go 1.22+ method patterns (`GET /{$}`, `POST /mahasiswa/store`); the only dependency is the MySQL driver.
- 🧩 **Server-rendered fragments.** The form and the table rows are Go templates; the server returns HTML for the modal and JSON with re-rendered rows after each change.
- 📦 **Single binary.** Templates are embedded with `//go:embed`, so the server runs from any directory.
- ✅ **Validation on the server.** Required fields, length limits, gender `M`/`F` and a real `YYYY-MM-DD` date.
- 🛡️ **Hardened server.** `http.CrossOriginProtection` (CSRF), a 1 MB request body limit and read, write and idle timeouts.
- 🔒 **Safe SQL.** Every query uses placeholders.

## 🧭 How a request flows

```mermaid
sequenceDiagram
    autonumber
    participant B as Browser
    participant S as Go server (net/http)
    participant DB as MySQL

    B->>S: GET /
    S->>DB: SELECT … FROM mahasiswa
    S-->>B: index.html with rows (html/template)
    B->>S: GET /mahasiswa/get_form?id=2
    S-->>B: form.html (filled), shown in a Bootstrap modal
    B->>S: POST /mahasiswa/store (form data)
    S->>DB: UPDATE mahasiswa …
    S-->>B: { "message": "Data berhasil diubah", "data": "<tr>…</tr>" }
    Note over B: tbody.innerHTML = data, then close the modal
```

## 📡 Routes

| Method | Path | Returns |
| --- | --- | --- |
| `GET` | `/` | Page with the full table |
| `GET` | `/mahasiswa/get_form` | Empty "Add" form (HTML fragment) |
| `GET` | `/mahasiswa/get_form?id={id}` | Filled "Edit" form (HTML fragment) |
| `POST` | `/mahasiswa/store` | Create, or update when `txt_id` is set → `{ message, data }` |
| `POST` | `/mahasiswa/delete` | Delete by `id` → `{ message, data }` |

## 🚀 Getting started

Requirements: Go 1.27+ and MySQL or MariaDB.

**1. Create the table**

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

**2. Run the server**

```sh
go mod tidy
DATABASE_DSN="root:@tcp(localhost:3306)/golang" go run ./cmd/server
```

Open <http://localhost:8000>. If `DATABASE_DSN` is not set, it falls back to `root:@tcp(localhost:3306)/golang`.

## 📁 Project structure

```
cmd/server/main.go           HTTP server, routes and timeouts
internal/database/           MySQL connection (DATABASE_DSN)
internal/mahasiswa/
  mahasiswa.go               model
  repository.go              SQL queries
  handler.go                 handlers, validation, JSON responses
web/
  web.go                     //go:embed templates
  templates/index.html       page + fetch logic
  templates/form.html        add / edit modal
  templates/data.html        table rows
```
