package database

import (
	_ "TheList/models"
	_ "fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/tursodatabase/libsql-client-go/libsql"
	_ "github.com/tursodatabase/libsql-client-go/libsql"
	_ "gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "gorm.io/gorm"
	"log"
)

var DB *gorm.DB

//func Connect() {
//	dsn := "root:root@1234@tcp(127.0.0.1:3306)/theList?charset=utf8mb4&parseTime=True&loc=Local"
//	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
//	if err != nil {
//		log.Fatal("Failed to connect to DB:", err)
//	}
//	DB = database
//
//	dbModels := []interface{}{
//		&models.User{},
//		&models.Group{},
//		&models.Membership{},
//		&models.Item{},
//	}
//	err = DB.AutoMigrate(dbModels...)
//	if err != nil {
//		return
//	}
//}

func Connect() {
	tursoURL := "libsql://thelist-meliodas.aws-ap-south-1.turso.io"
	tursoToken := "eyJhbGciOiJFZERTQSIsInR5cCI6IkpXVCJ9.eyJhIjoicnciLCJpYXQiOjE3NTQ3NTc4MzksImlkIjoiNzM0NDExMGMtYTFjZS00YjM3LThjOGQtZDRkOWI5MjE0ZGMxIiwicmlkIjoiODdmYzc2YzAtN2U3Yy00YTU4LWJiZjEtYTVkNDA5NWI1ZWE3In0.uy19L7QtU_skffhdPydZTSIB2wcjQ_AvMeqPZDZJszET8Hoeh_AN7cUxgG534TVVUe72h_v04rS2EtImgKOkBg"

	sqlDB, err := libsql.Open(tursoURL, tursoToken)
	if err != nil {
		log.Fatalf("Failed to open Turso connection: %v", err)
	}

	// Wrap sql.DB with GORM
	gormDB, err := gorm.Open(sqlite.Dialector{Conn: sqlDB}, &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to Turso with GORM: %v", err)
	}

	log.Println("✅ Connected to Turso DB with GORM!")
	DB = gormDB
}
