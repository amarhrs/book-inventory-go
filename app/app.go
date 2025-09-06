package app

import (
	"book-inventory/auth"
	"book-inventory/models"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
)

type Handler struct {
	DB *gorm.DB
}

func New(db *gorm.DB) Handler {
	return Handler{DB: db}
}

func (h *Handler) GetBooks(c *gin.Context) {
	var books []models.Books

	// Ambil username dari context
	username, _ := c.Get("username")

	if err := h.DB.Find(&books).Error; err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	c.HTML(http.StatusOK, "index.html", gin.H{
		"title":    "Dashboard",
		"payload":  books,
		"username": username,
	})
}

func (h *Handler) GetBookByID(c *gin.Context) {
	var book models.Books
	username, _ := c.Get("username")
	bookId := c.Param("id")

	if h.DB.First(&book, "id = ?", bookId).RecordNotFound() {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	c.HTML(http.StatusOK, "book.html", gin.H{
		"title":    book.Title,
		"payload":  book,
		"username": username,
	})
}

func (h *Handler) AddBook(c *gin.Context) {
	username, _ := c.Get("username")
	c.HTML(http.StatusOK, "formBook.html", gin.H{
		"title":    "Add Book",
		"message":  "",
		"username": username,
	})
}

func (h *Handler) PostBook(c *gin.Context) {
	username, _ := c.Get("username")
	var input models.Books

	if err := c.Bind(&input); err != nil {
		c.HTML(http.StatusBadRequest, "formBook.html", gin.H{
			"title":   "Add Book",
			"message": []string{"Invalid request"},
		})
		return
	}

	if ok, errors := auth.ValidateBookInput(input); !ok {
		log.Println("Validation errors:", errors)
		c.HTML(http.StatusBadRequest, "formBook.html", gin.H{
			"title":    "Dashboard",
			"message":  errors,
			"username": username,
			"form": gin.H{
				"title":       input.Title,
				"author":      input.Author,
				"stock":       input.Stock,
				"description": input.Description,
			},
		})
		return

	}

	var existingTitle models.Books
	if err := h.DB.Where("title = ?", input.Title).First(&existingTitle).Error; err == nil {
		c.HTML(http.StatusBadRequest, "formBook.html", gin.H{
			"title":    "Add Book",
			"message":  []string{"Title is already in use"},
			"username": username,
			"form": gin.H{
				"title":       input.Title,
				"author":      input.Author,
				"stock":       input.Stock,
				"description": input.Description,
			},
		})
		return
	}

	var book = input

	h.DB.Create(&book)
	c.Redirect(http.StatusSeeOther, "/books")
}

func (h *Handler) UpdateBook(c *gin.Context) {
	username, _ := c.Get("username")
	var book models.Books
	bookId := c.Param("id")

	if h.DB.First(&book, "id = ?", bookId).RecordNotFound() {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	c.HTML(http.StatusOK, "formBook.html", gin.H{
		"title":    "Update Book",
		"payload":  book,
		"username": username,
	})
}

func (h *Handler) PutBook(c *gin.Context) {
	username, _ := c.Get("username")
	bookId := c.Param("id")
	var existingBook models.Books

	if h.DB.First(&existingBook, "id = ?", bookId).RecordNotFound() {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	var input models.Books
	if err := c.Bind(&input); err != nil {
		c.HTML(http.StatusBadRequest, "formBook.html", gin.H{
			"title":   "Update Book",
			"message": []string{"Invalid request"},
		})
		return
	}

	if ok, errors := auth.ValidateBookInput(input); !ok {
		log.Println("Validation errors:", errors)
		c.HTML(http.StatusBadRequest, "formBook.html", gin.H{
			"title":    "Update Book",
			"message":  errors,
			"username": username,
			"form": gin.H{
				"title":       input.Title,
				"author":      input.Author,
				"stock":       input.Stock,
				"description": input.Description,
			},
		})
		return
	}

	var bookWithSameTitle models.Books
	if err := h.DB.Where("title = ? AND id <> ?", input.Title, bookId).First(&bookWithSameTitle).Error; err == nil {
		c.HTML(http.StatusConflict, "formBook.html", gin.H{
			"title":    "Add Book",
			"message":  []string{"Title is already in use"},
			"username": username,
			"form": gin.H{
				"title":       input.Title,
				"author":      input.Author,
				"stock":       input.Stock,
				"description": input.Description,
			},
		})
		return
	}

	existingBook.Title = input.Title
	existingBook.Author = input.Author
	existingBook.Stock = input.Stock
	existingBook.Description = input.Description

	h.DB.Save(&existingBook)
	c.Redirect(http.StatusSeeOther, "/books")
}

func (h *Handler) DeleteBook(c *gin.Context) {
	var book models.Books
	bookId := c.Param("id")

	if h.DB.First(&book, "id = ?", bookId).RecordNotFound() {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	h.DB.Delete(&book)

	c.Redirect(http.StatusSeeOther, "/books")
}
