package db

import (
	"book-inventory/models"
	"log"
	"os"

	_ "database/sql"

	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

func InitDB() *gorm.DB {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error load env")
	}

	conn := os.Getenv("POSTGRES_URL")
	db, err := gorm.Open("postgres", conn)

	if err != nil {
		log.Fatal(err)
	}

	Migrate(db)

	return db
}

func Migrate(db *gorm.DB) {
	db.AutoMigrate(&models.Books{}, &models.User{})

	dataBooks := models.Books{}
	dataUsers := models.User{}

	if db.First(&dataBooks).RecordNotFound() {
		seederBook(db)
	}

	if db.First(&dataUsers).RecordNotFound() {
		seederUser(db)
	}
}

func seederBook(db *gorm.DB) {
	dataBoooks := []models.Books{{
		Title:       "Perjalanan Ini",
		Author:      "Jojo",
		Description: "Buku tentang perjalanan",
		Stock:       10,
	}, {
		Title:       "Pengobatan Herbal",
		Author:      "Sindy",
		Description: "Buku tentang pengobatan",
		Stock:       5,
	}, {
		Title:       "Seputar Hewan",
		Author:      "Kiki",
		Description: "Buku tentang hewan",
		Stock:       7,
	}, {
		Title:       "Berita terkini",
		Author:      "Sindy",
		Description: "Buku tentang berita",
		Stock:       5,
	}}

	for _, v := range dataBoooks {
		db.Create(&v)
	}
}

func seederUser(db *gorm.DB) {

	rawPassword := "Amarhrs123"

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)

	if err != nil {
		log.Fatal("Gagal enkripsi password:", err)
	}

	dataUsers := []models.User{{
		Username: "amarhrs",
		Email:    "amarharis@gmail.com",
		Password: string(hashedPassword),
	}}

	for _, v := range dataUsers {
		db.Create(&v)
	}
}
