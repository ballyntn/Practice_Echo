package service

import (
	user "echo2/models"
	"net/http"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	userRepo user.UserRepository
}

func NewUserRepository(userRepo user.UserRepository) *Handler {
	return &Handler{userRepo: userRepo}
}

// CreateUser
func (h *Handler) CreateUser(c echo.Context) error {
	user := new(user.User)
	if err := c.Bind(user); err != nil { // Bind request body (JSON) to User struct
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if user.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name cannot be empty."})
	}
	if user.Surname == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name cannot be empty."})
	}
	if user.Address == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name cannot be empty."})
	}
	if user.Phone == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name cannot be empty."})
	}
	if user.Passport == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name cannot be empty."})
	}

	// insertSQL := `INSERT INTO users (name,surname,address,phone,passprot) VALUES ($1,$2,$3,$4,$5) RETURNING name;`
	var id int
	// use c.Request().Context() แทน context.Background()
	// err := h..QueryRow(c.Request().Context(), insertSQL, user.Name, user.Name).Scan(&id)
	// if err != nil {
	// 	// Check for duplicate email errors
	// 	if pgxErr, ok := err.(*pgconn.PgError); ok && pgxErr.Code == "23505" { // 23505 is unique_violation
	// 		return c.JSON(http.StatusConflict, map[string]string{"error": " already exists"})
	// 	}
	// 	log.Printf("Failed to insert user: %v", err)
	// 	return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to create user"})
	// }
	user.ID = id                            // Force the name obtained from the database back into the user struct.
	return c.JSON(http.StatusCreated, user) // Returns successfully created user data with status 201 Created.
}


