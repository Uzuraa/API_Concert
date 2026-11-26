package main

import (
	"errors"
	"log"
	"strconv"

	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"gorm.io/gorm"
)

// --- MODÈLES DE DONNÉES ---

type Artist struct {
	ID    int    `json:"id" gorm:"primaryKey"`
	Name  string `json:"name"`
	Genre string `json:"genre"`
}

type Concert struct {
	ID       int    `json:"id" gorm:"primaryKey"`
	Date     string `json:"date"`
	ArtistID int    `json:"artist_id"`
	VenueID  int    `json:"venue_id"`
}

type Venue struct {
	ID      int    `json:"id" gorm:"primaryKey"`
	City    string `json:"city"`
	Country string `json:"country"`
}

// --- LES 5 HANDLERS GÉNÉRIQUES AVEC GORM ---

// GET : récupérer tous les éléments
func getAll[T any](db *gorm.DB, message string) fiber.Handler {
	return func(c fiber.Ctx) error {
		var items []T
		if err := db.Find(&items).Error; err != nil {
			return fiber.NewError(500, "Erreur base de données")
		}
		if len(items) == 0 {
			return fiber.NewError(404, message)
		}
		return c.JSON(items)
	}
}

// GET : récupérer un élément par son ID
func getByID[T any](db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return fiber.NewError(400, "ID invalide")
		}

		var item T
		// First cherche l'élément par sa clé primaire (id)
		if err := db.First(&item, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fiber.NewError(404, "Element not found")
			}
			return fiber.NewError(500, "Erreur base de données")
		}
		return c.JSON(item)
	}
}

// POST : ajouter un élément
func create[T any](db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		item := new(T)
		if err := c.Bind().Body(item); err != nil {
			return fiber.NewError(400, "Invalid JSON")
		}

		if err := db.Create(item).Error; err != nil {
			return fiber.NewError(500, "Impossible de créer l'élément")
		}
		return c.Status(201).JSON(item)
	}
}

// PUT : modifier un élément
func update[T any](db *gorm.DB, setID func(*T, int)) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return fiber.NewError(400, "ID invalide")
		}

		// 1. Vérifier si l'élément existe avant de le modifier
		var existing T
		if err := db.First(&existing, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fiber.NewError(404, "Element not found")
			}
			return fiber.NewError(500, "Erreur base de données")
		}

		// 2. Récupérer les nouvelles données
		item := new(T)
		if err := c.Bind().Body(item); err != nil {
			return fiber.NewError(400, "Invalid JSON")
		}

		// 3. Forcer l'ID de l'URL et sauvegarder
		setID(item, id)
		if err := db.Save(item).Error; err != nil {
			return fiber.NewError(500, "Erreur lors de la mise à jour")
		}

		return c.JSON(item)
	}
}

// PATCH : modifier partiellement un élément
func patch[T any](db *gorm.DB, setID func(*T, int)) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return fiber.NewError(400, "ID invalide")
		}

		// 1. Récupérer l'élément existant
		var item T
		if err := db.First(&item, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fiber.NewError(404, "Element not found")
			}
			return fiber.NewError(500, "Erreur base de données")
		}

		// 2. Appliquer uniquement les champs envoyés par-dessus l'existant
		if err := c.Bind().Body(&item); err != nil {
			return fiber.NewError(400, "Invalid JSON")
		}

		// 3. Empêcher de changer l'ID via le body, puis sauvegarder
		setID(&item, id)
		if err := db.Save(&item).Error; err != nil {
			return fiber.NewError(500, "Erreur lors de la mise à jour")
		}

		return c.JSON(item)
	}
}

// DELETE : supprimer un élément
func delete[T any](db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return fiber.NewError(400, "ID invalide")
		}

		var item T
		result := db.Delete(&item, id)
		if result.Error != nil {
			return fiber.NewError(500, "Erreur base de données")
		}
		if result.RowsAffected == 0 {
			return fiber.NewError(404, "Element not found")
		}

		return c.SendStatus(204)
	}
}

// --- FONCTIONS UTILITAIRES ---

// Insère les données de test uniquement si la base est vide
func seedDatabase(db *gorm.DB) {
	var count int64
	db.Model(&Artist{}).Count(&count)
	if count == 0 {
		db.Create(&[]Artist{
			{Name: "PLK", Genre: "RAP"},
			{Name: "Gorillaz", Genre: "ROCK"},
		})
		db.Create(&[]Venue{
			{City: "Paris", Country: "France"},
			{City: "Lima", Country: "Perou"},
		})
		db.Create(&[]Concert{
			{Date: "04-09-2026", ArtistID: 1, VenueID: 1},
			{Date: "23-11-2026", ArtistID: 2, VenueID: 2},
		})
	}
}

// --- MAIN ---

func main() {
	// 1. Connexion à la base de données SQLite (crée un fichier concerts.db)
	db, err := gorm.Open(sqlite.Open("concerts.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Échec de connexion à la base de données :", err)
	}

	// 2. Création automatique des tables
	if err := db.AutoMigrate(&Artist{}, &Concert{}, &Venue{}); err != nil {
		log.Fatal("Échec de la migration :", err)
	}

	// 3. Ajout des données initiales
	seedDatabase(db)

	// 4. Initialisation de Fiber
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code, message := fiber.StatusInternalServerError, "Erreur interne du serveur"
			var e *fiber.Error
			if errors.As(err, &e) {
				code = e.Code
				message = e.Message
			}
			return c.Status(code).JSON(fiber.Map{
				"error":   true,
				"status":  code,
				"message": message,
			})
		},
	})

	app.Use(logger.New())

	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Content-Type"},
	}))

	app.Get("/", getAll[Artist](db, "No artists found"))

	// ROUTES ARTISTES
	app.Get("/artists", getAll[Artist](db, "No artists found"))
	app.Get("/artists/:id", getByID[Artist](db))
	app.Post("/artists", create[Artist](db))
	app.Put("/artists/:id", update[Artist](db, func(a *Artist, id int) { a.ID = id }))
	app.Delete("/artists/:id", delete[Artist](db))
	app.Patch("/artists/:id", patch[Artist](db, func(a *Artist, id int) { a.ID = id }))

	// ROUTES CONCERTS
	app.Get("/concerts", getAll[Concert](db, "No concerts found"))
	app.Get("/concerts/:id", getByID[Concert](db))
	app.Post("/concerts", create[Concert](db))
	app.Put("/concerts/:id", update[Concert](db, func(c *Concert, id int) { c.ID = id }))
	app.Delete("/concerts/:id", delete[Concert](db))
	app.Patch("/concerts/:id", patch[Concert](db, func(c *Concert, id int) { c.ID = id }))

	// ROUTES VENUES
	app.Get("/venues", getAll[Venue](db, "No venues found"))
	app.Get("/venues/:id", getByID[Venue](db))
	app.Post("/venues", create[Venue](db))
	app.Put("/venues/:id", update[Venue](db, func(v *Venue, id int) { v.ID = id }))
	app.Delete("/venues/:id", delete[Venue](db))
	app.Patch("/venues/:id", patch[Venue](db, func(v *Venue, id int) { v.ID = id }))

	log.Fatal(app.Listen(":3000"))
}