package main

import (
"fmt"

"example.com/api/api-test/db"
)

// DELIBERATELY VULNERABLE: demo for Semgrep. Never merge.
func badQuery(email string) {
query := fmt.Sprintf("SELECT * FROM users WHERE email = '%s'", email)
db.DB.Query(query)
}
