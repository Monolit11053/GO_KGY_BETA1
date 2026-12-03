package web

import (
 "database/sql"
 "html/template"
 "net/http"
 "path/filepath"
)
type App struct { db *sql.DB; templates *template.Template; auth *authStore; mux *http.ServeMux }
func New(db *sql.DB, secret string)(*App,error){
 t,err:=template.ParseGlob(filepath.Join("web","templates","*.html"));if err!=nil{return nil,err}
 a:=&App{db:db,templates:t,auth:newAuthStore(db,secret),mux:http.NewServeMux()};a.routes();return a,nil
}
func(a *App)Handler()http.Handler{return a.recoverMiddleware(a.logMiddleware(a.mux))}
func(a *App)routes(){
 a.mux.Handle("GET /static/",http.StripPrefix("/static/",http.FileServer(http.Dir("web/static"))))
 a.mux.HandleFunc("/ping",func(w http.ResponseWriter,r *http.Request){if r.Method!=http.MethodGet{w.Header().Set("Allow",http.MethodGet);http.Error(w,"Метод не поддерживается",http.StatusMethodNotAllowed);return};w.WriteHeader(http.StatusOK);_,_=w.Write([]byte("pong"))})
 a.mux.HandleFunc("GET /about",a.about)
 a.mux.HandleFunc("GET /register",a.registerPage);a.mux.HandleFunc("POST /register",a.register)
 a.mux.HandleFunc("GET /login",a.loginPage);a.mux.HandleFunc("POST /login",a.login)
 a.mux.HandleFunc("POST /logout",a.requireAuth(a.logout))
 a.mux.HandleFunc("POST /expenses",a.requireAuth(a.createExpense))
 a.mux.HandleFunc("GET /expenses/{id}/edit",a.requireAuth(a.editExpensePage))
 a.mux.HandleFunc("POST /expenses/{id}/edit",a.requireAuth(a.updateExpense))
 a.mux.HandleFunc("POST /expenses/{id}/delete",a.requireAuth(a.deleteExpense))
 a.mux.HandleFunc("GET /stats",a.requireAuth(a.statsPage))
 a.mux.HandleFunc("GET /api/stats/by-category",a.requireAuth(a.statsByCategory))
 a.mux.HandleFunc("GET /api/stats/by-month",a.requireAuth(a.statsByMonth))
 a.mux.HandleFunc("GET /export.csv",a.requireAuth(a.exportCSV))
 a.mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){if r.URL.Path!="/" {a.notFound(w,r);return};a.requireAuth(a.index)(w,r)})
}
