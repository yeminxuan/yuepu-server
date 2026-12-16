package db

import (
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

var DB *sqlx.DB

// InitMysql 初始化 MySQL 连接池
func InitMysql(dsn string) error {
	conn, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		return err
	}
	conn.SetMaxOpenConns(50)
	conn.SetMaxIdleConns(20)
	conn.SetConnMaxLifetime(1 * time.Hour)
	DB = conn
	log.Println("mysql sqlx connect success")
	return nil
}

// GetTx 开启事务
func GetTx() (*sqlx.Tx, error) {
	return DB.Beginx()
}
