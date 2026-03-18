package main

import (
	"github.com/brennoluan/api-students-gin/database"
	"github.com/brennoluan/api-students-gin/routes"
)

func main() {
	database.ConnectWithDatabase()

	routes.HandleRequest()
}
