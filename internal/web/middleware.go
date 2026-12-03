package web

import (
	"log"
	"net/http"
	"runtime/debug"
	"time"
)

type statusWriter struct { http.ResponseWriter; status int }
func (w *statusWriter) WriteHeader(code int){w.status=code;w.ResponseWriter.WriteHeader(code)}
func (w *statusWriter) Write(b []byte)(int,error){if w.status==0{w.WriteHeader(http.StatusOK)};return w.ResponseWriter.Write(b)}

func (a *App) logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		start:=time.Now();sw:=&statusWriter{ResponseWriter:w}
		next.ServeHTTP(sw,r)
		status:=sw.status;if status==0{status=http.StatusOK}
		log.Printf("%s %s %d %s",r.Method,r.URL.Path,status,time.Since(start))
	})
}

func (a *App) recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		defer func(){if v:=recover();v!=nil{log.Printf("panic: %v\n%s",v,debug.Stack());http.Error(w,"Внутренняя ошибка сервера",http.StatusInternalServerError)}}()
		next.ServeHTTP(w,r)
	})
}
