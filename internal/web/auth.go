package web

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type user struct {
	ID    int64
	Email string
}

type authStore struct {
	db     *sql.DB
	secret []byte
}

func newAuthStore(db *sql.DB, secret string) *authStore {
	return &authStore{db: db, secret: []byte(secret)}
}

func (a *App) registerPage(w http.ResponseWriter, r *http.Request) {
	a.render(w, "auth.html", map[string]any{"Title": "Регистрация", "Register": true})
}

func (a *App) loginPage(w http.ResponseWriter, r *http.Request) {
	a.render(w, "auth.html", map[string]any{"Title": "Вход"})
}

func (a *App) register(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.renderError(w, http.StatusBadRequest, "Некорректная форма")
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")
	if !strings.Contains(email, "@") || len(password) < 8 {
		a.render(w, "auth.html", map[string]any{"Title":"Регистрация", "Register":true, "Error":"Введите корректный email и пароль не короче 8 символов"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		a.renderError(w, http.StatusInternalServerError, "Не удалось создать пользователя")
		return
	}
	res, err := a.db.Exec("INSERT INTO users(email, password_hash) VALUES(?, ?)", email, string(hash))
	if err != nil {
		a.render(w, "auth.html", map[string]any{"Title":"Регистрация", "Register":true, "Error":"Этот email уже зарегистрирован"})
		return
	}
	id, _ := res.LastInsertId()
	if err := a.auth.createSession(w, id); err != nil {
		a.renderError(w, http.StatusInternalServerError, "Не удалось создать сессию")
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.renderError(w, http.StatusBadRequest, "Некорректная форма")
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	var u user
	var hash string
	err := a.db.QueryRow("SELECT id, email, password_hash FROM users WHERE email = ?", email).Scan(&u.ID, &u.Email, &hash)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(r.FormValue("password"))) != nil {
		a.render(w, "auth.html", map[string]any{"Title":"Вход", "Error":"Неверный email или пароль"})
		return
	}
	if err := a.auth.createSession(w, u.ID); err != nil {
		a.renderError(w, http.StatusInternalServerError, "Не удалось создать сессию")
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *authStore) createSession(w http.ResponseWriter, userID int64) error {
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return err
	}
	token := hex.EncodeToString(random)
	sum := sha256.Sum256([]byte(token + string(s.secret)))
	_, err := s.db.Exec("INSERT INTO sessions(token_hash, user_id, expires_at) VALUES(?, ?, ?)", hex.EncodeToString(sum[:]), userID, time.Now().Add(7*24*time.Hour))
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name:"session", Value:token, Path:"/", HttpOnly:true, SameSite:http.SameSiteLaxMode, Expires:time.Now().Add(7*24*time.Hour)})
	return nil
}

func (a *App) currentUser(r *http.Request) (user, error) {
	cookie, err := r.Cookie("session")
	if err != nil || cookie.Value == "" {
		return user{}, errors.New("no session")
	}
	sum := sha256.Sum256([]byte(cookie.Value + string(a.auth.secret)))
	var u user
	err = a.db.QueryRow(`SELECT users.id, users.email FROM sessions
		JOIN users ON users.id = sessions.user_id
		WHERE sessions.token_hash = ? AND sessions.expires_at > ?`, hex.EncodeToString(sum[:]), time.Now()).Scan(&u.ID, &u.Email)
	return u, err
}

func (a *App) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := a.currentUser(r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r.WithContext(withUser(r.Context(), u)))
	}
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("session"); err == nil {
		sum := sha256.Sum256([]byte(c.Value + string(a.auth.secret)))
		_, _ = a.db.Exec("DELETE FROM sessions WHERE token_hash = ?", hex.EncodeToString(sum[:]))
	}
	http.SetCookie(w, &http.Cookie{Name:"session", Value:"", Path:"/", HttpOnly:true, SameSite:http.SameSiteLaxMode, MaxAge:-1})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
