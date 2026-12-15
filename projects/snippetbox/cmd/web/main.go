package main

import (
	"database/sql"
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/dbsherry890/snippetbox/internal/models"
	_ "github.com/go-sql-driver/mysql"
)

type application struct { // holds app-wide dependencies for web app.
	errorLog *log.Logger
	infoLog  *log.Logger
	snippets *models.SnippetModel
}

func main() {
	// parse runtime config settings
	addr := flag.String("addr", ":4000", "HTTP network address")
	dsn := flag.String("dsn", "root:Worldusurp22@/snippetbox?parseTime=true", "MySQL data source name")

	flag.Parse()

	// logging
	infoLog := log.New(os.Stdout, "INFO:\t", log.Ldate|log.Ltime)
	errorLog := log.New(os.Stderr, "ERROR:\t", log.Ldate|log.Ltime|log.Lshortfile)

	db, err := openDB(*dsn)
	if err != nil {
		errorLog.Fatal(err)
	}

	defer db.Close()

	// building app object with two dependencies
	app := &application{
		errorLog: errorLog,
		infoLog:  infoLog,
		snippets: &models.SnippetModel{DB: db},
	}

	srv := &http.Server{
		Addr:     *addr,
		ErrorLog: errorLog,
		Handler:  app.routes(), // returns a *http.ServeMux with routes registered
	}

	infoLog.Printf("Starting server on port %s", *addr)
	err = srv.ListenAndServe()
	errorLog.Fatal(err)

}

// The openDB() function wraps sql.Open() and returns a sql.DB connection pool
// for a given DSN.
func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err = db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}
