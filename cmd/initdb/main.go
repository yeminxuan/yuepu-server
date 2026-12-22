// Run from the server directory with go run ./cmd/initdb.
package main

import (
	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"log"
	"music-score-server/config"
	"os"
	"strings"
)

func main() {
	if err := config.LoadConfig(); err != nil {
		log.Fatal(err)
	}
	cfg, err := mysql.ParseDSN(config.GetConfig().Database.DSN)
	if err != nil || cfg.DBName != "music_score" {
		log.Fatal("expected music_score DSN")
	}
	cfg.DBName = ""
	conn, err := sqlx.Connect("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	conn.SetMaxOpenConns(1)
	data, err := os.ReadFile("conf/schema.sql")
	if err != nil {
		log.Fatal(err)
	}
	for _, stmt := range strings.Split(string(data), ";") {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if _, err := conn.Exec(stmt); err != nil {
			log.Fatal(err)
		}
	}
	var tables []string
	if err := conn.Select(&tables, "SELECT CONCAT(table_name, ' ',table_collation) FROM information_schema.tables WHERE table_schema='music_score'"); err != nil {
		log.Fatal(err)
	}
	log.Println(tables)
}
