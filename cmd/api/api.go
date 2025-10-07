package api

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/dnowosinski/go-ecommerce-server/service/cart"
	"github.com/dnowosinski/go-ecommerce-server/service/order"
	"github.com/dnowosinski/go-ecommerce-server/service/product"
	"github.com/dnowosinski/go-ecommerce-server/service/user"
	"github.com/gorilla/mux"
)

type APIServer struct {
	addr string
	db   *sql.DB
}

func NewAPIServer(addr string, db *sql.DB) *APIServer {
	return &APIServer{
		addr: addr,
		db:   db,
	}
}

func (s *APIServer) Run() error {
	r := mux.NewRouter()
	subR := r.PathPrefix("/api/v1").Subrouter()

	userStore := user.NewStore(s.db)
	user.NewHandler(userStore).RegisterRoutes(subR)

	productStore := product.NewStore(s.db)
	product.NewHandler(productStore).RegisterRoutes(subR)

	orderStore := order.NewStore(s.db)
	cart.NewHandler(orderStore, productStore, userStore).RegisterRoutes(subR)

	log.Println("Server listening on port: ", s.addr)
	return http.ListenAndServe(s.addr, r)
}
