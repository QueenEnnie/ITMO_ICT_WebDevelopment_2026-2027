package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func (a *api) completeRun(w http.ResponseWriter, r *http.Request) {
	if !a.user(w, r, true) {
		return
	}
	id, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if e != nil || id < 1 {
		writeJSON(w, 400, map[string]string{"error": "invalid id"})
		return
	}
	ctx := r.Context()
	tx, e := a.db.Begin(ctx)
	if e != nil {
		writeJSON(w, 500, map[string]string{"error": "database error"})
		return
	}
	defer tx.Rollback(ctx)
	var houseID int64
	e = tx.QueryRow(ctx, "SELECT printing_house_id FROM print_runs WHERE id=$1", id).Scan(&houseID)
	if e != nil {
		writeJSON(w, 409, map[string]string{"error": "run not found"})
		return
	}
	var closed bool
	e = tx.QueryRow(ctx, "SELECT closed_at IS NOT NULL FROM printing_houses WHERE id=$1 FOR UPDATE", houseID).Scan(&closed)
	if e != nil || closed {
		writeJSON(w, 409, map[string]string{"error": "printing house unavailable"})
		return
	}
	tag, e := tx.Exec(ctx, `UPDATE print_runs SET status='printed' WHERE id=$1 AND status='planned' AND printing_house_id=$2`, id, houseID)
	if e != nil {
		writeJSON(w, 500, map[string]string{"error": "database error"})
		return
	}
	if tag.RowsAffected() == 0 {
		writeJSON(w, 409, map[string]string{"error": "run cannot be completed"})
		return
	}
	if tx.Commit(ctx) != nil {
		writeJSON(w, 500, map[string]string{"error": "database error"})
		return
	}
	w.WriteHeader(204)
}

func (a *api) dispatch(w http.ResponseWriter, r *http.Request) {
	if !a.user(w, r, true) {
		return
	}
	id, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if e != nil || id < 1 {
		writeJSON(w, 400, map[string]string{"error": "invalid id"})
		return
	}
	tag, e := a.db.Exec(r.Context(), `UPDATE allocations SET status='dispatched',dispatched_at=CURRENT_TIMESTAMP WHERE id=$1 AND status='planned' AND EXISTS (SELECT 1 FROM print_runs pr WHERE pr.id=print_run_id AND pr.status='printed')`, id)
	if e != nil {
		writeJSON(w, 500, map[string]string{"error": "database error"})
		return
	}
	if tag.RowsAffected() == 0 {
		writeJSON(w, 409, map[string]string{"error": "allocation cannot be dispatched"})
		return
	}
	w.WriteHeader(204)
}

func (a *api) closeHouse(w http.ResponseWriter, r *http.Request) {
	if !a.user(w, r, true) {
		return
	}
	id, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if e != nil || id < 1 {
		writeJSON(w, 400, map[string]string{"error": "invalid id"})
		return
	}
	var input struct {
		TargetID int64 `json:"target_id"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	if input.TargetID < 1 || input.TargetID == id {
		writeJSON(w, 400, map[string]string{"error": "invalid target_id"})
		return
	}
	ctx := r.Context()
	tx, e := a.db.Begin(ctx)
	if e != nil {
		writeJSON(w, 500, map[string]string{"error": "database error"})
		return
	}
	defer tx.Rollback(ctx)
	var closed bool
	var targetClosed bool
	first, second := id, input.TargetID
	if first > second {
		first, second = second, first
	}
	for _, houseID := range []int64{first, second} {
		var value bool
		e = tx.QueryRow(ctx, "SELECT closed_at IS NOT NULL FROM printing_houses WHERE id=$1 FOR UPDATE", houseID).Scan(&value)
		if e != nil {
			writeJSON(w, 404, map[string]string{"error": "printing house not found"})
			return
		}
		if houseID == id {
			closed = value
		} else {
			targetClosed = value
		}
	}
	if closed || targetClosed {
		writeJSON(w, 409, map[string]string{"error": "printing house already closed"})
		return
	}
	var pending int
	e = tx.QueryRow(ctx, `SELECT COUNT(*) FROM allocations al JOIN print_runs pr ON pr.id=al.print_run_id WHERE pr.printing_house_id=$1 AND pr.status='printed' AND al.status='planned'`, id).Scan(&pending)
	if e != nil || pending > 0 {
		writeJSON(w, 409, map[string]string{"error": "complete pending deliveries first"})
		return
	}
	_, e = tx.Exec(ctx, "UPDATE print_runs SET printing_house_id=$1 WHERE printing_house_id=$2 AND status='planned'", input.TargetID, id)
	if e != nil {
		writeJSON(w, 500, map[string]string{"error": "cannot transfer runs"})
		return
	}
	_, e = tx.Exec(ctx, "UPDATE printing_houses SET closed_at=CURRENT_TIMESTAMP WHERE id=$1", id)
	if e != nil || tx.Commit(ctx) != nil {
		writeJSON(w, 500, map[string]string{"error": "cannot close printing house"})
		return
	}
	w.WriteHeader(204)
}

func (a *api) closurePlan(w http.ResponseWriter, r *http.Request) {
	if !a.user(w, r, false) {
		return
	}
	id, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if e != nil || id < 1 {
		writeJSON(w, 400, map[string]string{"error": "invalid id"})
		return
	}
	var name string
	var closed bool
	e = a.db.QueryRow(r.Context(), "SELECT name,closed_at IS NOT NULL FROM printing_houses WHERE id=$1", id).Scan(&name, &closed)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	rows, e := a.db.Query(r.Context(), `SELECT row_to_json(x) FROM (SELECT pr.id,pr.issue_id,pr.quantity,n.title newspaper FROM print_runs pr JOIN issues i ON i.id=pr.issue_id JOIN newspapers n ON n.id=i.newspaper_id WHERE pr.printing_house_id=$1 AND pr.status='planned' ORDER BY pr.id)x`, id)
	if e != nil {
		writeJSON(w, 500, map[string]string{"error": "database error"})
		return
	}
	defer rows.Close()
	items := []any{}
	for rows.Next() {
		var b []byte
		if rows.Scan(&b) != nil {
			writeJSON(w, 500, map[string]string{"error": "database error"})
			return
		}
		items = append(items, json.RawMessage(b))
	}
	if rows.Err() != nil {
		writeJSON(w, 500, map[string]string{"error": "database error"})
		return
	}
	var pending int
	e = a.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM allocations al JOIN print_runs pr ON pr.id=al.print_run_id WHERE pr.printing_house_id=$1 AND pr.status='printed' AND al.status='planned'`, id).Scan(&pending)
	if e != nil {
		writeJSON(w, 500, map[string]string{"error": "database error"})
		return
	}
	writeJSON(w, 200, map[string]any{"id": id, "name": name, "closed": closed, "planned_runs": items, "pending_deliveries": pending})
}
