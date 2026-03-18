package routes

import (
	"github.com/brennoluan/api-students-gin/controllers"
	"github.com/gin-gonic/gin"
)

func HandleRequest() {
	r := gin.Default()
	r.GET("/students", controllers.ShowStudents)
	r.GET("/student/:id", controllers.ShowStudent)
	r.GET("/:name", controllers.Greeting)
	r.POST("/students", controllers.CreateStudent)
	r.PATCH("/student/:id", controllers.UpdateStudent)
	r.DELETE("/student/:id", controllers.DeleteStudent)
	r.GET("/student/cpf/:cpf", controllers.ShowStudentByCPF)
	r.Run(":8000")
}
