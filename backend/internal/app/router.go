package app

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lcaohoanq/shoppe/backend/internal/config"
	"github.com/lcaohoanq/shoppe/backend/internal/database/db"
	"github.com/lcaohoanq/shoppe/backend/internal/modules/auth"
	"github.com/lcaohoanq/shoppe/backend/internal/modules/cart"
	"github.com/lcaohoanq/shoppe/backend/internal/modules/category"
	"github.com/lcaohoanq/shoppe/backend/internal/modules/order"
	"github.com/lcaohoanq/shoppe/backend/internal/modules/product"
	"github.com/lcaohoanq/shoppe/backend/internal/modules/user"
	"github.com/lcaohoanq/shoppe/backend/internal/platform/httpx"
	"github.com/lcaohoanq/shoppe/backend/internal/platform/middleware"
)

type Services struct {
	Auth       *auth.Service
	Users      *user.Service
	Categories *category.Service
	Products   *product.Service
	Carts      *cart.Service
	Orders     *order.Service
}

func NewServices(pool *pgxpool.Pool, c config.Config) Services {
	q := db.New(pool)
	accounts := user.NewRepository(pool)
	orders := order.NewService(order.NewRepository(pool))
	return Services{
		Auth:       auth.NewService(auth.NewRepository(q), accounts, c.Secret),
		Users:      user.NewService(accounts, c.Uploads),
		Categories: category.NewService(category.NewRepository(q)),
		Products:   product.NewService(product.NewRepository(q)),
		Carts:      cart.NewService(cart.NewRepository(pool), orders),
		Orders:     orders,
	}
}

func Router(services Services, ping func(context.Context) error, origin, imagesDir string) http.Handler {
	root := chi.NewRouter()
	root.Use(chimw.GetHead, middleware.Recover)
	const base = "/api/v1"
	root.Route(base, func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			if ping(ctx) != nil {
				httpx.Fail(w, 503, "Database unavailable")
				return
			}
			httpx.OK(w, "healthy")
		})
		auth.New(services.Auth).Routes(r)
		users := user.New(services.Users)
		r.Get("/images/{file}", users.ServeAvatar)
		r.Get("/categories", category.New(services.Categories))
		p := product.New(services.Products)
		r.Get("/products", p.List)
		r.Get("/products/{id}", p.Detail)
		images := http.StripPrefix(base+"/assets/images/", http.FileServer(http.Dir(imagesDir)))
		r.Get("/assets/images/*", images.ServeHTTP)

		r.Group(func(r chi.Router) {
			r.Use(middleware.Require(services.Auth))
			users.Routes(r)

			carts := cart.New(services.Carts)
			orders := order.New(services.Orders)
			r.Get("/carts", carts.List)
			r.Post("/carts/add-to-cart", carts.Change(true))
			r.Put("/carts/update-purchase", carts.Change(false))
			r.Delete("/carts", carts.Delete)
			r.Post("/carts/buy-products", orders.Buy)
		})
	})
	return middleware.CORS(origin, root)
}
