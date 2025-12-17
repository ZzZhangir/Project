package endpoints

import (
	"encoding/json"
	"net/http"

	"github.com/zzzhangir/project/internal/utils"
)

func Echo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	utils.WriteJSON(w, http.StatusOK, body)
}
