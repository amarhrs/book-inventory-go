# 📚 Book Inventory (Go)

Aplikasi manajemen buku sederhana berbasis **Golang** menggunakan **Gin**, **GORM**, dan **JWT Authentication**.

---

## 🚀 Fitur

- Register & Login dengan JWT (cookie)
- Logout user
- CRUD data buku
- Middleware JWT untuk proteksi route

---

## 🛠️ Teknologi

- Go (Gin Framework)
- GORM (ORM)
- JWT untuk autentikasi
- Bcrypt untuk hash password
- Database: MySQL / PostgreSQL / SQLite

---

## ⚙️ Instalasi

1. Clone repo:

   ```bash
   git clone https://github.com/username/book-inventory.git
   cd book-inventory

   ```

2. Install dependency:

   ```bash
   go mod tidy

   ```

3. Buat database book_inventory dan sesuaikan config di db/db.go.

4. Jalankan aplikasi:

   ```bash
   go run main.go

   ```

5. Akses aplikasi:

   ```bash
   http://localhost:8080

   ```
