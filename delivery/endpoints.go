package delivery

import (
	"github.com/gorilla/mux"
	"github.com/zzzhangir/project/delivery/endpoints"
)

func InitEndpoints() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/hello", endpoints.Hello).Methods("GET")
	r.HandleFunc("/echo", endpoints.Echo).Methods("POST")

	r.HandleFunc("/users", endpoints.CreateUser).Methods("POST")
	r.HandleFunc("/users/{id}", endpoints.UpdateUser).Methods("PUT", "PATCH")
	r.HandleFunc("/users/{id}", endpoints.DeleteUser).Methods("DELETE")
	r.HandleFunc("/users/", endpoints.ListUsersSort).Methods("GET")
	r.HandleFunc("/users", endpoints.ListUsers).Methods("GET")
	r.HandleFunc("/users/{id}", endpoints.GetUserByID).Methods("GET")

	r.HandleFunc("/products", endpoints.AddProduct).Methods("POST")
	r.HandleFunc("/products/{id}", endpoints.UpdateProduct).Methods("PUT", "PATCH")
	r.HandleFunc("/products/{id}", endpoints.DeleteProduct).Methods("DELETE")
	r.HandleFunc("/products/", endpoints.ListProductsSort).Methods("GET")
	r.HandleFunc("/products", endpoints.ListProducts).Methods("GET")
	r.HandleFunc("/products/{id}", endpoints.GetProductByID).Methods("GET")

	r.HandleFunc("/purchase", endpoints.AddPurchase).Methods("POST")
	r.HandleFunc("/purchase/{id}", endpoints.UpdatePurchase).Methods("PUT", "PATCH")

	return r
}
