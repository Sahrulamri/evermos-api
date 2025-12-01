package router

import (
	"evermos/infrastructure/middleware"
	"evermos/internal/handler"

	"github.com/labstack/echo/v4"
)

func RegisterRoutes(
	e *echo.Echo,

	authHandler handler.AuthHandler,
	userHandler handler.UserHandler,
	tokoHandler handler.TokoHandler,
	alamatHandler handler.AlamatHandler,
	categoryHandler handler.CategoryHandler,
	produkHandler handler.ProdukHandler,
	fotoProdukHandler handler.FotoProdukHandler,
	trxHandler handler.TrxHandler,

	jwtMiddleware middleware.JWTMiddleware,
	adminMiddleware middleware.AdminMiddleware,
) {

	// ----- Public Routes -----
	auth := e.Group("/auth")
	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)

	// ----- Routes Require JWT -----
	api := e.Group("/api")
	api.Use(jwtMiddleware.Validate())

	// === USER ===
	api.GET("/user/profile", userHandler.GetProfile)
	api.PUT("/user/profile", userHandler.UpdateProfile)

	// === TOKO ===
	api.GET("/toko/me", tokoHandler.GetMyToko)
	api.POST("/toko", tokoHandler.CreateOrUpdate)

	// === ALAMAT ===
	api.GET("/alamat", alamatHandler.GetMyAlamat)
	api.POST("/alamat", alamatHandler.Create)
	api.PUT("/alamat/:id", alamatHandler.Update)
	api.DELETE("/alamat/:id", alamatHandler.Delete)

	// === CATEGORY ===
	api.GET("/category", categoryHandler.GetAll)

	// === PRODUK ===
	api.GET("/produk", produkHandler.GetAll)
	api.GET("/produk/:id", produkHandler.GetByID)
	api.POST("/produk", produkHandler.Create)
	api.PUT("/produk/:id", produkHandler.Update)
	api.DELETE("/produk/:id", produkHandler.Delete)

	// === FOTO PRODUK ===
	api.POST("/foto-produk/:id", fotoProdukHandler.Upload)
	api.DELETE("/foto-produk/:id", fotoProdukHandler.DeleteAll)

	// === TRANSAKSI ===
	api.POST("/trx", trxHandler.Create)
	api.GET("/trx", trxHandler.GetByUser)

	// ----- Admin Routes -----
	admin := e.Group("/admin")
	admin.Use(jwtMiddleware.Validate())
	admin.Use(adminMiddleware.Check())

	admin.GET("/produk", produkHandler.AdminList)
	admin.GET("/trx", trxHandler.AdminList)
}
