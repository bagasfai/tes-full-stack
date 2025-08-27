package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
)

type User struct {
	RealName string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func hashPassword(password string) string {
	h := sha1.New()
	h.Write([]byte(password))
	return hex.EncodeToString(h.Sum(nil))
}

func loginHandler(rdb *redis.Client, ctx context.Context) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req LoginRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Request tidak valid"})
		}
		if req.Username == "" || req.Password == "" {
			return c.Status(400).JSON(fiber.Map{"error": "Username dan password wajib diisi"})
		}

		key := fmt.Sprintf("login_%s", req.Username)
		data, err := rdb.Get(ctx, key).Result()
		if err == redis.Nil {
			return c.Status(401).JSON(fiber.Map{"error": "Username atau password salah"})
		}
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Kesalahan server"})
		}

		var user User
		if err := json.Unmarshal([]byte(data), &user); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Data user korup"})
		}

		if user.Password != hashPassword(req.Password) {
			return c.Status(401).JSON(fiber.Map{"error": "Username atau password salah"})
		}

		return c.JSON(fiber.Map{
			"realname": user.RealName,
			"email":    user.Email,
			"message":  "Login berhasil",
		})
	}
}

func main() {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
	})

	// Cek koneksi Redis
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Tidak bisa konek ke Redis: %v", err)
	}

	app := fiber.New()
	app.Post("/login", loginHandler(rdb, ctx))

	log.Println("Server berjalan di port 3000")
	if err := app.Listen(":3000"); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
