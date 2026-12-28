package main

import (
	"log"
	"math"
	"strings"
	"sync"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

const receiptLimit = 1024

type Wallet struct {
	ID      string  `json:"id"`
	Balance float64 `json:"balance"`
}

type TransactionRequest struct {
	UserID   string  `json:"user_id"`
	Amount   float64 `json:"amount"`
	Quantity float64 `json:"quantity"`
	Price    float64 `json:"price"`
	Type     string  `json:"type"`
}

type receipt struct {
	request TransactionRequest
	wallet  Wallet
}

func newApp() *fiber.App {
	wallets := map[string]Wallet{"user123": {ID: "user123", Balance: 10000}}
	receipts := make(map[string]receipt)
	var keys []string
	var mutex sync.Mutex
	app := fiber.New()
	app.Use(cors.New())

	// ROTA 1: VER SALDO
	app.Get("/balance/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		mutex.Lock()
		wallet, exists := wallets[id]
		mutex.Unlock()

		if !exists {
			return c.Status(404).JSON(fiber.Map{"error": "Carteira não encontrada"})
		}
		return c.JSON(wallet)
	})

	// ROTA 2: TRANSAÇÃO
	app.Post("/transaction", func(c *fiber.Ctx) error {
		var req TransactionRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Dados inválidos"})
		}

		key := strings.TrimSpace(c.Get("Idempotency-Key"))
		if len(key) > 128 || len(req.Type) > 64 {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid key or transaction type"})
		}
		cents := math.Round(req.Amount * 100)
		if cents == 0 || math.Abs(cents) > 1e12 || req.Amount != cents/100 {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid cent amount"})
		}

		mutex.Lock()
		defer mutex.Unlock()
		if saved, ok := receipts[key]; ok {
			if saved.request != req {
				return c.Status(409).JSON(fiber.Map{"error": "Key already used for another settlement"})
			}
			c.Set("Idempotency-Replayed", "true")
			return c.JSON(saved.wallet)
		}

		wallet, exists := wallets[req.UserID]
		if !exists {
			return c.Status(404).JSON(fiber.Map{"error": "Usuário inexistente"})
		}

		next := math.Round(wallet.Balance*100) + cents
		if next < 0 {
			return c.Status(400).JSON(fiber.Map{"error": "Saldo insuficiente"})
		}
		if next > 1e12 {
			return c.Status(400).JSON(fiber.Map{"error": "Balance limit exceeded"})
		}
		wallet.Balance = next / 100
		wallets[req.UserID] = wallet
		if key != "" {
			// Fiber reuses request buffers after the handler returns.
			key = strings.Clone(key)
			req.UserID = strings.Clone(req.UserID)
			req.Type = strings.Clone(req.Type)
			if len(keys) == receiptLimit {
				delete(receipts, keys[0])
				keys = keys[1:]
			}
			keys = append(keys, key)
			receipts[key] = receipt{req, wallet}
		}
		return c.JSON(wallet)
	})

	return app
}

func main() {
	log.Fatal(newApp().Listen("127.0.0.1:3001"))
}
