package seeders

import (
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/delvinnuryadi/pocket/internal/models"
)

func UserSeeder(db *gorm.DB) {
	users := []models.User{
		{
			FullName: "User 1",
			Email:    "example1@mail.net",
			Password: hashPassword("password"),
		},
		{
			FullName: "User 2",
			Email:    "example2@mail.net",
			Password: hashPassword("password"),
		},
	}

	for _, user := range users {
		var existing models.User
		err := db.Where("email = ?", user.Email).First(&existing).Error

		if err == gorm.ErrRecordNotFound {
			db.Create(&user)
			log.Println("Seeded user:", user.Email)
		}
	}
}

func hashPassword(password string) string {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	return string(bytes)
}
