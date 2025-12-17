package endpoints

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/zzzhangir/project/internal/domain/models"
	"github.com/zzzhangir/project/internal/services"
	"github.com/zzzhangir/project/internal/utils"
)

func AddProduct(w http.ResponseWriter, r *http.Request) {
	// Check all delivery params
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	defer r.Body.Close()

	// Read request params
	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("bad request: %v", err), http.StatusInternalServerError)
		return
	}

	// Unmarshall request params to convinient structure
	product := &models.Product{}
	err = json.Unmarshal(data, product)
	if err != nil {
		http.Error(w, fmt.Sprintf("bad request, invalid json: %v", err), http.StatusBadRequest)
		return
	}

	// Check structures
	if product.ProductName == "" {
		http.Error(w, "bad request: product name is empty", http.StatusBadRequest)
		return
	}

	if product.Quantity <= 0 {
		http.Error(w, "bad request: product quantity is empty", http.StatusBadRequest)
		return
	}

	if product.Price <= 0 {
		http.Error(w, "bad request: product price is empty", http.StatusBadRequest)
		return
	}

	// Bussiness logic
	err = services.Repository().AddProduct(product)
	if err != nil {
		http.Error(w, fmt.Sprintf("internal server error:%v", err), http.StatusInternalServerError)
		return
	}

	// Return response
	utils.WriteJSON(w, http.StatusCreated, product)
}

func UpdateProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	defer r.Body.Close()

	vars := mux.Vars(r)
	id := vars["id"]

	if id == "" {
		http.Error(w, "user ID is required", http.StatusBadRequest)
		return
	}

	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("bad request: %v", err), http.StatusBadRequest)
		return
	}

	product := &models.Product{
		ProductID: id,
	}
	err = json.Unmarshal(data, product)
	if err != nil {
		http.Error(w, fmt.Sprintf("bad request: %v", err), http.StatusBadRequest)
		return
	}

	err = services.Repository().UpdateProduct(product)
	if err != nil {
		http.Error(w, fmt.Sprintf("internal server error: %v", err), http.StatusInternalServerError)
		return
	}
	utils.WriteJSON(w, http.StatusOK, product)
}

func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		http.Error(w, "product ID is required", http.StatusBadRequest)
		return
	}

	if err := services.Repository().DeleteProduct(id); err != nil {
		log.Printf("Delete product error: %v", err)
		http.Error(w, fmt.Sprintf("internal server error: %v", err), http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]string{
		"status": "deleted",
		"id":     id,
	})
}

func ListProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	products, err := services.Repository().ListProducts()
	if err != nil {
		log.Printf("ListProduct error: %v", err)
		http.Error(w, fmt.Sprintf("internal server error: %v", err), http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusOK, products)
}

func GetProductByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		http.Error(w, "product ID is required", http.StatusBadRequest)
		return
	}
	product, err := services.Repository().GetProductByID(id)
	if err != nil {
		log.Printf("GetProductByID error: %v", err)
		http.Error(w, fmt.Sprintf("internal server error: %v", err), http.StatusInternalServerError)
		return
	}
	if product == nil {
		http.Error(w, "product not found", http.StatusNotFound)
		return
	}

	utils.WriteJSON(w, http.StatusOK, product)
}

func ListProductsSort(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query()

	sort := query.Get("sort")
	order := query.Get("order")

	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil || limit <= 0 {
		limit = 1
	}

	offset, err := strconv.Atoi(query.Get("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}

	products, err := services.Repository().ListProductsSort(sort, order, limit, offset)
	if err != nil {
		http.Error(w, fmt.Sprintf("internal server error: %v", err), http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusOK, products)
}
