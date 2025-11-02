package main

import (
    "database/sql"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "strconv"
    "time"

    "github.com/jmoiron/sqlx"
    _ "github.com/lib/pq"
)

type UserResponse struct {
    ID          int    `db:"id" json:"id"`
    Name        string `db:"name" json:"name"`
    City        string `db:"city" json:"city"`
    TotalOrders int    `db:"total_orders" json:"total_orders"`
}

var db *sqlx.DB

func main() {
    var err error
    db, err = sqlx.Connect("postgres", "host=localhost port=5432 user=postgres password=1234 dbname=test sslmode=disable")
    if err != nil {
        panic(err)
    }

    http.HandleFunc("/users", getUsers)
    log.Println("Server started on :8080")
    http.ListenAndServe(":8080", nil)
}

func getUsers(w http.ResponseWriter, r *http.Request) {
    q := r.URL.Query()
    city := q.Get("city")

    limit, _ := strconv.Atoi(q.Get("limit"))
    offset, _ := strconv.Atoi(q.Get("offset"))

    args := []interface{}{}
    sqlStr := `
        SELECT u.id, u.name, u.city, COUNT(o.id) AS total_orders
        FROM users u
        LEFT JOIN orders o ON u.id = o.user_id
    `

    if city != "" {
        sqlStr += " WHERE u.city = ? "
        args = append(args, city)
    }

    sqlStr += `
        GROUP BY u.id
        ORDER BY total_orders DESC, u.id DESC
    `

    if limit > 0 {
        sqlStr += " LIMIT ? "
        args = append(args, limit)
    }

    if offset > 0 {
        sqlStr += " OFFSET ? "
        args = append(args, offset)
    }

    start := time.Now()
    rows := []UserResponse{}
    err := db.Select(&rows, db.Rebind(sqlStr), args...)
    queryTime := time.Since(start).Milliseconds()

    w.Header().Set("X-Query-Time", fmt.Sprintf("%dms", queryTime))
    w.Header().Set("Content-Type", "application/json")

    if err != nil && err != sql.ErrNoRows {
        http.Error(w, err.Error(), 500)
        return
    }

    json.NewEncoder(w).Encode(rows)
}
