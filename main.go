package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"strconv"

	db "echo2/config"
	model "echo2/models"
	service "echo2/service"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Surname  string `json:"surname"`
	Address  string `json:"address"`
	Phone    string `json:"phone"`
	Passport string `json:"passport"`
}

type Handler struct {
	db *pgx.Conn
}

// GetAllUser
func (h *Handler) GetAllUsers(c echo.Context) error {
	selectSQL := `SELECT id, name, surname, addrress, phone, passport FROM users ORDER BY id ASC;`
	// Use c.Request().Context() instead of context.Background().
	rows, err := h.db.Query(c.Request().Context(), selectSQL)
	if err != nil {
		log.Printf("Failed to query users: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch users"})
	}
	defer rows.Close() // Close rows when finished

	var users []User // Create a slice to store readable users data.
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Name, &user.Surname, &user.Address, &user.Phone, &user.Passport); err != nil {
			log.Printf("Failed to scan user row: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to process user data"})
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		log.Printf("Error during rows iteration: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Error fetching users"})
	}

	return c.JSON(http.StatusOK, users) // Return all user data with status 200 OK.
}

// GetUserByID
func (h *Handler) GetUserByID(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr) // Convert ID from string in URL to int
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid user ID"})
	}

	selectSQL := `SELECT id, name,surname, address, phone, passport FROM users WHERE id = $1;`
	var user User
	// use c.Request().Context() instead context.Background()
	err = h.db.QueryRow(c.Request().Context(), selectSQL, id).Scan(&user.ID, &user.Name, &user.Surname, &user.Address, &user.Phone, &user.Passport)
	if err != nil {
		if err == pgx.ErrNoRows { // In case the user is not found
			return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
		}
		log.Printf("Failed to query user by ID: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to fetch user"})
	}
	return c.JSON(http.StatusOK, user) // Return the found user data with status 200 OK.
}

// UpdateUser handler: Updates user data based on the ID specified in the URL and new data from the request body.
func (h *Handler) UpdateUser(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid user ID"})
	}

	user := new(User)
	if err := c.Bind(user); err != nil { // Bind request body (JSON) to User struct
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	updateSQL := `UPDATE users SET name = $1, surname = $2, address =$3, phone =$4, passport =5$ WHERE id = $6;`
	// ใช้ c.Request().Context() แทน context.Background()
	commandTag, err := h.db.Exec(c.Request().Context(), updateSQL, user.Name, user.Surname, user.Address, user.Phone, user.Passport, id)
	if err != nil {
		// ตรวจสอบข้อผิดพลาดกรณีอีเมลซ้ำ
		if pgxErr, ok := err.(*pgconn.PgError); ok && pgxErr.Code == "23505" {
			return c.JSON(http.StatusConflict, map[string]string{"error": "already exists"})
		}
		log.Printf("Failed to update user: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update user"})
	}

	if commandTag.RowsAffected() == 0 { // ตรวจสอบว่ามีแถวใดถูกอัปเดตหรือไม่
		return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found or no changes made"})
	}

	user.ID = id                       // กำหนด ID กลับไปยัง struct user เพื่อส่งคืนใน response
	return c.JSON(http.StatusOK, user) // ส่งข้อมูลผู้ใช้ที่อัปเดตแล้วกลับไปพร้อมสถานะ 200 OK
}

// DeleteUser handler: Deletes user data from the database based on the ID specified in the URL.
func (h *Handler) DeleteUser(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid user ID"})
	}
	deleteSQL := `DELETE FROM users WHERE id = $1;`
	// ใช้ c.Request().Context() แทน context.Background()
	commandTag, err := h.db.Exec(c.Request().Context(), deleteSQL, id)
	if err != nil {
		log.Printf("Failed to delete user: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to delete user"})
	}

	if commandTag.RowsAffected() == 0 { // ตรวจสอบว่ามีแถวใดถูกลบหรือไม่
		return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found"})
	}

	return c.NoContent(http.StatusNoContent) // ส่งสถานะ 204 No Content สำหรับการลบสำเร็จ
}

func main() {
	//************************ Connecting to PostgreSQL ******************************
	db.InitDB()

	defer db.CloseDB()
	conn := db.GetDB()

	// ****************************** Create table 'users' if it does not exist *******************************
	createTableSQL := `
CREATE TABLE IF NOT EXISTS test (
	id SERIAL PRIMARY KEY,
	name VARCHAR(50) NOT NULL,
	surname VARCHAR(50) NOT NULL,
	address VARCHAR(100) NOT NULL,
	phone VARCHAR(20) NOT NULL,
	passport VARCHAR(50) NOT NULL
);
`
	db, err := conn.Exec(context.Background(), createTableSQL)
	if err != nil {
		log.Fatalf("สร้างตารางล้มเหลว: %v", err)
	}
	fmt.Println(db)

	// ******************************** CREATE INITIAL DATA (FROM SECOND SCRIPT) ***************************
	insertSQL := `INSERT INTO test (name, surname, address, phone, passport) VALUES ($1, $2, $3, $4, $5);`
	insertUsers := []struct {
		name     string
		surname  string
		address  string
		phone    string
		passport string
	}{
		{name: "ณัฐธเนศ", surname: "บอล", address: "123กรุงเทพฯ", phone: "1111111111", passport: "AB1234567"},
		{name: "อิอิ", surname: "ขำๆ", address: "234กรุงเทพฯ", phone: "2222222222", passport: "CD1234567"},
	}
	fmt.Println("\n--- กำลังเพิ่มข้อมูลเริ่มต้น ---")
	for _, user := range insertUsers {
		_, err := conn.Exec(context.Background(), insertSQL, user.name, user.surname, user.address, user.phone, user.passport)
		if err != nil {
			log.Printf("เพิ่มข้อมูล %s %s %s %s %s ล้มเหลว:%s\n", user.name, user.surname, user.address, user.phone, user.passport, err)
		} else {
			fmt.Printf("เพิ่มข้อมูล %s แล้ว \n", user.name)
		}
	}

	// ******************************* READ Initial data (from the second script) *****************************************
	fmt.Println("\n--- กำลังอ่านข้อมูลเริ่มต้นจากตาราง 'users' ---")
	selectSQL := `SELECT id, name, surname, address, phone, passport FROM test ORDER BY id ASC;`

	rows, err := conn.Query(context.Background(), selectSQL)
	if err != nil {
		log.Fatalf("เรียกดูข้อมูลเริ่มต้นล้มเหลว: %v", err)
	}
	defer rows.Close()      // IMPORTANT: Close rows when finished.
	var initialUsers []User // Use different variable names to avoid confusion with users in the handler.
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Name, &user.Surname, &user.Address, &user.Phone, &user.Passport); err != nil {
			log.Fatalf("สแกนข้อมูลเริ่มต้นล้มเหลว: %v", err)
		}
		initialUsers = append(initialUsers, user)
	}
	if err := rows.Err(); err != nil {
		log.Fatalf("ข้อผิดพลาดระหว่างการวนลูปข้อมูลเริ่มต้น: %v", err)
	}
	if len(initialUsers) == 0 {
		fmt.Println("ไม่พบข้อมูลเริ่มต้นในตาราง 'users'.")
	} else {
		fmt.Println("ข้อมูลผู้ใช้เริ่มต้น:")
		for _, user := range initialUsers {
			fmt.Printf("ID: %d, Name: %s, Surname: %s,Address: %s,Phone: %s,Passport: %s,\n", user.ID, user.Name, user.Surname, user.Address, user.Phone, user.Passport)
		}
	}
	fmt.Println("\n--- การเตรียมข้อมูลเริ่มต้นเสร็จสมบูรณ์ ---")

	// ******************************* UPDATE Initial data (from second script) *****************************************
	updateSQL := `UPDATE test SET name = $1, address = $2 WHERE id = 1;`
	updateName := "" // Change the name to make it different
	updateSurname := ""

	fmt.Println("\n--- กำลังอัปเดตข้อมูลเริ่มต้น ---")
	commandTag, err := conn.Exec(context.Background(), updateSQL, updateName, updateSurname)
	if err != nil {
		log.Fatalf("อัปเดตข้อมูลล้มเหลว: %v", err)
	}
	if commandTag.RowsAffected() == 0 {
		fmt.Printf("ไม่พบข้อมูลที่มีอีเมล '%s' เพื่อทำการอัปเดต หรือข้อมูลไม่เปลี่ยนแปลง.\n", updateSurname)
	} else {
		fmt.Printf("อัปเดตข้อมูลสำเร็จ: %d แถวได้รับผลกระทบ.\n", commandTag.RowsAffected())
	}

	// *************************** Create Echo instance *******************************
	e := echo.New()

	// *************************** Middleware Configuration *******************************
	e.Use(middleware.Logger())  // To display a log of incoming requests.
	e.Use(middleware.Recover()) // For recovery when a panic occurs in the handler

	// Create an instance of Handler and pass a database connection to it.
	// Route: Health Check
	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "API is running!")
	})

	userRepo := model.NewUserRepository(conn)

	userHandle := service.NewUserRepository(userRepo)


	// Route: CREATE User (POST /users)
	e.POST("/users", userHandle.CreateUser)
	e.POST("/getByParentId", userHandle.CreateUser)
	e.POST("/getId", userHandle.CreateUser)
	e.GET("/getId", userHandle.CreateUser)

	// // Route: READ All Users (GET /users)
	// e.GET("/users", h.GetAllUsers)

	// // Route: READ Single User by ID (GET /users/:id)
	// e.GET("/users/:id", h.GetUserByID)

	// // Route: UPDATE User (PUT /users/:id)
	// e.PUT("/users/:id", h.UpdateUser)

	// // Route: DELETE User (DELETE /users/:id)
	// e.DELETE("/users/:id", h.DeleteUser)

	// Start the server on Port 3000
	e.Logger.Fatal(e.Start(":3000"))
}
