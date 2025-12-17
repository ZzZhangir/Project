package endpoints

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/zzzhangir/project/internal/domain/models"
	"github.com/zzzhangir/project/internal/services"
	"github.com/zzzhangir/project/internal/utils"
)

type PurchaseRequest struct {
	UserID    string `json:"user_id"`
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

func AddPurchase(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	defer r.Body.Close()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("bad request: %v", err), http.StatusBadRequest)
		return
	}

	var purchaseReq PurchaseRequest
	err = json.Unmarshal(data, &purchaseReq)
	if err != nil {
		http.Error(w, fmt.Sprintf("bad request, invalid json: %v", err), http.StatusBadRequest)
		return
	}

	if purchaseReq.UserID == "" {
		http.Error(w, "bad request: user id is required", http.StatusBadRequest)
		return
	}

	if purchaseReq.ProductID == "" {
		http.Error(w, "bad request: product id is required", http.StatusBadRequest)
		return
	}

	if purchaseReq.Quantity <= 0 {
		http.Error(w, "bad request: quantity must be positive", http.StatusBadRequest)
		return
	}

	err = services.Repository().ProcessPurchase(purchaseReq.UserID, purchaseReq.ProductID, purchaseReq.Quantity)
	if err != nil {
		errorMsg := fmt.Sprintf("purchase failed: %v", err)
		status := http.StatusBadRequest

		if err.Error() == "user not found" || err.Error() == "product not found" {
			status = http.StatusNotFound
		} else if err.Error() == "insufficient quantity" {
			status = http.StatusConflict
		}

		http.Error(w, errorMsg, status)
		return
	}

	utils.WriteJSON(w, http.StatusCreated, map[string]string{
		"status":     "purchase completed successfully",
		"user_id":    purchaseReq.UserID,
		"product_id": purchaseReq.ProductID,
		"quantity":   strconv.Itoa(purchaseReq.Quantity),
	})
}

func UpdatePurchase(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	defer r.Body.Close()

	vars := mux.Vars(r)
	id := vars["id"]

	if id == "" {
		http.Error(w, "purchase ID is required", http.StatusBadRequest)
		return
	}

	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("bad request: %v", err), http.StatusBadRequest)
		return
	}

	purchase := &models.Purchase{
		ID: id,
	}
	err = json.Unmarshal(data, purchase)
	if err != nil {
		http.Error(w, fmt.Sprintf("bad request: %v", err), http.StatusBadRequest)
		return
	}

	err = services.Repository().UpdatePurchase(purchase)
	if err != nil {
		http.Error(w, fmt.Sprintf("internal server error: %v", err), http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusOK, purchase)

}
