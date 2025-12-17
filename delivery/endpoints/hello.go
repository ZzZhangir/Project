package endpoints

import (
	"net/http"

	"github.com/zzzhangir/project/internal/utils"
)

func Hello(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "hello, world"})
}
