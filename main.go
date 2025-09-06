package main

import (
	"book-inventory/app"
	"book-inventory/auth"
	"book-inventory/db"
	"book-inventory/middleware"
	"html/template"

	"github.com/gin-gonic/gin"
)

func main() {
	conn := db.InitDB()
	router := gin.Default()

	// FuncMap untuk helper inc
	funcMap := template.FuncMap{
		"inc": func(i int) int {
			return i + 1
		},
	}

	// Load template dengan helper
	tmpl := template.Must(template.New("").Funcs(funcMap).ParseGlob("src/*.html"))
	router.SetHTMLTemplate(tmpl)

	// Serve static files
	router.Static("/static", "./src")
	router.Static("/node_modules", "./node_modules")

	// Init handler
	handler := app.New(conn)
	authHandler := auth.NewAuthHandler(conn)

	// Home
	router.GET("/", auth.HomeHandler)

	// Login
	router.GET("/login", auth.LoginGetHandler)
	router.POST("/login", authHandler.LoginPostHandler)

	// Register
	router.GET("/register", auth.RegisterGetHandler)
	router.POST("/register", authHandler.RegisterPostHandler)

	// Logout
	router.GET("/logout", auth.LogoutHandler)

	// Get all books
	router.GET("/books", middleware.AuthValid, handler.GetBooks)
	router.GET("/book/:id", middleware.AuthValid, handler.GetBookByID)

	// Add book
	router.GET("/addBook", middleware.AuthValid, handler.AddBook)
	router.POST("/book", middleware.AuthValid, handler.PostBook)

	// Update book
	router.GET("/updateBook/:id", middleware.AuthValid, handler.UpdateBook)
	router.POST("/updateBook/:id", middleware.AuthValid, handler.PutBook)

	// Delete book
	router.POST("/deleteBook/:id", middleware.AuthValid, handler.DeleteBook)

	router.Run()
}
