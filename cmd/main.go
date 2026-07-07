<<<<<<< HEAD
package main

import (
	"log"

	"url-shortener/config"
	router "url-shortener/routers"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	r := gin.Default()

	router.SetupRoutes(r)

	log.Println("Server running at http://localhost:8080")
	r.Run(":8080")
}
=======
package main

import (
	"log"

	"url-shortener/config"
	router "url-shortener/routers"

	"github.com/gin-gonic/gin"
)
func main() {
	config.ConnectDB()

	r := gin.Default()

	router.SetupRoutes(r)

	log.Println("Server running at http://localhost:8080")
	r.Run(":8080")
}
>>>>>>> 1b332a72eb30ddb82fd9e843c0fe7108981ab33e
