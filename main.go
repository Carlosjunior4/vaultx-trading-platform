package main

import (
	"log"
	"math"
	"sync"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

// --- ESTRUTURAS ---
type Wallet struct {
	ID      string  `json:"id"`
	Balance float64 `json:"balance"`
}

type TransactionRequest struct {
	UserID string  `json:"user_id"`
	Amount float64 `json:"amount"`
	Type   string  `json:"type"`
}

func newApp() *fiber.App {
	wallets := map[string]Wallet{"user123": {ID: "user123", Balance: 10000}}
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

		mutex.Lock()
		defer mutex.Unlock()

		wallet, exists := wallets[req.UserID]
		if !exists {
			return c.Status(404).JSON(fiber.Map{"error": "Usuário inexistente"})
		}

		// Verifica saldo se for saque/compra (valor negativo)
		if req.Amount < 0 && (wallet.Balance+req.Amount) < 0 {
			return c.Status(400).JSON(fiber.Map{"error": "Saldo insuficiente"})
		}

		cents := math.Round(req.Amount * 100)
		if cents == 0 || math.Abs(cents) > 1e12 || req.Amount != cents/100 {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid cent amount"})
		}
		next := math.Round(wallet.Balance*100) + cents
		if next > 1e12 {
			return c.Status(400).JSON(fiber.Map{"error": "Balance limit exceeded"})
		}
		wallet.Balance = next / 100
		wallets[req.UserID] = wallet
		return c.JSON(wallet)
	})

	return app
}

func main() {
	log.Fatal(newApp().Listen("127.0.0.1:3001"))
}
