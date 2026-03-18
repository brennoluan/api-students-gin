package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/brennoluan/api-students-gin/controllers"
	"github.com/brennoluan/api-students-gin/database"
	"github.com/brennoluan/api-students-gin/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

var ID int

func Setup() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	routes := gin.Default()
	return routes
}

func CreateStudentMock() {
	student := models.Student{
		Name: "John Doe",
		CPF:  "12345678900",
		RG:   "123456789",
	}
	database.DB.Create(&student)
	ID = int(student.ID)
}

func DeleteStudentMock() {
	var student models.Student
	database.DB.Delete(&student, ID)
}

func TestCheckGreetingStatusCodeWithParams(t *testing.T) {
	r := Setup()
	r.GET("/:name", controllers.Greeting)
	req, _ := http.NewRequest("GET", "/brenno", nil)
	response := httptest.NewRecorder()
	r.ServeHTTP(response, req)

	assert.Equal(t, http.StatusOK, response.Code)

	mockResponse := `{"message":"API it says: Hi brenno!"}`
	responseBody, _ := io.ReadAll(response.Body)
	assert.Equal(t, mockResponse, string(responseBody))
}

func TestShowAllStudents(t *testing.T) {
	database.ConnectWithDatabase()
	CreateStudentMock()
	defer DeleteStudentMock()

	r := Setup()
	r.GET("/students", controllers.ShowStudents)
	req, _ := http.NewRequest("GET", "/students", nil)
	response := httptest.NewRecorder()
	r.ServeHTTP(response, req)

	assert.Equal(t, http.StatusOK, response.Code)
}

func TestShowStudent(t *testing.T) {
	database.ConnectWithDatabase()
	CreateStudentMock()
	defer DeleteStudentMock()
	r := Setup()
	r.GET("/student/:id", controllers.ShowStudent)
	path := fmt.Sprintf("/student/%d", ID)
	req, _ := http.NewRequest("GET", path, nil)
	response := httptest.NewRecorder()
	r.ServeHTTP(response, req)

	var studentMock models.Student
	json.Unmarshal(response.Body.Bytes(), &studentMock)
	assert.Equal(t, "John Doe", studentMock.Name)
	assert.Equal(t, "12345678900", studentMock.CPF)
	assert.Equal(t, "123456789", studentMock.RG)
	assert.Equal(t, http.StatusOK, response.Code)

}

func TestShowStudentByCPF(t *testing.T) {
	database.ConnectWithDatabase()
	CreateStudentMock()
	defer DeleteStudentMock()
	r := Setup()
	r.GET("/student/cpf/:cpf", controllers.ShowStudentByCPF)
	req, _ := http.NewRequest("GET", "/student/cpf/12345678900", nil)
	response := httptest.NewRecorder()
	r.ServeHTTP(response, req)

	var studentMock models.Student
	json.Unmarshal(response.Body.Bytes(), &studentMock)
	assert.Equal(t, "John Doe", studentMock.Name)
	assert.Equal(t, "12345678900", studentMock.CPF)
	assert.Equal(t, "123456789", studentMock.RG)
	assert.Equal(t, http.StatusOK, response.Code)
}

func TestCreateStudent(t *testing.T) {
	database.ConnectWithDatabase()
	r := Setup()
	r.POST("/students", controllers.CreateStudent)
	student := models.Student{
		Name: "John Doe",
		CPF:  "12345678900",
		RG:   "123456789",
	}
	valueJSON, _ := json.Marshal(student)
	req, _ := http.NewRequest("POST", "/students", bytes.NewBuffer(valueJSON))
	response := httptest.NewRecorder()
	r.ServeHTTP(response, req)

	var studentMock models.Student
	json.Unmarshal(response.Body.Bytes(), &studentMock)
	assert.Equal(t, "John Doe", studentMock.Name)
	assert.Equal(t, "12345678900", studentMock.CPF)
	assert.Equal(t, "123456789", studentMock.RG)
	assert.Equal(t, http.StatusCreated, response.Code)
}

func TestUpdateStudent(t *testing.T) {
	database.ConnectWithDatabase()
	CreateStudentMock()
	defer DeleteStudentMock()
	r := Setup()
	r.PATCH("/student/:id", controllers.UpdateStudent)
	student := models.Student{
		Name: "John Doe Smith",
		CPF:  "12345678900",
		RG:   "123456789",
	}
	valueJSON, _ := json.Marshal(student)
	path := fmt.Sprintf("/student/%d", ID)
	req, _ := http.NewRequest("PATCH", path, bytes.NewBuffer(valueJSON))
	response := httptest.NewRecorder()
	r.ServeHTTP(response, req)

	var studentMock models.Student
	json.Unmarshal(response.Body.Bytes(), &studentMock)
	assert.Equal(t, "John Doe Smith", studentMock.Name)
	assert.Equal(t, "12345678900", studentMock.CPF)
	assert.Equal(t, "123456789", studentMock.RG)
	assert.Equal(t, http.StatusOK, response.Code)
}

func TestDeleteStudent(t *testing.T) {
	database.ConnectWithDatabase()
	CreateStudentMock()
	r := Setup()
	r.DELETE("/student/:id", controllers.DeleteStudent)
	path := fmt.Sprintf("/student/%d", ID)
	req, _ := http.NewRequest("DELETE", path, nil)
	response := httptest.NewRecorder()
	r.ServeHTTP(response, req)

	assert.Equal(t, http.StatusOK, response.Code)
}
