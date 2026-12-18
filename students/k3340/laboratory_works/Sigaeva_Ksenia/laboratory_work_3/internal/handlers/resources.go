package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type resource struct {
	table  string
	fields []string
}

var resources = map[string]resource{
	"newspapers": {"newspapers", []string{
		"title", "publication_index", "editor_last_name", "editor_first_name",
		"editor_middle_name", "current_price", "is_active",
	}},
	"issues":          {"issues", []string{"newspaper_id", "issue_date"}},
	"printing-houses": {"printing_houses", []string{"name", "address"}},
	"post-offices":    {"post_offices", []string{"number", "address", "is_active"}},
	"demands":         {"demands", []string{"issue_id", "post_office_id", "quantity"}},
	"print-runs":      {"print_runs", []string{"issue_id", "printing_house_id", "quantity"}},
	"allocations":     {"allocations", []string{"print_run_id", "demand_id", "quantity"}},
}

type api struct {
	db   *pgxpool.Pool
	auth *authHandler
}

func (a *api) user(w http.ResponseWriter, r *http.Request, write bool) bool {
	id, _, err := a.auth.authenticate(r)
	if err != nil {
		writeJSON(w, 401, map[string]string{"error": "unauthorized"})
		return false
	}
	if write {
		var role string
		err := a.db.QueryRow(
			r.Context(),
			"SELECT role FROM users WHERE id=$1",
			id,
		).Scan(&role)
		if err != nil || role != "operator" {
			writeJSON(w, 403, map[string]string{"error": "operator role required"})
			return false
		}
	}
	return true
}

func decodeMap(w http.ResponseWriter, r *http.Request) (map[string]any, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.UseNumber()
	var v map[string]any
	if err := d.Decode(&v); err != nil || v == nil {
		writeJSON(w, 400, map[string]string{"error": "invalid JSON object"})
		return nil, false
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		writeJSON(w, 400, map[string]string{"error": "extra JSON content"})
		return nil, false
	}
	return v, true
}

func (a *api) collection(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("resource")
	res, ok := resources[name]
	if !ok {
		http.NotFound(w, r)
		return
	}
	if !a.user(w, r, r.Method == "POST") {
		return
	}
	if r.Method == "GET" {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		if page < 1 {
			page = 1
		}
		if page > 1000000 {
			writeJSON(w, 400, map[string]string{"error": "invalid page"})
			return
		}
		query := "SELECT row_to_json(t) FROM (SELECT * FROM " + res.table +
			" ORDER BY id LIMIT 20 OFFSET $1) t"
		rows, err := a.db.Query(r.Context(), query, (page-1)*20)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "database error"})
			return
		}
		defer rows.Close()
		items := []json.RawMessage{}
		for rows.Next() {
			var b []byte
			if rows.Scan(&b) != nil {
				break
			}
			items = append(items, b)
		}
		if rows.Err() != nil {
			writeJSON(w, 500, map[string]string{"error": "database error"})
			return
		}
		writeJSON(w, 200, map[string]any{"page": page, "items": items})
		return
	}
	v, ok := decodeMap(w, r)
	if !ok {
		return
	}
	if err := validateFields(name, v, true); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if name == "allocations" {
		a.createAllocation(w, r, v)
		return
	}
	if name == "print-runs" {
		a.createRun(w, r, v)
		return
	}
	cols, args := columns(res, v)
	marks := make([]string, len(cols))
	for i := range marks {
		marks[i] = fmt.Sprintf("$%d", i+1)
		if cols[i] == "current_price" {
			marks[i] += "::text::numeric"
		}
	}
	var data []byte
	query := "INSERT INTO " + res.table + " (" + strings.Join(cols, ",") +
		") VALUES (" + strings.Join(marks, ",") +
		") RETURNING row_to_json(" + res.table + ")"
	err := a.db.QueryRow(r.Context(), query, args...).Scan(&data)
	if err != nil {
		writeJSON(w, 409, map[string]string{"error": "invalid or conflicting data"})
		return
	}
	writeJSON(w, 201, json.RawMessage(data))
}

func (a *api) item(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("resource")
	res, ok := resources[name]
	if !ok {
		http.NotFound(w, r)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeJSON(w, 400, map[string]string{"error": "invalid id"})
		return
	}
	if !a.user(w, r, r.Method != "GET") {
		return
	}
	if r.Method == "GET" {
		var b []byte
		query := "SELECT row_to_json(t) FROM (SELECT * FROM " + res.table +
			" WHERE id=$1) t"
		err := a.db.QueryRow(r.Context(), query, id).Scan(&b)
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "database error"})
			return
		}
		writeJSON(w, 200, json.RawMessage(b))
		return
	}
	if r.Method == "DELETE" {
		if name == "allocations" || name == "print-runs" {
			writeJSON(w, 409, map[string]string{"error": "historical records cannot be deleted"})
			return
		}
		tag, err := a.db.Exec(r.Context(), "DELETE FROM "+res.table+" WHERE id=$1", id)
		if err != nil {
			writeJSON(w, 409, map[string]string{"error": "record has dependencies"})
			return
		}
		if tag.RowsAffected() == 0 {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(204)
		return
	}
	v, ok := decodeMap(w, r)
	if !ok {
		return
	}
	if err := validateFields(name, v, false); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if name == "allocations" || name == "print-runs" || name == "issues" || name == "demands" {
		writeJSON(w, 409, map[string]string{"error": "changes to linked records require a dedicated operation"})
		return
	}
	cols, args := columns(res, v)
	if len(cols) == 0 {
		writeJSON(w, 400, map[string]string{"error": "empty update"})
		return
	}
	sets := make([]string, len(cols))
	for i, c := range cols {
		sets[i] = fmt.Sprintf("%s=$%d", c, i+1)
		if c == "current_price" {
			sets[i] += "::text::numeric"
		}
	}
	args = append(args, id)
	var b []byte
	query := "UPDATE " + res.table + " SET " + strings.Join(sets, ",") +
		fmt.Sprintf(" WHERE id=$%d RETURNING row_to_json(%s)", len(args), res.table)
	err = a.db.QueryRow(r.Context(), query, args...).Scan(&b)
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		writeJSON(w, 409, map[string]string{"error": "invalid or conflicting data"})
		return
	}
	writeJSON(w, 200, json.RawMessage(b))
}

func columns(res resource, v map[string]any) ([]string, []any) {
	cols := []string{}
	args := []any{}
	for _, f := range res.fields {
		if x, ok := v[f]; ok {
			cols = append(cols, f)
			if n, ok := x.(json.Number); ok {
				if f == "current_price" {
					args = append(args, n.String())
				} else {
					i, _ := n.Int64()
					args = append(args, i)
				}
			} else {
				args = append(args, x)
			}
		}
	}
	return cols, args
}

func positive(v any) bool {
	n, ok := v.(json.Number)
	if !ok {
		return false
	}
	i, e := n.Int64()
	return e == nil && i > 0
}

func validateFields(name string, v map[string]any, create bool) error {
	res := resources[name]
	allowed := map[string]bool{}
	for _, f := range res.fields {
		allowed[f] = true
	}
	for f, x := range v {
		if !allowed[f] {
			return fmt.Errorf("unknown field %s", f)
		}
		if strings.HasSuffix(f, "_id") || f == "quantity" {
			if !positive(x) {
				return fmt.Errorf("%s must be a positive integer", f)
			}
		}
		if f == "issue_date" {
			s, ok := x.(string)
			if !ok {
				return fmt.Errorf("invalid issue_date")
			}
			if _, err := time.Parse("2006-01-02", s); err != nil {
				return fmt.Errorf("invalid issue_date")
			}
		}
		if f == "current_price" {
			n, ok := x.(json.Number)
			if !ok {
				return fmt.Errorf("invalid current_price")
			}
			price, err := strconv.ParseFloat(n.String(), 64)
			if err != nil || price < 0 {
				return fmt.Errorf("invalid current_price")
			}
		}
		if f == "is_active" {
			if _, ok := x.(bool); !ok {
				return fmt.Errorf("invalid is_active")
			}
		}
		if f != "current_price" && f != "is_active" &&
			f != "issue_date" && f != "quantity" &&
			!strings.HasSuffix(f, "_id") && x != nil {
			s, ok := x.(string)
			if !ok || strings.TrimSpace(s) == "" {
				return fmt.Errorf("invalid %s", f)
			}
		}
	}
	if create {
		required := map[string][]string{
			"newspapers":      {"title", "publication_index", "editor_last_name", "editor_first_name", "current_price"},
			"issues":          {"newspaper_id", "issue_date"},
			"printing-houses": {"name", "address"},
			"post-offices":    {"number", "address"},
			"demands":         {"issue_id", "post_office_id", "quantity"},
			"print-runs":      {"issue_id", "printing_house_id", "quantity"},
			"allocations":     {"print_run_id", "demand_id", "quantity"},
		}
		for _, f := range required[name] {
			if v[f] == nil {
				return fmt.Errorf("%s is required", f)
			}
		}
	}
	return nil
}

func (a *api) createAllocation(w http.ResponseWriter, r *http.Request, v map[string]any) {
	ctx := r.Context()
	runID, _ := v["print_run_id"].(json.Number).Int64()
	demandID, _ := v["demand_id"].(json.Number).Int64()
	n, _ := v["quantity"].(json.Number).Int64()
	tx, err := a.db.Begin(ctx)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "database error"})
		return
	}
	defer tx.Rollback(ctx)
	var ri, di, rq, dq, usedR, usedD int64
	var status string
	err = tx.QueryRow(ctx, `
		SELECT issue_id, quantity, status
		FROM print_runs
		WHERE id = $1
		FOR UPDATE
	`, runID).Scan(&ri, &rq, &status)
	if err == nil {
		err = tx.QueryRow(ctx, `
			SELECT issue_id, quantity
			FROM demands
			WHERE id = $1
			FOR UPDATE
		`, demandID).Scan(&di, &dq)
	}
	if err != nil || ri != di || status != "planned" {
		writeJSON(w, 422, map[string]string{"error": "invalid print run or demand"})
		return
	}
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(quantity), 0)
		FROM allocations
		WHERE print_run_id = $1
	`, runID).Scan(&usedR)
	if err == nil {
		err = tx.QueryRow(ctx, `
			SELECT COALESCE(SUM(quantity), 0)
			FROM allocations
			WHERE demand_id = $1
		`, demandID).Scan(&usedD)
	}
	if err != nil || n+usedR > rq || n+usedD > dq {
		writeJSON(w, 422, map[string]string{"error": "quantity exceeds print run or demand"})
		return
	}
	var b []byte
	err = tx.QueryRow(ctx, `
		INSERT INTO allocations (print_run_id, demand_id, quantity)
		VALUES ($1, $2, $3)
		ON CONFLICT (print_run_id, demand_id) DO UPDATE
		SET quantity = allocations.quantity + EXCLUDED.quantity
		WHERE allocations.status = 'planned'
		RETURNING row_to_json(allocations)
	`, runID, demandID, n).Scan(&b)
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, 409, map[string]string{"error": "allocation already dispatched"})
		return
	}
	if err != nil {
		writeJSON(w, 409, map[string]string{"error": "invalid or conflicting data"})
		return
	}
	if tx.Commit(ctx) != nil {
		writeJSON(w, 500, map[string]string{"error": "database error"})
		return
	}
	writeJSON(w, 201, json.RawMessage(b))
}

func (a *api) createRun(w http.ResponseWriter, r *http.Request, v map[string]any) {
	ctx := r.Context()
	issueID, _ := v["issue_id"].(json.Number).Int64()
	houseID, _ := v["printing_house_id"].(json.Number).Int64()
	quantity, _ := v["quantity"].(json.Number).Int64()
	tx, e := a.db.Begin(ctx)
	if e != nil {
		writeJSON(w, 500, map[string]string{"error": "database error"})
		return
	}
	defer tx.Rollback(ctx)
	var closed bool
	e = tx.QueryRow(ctx, `
		SELECT closed_at IS NOT NULL
		FROM printing_houses
		WHERE id = $1
		FOR UPDATE
	`, houseID).Scan(&closed)
	if e != nil || closed {
		writeJSON(w, 422, map[string]string{"error": "printing house unavailable"})
		return
	}
	var b []byte
	e = tx.QueryRow(ctx, `
		INSERT INTO print_runs (issue_id, printing_house_id, quantity)
		VALUES ($1, $2, $3)
		RETURNING row_to_json(print_runs)
	`, issueID, houseID, quantity).Scan(&b)
	if e != nil {
		writeJSON(w, 409, map[string]string{"error": "invalid print run"})
		return
	}
	if tx.Commit(ctx) != nil {
		writeJSON(w, 500, map[string]string{"error": "database error"})
		return
	}
	writeJSON(w, 201, json.RawMessage(b))
}
