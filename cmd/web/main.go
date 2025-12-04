package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"time"

	"logical-replication/internal/db"
)

var (
	legacyDB  *sql.DB
	harmonyDB *sql.DB
	tmpl      *template.Template
)

type User struct {
	ID        int
	Name      string
	Email     string
	CreatedAt time.Time
}

func main() {
	var err error

	legacyDB, err = sql.Open("postgres", db.LegacyConnStr)
	if err != nil {
		log.Fatal(err)
	}
	harmonyDB, err = sql.Open("postgres", db.HarmonyConnStr)
	if err != nil {
		log.Fatal(err)
	}

	tmpl = template.Must(template.New("").Parse(htmlTemplate))

	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/users/legacy", handleUsers("legacy", legacyDB))
	http.HandleFunc("/users/harmony", handleUsers("harmony", harmonyDB))
	http.HandleFunc("/insert/legacy", handleInsert(legacyDB))
	http.HandleFunc("/insert/harmony", handleInsert(harmonyDB))
	http.HandleFunc("/update/legacy", handleUpdate(legacyDB))
	http.HandleFunc("/update/harmony", handleUpdate(harmonyDB))
	http.HandleFunc("/delete/legacy", handleDelete(legacyDB))
	http.HandleFunc("/delete/harmony", handleDelete(harmonyDB))

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	tmpl.ExecuteTemplate(w, "index", nil)
}

func handleUsers(name string, conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		users := getUsers(conn)
		tmpl.ExecuteTemplate(w, "users", map[string]any{"db": name, "users": users})
	}
}

func handleInsert(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		name := r.FormValue("name")
		email := r.FormValue("email")
		conn.Exec("INSERT INTO users (name, email) VALUES ($1, $2)", name, email)
		w.Header().Set("HX-Trigger", "refresh")
		w.WriteHeader(200)
	}
}

func handleUpdate(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		id := r.FormValue("id")
		name := r.Header.Get("HX-Prompt")
		conn.Exec("UPDATE users SET name = $1 WHERE id = $2", name, id)
		w.Header().Set("HX-Trigger", "refresh")
		w.WriteHeader(200)
	}
}

func handleDelete(conn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		id := r.FormValue("id")
		conn.Exec("DELETE FROM users WHERE id = $1", id)
		w.Header().Set("HX-Trigger", "refresh")
		w.WriteHeader(200)
	}
}

func getUsers(conn *sql.DB) []User {
	rows, err := conn.Query("SELECT id, name, email, created_at FROM users ORDER BY id")
	if err != nil {
		return nil
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
		users = append(users, u)
	}
	return users
}

const htmlTemplate = `
{{define "index"}}
<!DOCTYPE html>
<html>
<head>
    <title>PostgreSQL Replication Demo</title>
    <script src="https://unpkg.com/htmx.org@1.9.10"></script>
    <style>
        * { box-sizing: border-box; margin: 0; padding: 0; }
        body { 
            font-family: 'SF Mono', 'Consolas', monospace; 
            background: #0d1117; 
            color: #c9d1d9; 
            padding: 2rem;
        }
        h1 { 
            text-align: center; 
            margin-bottom: 2rem; 
            color: #58a6ff;
            font-weight: 400;
        }
        .container { 
            display: grid; 
            grid-template-columns: 1fr 1fr; 
            gap: 2rem; 
            max-width: 1400px; 
            margin: 0 auto;
        }
        .panel { 
            background: #161b22; 
            border: 1px solid #30363d; 
            border-radius: 8px; 
            padding: 1.5rem;
        }
        .panel h2 { 
            color: #8b949e; 
            font-size: 0.75rem; 
            text-transform: uppercase; 
            letter-spacing: 0.1em;
            margin-bottom: 1rem;
            display: flex;
            align-items: center;
            gap: 0.5rem;
        }
        .legacy h2::before { content: "●"; color: #f97583; }
        .harmony h2::before { content: "●"; color: #7ee787; }
        table { width: 100%; border-collapse: collapse; margin-bottom: 1rem; }
        th, td { 
            padding: 0.75rem; 
            text-align: left; 
            border-bottom: 1px solid #21262d;
        }
        th { color: #8b949e; font-weight: 500; font-size: 0.75rem; }
        tr:hover { background: #1f2428; }
        form { display: flex; gap: 0.5rem; flex-wrap: wrap; }
        input { 
            background: #0d1117; 
            border: 1px solid #30363d; 
            color: #c9d1d9; 
            padding: 0.5rem 0.75rem; 
            border-radius: 4px;
            font-family: inherit;
            flex: 1;
            min-width: 100px;
        }
        input:focus { outline: none; border-color: #58a6ff; }
        button { 
            background: #238636; 
            color: white; 
            border: none; 
            padding: 0.5rem 1rem; 
            border-radius: 4px; 
            cursor: pointer;
            font-family: inherit;
        }
        button:hover { background: #2ea043; }
        button.delete { background: #da3633; }
        button.delete:hover { background: #f85149; }
        button.update { background: #1f6feb; }
        button.update:hover { background: #388bfd; }
        .empty { color: #484f58; font-style: italic; padding: 1rem 0; }
        .actions { display: flex; gap: 0.25rem; }
        .actions button { padding: 0.25rem 0.5rem; font-size: 0.75rem; }
    </style>
</head>
<body hx-on::refresh="htmx.trigger(document.body, 'load')">
    <h1>⚡ PostgreSQL Bidirectional Replication</h1>
    <div class="container">
        <div class="panel legacy">
            <h2>Legacy (5432)</h2>
            <div hx-get="/users/legacy" hx-trigger="load, refresh from:body" hx-swap="innerHTML"></div>
            <form hx-post="/insert/legacy" hx-swap="none">
                <input name="name" placeholder="Name" required>
                <input name="email" placeholder="Email" required>
                <button type="submit">Insert</button>
            </form>
        </div>
        <div class="panel harmony">
            <h2>Harmony (5433)</h2>
            <div hx-get="/users/harmony" hx-trigger="load, refresh from:body" hx-swap="innerHTML"></div>
            <form hx-post="/insert/harmony" hx-swap="none">
                <input name="name" placeholder="Name" required>
                <input name="email" placeholder="Email" required>
                <button type="submit">Insert</button>
            </form>
        </div>
    </div>
</body>
</html>
{{end}}

{{define "users"}}
<table>
    <thead>
        <tr><th>ID</th><th>Name</th><th>Email</th><th></th></tr>
    </thead>
    <tbody>
        {{range .users}}
        <tr>
            <td>{{.ID}}</td>
            <td>{{.Name}}</td>
            <td>{{.Email}}</td>
            <td class="actions">
                <button class="update" hx-post="/update/{{$.db}}" hx-vals='{"id":"{{.ID}}"}' hx-prompt="New name:" hx-swap="none">✎</button>
                <button class="delete" hx-post="/delete/{{$.db}}" hx-vals='{"id":"{{.ID}}"}' hx-confirm="Delete?" hx-swap="none">✕</button>
            </td>
        </tr>
        {{else}}
        <tr><td colspan="4" class="empty">No users</td></tr>
        {{end}}
    </tbody>
</table>
{{end}}
`
