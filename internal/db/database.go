package db 
import (
	"fmt"
	"log"
	"os"

	"taskify/internal/models"
		"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB 

func connectDatabase(){
	var err error 
	DB,err = gorm.Open(sqlite.Open("taskify.db"),&gorm.Config{})
	if err!=nil{
		log.Fatal("Failed to connect databse")
	}
	fmt.Println("Connected to SQLite databse")

	DB.AutoMigrate(&models.User{},&models.Task{})
}
