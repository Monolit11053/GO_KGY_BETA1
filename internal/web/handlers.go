package web

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type expense struct {
	ID int64
	Amount float64
	Description string
	Date string
	CategoryID sql.NullInt64
	Category string
}

type category struct { ID int64; Name string }

func (a *App) index(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	cats, err := a.categories(u.ID)
	if err != nil { a.renderError(w, 500, "Ошибка загрузки категорий"); return }
	query := `SELECT e.id, e.amount, e.description, e.expense_date, e.category_id, COALESCE(c.name, '')
		FROM expenses e LEFT JOIN categories c ON c.id=e.category_id
		WHERE e.user_id=?`
	args := []any{u.ID}
	q := r.URL.Query()
	if id := q.Get("category"); id != "" {
		if n, err := strconv.ParseInt(id,10,64); err == nil { query += " AND e.category_id=?"; args=append(args,n) }
	}
	if from := q.Get("from"); validDate(from) { query += " AND e.expense_date>=?"; args=append(args,from) }
	if to := q.Get("to"); validDate(to) { query += " AND e.expense_date<=?"; args=append(args,to) }
	query += " ORDER BY e.expense_date DESC, e.id DESC"
	rows, err := a.db.Query(query,args...)
	if err != nil { a.renderError(w,500,"Ошибка чтения расходов"); return }
	defer rows.Close()
	var items []expense
	for rows.Next() {
		var e expense
		if err := rows.Scan(&e.ID,&e.Amount,&e.Description,&e.Date,&e.CategoryID,&e.Category); err != nil { a.renderError(w,500,"Ошибка чтения записи"); return }
		items=append(items,e)
	}
	a.render(w,"index.html",map[string]any{"Title":"Мои расходы","User":u,"Expenses":items,"Categories":cats,"Filter":map[string]string{"category":q.Get("category"),"from":q.Get("from"),"to":q.Get("to")}})
}

func (a *App) categories(userID int64) ([]category,error) {
	rows,err:=a.db.Query("SELECT id,name FROM categories WHERE user_id=? ORDER BY name",userID)
	if err!=nil{return nil,err}; defer rows.Close()
	var out []category
	for rows.Next(){var c category;if err:=rows.Scan(&c.ID,&c.Name);err!=nil{return nil,err};out=append(out,c)}
	return out,rows.Err()
}

func (a *App) createExpense(w http.ResponseWriter,r *http.Request) {
	u:=userFrom(r.Context()); if err:=r.ParseForm();err!=nil{a.renderError(w,400,"Некорректная форма");return}
	amount,err:=strconv.ParseFloat(r.FormValue("amount"),64); desc:=strings.TrimSpace(r.FormValue("description")); date:=r.FormValue("date")
	if err!=nil||amount<=0||amount>1e9||desc==""||len(desc)>300||!validDate(date){a.renderError(w,400,"Проверьте сумму, описание и дату");return}
	catID,_:=strconv.ParseInt(r.FormValue("category_id"),10,64)
	if catID>0 {var exists int;if a.db.QueryRow("SELECT COUNT(*) FROM categories WHERE id=? AND user_id=?",catID,u.ID).Scan(&exists)!=nil||exists==0{a.renderError(w,400,"Неизвестная категория");return}}
	_,err=a.db.Exec("INSERT INTO expenses(user_id,category_id,amount,description,expense_date) VALUES(?,?,?,?,?)",u.ID,nullInt(catID),amount,desc,date)
	if err!=nil{a.renderError(w,500,"Не удалось сохранить расход");return};http.Redirect(w,r,"/",http.StatusSeeOther)
}

func (a *App) editExpensePage(w http.ResponseWriter,r *http.Request) {
	u:=userFrom(r.Context());id,err:=strconv.ParseInt(r.PathValue("id"),10,64);if err!=nil{a.notFound(w,r);return}
	var e expense
	err=a.db.QueryRow("SELECT id,amount,description,expense_date,category_id FROM expenses WHERE id=? AND user_id=?",id,u.ID).Scan(&e.ID,&e.Amount,&e.Description,&e.Date,&e.CategoryID)
	if err!=nil{a.notFound(w,r);return};cats,_:=a.categories(u.ID)
	a.render(w,"edit.html",map[string]any{"Title":"Изменить расход","User":u,"Expense":e,"Categories":cats})
}

func (a *App) updateExpense(w http.ResponseWriter,r *http.Request) {
	u:=userFrom(r.Context());id,err:=strconv.ParseInt(r.PathValue("id"),10,64);if err!=nil{a.notFound(w,r);return}
	if err:=r.ParseForm();err!=nil{a.renderError(w,400,"Некорректная форма");return}
	amount,err:=strconv.ParseFloat(r.FormValue("amount"),64);desc:=strings.TrimSpace(r.FormValue("description"));date:=r.FormValue("date")
	if err!=nil||amount<=0||desc==""||len(desc)>300||!validDate(date){a.renderError(w,400,"Проверьте сумму, описание и дату");return}
	catID,parseErr:=strconv.ParseInt(r.FormValue("category_id"),10,64)
	if parseErr!=nil { a.renderError(w,400,"Некорректная категория"); return }
	if catID>0 { var exists int; if err:=a.db.QueryRow("SELECT COUNT(*) FROM categories WHERE id=? AND user_id=?",catID,u.ID).Scan(&exists); err!=nil || exists==0 { a.renderError(w,400,"Неизвестная категория"); return } }
	if amount>1e9 { a.renderError(w,400,"Слишком большая сумма"); return }
	res,err:=a.db.Exec("UPDATE expenses SET amount=?,description=?,expense_date=?,category_id=? WHERE id=? AND user_id=?",amount,desc,date,nullInt(catID),id,u.ID)
	if err!=nil{a.renderError(w,500,"Не удалось обновить расход");return};n,_:=res.RowsAffected();if n==0{a.notFound(w,r);return};http.Redirect(w,r,"/",http.StatusSeeOther)
}

func (a *App) deleteExpense(w http.ResponseWriter,r *http.Request) {
	u:=userFrom(r.Context());id,err:=strconv.ParseInt(r.PathValue("id"),10,64);if err!=nil{a.notFound(w,r);return}
	_,err=a.db.Exec("DELETE FROM expenses WHERE id=? AND user_id=?",id,u.ID);if err!=nil{a.renderError(w,500,"Не удалось удалить расход");return};http.Redirect(w,r,"/",http.StatusSeeOther)
}

func (a *App) statsPage(w http.ResponseWriter,r *http.Request) { a.render(w,"stats.html",map[string]any{"Title":"Статистика","User":userFrom(r.Context())}) }

func (a *App) statsByCategory(w http.ResponseWriter,r *http.Request) {
	u:=userFrom(r.Context());rows,err:=a.db.Query("SELECT COALESCE(c.name,'Без категории'),SUM(e.amount) FROM expenses e LEFT JOIN categories c ON c.id=e.category_id WHERE e.user_id=? GROUP BY c.name ORDER BY SUM(e.amount) DESC",u.ID)
	if err!=nil{a.renderError(w,500,"Ошибка статистики");return};defer rows.Close()
	type point struct{Name string `json:"name"`;Total float64 `json:"total"`};var out []point
	for rows.Next(){var p point;if rows.Scan(&p.Name,&p.Total)!=nil{continue};out=append(out,p)}
	writeJSON(w,out)
}

func (a *App) statsByMonth(w http.ResponseWriter,r *http.Request) {
	u:=userFrom(r.Context());year:=r.URL.Query().Get("year");if len(year)!=4{year=strconv.Itoa(time.Now().Year())}
	rows,err:=a.db.Query("SELECT substr(expense_date,1,7),SUM(amount) FROM expenses WHERE user_id=? AND substr(expense_date,1,4)=? GROUP BY substr(expense_date,1,7) ORDER BY 1",u.ID,year)
	if err!=nil{a.renderError(w,500,"Ошибка статистики");return};defer rows.Close()
	type point struct{Month string `json:"month"`;Total float64 `json:"total"`};var out []point
	for rows.Next(){var p point;if rows.Scan(&p.Month,&p.Total)!=nil{continue};out=append(out,p)}
	writeJSON(w,out)
}

func (a *App) exportCSV(w http.ResponseWriter,r *http.Request) {
	u:=userFrom(r.Context());rows,err:=a.db.Query("SELECT e.expense_date,e.amount,e.description,COALESCE(c.name,'') FROM expenses e LEFT JOIN categories c ON c.id=e.category_id WHERE e.user_id=? ORDER BY e.expense_date DESC",u.ID)
	if err!=nil{a.renderError(w,500,"Ошибка экспорта");return};defer rows.Close()
	w.Header().Set("Content-Type","text/csv; charset=utf-8");w.Header().Set("Content-Disposition",`attachment; filename="expenses.csv"`)
	writer:=csv.NewWriter(w);_ = writer.Write([]string{"date","amount","description","category"})
	for rows.Next(){var d,c,desc string;var amount float64;if rows.Scan(&d,&amount,&desc,&c)!=nil{continue};_ = writer.Write([]string{d,fmt.Sprintf("%.2f",amount),desc,c})}
	writer.Flush()
}

func nullInt(v int64) any {if v==0{return nil};return v}
func validDate(v string) bool {t,err:=time.Parse("2006-01-02",v);return err==nil&&t.Format("2006-01-02")==v}
func writeJSON(w http.ResponseWriter,v any){w.Header().Set("Content-Type","application/json; charset=utf-8");_ = json.NewEncoder(w).Encode(v)}
