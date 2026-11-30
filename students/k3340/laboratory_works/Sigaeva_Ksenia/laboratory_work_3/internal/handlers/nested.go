package handlers

import (
	"encoding/json"
	"net/http"
)

func (a *api) houseDetail(w http.ResponseWriter, r *http.Request) {
	if !a.user(w, r, false) {
		return
	}
	var b []byte
	e := a.db.QueryRow(r.Context(), `SELECT row_to_json(x) FROM (SELECT ph.id,ph.name,ph.address,ph.closed_at,COALESCE((SELECT json_agg(y) FROM (SELECT pr.id,pr.quantity,pr.status,i.issue_date,n.title newspaper FROM print_runs pr JOIN issues i ON i.id=pr.issue_id JOIN newspapers n ON n.id=i.newspaper_id WHERE pr.printing_house_id=ph.id ORDER BY pr.id)y),'[]') print_runs FROM printing_houses ph WHERE ph.id=$1)x`, r.PathValue("id")).Scan(&b)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, 200, json.RawMessage(b))
}

func (a *api) newspaperHouses(w http.ResponseWriter, r *http.Request) {
	if !a.user(w, r, false) {
		return
	}
	var b []byte
	e := a.db.QueryRow(r.Context(), `SELECT row_to_json(x) FROM (SELECT n.id,n.title,COALESCE((SELECT json_agg(y) FROM (SELECT DISTINCT ph.id,ph.name,ph.address FROM printing_houses ph JOIN print_runs pr ON pr.printing_house_id=ph.id JOIN issues i ON i.id=pr.issue_id WHERE i.newspaper_id=n.id AND pr.status<>'cancelled' ORDER BY ph.id)y),'[]') printing_houses FROM newspapers n WHERE n.id=$1)x`, r.PathValue("id")).Scan(&b)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, 200, json.RawMessage(b))
}
