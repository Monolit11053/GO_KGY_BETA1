package database

import (
 "database/sql"
 "embed"
 "fmt"
 "time"

 _ "github.com/mattn/go-sqlite3"
)

//go:embed migrations/001_init.sql
var migrationFS embed.FS

func Open(path string)(*sql.DB,error){
 db,err:=sql.Open("sqlite3",path+"?_foreign_keys=on&_busy_timeout=5000")
 if err!=nil{return nil,fmt.Errorf("open SQLite: %w",err)}
 db.SetMaxOpenConns(1);db.SetConnMaxLifetime(time.Minute)
 if err=db.Ping();err!=nil{_ = db.Close();return nil,fmt.Errorf("ping SQLite: %w",err)}
 if err=migrate(db);err!=nil{_ = db.Close();return nil,err}
 return db,nil
}
func migrate(db *sql.DB)error{
 schema,err:=migrationFS.ReadFile("migrations/001_init.sql");if err!=nil{return fmt.Errorf("read migration: %w",err)}
 if _,err=db.Exec(string(schema));err!=nil{return fmt.Errorf("run database migrations: %w",err)}
 return nil
}
