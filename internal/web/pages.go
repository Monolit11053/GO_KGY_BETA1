package web

import (
	"fmt"
	"net/http"
)

func (a *App) render(w http.ResponseWriter,name string,data any) {
	w.Header().Set("Content-Type","text/html; charset=utf-8")
	if err:=a.templates.ExecuteTemplate(w,name,data);err!=nil{http.Error(w,"Ошибка отображения страницы",http.StatusInternalServerError)}
}
func (a *App) renderError(w http.ResponseWriter,status int,message string){w.Header().Set("Content-Type","text/html; charset=utf-8");w.WriteHeader(status);if err:=a.templates.ExecuteTemplate(w,"error.html",map[string]any{"Title":fmt.Sprint(status),"Message":message});err!=nil{http.Error(w,"Внутренняя ошибка сервера",http.StatusInternalServerError)}}
func (a *App) about(w http.ResponseWriter,r *http.Request){a.render(w,"about.html",map[string]any{"Title":"О проекте"})}
func (a *App) notFound(w http.ResponseWriter,r *http.Request){a.renderError(w,http.StatusNotFound,"Страница не найдена")}
