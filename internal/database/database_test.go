package database

import (
 "path/filepath"
 "testing"
)

func TestOpenCreatesSchema(t *testing.T) {
 db,err:=Open(filepath.Join(t.TempDir(),"test.db"))
 if err!=nil { t.Fatalf("Open() error = %v",err) }
 defer db.Close()
 for _,table:=range []string{"users","categories","expenses","sessions"} {
  var name string
  if err:=db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name=?",table).Scan(&name);err!=nil {
   t.Errorf("table %q was not created: %v",table,err)
  }
 }
}
