package main

import (
	"database/sql"
	"example/url_shortener/handlers"
	"log"
	"net/http"
	"os"

	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func getDB(addr, user, password, dbName, driverName string) (*sql.DB, error) {
	cfg := mysql.NewConfig()
	cfg.Addr = addr
	cfg.User = user
	cfg.Passwd = password
	cfg.DBName = dbName
	cfg.ParseTime = true
	cfg.TLSConfig = "false"

	dsn := cfg.FormatDSN()
	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, err
	}
	return db, nil
}


func main() {
	godotenv.Load()
	dbAddr := os.Getenv("DB_ADDR")
	dbUser := os.Getenv("DB_USER")
	dbPwd := os.Getenv("DB_PWD")
	dbName := os.Getenv("DB_NAME")
	dbDriver := os.Getenv("DB_DRIVER")

	db, err := getDB(dbAddr, dbUser, dbPwd, dbName, dbDriver)
	if err != nil {
		log.Fatal("Cannot connect to DB")
	}

	shortenerHandler := handlers.NewShortenerHandler(db)
	
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/shortener", shortenerHandler.CreateShortenedURLHandler)

	err = http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal("ListenAndServe failed")
	}

}