package config

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB
var JWTSecret = []byte("your_secret_key")
var RefreshSecret = []byte("your_refresh_secret_key")

const (
	DBUser     = "root"
	DBPassword = "Vidhi"
	DBHost     = "localhost"
	DBPort     = "3306"
	DBName     = "url_shortener"
)

func ConnectDB() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", //build conn
		DBUser, DBPassword, DBHost, DBPort, DBName)

	var err error
	DB, err = sql.Open("mysql", dsn) //open conn
	if err != nil {
		log.Fatal("could not connect to MySQL:", err)
	}

	if err = DB.Ping(); err != nil { //test conn
		log.Fatal("could not ping MySQL:", err)
	}

	log.Println("MySQL connected successfully!")
}
