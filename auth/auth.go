package auth

import (
	"book-inventory/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jinzhu/gorm"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	DB *gorm.DB
}

func NewAuthHandler(db *gorm.DB) AuthHandler {
	return AuthHandler{DB: db}
}

func HomeHandler(c *gin.Context) {
	c.Redirect(http.StatusSeeOther, "/login")
}

func LoginGetHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{
		"message": "",
	})
}

func (h *AuthHandler) LoginPostHandler(c *gin.Context) {
	var credential models.User

	// Bind form
	if err := c.Bind(&credential); err != nil {
		c.HTML(http.StatusBadRequest, "login.html", gin.H{
			"title":   "Login",
			"message": "Invalid request",
		})
		return
	}

	// Cari user di database
	var user models.User
	if err := h.DB.Where("username = ?", credential.Username).First(&user).Error; err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"title":   "Login",
			"message": "Username/Password is invalid",
		})
		return
	}

	// Cocokan password dengan bcrypt
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(credential.Password)); err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"title":   "Login",
			"message": "Username/Password is invalid",
		})
		return
	}

	// Buat JWT token
	claims := jwt.RegisteredClaims{
		Subject:   user.Username,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(60 * time.Minute)),
		Issuer:    "Book Inventory",
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(models.SECRET))
	if err != nil {
		c.HTML(http.StatusInternalServerError, "login.html", gin.H{
			"title":   "Login",
			"message": "Failed to generate token",
		})
		return
	}

	// Simpan token di cookie
	c.SetCookie("auth_token", signedToken, 3600, "/", "", false, true)

	// Redirect ke /books
	c.Redirect(http.StatusSeeOther, "/books")
}

func RegisterGetHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", gin.H{
		"message": "",
	})
}

func (h *AuthHandler) RegisterPostHandler(c *gin.Context) {
	var input models.User

	// Bind form
	if err := c.Bind(&input); err != nil {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"title":   "Register",
			"message": []string{"Invalid request"},
			"form": gin.H{
				"username": input.Username,
				"email":    input.Email,
			},
		})
		return
	}

	// Validasi
	if ok, errors := ValidateRegisterInput(input); !ok {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"title":   "Register",
			"message": errors,
			"form": gin.H{
				"username": input.Username,
				"email":    input.Email,
			},
		})
		return
	}

	// Cek username sudah ada atau belum
	var existingUser models.User
	if err := h.DB.Where("username = ?", input.Username).First(&existingUser).Error; err == nil {
		c.HTML(http.StatusConflict, "register.html", gin.H{
			"title":   "Register",
			"message": []string{"Username is already in use"},
			"form": gin.H{
				"username": input.Username,
				"email":    input.Email,
			},
		})
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "register.html", gin.H{
			"title":   "Register",
			"message": []string{"Failed to hash password"},
		})
		return
	}
	input.Password = string(hashedPassword)

	// Simpan ke DB
	if err := h.DB.Create(&input).Error; err != nil {
		c.HTML(http.StatusInternalServerError, "register.html", gin.H{
			"title":   "Register",
			"message": []string{"Failed to register user"},
		})
		return
	}

	// Redirect ke login setelah sukses
	c.Redirect(http.StatusSeeOther, "/login")
}

func LogoutHandler(c *gin.Context) {
	// Hapus cookie auth_token
	c.SetCookie("auth_token", "", -1, "/", "", false, true)

	// Redirect ke halaman login
	c.Redirect(http.StatusSeeOther, "/login")
}
