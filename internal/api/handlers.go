package api
import (
    "encoding/json"
    "net/http"
    "project/internal/storage"
    "project/internal/worker"
    "strconv"
    "strings"
)
type submitRequest struct {
    Links []string `json:"links"`
}
func RegisterHandlers(mux *http.ServeMux, store storage.Storage, q worker.Queue) {
    mux.HandleFunc("/submit", func(w http.ResponseWriter, r *http.Request) {
        var req submitRequest
        json.NewDecoder(r.Body).Decode(&req)
        id := store.CreateTask(req.Links)
        q.Enqueue(id)
        res := store.LoadTask(id)
        out := map[string]any{
            "links":     res.Results,
            "links_num": id,
        }
        json.NewEncoder(w).Encode(out)
    })
    mux.HandleFunc("/report", func(w http.ResponseWriter, r *http.Request) {
        raw := r.URL.Query().Get("links_list")
        parts := strings.Split(raw, ",")
        ids := []int{}
        for _, p := range parts {
            v, _ := strconv.Atoi(strings.TrimSpace(p))
            ids = append(ids, v)
        }
        pdf, _ := store.GenerateReport(ids)
        w.Header().Set("Content-Type", "application/pdf")
        w.Write(pdf)
    })
}
