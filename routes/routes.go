package routes

import (
	"github.com/brennoluan/api-students-gin/controllers"
	"github.com/gin-gonic/gin"
)

func HandleRequest() {
	r := gin.Default()
	r.LoadHTMLGlob("templates/*")
	r.Static("/assets", "./assets")
	r.GET("/students", controllers.ShowStudents)
	r.GET("/student/:id", controllers.ShowStudent)
	r.GET("/:name", controllers.Greeting)
	r.POST("/students", controllers.CreateStudent)
	r.PATCH("/student/:id", controllers.UpdateStudent)
	r.DELETE("/student/:id", controllers.DeleteStudent)
	r.GET("/student/cpf/:cpf", controllers.ShowStudentByCPF)
	r.GET("/index", controllers.ShowIndexPage)
	r.NoRoute(controllers.RouteNotFound)
	r.Run(":8000")
}
