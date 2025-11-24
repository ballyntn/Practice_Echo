package repository

import(
	
)

// Route: CREATE User (POST /users)
e.POST("/users", userHandle.CreateUser)

// // Route: READ All Users (GET /users)
 e.GET("/users", h.GetAllUsers)

// // Route: READ Single User by ID (GET /users/:id)
 e.GET("/users/:id", h.GetUserByID)

// // Route: UPDATE User (PUT /users/:id)
 e.PUT("/users/:id", h.UpdateUser)

// // Route: DELETE User (DELETE /users/:id)
 e.DELETE("/users/:id", h.DeleteUser)

// Start the server on Port 3000
e.Logger.Fatal(e.Start(":3000"))

