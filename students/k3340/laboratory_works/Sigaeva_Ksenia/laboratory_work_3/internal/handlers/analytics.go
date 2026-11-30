package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5"
)

var analytics = map[string]struct{ param, sql string }{
	"printing-addresses": {"newspaper_id", `
		SELECT DISTINCT ph.id, ph.name, ph.address
		FROM printing_houses ph
		JOIN print_runs pr ON pr.printing_house_id = ph.id
		JOIN issues i ON i.id = pr.issue_id
		WHERE i.newspaper_id = $1::text::bigint
		  AND pr.status = 'printed'
		ORDER BY ph.id
	`},
	"largest-circulation": {"printing_house_id", `
		WITH runs AS (
			SELECT n.id, n.title, n.editor_last_name, pr.quantity
			FROM newspapers n
			JOIN issues i ON i.newspaper_id = n.id
			JOIN print_runs pr ON pr.issue_id = i.id
			WHERE pr.printing_house_id = $1::text::bigint
			  AND pr.status = 'printed'
		)
		SELECT DISTINCT id, title, editor_last_name, quantity
		FROM runs
		WHERE quantity = (SELECT MAX(quantity) FROM runs)
	`},
	"post-offices": {"min_price", `
		SELECT DISTINCT po.id, po.number, po.address
		FROM post_offices po
		JOIN demands d ON d.post_office_id = po.id
		JOIN allocations a ON a.demand_id = d.id
		JOIN issues i ON i.id = d.issue_id
		JOIN newspapers n ON n.id = i.newspaper_id
		WHERE a.status = 'dispatched'
		  AND n.current_price > $1::text::numeric
		ORDER BY po.id
	`},
	"small-deliveries": {"max_quantity", `
		SELECT n.id, n.title, po.number, SUM(a.quantity) quantity
		FROM allocations a
		JOIN demands d ON d.id = a.demand_id
		JOIN post_offices po ON po.id = d.post_office_id
		JOIN issues i ON i.id = d.issue_id
		JOIN newspapers n ON n.id = i.newspaper_id
		WHERE a.status = 'dispatched'
		GROUP BY n.id, po.number
		HAVING SUM(a.quantity) < $1::text::bigint
		ORDER BY n.id, po.number
	`},
}

func (a *api) analytics(w http.ResponseWriter, r *http.Request) {
	if !a.user(w, r, false) {
		return
	}
	name := r.PathValue("name")
	if name == "printing-addresses" && r.URL.Query().Get("title") != "" {
		rows, err := a.db.Query(r.Context(), `
			SELECT row_to_json(x)
			FROM (
				SELECT DISTINCT ph.id, ph.name, ph.address
				FROM printing_houses ph
				JOIN print_runs pr ON pr.printing_house_id = ph.id
				JOIN issues i ON i.id = pr.issue_id
				JOIN newspapers n ON n.id = i.newspaper_id
				WHERE n.title = $1
				  AND pr.status = 'printed'
				ORDER BY ph.id
			) x
		`, r.URL.Query().Get("title"))
		a.rows(w, rows, err)
		return
	}
	if name == "destinations" {
		id := r.URL.Query().Get("newspaper_id")
		address := r.URL.Query().Get("printing_address")
		if id == "" || address == "" {
			writeJSON(w, 400, map[string]string{"error": "newspaper_id and printing_address are required"})
			return
		}
		rows, err := a.db.Query(r.Context(), `
			SELECT row_to_json(x)
			FROM (
				SELECT po.id, po.number, po.address, SUM(al.quantity) quantity
				FROM post_offices po
				JOIN demands d ON d.post_office_id = po.id
				JOIN allocations al ON al.demand_id = d.id
				JOIN print_runs pr ON pr.id = al.print_run_id
				JOIN printing_houses ph ON ph.id = pr.printing_house_id
				JOIN issues i ON i.id = pr.issue_id
				WHERE i.newspaper_id = $1::text::bigint
				  AND ph.address = $2
				  AND al.status = 'dispatched'
				GROUP BY po.id
				ORDER BY po.id
			) x
		`, id, address)
		a.rows(w, rows, err)
		return
	}
	q, ok := analytics[name]
	if !ok {
		http.NotFound(w, r)
		return
	}
	value := r.URL.Query().Get(q.param)
	if value == "" {
		writeJSON(w, 400, map[string]string{"error": q.param + " is required"})
		return
	}
	rows, err := a.db.Query(r.Context(), "SELECT row_to_json(x) FROM ("+q.sql+") x", value)
	a.rows(w, rows, err)
}

func (a *api) rows(w http.ResponseWriter, rows pgx.Rows, err error) {
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid query"})
		return
	}
	defer rows.Close()
	items := []json.RawMessage{}
	for rows.Next() {
		var b []byte
		if e := rows.Scan(&b); e != nil {
			writeJSON(w, 500, map[string]string{"error": "database error"})
			return
		}
		items = append(items, b)
	}
	if rows.Err() != nil {
		writeJSON(w, 500, map[string]string{"error": "database error"})
		return
	}
	writeJSON(w, 200, items)
}

func (a *api) certificate(w http.ResponseWriter, r *http.Request) {
	if !a.user(w, r, false) {
		return
	}
	var b []byte
	err := a.db.QueryRow(r.Context(), `SELECT row_to_json(t) FROM (SELECT id,title,publication_index,current_price,CURRENT_TIMESTAMP generated_at FROM newspapers WHERE id=$1) t`, r.PathValue("id")).Scan(&b)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, 200, json.RawMessage(b))
}

func (a *api) report(w http.ResponseWriter, r *http.Request) {
	if !a.user(w, r, false) {
		return
	}
	rows, err := a.db.Query(r.Context(), `SELECT row_to_json(z) FROM (SELECT ph.id,ph.name,ph.address,
	COALESCE((SELECT SUM(pr.quantity) FROM print_runs pr WHERE pr.printing_house_id=ph.id AND pr.status='printed'),0) total_printed,
	COALESCE((SELECT json_agg(x) FROM (SELECT n.id newspaper_id,n.title,SUM(pr.quantity) quantity FROM print_runs pr JOIN issues i ON i.id=pr.issue_id JOIN newspapers n ON n.id=i.newspaper_id WHERE pr.printing_house_id=ph.id AND pr.status='printed' GROUP BY n.id ORDER BY n.id) x),'[]') newspapers,
	COALESCE((SELECT json_agg(y) FROM (SELECT po.number,po.address,n.title,SUM(al.quantity) quantity FROM allocations al JOIN print_runs pr ON pr.id=al.print_run_id JOIN demands d ON d.id=al.demand_id JOIN post_offices po ON po.id=d.post_office_id JOIN issues i ON i.id=pr.issue_id JOIN newspapers n ON n.id=i.newspaper_id WHERE pr.printing_house_id=ph.id AND al.status='dispatched' GROUP BY po.id,n.id ORDER BY po.number,n.id) y),'[]') deliveries
	FROM printing_houses ph ORDER BY ph.id) z`)
	a.rows(w, rows, err)
}
