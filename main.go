package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const defaultKareAPI = "https://apikare.ulued.org"

type PageData struct {
	Title string
}

type App struct {
	templates *template.Template
	store     *Store
	client    *http.Client
	remoteURL string
}

type Store struct {
	mu           sync.RWMutex
	users        map[string]User
	sessions     map[string]Session
	applications []Application
	meetings     []Meeting
	messages     []Message
	assignments  []Assignment
	weeklyNotes  []WeeklyNote
	noteLogs     []NoteEditLog
	feedback     []FeedbackThread
	smsLogs      []SMSLog
	weeks        []Week
	logs         []AuditLog
	nextID       int
}

type Session struct {
	Phone       string
	RemoteToken string
	RemoteUser  map[string]any
}

type User struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	Phone     string `json:"phone"`
	BirthDate string `json:"birthDate,omitempty"`
	City      string `json:"city,omitempty"`
	Active    bool   `json:"active"`
	Password  string `json:"-"`
}

type Application struct {
	ID        int               `json:"id"`
	Type      string            `json:"type"`
	Status    string            `json:"status"`
	Name      string            `json:"name"`
	Phone     string            `json:"phone"`
	City      string            `json:"city"`
	Payload   map[string]string `json:"payload"`
	CreatedAt time.Time         `json:"createdAt"`
}

type Meeting struct {
	ID        int       `json:"id"`
	Student   string    `json:"student"`
	Coach     string    `json:"coach"`
	Note      string    `json:"note"`
	Status    string    `json:"status"`
	Visible   bool      `json:"visible"`
	CreatedAt time.Time `json:"createdAt"`
}

type Message struct {
	ID        int       `json:"id"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
}

type Assignment struct {
	ID               int       `json:"id"`
	StudentPhone     string    `json:"studentPhone"`
	StudentName      string    `json:"studentName"`
	CoachPhone       string    `json:"coachPhone,omitempty"`
	CoachName        string    `json:"coachName,omitempty"`
	CoordinatorPhone string    `json:"coordinatorPhone,omitempty"`
	CoordinatorName  string    `json:"coordinatorName,omitempty"`
	CreatedAt        time.Time `json:"createdAt"`
}

type WeeklyNote struct {
	ID           int       `json:"id"`
	StudentPhone string    `json:"studentPhone"`
	StudentName  string    `json:"studentName"`
	CoachPhone   string    `json:"coachPhone"`
	CoachName    string    `json:"coachName"`
	WeekNumber   int       `json:"weekNumber"`
	InternalNote string    `json:"internalNote"`
	ParentNote   string    `json:"parentNote"`
	Mood         string    `json:"mood"`
	Performance  int       `json:"performance"`
	HomeworkDone bool      `json:"homeworkDone"`
	Attendance   bool      `json:"attendance"`
	Status       string    `json:"status"`
	Visible      bool      `json:"visible"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type NoteEditLog struct {
	ID              int       `json:"id"`
	NoteID          int       `json:"noteId"`
	Actor           string    `json:"actor"`
	OldInternalNote string    `json:"oldInternalNote"`
	OldParentNote   string    `json:"oldParentNote"`
	NewInternalNote string    `json:"newInternalNote"`
	NewParentNote   string    `json:"newParentNote"`
	CreatedAt       time.Time `json:"createdAt"`
}

type FeedbackThread struct {
	ID           int       `json:"id"`
	StudentPhone string    `json:"studentPhone"`
	StudentName  string    `json:"studentName"`
	Subject      string    `json:"subject"`
	Status       string    `json:"status"`
	Messages     []Message `json:"messages"`
	CreatedAt    time.Time `json:"createdAt"`
}

type SMSLog struct {
	ID        int       `json:"id"`
	To        string    `json:"to"`
	Body      string    `json:"body"`
	Kind      string    `json:"kind"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

type Week struct {
	ID          int       `json:"id"`
	Number      int       `json:"number"`
	StartDate   string    `json:"startDate"`
	EndDate     string    `json:"endDate"`
	Status      string    `json:"status"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
}

type AuditLog struct {
	ID        int       `json:"id"`
	Actor     string    `json:"actor"`
	Action    string    `json:"action"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"createdAt"`
}

type LocationOption struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func main() {
	app := &App{
		templates: template.Must(template.ParseGlob("*.html")),
		store:     NewStore(),
		client:    &http.Client{Timeout: 10 * time.Second},
		remoteURL: remoteBaseURL(),
	}

	mux := http.NewServeMux()

	// Statik dosyalar (CSS, JS, SVG)
	mux.HandleFunc("/styles.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "styles.css")
	})
	mux.HandleFunc("/app.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "app.js")
	})
	mux.HandleFunc("/kare-logo.svg", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "kare-logo.svg")
	})

	mux.HandleFunc("/", app.home)
	mux.HandleFunc("/login", app.loginPage)
	mux.HandleFunc("/panel", app.panelPage)
	mux.HandleFunc("/ogrenci-kayit-formu", app.studentFormPage)
	mux.HandleFunc("/koc-on-basvuru", app.coachFormPage)
	mux.HandleFunc("/kayit/ogrenci", app.studentFormPage)
	mux.HandleFunc("/kayit/koc", app.coachFormPage)
	mux.HandleFunc("/api/login", app.loginAPI)
	mux.HandleFunc("/api/logout", app.logoutAPI)
	mux.HandleFunc("/api/me", app.meAPI)
	mux.HandleFunc("/api/options", app.optionsAPI)
	mux.HandleFunc("/api/locations/cities", app.citiesAPI)
	mux.HandleFunc("/api/locations/districts", app.districtsAPI)
	mux.HandleFunc("/api/applications/student", app.studentApplicationAPI)
	mux.HandleFunc("/api/applications/coach", app.coachApplicationAPI)
	mux.HandleFunc("/api/dashboard", app.dashboardAPI)
	mux.HandleFunc("/api/remote/tasks", app.remoteTasksAPI)
	mux.HandleFunc("/api/remote/tasks/update", app.remoteTaskUpdateAPI)
	mux.HandleFunc("/api/meetings", app.meetingsAPI)
	mux.HandleFunc("/api/meetings/", app.meetingDetailAPI)
	mux.HandleFunc("/api/messages", app.messagesAPI)
	mux.HandleFunc("/api/users", app.usersAPI)
	mux.HandleFunc("/api/assignments", app.assignmentsAPI)
	mux.HandleFunc("/api/weeks", app.weeksAPI)
	mux.HandleFunc("/api/weeks/auto-close", app.autoCloseWeeksAPI)
	mux.HandleFunc("/api/weekly-notes", app.weeklyNotesAPI)
	mux.HandleFunc("/api/weekly-notes/", app.weeklyNoteDetailAPI)
	mux.HandleFunc("/api/feedback", app.feedbackAPI)
	mux.HandleFunc("/api/feedback/", app.feedbackDetailAPI)
	mux.HandleFunc("/api/sms/credentials", app.smsCredentialsAPI)
	mux.HandleFunc("/api/sms/bulk", app.smsBulkAPI)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("KARE web sitesi http://localhost:%s adresinde çalışıyor", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func NewStore() *Store {
	now := time.Now()
	weekStart := startOfWeek(now)
	weekEnd := weekStart.AddDate(0, 0, 6)
	return &Store{
		users: map[string]User{
			"05557770042": {ID: "u-admin", Name: "KARE Admin", Role: "admin", Phone: "05557770042", City: "Bursa", Active: true, Password: "kare2027"},
			"05550000001": {ID: "u-coach", Name: "Ayşe Koç", Role: "koc", Phone: "05550000001", City: "Bursa", Active: true, Password: "koc2027"},
			"05550000002": {ID: "u-coordinator", Name: "Bursa Koordinatör", Role: "koordinator", Phone: "05550000002", BirthDate: "1988-05-12", City: "Bursa", Active: true, Password: "vakif2027"},
			"05551234567": {ID: "u-student-1", Name: "Elif Yılmaz", Role: "ogrenci", Phone: "05551234567", BirthDate: "2008-03-21", City: "Bursa", Active: true, Password: "ogrenci2027"},
			"05559876543": {ID: "u-parent-1", Name: "Zeynep Yılmaz", Role: "veli", Phone: "05559876543", City: "Bursa", Active: true, Password: "veli2027"},
		},
		sessions: make(map[string]Session),
		applications: []Application{
			{ID: 1, Type: "student", Status: "ön kayıt", Name: "Elif Yılmaz", Phone: "05551234567", City: "Bursa", CreatedAt: now.Add(-18 * time.Hour)},
			{ID: 2, Type: "coach", Status: "havuzda", Name: "Mehmet Kaya", Phone: "05557654321", City: "İstanbul", CreatedAt: now.Add(-7 * time.Hour)},
		},
		meetings: []Meeting{
			{ID: 3, Student: "Elif Yılmaz", Coach: "Ayşe Koç", Note: "Haftalık çalışma planı yenilendi, deneme analizi yapıldı.", Status: "onay bekliyor", Visible: false, CreatedAt: now.Add(-3 * time.Hour)},
			{ID: 4, Student: "Kerem Demir", Coach: "Ayşe Koç", Note: "Veli bilgilendirme notu hazırlandı.", Status: "onaylandı", Visible: true, CreatedAt: now.Add(-27 * time.Hour)},
		},
		messages: []Message{
			{ID: 5, From: "Veli Paneli", To: "Koordinatör", Body: "Bu haftaki görüş raporu için teşekkürler.", CreatedAt: now.Add(-2 * time.Hour)},
		},
		assignments: []Assignment{
			{ID: 7, StudentPhone: "05551234567", StudentName: "Elif Yılmaz", CoachPhone: "05550000001", CoachName: "Ayşe Koç", CoordinatorPhone: "05550000002", CoordinatorName: "Bursa Koordinatör", CreatedAt: now.Add(-72 * time.Hour)},
		},
		weeklyNotes: []WeeklyNote{
			{ID: 8, StudentPhone: "05551234567", StudentName: "Elif Yılmaz", CoachPhone: "05550000001", CoachName: "Ayşe Koç", WeekNumber: isoWeekNumber(now), InternalNote: "Deneme analizi yapıldı. Matematik problemlerinde süre yönetimi çalışılacak.", ParentNote: "Bu hafta çalışma planı düzenli ilerledi. Matematikte süre yönetimi için ek takip yapılacak.", Mood: "neutral", Performance: 4, HomeworkDone: true, Attendance: true, Status: "approved", Visible: true, CreatedAt: now.Add(-48 * time.Hour), UpdatedAt: now.Add(-24 * time.Hour)},
		},
		noteLogs: []NoteEditLog{
			{ID: 9, NoteID: 8, Actor: "KARE Admin", OldInternalNote: "Matematik tekrar edildi.", OldParentNote: "Hafta iyi geçti.", NewInternalNote: "Deneme analizi yapıldı. Matematik problemlerinde süre yönetimi çalışılacak.", NewParentNote: "Bu hafta çalışma planı düzenli ilerledi. Matematikte süre yönetimi için ek takip yapılacak.", CreatedAt: now.Add(-24 * time.Hour)},
		},
		feedback: []FeedbackThread{
			{ID: 10, StudentPhone: "05551234567", StudentName: "Elif Yılmaz", Subject: "Görüşme saati talebi", Status: "open", Messages: []Message{{ID: 11, From: "Elif Yılmaz", To: "Admin", Body: "Görüşme saatinin cumartesiye alınmasını rica ediyorum.", CreatedAt: now.Add(-6 * time.Hour)}}, CreatedAt: now.Add(-6 * time.Hour)},
		},
		smsLogs: []SMSLog{
			{ID: 12, To: "05551234567", Body: "KARE giriş bilgileriniz hazır.", Kind: "credentials", Status: "demo_kayit", CreatedAt: now.Add(-20 * time.Hour)},
		},
		weeks: []Week{
			{ID: 13, Number: isoWeekNumber(now), StartDate: weekStart.Format("2006-01-02"), EndDate: weekEnd.Format("2006-01-02"), Status: "open", Description: "Haftalık rehberlik görüşmeleri", CreatedAt: now.Add(-24 * time.Hour)},
		},
		logs: []AuditLog{
			{ID: 6, Actor: "Sistem", Action: "başlangıç", Detail: "Demo veriler oluşturuldu", CreatedAt: now.Add(-30 * time.Hour)},
		},
		nextID: 14,
	}
}

func (a *App) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	a.render(w, "index.html", PageData{Title: "KARE Rehber Uygulaması"})
}

func (a *App) loginPage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/login" {
		http.NotFound(w, r)
		return
	}
	if _, ok := a.currentUser(r); ok {
		http.Redirect(w, r, "/panel", http.StatusSeeOther)
		return
	}
	a.render(w, "login.html", PageData{Title: "Giriş Yap | KARE"})
}

func (a *App) panelPage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/panel" {
		http.NotFound(w, r)
		return
	}
	if _, ok := a.currentUser(r); !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	a.render(w, "panel.html", PageData{Title: "Panel | KARE"})
}

func (a *App) studentFormPage(w http.ResponseWriter, r *http.Request) {
	a.render(w, "student_form.html", PageData{Title: "Öğrenci Kayıt Formu | KARE"})
}

func (a *App) coachFormPage(w http.ResponseWriter, r *http.Request) {
	a.render(w, "coach_form.html", PageData{Title: "Rehber ve Koçluk Başvurusu | KARE"})
}

func (a *App) render(w http.ResponseWriter, name string, data PageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := a.templates.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, "sayfa yüklenemedi", http.StatusInternalServerError)
		log.Printf("template %s: %v", name, err)
	}
}

func (a *App) loginAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}

	var req struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Geçersiz istek.")
		return
	}

	phone := normalizePhone(req.Phone)
	user, remoteToken, remoteUser, remoteOK := a.remoteLogin(phone, req.Password)
	if !remoteOK {
		var ok bool
		user, ok = a.store.authenticate(phone, req.Password)
		if !ok {
			writeError(w, http.StatusUnauthorized, "Telefon veya şifre hatalı.")
			return
		}
	}

	token, err := newToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Oturum oluşturulamadı.")
		return
	}

	a.store.createSession(token, Session{Phone: user.Phone, RemoteToken: remoteToken, RemoteUser: remoteUser})
	http.SetCookie(w, &http.Cookie{
		Name:     "kare_session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(12 * time.Hour),
	})

	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "user": user, "remote": remoteOK})
}

func (a *App) logoutAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if cookie, err := r.Cookie("kare_session"); err == nil {
		a.store.deleteSession(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "kare_session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) meAPI(w http.ResponseWriter, r *http.Request) {
	user, ok := a.currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Oturum bulunamadı.")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (a *App) optionsAPI(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"grades": []string{"İlkokul 1", "İlkokul 2", "İlkokul 3", "İlkokul 4", "Ortaokul 5", "Ortaokul 6", "Ortaokul 7", "Ortaokul 8 LGS", "Lise 9", "Lise 10", "Lise 11", "Lise 12 YKS", "Mezun YKS"},
	})
}

func (a *App) citiesAPI(w http.ResponseWriter, r *http.Request) {
	cities, err := a.remoteLocations("/api/tanimla/getir-il-listesi")
	if err != nil || len(cities) == 0 {
		writeJSON(w, http.StatusOK, fallbackCities())
		return
	}
	writeJSON(w, http.StatusOK, cities)
}

func (a *App) districtsAPI(w http.ResponseWriter, r *http.Request) {
	ilID := r.URL.Query().Get("ilId")
	if ilID == "" {
		writeError(w, http.StatusBadRequest, "İl seçimi zorunlu.")
		return
	}
	districts, err := a.remoteLocations("/api/tanimla/getir-ilce-listesi?ilId=" + ilID)
	if err != nil || len(districts) == 0 {
		writeJSON(w, http.StatusOK, fallbackDistricts(ilID))
		return
	}
	writeJSON(w, http.StatusOK, districts)
}

func (a *App) studentApplicationAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	payload, err := readPayload(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Form okunamadı.")
		return
	}
	required := []string{"ad", "soyad", "telefon", "dogumTarih", "sinif", "okulTuru", "sonSeneOkulPuani", "hedef", "gunlukDersCalismaSuresi", "il", "ilce", "kaldigiYer", "veliAd", "veliSoyad", "veliTelefon", "duyumKaynagi"}
	if err := requireFields(payload, required...); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	app := a.store.addApplication("student", payload)
	remoteResult, remoteErr := a.remotePost("/api/kayit/ogrenci-kaydet", studentRemotePayload(payload), "")
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "application": app, "remote": remoteSummary(remoteResult, remoteErr), "message": "Öğrenci ön kaydı alındı."})
}

func (a *App) coachApplicationAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	payload, err := readPayload(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Form okunamadı.")
		return
	}
	required := []string{"ad", "soyad", "telefon", "email", "dogumTarih", "il", "ilce", "acikAdres", "mezunBolum", "aktifCalisiyorMu", "dahaOnceRehberlikYaptiMi", "yasGruplari", "destekAlanlari"}
	if err := requireFields(payload, required...); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	app := a.store.addApplication("coach", payload)
	remoteResult, remoteErr := a.remotePost("/api/kayit/koc-on-basvuru-kaydet", coachRemotePayload(payload), "")
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "application": app, "remote": remoteSummary(remoteResult, remoteErr), "message": "Koç başvurusu alındı."})
}

func (a *App) dashboardAPI(w http.ResponseWriter, r *http.Request) {
	user, ok := a.currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Oturum bulunamadı.")
		return
	}
	result := a.store.dashboard(user)
	if session, ok := a.currentSession(r); ok && session.RemoteToken != "" {
		if tasks, err := a.remoteGet("/api/Koc/bugunki-gorevler", session.RemoteToken); err == nil {
			result["remoteTasks"] = tasks
		}
	}
	writeJSON(w, http.StatusOK, result)
}

func (a *App) remoteTasksAPI(w http.ResponseWriter, r *http.Request) {
	session, ok := a.currentSession(r)
	if !ok || session.RemoteToken == "" {
		writeError(w, http.StatusUnauthorized, "Gerçek KARE oturumu bulunamadı.")
		return
	}
	payload, err := a.remoteGet("/api/Koc/bugunki-gorevler", session.RemoteToken)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Görevler alınamadı.")
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

func (a *App) remoteTaskUpdateAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	session, ok := a.currentSession(r)
	if !ok || session.RemoteToken == "" {
		writeError(w, http.StatusUnauthorized, "Gerçek KARE oturumu bulunamadı.")
		return
	}
	var payload map[string]any
	if err := decodeJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "Görev güncelleme verisi okunamadı.")
		return
	}
	result, err := a.remotePost("/api/Koc/gorev-durumu-guncelle", payload, session.RemoteToken)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Görev güncellenemedi.")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (a *App) meetingsAPI(w http.ResponseWriter, r *http.Request) {
	user, ok := a.currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Oturum bulunamadı.")
		return
	}
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if user.Role != "admin" && user.Role != "koc" && user.Role != "koordinator" {
		writeError(w, http.StatusForbidden, "Bu işlem için yetkiniz yok.")
		return
	}

	var req struct {
		Student string `json:"student"`
		Coach   string `json:"coach"`
		Note    string `json:"note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Geçersiz görüş kaydı.")
		return
	}
	if strings.TrimSpace(req.Student) == "" || strings.TrimSpace(req.Note) == "" {
		writeError(w, http.StatusBadRequest, "Öğrenci ve not alanları zorunlu.")
		return
	}
	if strings.TrimSpace(req.Coach) == "" {
		req.Coach = user.Name
	}

	meeting := a.store.addMeeting(req.Student, req.Coach, req.Note, user.Name)
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "meeting": meeting})
}

func (a *App) meetingDetailAPI(w http.ResponseWriter, r *http.Request) {
	user, ok := a.currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Oturum bulunamadı.")
		return
	}
	if user.Role != "admin" && user.Role != "koordinator" {
		writeError(w, http.StatusForbidden, "Sadece admin veya koordinatör onaylayabilir.")
		return
	}
	if r.Method != http.MethodPatch {
		methodNotAllowed(w)
		return
	}

	idText := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/meetings/"), "/approve")
	idText = strings.Trim(idText, "/")
	id, err := strconv.Atoi(idText)
	if err != nil || !strings.HasSuffix(r.URL.Path, "/approve") {
		writeError(w, http.StatusBadRequest, "Geçersiz görüş kaydı.")
		return
	}

	meeting, ok := a.store.approveMeeting(id, user.Name)
	if !ok {
		writeError(w, http.StatusNotFound, "Görüş kaydı bulunamadı.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "meeting": meeting})
}

func (a *App) messagesAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		From string `json:"from"`
		To   string `json:"to"`
		Body string `json:"body"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Mesaj okunamadı.")
		return
	}
	if strings.TrimSpace(req.From) == "" || strings.TrimSpace(req.To) == "" || strings.TrimSpace(req.Body) == "" {
		writeError(w, http.StatusBadRequest, "Gönderen, alıcı ve mesaj zorunlu.")
		return
	}
	msg := a.store.addMessage(req.From, req.To, req.Body)
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "message": msg})
}

func (a *App) usersAPI(w http.ResponseWriter, r *http.Request) {
	user, ok := a.currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Oturum bulunamadı.")
		return
	}
	if user.Role != "admin" {
		writeError(w, http.StatusForbidden, "Kullanıcı yönetimi sadece admin için açıktır.")
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, a.store.listUsers(r.URL.Query().Get("role"), r.URL.Query().Get("city"), r.URL.Query().Get("q")))
	case http.MethodPost:
		var req struct {
			Name      string `json:"name"`
			Role      string `json:"role"`
			Phone     string `json:"phone"`
			BirthDate string `json:"birthDate"`
			City      string `json:"city"`
			Password  string `json:"password"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "Kullanıcı verisi okunamadı.")
			return
		}
		created, err := a.store.createUser(req.Name, normalizeRole(req.Role), req.Phone, req.BirthDate, req.City, req.Password, user.Name)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "user": created})
	default:
		methodNotAllowed(w)
	}
}

func (a *App) assignmentsAPI(w http.ResponseWriter, r *http.Request) {
	user, ok := a.currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Oturum bulunamadı.")
		return
	}
	if user.Role != "admin" {
		writeError(w, http.StatusForbidden, "Eşleştirme sadece admin için açıktır.")
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusOK, a.store.assignments)
		return
	}
	var req struct {
		StudentPhones    []string `json:"studentPhones"`
		CoachPhone       string   `json:"coachPhone"`
		CoordinatorPhone string   `json:"coordinatorPhone"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Eşleştirme verisi okunamadı.")
		return
	}
	items, err := a.store.assignStudents(req.StudentPhones, req.CoachPhone, req.CoordinatorPhone, user.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "count": len(items), "assignments": items})
}

func (a *App) weeksAPI(w http.ResponseWriter, r *http.Request) {
	user, ok := a.currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Oturum bulunamadı.")
		return
	}
	if user.Role != "admin" && r.Method != http.MethodGet {
		writeError(w, http.StatusForbidden, "Hafta yönetimi sadece admin için açıktır.")
		return
	}
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, a.store.weeks)
		return
	}
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req Week
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Hafta verisi okunamadı.")
		return
	}
	week, err := a.store.addWeek(req.Number, req.StartDate, req.EndDate, req.Description, user.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "week": week})
}

func (a *App) autoCloseWeeksAPI(w http.ResponseWriter, r *http.Request) {
	user, ok := a.currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Oturum bulunamadı.")
		return
	}
	if user.Role != "admin" {
		writeError(w, http.StatusForbidden, "Bu işlem sadece admin için açıktır.")
		return
	}
	closed := a.store.autoCloseOldWeeks(user.Name)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "closed": closed})
}

func (a *App) weeklyNotesAPI(w http.ResponseWriter, r *http.Request) {
	user, ok := a.currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Oturum bulunamadı.")
		return
	}
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, a.store.notesForUser(user))
		return
	}
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if user.Role != "admin" && user.Role != "koc" {
		writeError(w, http.StatusForbidden, "Görüş notu sadece koç veya admin tarafından girilebilir.")
		return
	}
	var req WeeklyNote
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Not verisi okunamadı.")
		return
	}
	note, err := a.store.addWeeklyNote(req, user)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "note": note})
}

func (a *App) weeklyNoteDetailAPI(w http.ResponseWriter, r *http.Request) {
	user, ok := a.currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Oturum bulunamadı.")
		return
	}
	if user.Role != "admin" {
		writeError(w, http.StatusForbidden, "Not onayı ve düzenleme sadece admin için açıktır.")
		return
	}
	id, action, err := idAndAction(r.URL.Path, "/api/weekly-notes/")
	if err != nil {
		writeError(w, http.StatusBadRequest, "Geçersiz not isteği.")
		return
	}
	if r.Method != http.MethodPatch {
		methodNotAllowed(w)
		return
	}
	var req WeeklyNote
	if action != "approve" {
		if err := decodeJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "Not verisi okunamadı.")
			return
		}
	}
	note, err := a.store.updateWeeklyNote(id, action, req, user.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "note": note})
}

func (a *App) feedbackAPI(w http.ResponseWriter, r *http.Request) {
	user, ok := a.currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Oturum bulunamadı.")
		return
	}
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, a.store.feedbackForUser(user))
		return
	}
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		Subject string `json:"subject"`
		Body    string `json:"body"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Geri bildirim okunamadı.")
		return
	}
	thread, err := a.store.addFeedback(user, req.Subject, req.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "thread": thread})
}

func (a *App) feedbackDetailAPI(w http.ResponseWriter, r *http.Request) {
	user, ok := a.currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Oturum bulunamadı.")
		return
	}
	id, action, err := idAndAction(r.URL.Path, "/api/feedback/")
	if err != nil {
		writeError(w, http.StatusBadRequest, "Geçersiz geri bildirim isteği.")
		return
	}
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	if action == "close" {
		if user.Role != "admin" {
			writeError(w, http.StatusForbidden, "Yazışmayı sadece admin kapatabilir.")
			return
		}
		thread, err := a.store.closeFeedback(id, user.Name)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "thread": thread})
		return
	}
	var req struct {
		Body string `json:"body"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Cevap okunamadı.")
		return
	}
	thread, err := a.store.replyFeedback(id, user, req.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "thread": thread})
}

func (a *App) smsCredentialsAPI(w http.ResponseWriter, r *http.Request) {
	user, ok := a.currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Oturum bulunamadı.")
		return
	}
	if user.Role != "admin" {
		writeError(w, http.StatusForbidden, "SMS sadece admin tarafından gönderilebilir.")
		return
	}
	var req struct {
		Phone string `json:"phone"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "SMS verisi okunamadı.")
		return
	}
	logItem, err := a.store.sendCredentialSMS(req.Phone, user.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "sms": logItem})
}

func (a *App) smsBulkAPI(w http.ResponseWriter, r *http.Request) {
	user, ok := a.currentUser(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Oturum bulunamadı.")
		return
	}
	if user.Role != "admin" {
		writeError(w, http.StatusForbidden, "Toplu SMS sadece admin tarafından gönderilebilir.")
		return
	}
	var req struct {
		Phones []string `json:"phones"`
		Body   string   `json:"body"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "SMS verisi okunamadı.")
		return
	}
	items, err := a.store.sendBulkSMS(req.Phones, req.Body, user.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "count": len(items), "sms": items})
}

func (a *App) currentUser(r *http.Request) (User, bool) {
	session, ok := a.currentSession(r)
	if !ok {
		return User{}, false
	}
	return a.store.userByPhone(session.Phone)
}

func (a *App) currentSession(r *http.Request) (Session, bool) {
	cookie, err := r.Cookie("kare_session")
	if err != nil {
		return Session{}, false
	}
	return a.store.session(cookie.Value)
}

func (a *App) remoteLogin(phone, password string) (User, string, map[string]any, bool) {
	response, err := a.remotePost("/api/login/giris", map[string]string{"telefon": phone, "sifre": password}, "")
	if err != nil || !truthy(response["durum"]) {
		return User{}, "", nil, false
	}
	dataText, _ := response["data"].(string)
	var data map[string]any
	if err := json.Unmarshal([]byte(dataText), &data); err != nil {
		return User{}, "", nil, false
	}
	token, _ := data["token"].(string)
	user := User{
		ID:    fmt.Sprint(data["id"]),
		Name:  strings.TrimSpace(fmt.Sprint(data["ad"]) + " " + fmt.Sprint(data["soyad"])),
		Role:  remoteRole(data),
		Phone: phone,
	}
	a.store.upsertUser(user)
	return user, token, data, token != ""
}

func (a *App) remoteLocations(endpoint string) ([]LocationOption, error) {
	response, err := a.remoteGet(endpoint, "")
	if err != nil || !truthy(response["durum"]) {
		return nil, err
	}
	dataText, _ := response["data"].(string)
	var raw []struct {
		ID   int    `json:"ID"`
		Isim string `json:"isim"`
	}
	if err := json.Unmarshal([]byte(dataText), &raw); err != nil {
		return nil, err
	}
	locations := make([]LocationOption, 0, len(raw))
	for _, item := range raw {
		locations = append(locations, LocationOption{ID: item.ID, Name: strings.TrimSpace(item.Isim)})
	}
	return locations, nil
}

func (a *App) remoteGet(endpoint, token string) (map[string]any, error) {
	req, err := http.NewRequest(http.MethodGet, a.remoteURL+endpoint, nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return a.doRemote(req)
}

func (a *App) remotePost(endpoint string, payload any, token string) (map[string]any, error) {
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, a.remoteURL+endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return a.doRemote(req)
}

func (a *App) doRemote(req *http.Request) (map[string]any, error) {
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("remote status: %s", resp.Status)
	}
	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	return payload, nil
}

func (s *Store) authenticate(phone, password string) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.users[phone]
	return user, ok && user.Password == password
}

func (s *Store) createSession(token string, session Session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[token] = session
}

func (s *Store) deleteSession(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, token)
}

func (s *Store) session(token string) (Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[token]
	return session, ok
}

func (s *Store) userByPhone(phone string) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.users[phone]
	return user, ok
}

func (s *Store) upsertUser(user User) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if user.Password == "" {
		if existing, ok := s.users[user.Phone]; ok {
			user.Password = existing.Password
		}
	}
	s.users[user.Phone] = user
}

func (s *Store) addApplication(kind string, payload map[string]string) Application {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.next()
	app := Application{
		ID:        id,
		Type:      kind,
		Status:    "ön kayıt",
		Name:      strings.TrimSpace(first(payload, "ad", "name") + " " + first(payload, "soyad", "surname")),
		Phone:     normalizePhone(first(payload, "telefon", "phone")),
		City:      first(payload, "ilAd", "city", "il"),
		Payload:   payload,
		CreatedAt: time.Now(),
	}
	if kind == "coach" {
		app.Status = "başvuru alındı"
	}
	s.applications = append([]Application{app}, s.applications...)
	s.logs = append([]AuditLog{{ID: s.next(), Actor: "Web form", Action: kind + "_application", Detail: app.Name + " başvurusu alındı", CreatedAt: time.Now()}}, s.logs...)
	return app
}

func (s *Store) addMeeting(student, coach, note, actor string) Meeting {
	s.mu.Lock()
	defer s.mu.Unlock()
	meeting := Meeting{ID: s.next(), Student: student, Coach: coach, Note: note, Status: "onay bekliyor", CreatedAt: time.Now()}
	s.meetings = append([]Meeting{meeting}, s.meetings...)
	s.logs = append([]AuditLog{{ID: s.next(), Actor: actor, Action: "görüş_oluştur", Detail: student + " için görüş notu girildi", CreatedAt: time.Now()}}, s.logs...)
	return meeting
}

func (s *Store) approveMeeting(id int, actor string) (Meeting, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.meetings {
		if s.meetings[i].ID == id {
			s.meetings[i].Status = "onaylandı"
			s.meetings[i].Visible = true
			s.logs = append([]AuditLog{{ID: s.next(), Actor: actor, Action: "görüş_onay", Detail: fmt.Sprintf("%d numaralı görüş veli paneline açıldı", id), CreatedAt: time.Now()}}, s.logs...)
			return s.meetings[i], true
		}
	}
	return Meeting{}, false
}

func (s *Store) addMessage(from, to, body string) Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	msg := Message{ID: s.next(), From: from, To: to, Body: body, CreatedAt: time.Now()}
	s.messages = append([]Message{msg}, s.messages...)
	s.logs = append([]AuditLog{{ID: s.next(), Actor: from, Action: "mesaj_oluştur", Detail: to + " kullanıcısına mesaj gönderildi", CreatedAt: time.Now()}}, s.logs...)
	return msg
}

func (s *Store) listUsers(role, city, q string) []User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	role = normalizeRole(role)
	city = strings.ToLower(strings.TrimSpace(city))
	q = strings.ToLower(strings.TrimSpace(q))
	users := make([]User, 0, len(s.users))
	for _, user := range s.users {
		if role != "" && user.Role != role {
			continue
		}
		if city != "" && !strings.Contains(strings.ToLower(user.City), city) {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(user.Name+" "+user.Phone), q) {
			continue
		}
		users = append(users, user)
	}
	return users
}

func (s *Store) createUser(name, role, phone, birthDate, city, password, actor string) (User, error) {
	name = strings.TrimSpace(name)
	phone = normalizePhone(phone)
	if name == "" || role == "" || phone == "" {
		return User{}, errors.New("Ad, rol ve telefon zorunlu.")
	}
	if role == "koordinator" && birthDate == "" {
		return User{}, errors.New("Koordinatör için doğum tarihi zorunlu.")
	}
	if password == "" {
		password = "kare2027"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	user := User{ID: fmt.Sprintf("u-%d", s.next()), Name: name, Role: role, Phone: phone, BirthDate: birthDate, City: city, Active: true, Password: password}
	s.users[phone] = user
	s.logs = append([]AuditLog{{ID: s.next(), Actor: actor, Action: "kullanıcı_oluştur", Detail: name + " kullanıcısı oluşturuldu", CreatedAt: time.Now()}}, s.logs...)
	return user, nil
}

func (s *Store) assignStudents(studentPhones []string, coachPhone, coordinatorPhone, actor string) ([]Assignment, error) {
	if len(studentPhones) == 0 {
		return nil, errors.New("En az bir öğrenci seçilmeli.")
	}
	coachPhone = normalizePhone(coachPhone)
	coordinatorPhone = normalizePhone(coordinatorPhone)
	s.mu.Lock()
	defer s.mu.Unlock()
	var coach, coord User
	if coachPhone != "" {
		var ok bool
		coach, ok = s.users[coachPhone]
		if !ok || coach.Role != "koc" {
			return nil, errors.New("Geçerli bir koç seçilmeli.")
		}
	}
	if coordinatorPhone != "" {
		var ok bool
		coord, ok = s.users[coordinatorPhone]
		if !ok || coord.Role != "koordinator" {
			return nil, errors.New("Geçerli bir koordinatör seçilmeli.")
		}
	}
	items := make([]Assignment, 0, len(studentPhones))
	for _, phone := range studentPhones {
		phone = normalizePhone(phone)
		student, ok := s.users[phone]
		if !ok || student.Role != "ogrenci" {
			return nil, errors.New("Geçerli öğrenci bulunamadı: " + phone)
		}
		assignment := Assignment{ID: s.next(), StudentPhone: phone, StudentName: student.Name, CoachPhone: coach.Phone, CoachName: coach.Name, CoordinatorPhone: coord.Phone, CoordinatorName: coord.Name, CreatedAt: time.Now()}
		s.assignments = upsertAssignment(s.assignments, assignment)
		items = append(items, assignment)
	}
	s.logs = append([]AuditLog{{ID: s.next(), Actor: actor, Action: "toplu_eşleştirme", Detail: fmt.Sprintf("%d öğrenci eşleştirildi", len(items)), CreatedAt: time.Now()}}, s.logs...)
	return items, nil
}

func (s *Store) addWeek(number int, startDate, endDate, description, actor string) (Week, error) {
	if number <= 0 || startDate == "" || endDate == "" {
		return Week{}, errors.New("Hafta numarası, başlangıç ve bitiş tarihi zorunlu.")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	week := Week{ID: s.next(), Number: number, StartDate: startDate, EndDate: endDate, Status: "open", Description: description, CreatedAt: time.Now()}
	s.weeks = append([]Week{week}, s.weeks...)
	s.logs = append([]AuditLog{{ID: s.next(), Actor: actor, Action: "hafta_oluştur", Detail: fmt.Sprintf("%d. hafta oluşturuldu", number), CreatedAt: time.Now()}}, s.logs...)
	return week, nil
}

func (s *Store) autoCloseOldWeeks(actor string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	today := time.Now()
	closed := 0
	for i := range s.weeks {
		endDate, err := time.Parse("2006-01-02", s.weeks[i].EndDate)
		if err == nil && today.After(endDate.AddDate(0, 0, 1)) && s.weeks[i].Status == "open" {
			s.weeks[i].Status = "closed"
			closed++
		}
	}
	if closed > 0 {
		s.logs = append([]AuditLog{{ID: s.next(), Actor: actor, Action: "hafta_otomatik_kapat", Detail: fmt.Sprintf("%d hafta kapatıldı", closed), CreatedAt: time.Now()}}, s.logs...)
	}
	return closed
}

func (s *Store) addWeeklyNote(req WeeklyNote, actor User) (WeeklyNote, error) {
	if req.StudentPhone == "" || req.WeekNumber <= 0 || strings.TrimSpace(req.InternalNote) == "" {
		return WeeklyNote{}, errors.New("Öğrenci, hafta ve iç not zorunlu.")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	student, ok := s.users[normalizePhone(req.StudentPhone)]
	if !ok || student.Role != "ogrenci" {
		return WeeklyNote{}, errors.New("Geçerli öğrenci bulunamadı.")
	}
	coachName, coachPhone := actor.Name, actor.Phone
	if actor.Role == "admin" && req.CoachPhone != "" {
		if coach, ok := s.users[normalizePhone(req.CoachPhone)]; ok {
			coachName, coachPhone = coach.Name, coach.Phone
		}
	}
	now := time.Now()
	note := WeeklyNote{ID: s.next(), StudentPhone: student.Phone, StudentName: student.Name, CoachPhone: coachPhone, CoachName: coachName, WeekNumber: req.WeekNumber, InternalNote: req.InternalNote, ParentNote: req.ParentNote, Mood: firstNonEmpty(req.Mood, "neutral"), Performance: clamp(req.Performance, 1, 5), HomeworkDone: req.HomeworkDone, Attendance: req.Attendance, Status: "submitted", Visible: false, CreatedAt: now, UpdatedAt: now}
	s.weeklyNotes = append([]WeeklyNote{note}, s.weeklyNotes...)
	s.logs = append([]AuditLog{{ID: s.next(), Actor: actor.Name, Action: "haftalık_not_oluştur", Detail: fmt.Sprintf("%s için %d. hafta notu girildi", student.Name, note.WeekNumber), CreatedAt: now}}, s.logs...)
	return note, nil
}

func (s *Store) updateWeeklyNote(id int, action string, req WeeklyNote, actor string) (WeeklyNote, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.weeklyNotes {
		if s.weeklyNotes[i].ID != id {
			continue
		}
		if action == "approve" {
			s.weeklyNotes[i].Status = "approved"
			s.weeklyNotes[i].Visible = true
			s.weeklyNotes[i].UpdatedAt = time.Now()
			s.logs = append([]AuditLog{{ID: s.next(), Actor: actor, Action: "haftalık_not_onay", Detail: fmt.Sprintf("%d numaralı haftalık not veliye açıldı", id), CreatedAt: time.Now()}}, s.logs...)
			return s.weeklyNotes[i], nil
		}
		oldInternal, oldParent := s.weeklyNotes[i].InternalNote, s.weeklyNotes[i].ParentNote
		if strings.TrimSpace(req.InternalNote) != "" {
			s.weeklyNotes[i].InternalNote = req.InternalNote
		}
		if strings.TrimSpace(req.ParentNote) != "" {
			s.weeklyNotes[i].ParentNote = req.ParentNote
		}
		if req.Performance > 0 {
			s.weeklyNotes[i].Performance = clamp(req.Performance, 1, 5)
		}
		if req.Mood != "" {
			s.weeklyNotes[i].Mood = req.Mood
		}
		s.weeklyNotes[i].UpdatedAt = time.Now()
		s.noteLogs = append([]NoteEditLog{{ID: s.next(), NoteID: id, Actor: actor, OldInternalNote: oldInternal, OldParentNote: oldParent, NewInternalNote: s.weeklyNotes[i].InternalNote, NewParentNote: s.weeklyNotes[i].ParentNote, CreatedAt: time.Now()}}, s.noteLogs...)
		s.logs = append([]AuditLog{{ID: s.next(), Actor: actor, Action: "haftalık_not_düzenle", Detail: fmt.Sprintf("%d numaralı haftalık not düzenlendi", id), CreatedAt: time.Now()}}, s.logs...)
		return s.weeklyNotes[i], nil
	}
	return WeeklyNote{}, errors.New("Not bulunamadı.")
}

func (s *Store) notesForUser(user User) []WeeklyNote {
	s.mu.RLock()
	defer s.mu.RUnlock()
	notes := make([]WeeklyNote, 0, len(s.weeklyNotes))
	for _, note := range s.weeklyNotes {
		switch user.Role {
		case "admin":
			notes = append(notes, note)
		case "koc":
			if note.CoachPhone == user.Phone {
				notes = append(notes, note)
			}
		case "koordinator":
			if s.coordinatorHasStudent(user.Phone, note.StudentPhone) {
				notes = append(notes, note)
			}
		case "veli":
			if note.Visible && s.parentHasStudent(user.Phone, note.StudentPhone) {
				notes = append(notes, note)
			}
		case "ogrenci":
			if note.Visible && note.StudentPhone == user.Phone {
				notes = append(notes, note)
			}
		}
	}
	return notes
}

func (s *Store) addFeedback(user User, subject, body string) (FeedbackThread, error) {
	if strings.TrimSpace(body) == "" {
		return FeedbackThread{}, errors.New("Mesaj zorunlu.")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	msg := Message{ID: s.next(), From: user.Name, To: "Admin", Body: body, CreatedAt: time.Now()}
	thread := FeedbackThread{ID: s.next(), StudentPhone: user.Phone, StudentName: user.Name, Subject: firstNonEmpty(subject, "Geri bildirim"), Status: "open", Messages: []Message{msg}, CreatedAt: time.Now()}
	s.feedback = append([]FeedbackThread{thread}, s.feedback...)
	s.logs = append([]AuditLog{{ID: s.next(), Actor: user.Name, Action: "geri_bildirim", Detail: thread.Subject + " başlıklı yazışma açıldı", CreatedAt: time.Now()}}, s.logs...)
	return thread, nil
}

func (s *Store) feedbackForUser(user User) []FeedbackThread {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if user.Role == "admin" {
		return append([]FeedbackThread(nil), s.feedback...)
	}
	out := make([]FeedbackThread, 0)
	for _, thread := range s.feedback {
		if thread.StudentPhone == user.Phone {
			out = append(out, thread)
		}
	}
	return out
}

func (s *Store) replyFeedback(id int, user User, body string) (FeedbackThread, error) {
	if strings.TrimSpace(body) == "" {
		return FeedbackThread{}, errors.New("Cevap metni zorunlu.")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.feedback {
		if s.feedback[i].ID == id {
			msg := Message{ID: s.next(), From: user.Name, To: "Yazışma", Body: body, CreatedAt: time.Now()}
			s.feedback[i].Messages = append(s.feedback[i].Messages, msg)
			s.logs = append([]AuditLog{{ID: s.next(), Actor: user.Name, Action: "geri_bildirim_cevap", Detail: fmt.Sprintf("%d numaralı yazışmaya cevap yazıldı", id), CreatedAt: time.Now()}}, s.logs...)
			return s.feedback[i], nil
		}
	}
	return FeedbackThread{}, errors.New("Yazışma bulunamadı.")
}

func (s *Store) closeFeedback(id int, actor string) (FeedbackThread, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.feedback {
		if s.feedback[i].ID == id {
			s.feedback[i].Status = "closed"
			s.logs = append([]AuditLog{{ID: s.next(), Actor: actor, Action: "geri_bildirim_kapat", Detail: fmt.Sprintf("%d numaralı yazışma kapatıldı", id), CreatedAt: time.Now()}}, s.logs...)
			return s.feedback[i], nil
		}
	}
	return FeedbackThread{}, errors.New("Yazışma bulunamadı.")
}

func (s *Store) sendCredentialSMS(phone, actor string) (SMSLog, error) {
	phone = normalizePhone(phone)
	s.mu.Lock()
	defer s.mu.Unlock()
	user, ok := s.users[phone]
	if !ok {
		return SMSLog{}, errors.New("Kullanıcı bulunamadı.")
	}
	body := fmt.Sprintf("KARE giriş: https://kare.ulued.org/login Kullanıcı: %s Şifre: %s", user.Phone, firstNonEmpty(user.Password, "tanımlı"))
	item := SMSLog{ID: s.next(), To: user.Phone, Body: body, Kind: "credentials", Status: "demo_kayit", CreatedAt: time.Now()}
	s.smsLogs = append([]SMSLog{item}, s.smsLogs...)
	s.logs = append([]AuditLog{{ID: s.next(), Actor: actor, Action: "sms_giriş_bilgileri", Detail: user.Name + " için giriş bilgileri SMS kuyruğuna alındı", CreatedAt: time.Now()}}, s.logs...)
	return item, nil
}

func (s *Store) sendBulkSMS(phones []string, body, actor string) ([]SMSLog, error) {
	if len(phones) == 0 || strings.TrimSpace(body) == "" {
		return nil, errors.New("Alıcı ve mesaj zorunlu.")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	items := make([]SMSLog, 0, len(phones))
	for _, phone := range phones {
		item := SMSLog{ID: s.next(), To: normalizePhone(phone), Body: body, Kind: "bulk", Status: "demo_kayit", CreatedAt: time.Now()}
		s.smsLogs = append([]SMSLog{item}, s.smsLogs...)
		items = append(items, item)
	}
	s.logs = append([]AuditLog{{ID: s.next(), Actor: actor, Action: "toplu_sms", Detail: fmt.Sprintf("%d kişiye SMS kuyruğu oluşturuldu", len(items)), CreatedAt: time.Now()}}, s.logs...)
	return items, nil
}

func (s *Store) dashboard(user User) map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pendingMeetings := 0
	visibleMeetings := 0
	pendingNotes := 0
	visibleNotes := 0
	for _, meeting := range s.meetings {
		if meeting.Status == "onay bekliyor" {
			pendingMeetings++
		}
		if meeting.Visible {
			visibleMeetings++
		}
	}
	for _, note := range s.weeklyNotes {
		if note.Status != "approved" {
			pendingNotes++
		}
		if note.Visible {
			visibleNotes++
		}
	}
	notes := s.notesForUserUnlocked(user)
	feedback := s.feedbackForUserUnlocked(user)

	result := map[string]any{
		"user":        user,
		"weeklyNotes": notes,
		"feedback":    feedback,
	}

	switch user.Role {
	case "admin":
		result["stats"] = map[string]int{
			"students":        countApplications(s.applications, "student"),
			"coaches":         countApplications(s.applications, "coach"),
			"pendingMeetings": pendingMeetings,
			"visibleMeetings": visibleMeetings,
			"pendingNotes":    pendingNotes,
			"visibleNotes":    visibleNotes,
			"messages":        len(s.messages),
			"feedback":        len(s.feedback),
		}
		result["applications"] = s.applications
		result["meetings"] = s.meetings
		result["messages"] = s.messages
		result["users"] = s.listUsersUnlocked("", "", "")
		result["assignments"] = s.assignments
		result["weeks"] = s.weeks
		result["noteLogs"] = s.noteLogs
		result["smsLogs"] = s.smsLogs
		result["missingCoaches"] = s.missingCoachesUnlocked()
		result["reports"] = s.reportsUnlocked()
		result["logs"] = s.logs

	case "koc":
		// Koç sees their own meetings, weekly notes form, feedback, messages
		coachMeetings := make([]Meeting, 0)
		for _, m := range s.meetings {
			if m.Coach == user.Name {
				coachMeetings = append(coachMeetings, m)
			}
		}
		coachAssignments := make([]Assignment, 0)
		for _, a := range s.assignments {
			if a.CoachPhone == user.Phone {
				coachAssignments = append(coachAssignments, a)
			}
		}
		result["stats"] = map[string]int{
			"students":        len(coachAssignments),
			"pendingMeetings": pendingMeetings,
			"visibleNotes":    visibleNotes,
			"messages":        len(s.messages),
		}
		result["meetings"] = coachMeetings
		result["messages"] = s.messages
		result["assignments"] = coachAssignments

	case "koordinator":
		// Koordinatör sees their assigned students' meetings and notes
		coordMeetings := make([]Meeting, 0)
		coordAssignments := make([]Assignment, 0)
		for _, a := range s.assignments {
			if a.CoordinatorPhone == user.Phone {
				coordAssignments = append(coordAssignments, a)
				for _, m := range s.meetings {
					if m.Student == a.StudentName {
						coordMeetings = append(coordMeetings, m)
					}
				}
			}
		}
		result["stats"] = map[string]int{
			"students":        len(coordAssignments),
			"pendingMeetings": pendingMeetings,
			"visibleNotes":    visibleNotes,
			"messages":        len(s.messages),
		}
		result["meetings"] = coordMeetings
		result["messages"] = s.messages
		result["assignments"] = coordAssignments

	case "veli":
		// Veli sees approved/visible notes, feedback, messages
		visibleMeetingsList := make([]Meeting, 0)
		for _, m := range s.meetings {
			if m.Visible {
				visibleMeetingsList = append(visibleMeetingsList, m)
			}
		}
		result["stats"] = map[string]int{
			"visibleNotes": len(notes),
			"messages":     len(s.messages),
		}
		result["meetings"] = visibleMeetingsList
		result["messages"] = s.messages

	case "ogrenci":
		// Öğrenci sees their own visible notes and feedback
		result["stats"] = map[string]int{
			"visibleNotes": len(notes),
		}
	}

	return result
}

func (s *Store) listUsersUnlocked(role, city, q string) []User {
	role = normalizeRole(role)
	city = strings.ToLower(strings.TrimSpace(city))
	q = strings.ToLower(strings.TrimSpace(q))
	users := make([]User, 0, len(s.users))
	for _, user := range s.users {
		if role != "" && user.Role != role {
			continue
		}
		if city != "" && !strings.Contains(strings.ToLower(user.City), city) {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(user.Name+" "+user.Phone), q) {
			continue
		}
		users = append(users, user)
	}
	return users
}

func (s *Store) notesForUserUnlocked(user User) []WeeklyNote {
	notes := make([]WeeklyNote, 0, len(s.weeklyNotes))
	for _, note := range s.weeklyNotes {
		switch user.Role {
		case "admin":
			notes = append(notes, note)
		case "koc":
			if note.CoachPhone == user.Phone {
				notes = append(notes, note)
			}
		case "koordinator":
			if s.coordinatorHasStudent(user.Phone, note.StudentPhone) {
				notes = append(notes, note)
			}
		case "veli":
			if note.Visible && s.parentHasStudent(user.Phone, note.StudentPhone) {
				notes = append(notes, note)
			}
		case "ogrenci":
			if note.Visible && note.StudentPhone == user.Phone {
				notes = append(notes, note)
			}
		}
	}
	return notes
}

func (s *Store) feedbackForUserUnlocked(user User) []FeedbackThread {
	if user.Role == "admin" {
		return append([]FeedbackThread(nil), s.feedback...)
	}
	out := make([]FeedbackThread, 0)
	for _, thread := range s.feedback {
		if thread.StudentPhone == user.Phone {
			out = append(out, thread)
		}
	}
	return out
}

func (s *Store) coordinatorHasStudent(coordinatorPhone, studentPhone string) bool {
	for _, assignment := range s.assignments {
		if assignment.CoordinatorPhone == coordinatorPhone && assignment.StudentPhone == studentPhone {
			return true
		}
	}
	return false
}

func (s *Store) parentHasStudent(parentPhone, studentPhone string) bool {
	parent, ok := s.users[parentPhone]
	if !ok || parent.Role != "veli" {
		return false
	}
	student, ok := s.users[studentPhone]
	if !ok {
		return false
	}
	// Demo ilişkisi: aynı soyad veya aynı şehirdeki ilk veli hesabı. Gerçek entegrasyonda parent_student tablosu olmalı.
	return lastWord(parent.Name) == lastWord(student.Name) || parent.City == student.City
}

func (s *Store) missingCoachesUnlocked() []map[string]any {
	currentWeek := isoWeekNumber(time.Now())
	out := []map[string]any{}
	for _, assignment := range s.assignments {
		if assignment.CoachPhone == "" {
			continue
		}
		found := false
		for _, note := range s.weeklyNotes {
			if note.CoachPhone == assignment.CoachPhone && note.StudentPhone == assignment.StudentPhone && note.WeekNumber == currentWeek {
				found = true
				break
			}
		}
		if !found && isMondayOrLater() {
			out = append(out, map[string]any{"coachPhone": assignment.CoachPhone, "coachName": assignment.CoachName, "studentPhone": assignment.StudentPhone, "studentName": assignment.StudentName, "weekNumber": currentWeek, "status": "gecikti"})
		}
	}
	return out
}

func (s *Store) reportsUnlocked() map[string]any {
	cities := map[string]int{}
	for _, user := range s.users {
		if user.Role == "ogrenci" {
			cities[firstNonEmpty(user.City, "Belirsiz")]++
		}
	}
	coachNotes := map[string]int{}
	for _, note := range s.weeklyNotes {
		coachNotes[note.CoachName]++
	}
	active := 0
	passive := 0
	for _, user := range s.users {
		if user.Role == "ogrenci" {
			if user.Active {
				active++
			} else {
				passive++
			}
		}
	}
	return map[string]any{"cityDistribution": cities, "coachPerformance": coachNotes, "activeStudents": active, "passiveStudents": passive, "missingMeetings": len(s.missingCoachesUnlocked())}
}

func (s *Store) next() int {
	id := s.nextID
	s.nextID++
	return id
}

func countApplications(apps []Application, kind string) int {
	total := 0
	for _, app := range apps {
		if app.Type == kind {
			total++
		}
	}
	return total
}

func normalizeRole(role string) string {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "coach", "koç", "koc":
		return "koc"
	case "coordinator", "koordinatör", "koordinator":
		return "koordinator"
	case "student", "öğrenci", "ogrenci":
		return "ogrenci"
	case "parent", "veli":
		return "veli"
	case "admin", "super_admin":
		return "admin"
	default:
		return strings.ToLower(strings.TrimSpace(role))
	}
}

func upsertAssignment(items []Assignment, next Assignment) []Assignment {
	for i := range items {
		if items[i].StudentPhone == next.StudentPhone {
			if next.CoachPhone != "" {
				items[i].CoachPhone = next.CoachPhone
				items[i].CoachName = next.CoachName
			}
			if next.CoordinatorPhone != "" {
				items[i].CoordinatorPhone = next.CoordinatorPhone
				items[i].CoordinatorName = next.CoordinatorName
			}
			items[i].CreatedAt = next.CreatedAt
			return items
		}
	}
	return append([]Assignment{next}, items...)
}

func idAndAction(path, prefix string) (int, string, error) {
	rest := strings.Trim(strings.TrimPrefix(path, prefix), "/")
	parts := strings.Split(rest, "/")
	if len(parts) == 0 || parts[0] == "" {
		return 0, "", errors.New("id eksik")
	}
	id, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", err
	}
	action := ""
	if len(parts) > 1 {
		action = parts[1]
	}
	return id, action, nil
}

func startOfWeek(t time.Time) time.Time {
	day := int(t.Weekday())
	if day == 0 {
		day = 7
	}
	start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	return start.AddDate(0, 0, -(day - 1))
}

func isoWeekNumber(t time.Time) int {
	_, week := t.ISOWeek()
	return week
}

func isMondayOrLater() bool {
	return time.Now().Weekday() != time.Sunday
}

func clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func lastWord(value string) string {
	parts := strings.Fields(value)
	if len(parts) == 0 {
		return ""
	}
	return strings.ToLower(parts[len(parts)-1])
}

func readPayload(r *http.Request) (map[string]string, error) {
	var raw map[string]any
	if err := decodeJSON(r, &raw); err != nil {
		return nil, err
	}
	payload := make(map[string]string, len(raw))
	for key, value := range raw {
		switch v := value.(type) {
		case string:
			payload[key] = strings.TrimSpace(v)
		case []any:
			parts := make([]string, 0, len(v))
			for _, item := range v {
				parts = append(parts, strings.TrimSpace(fmt.Sprint(item)))
			}
			payload[key] = strings.Join(parts, ", ")
		default:
			payload[key] = strings.TrimSpace(fmt.Sprint(v))
		}
	}
	for _, key := range []string{"phone", "telefon", "parentPhone", "veliTelefon"} {
		if phone := payload[key]; phone != "" {
			payload[key] = normalizePhone(phone)
		}
	}
	return payload, nil
}

func requireFields(payload map[string]string, fields ...string) error {
	for _, field := range fields {
		if strings.TrimSpace(payload[field]) == "" {
			return errors.New("Zorunlu alan eksik: " + field)
		}
	}
	return nil
}

func studentRemotePayload(p map[string]string) map[string]any {
	return map[string]any{
		"ad": p["ad"], "soyad": p["soyad"], "telefon": normalizePhone(p["telefon"]), "email": nullable(p["email"]),
		"dogumTarih": p["dogumTarih"], "sinif": nullable(p["sinif"]), "sinifDiger": nullable(p["sinifDiger"]),
		"okulTuru": nullable(p["okulTuru"]), "okulTuruDiger": nullable(p["okulTuruDiger"]), "sonSeneOkulPuani": nullable(p["sonSeneOkulPuani"]),
		"hedef": nullable(p["hedef"]), "hedefinizNedir": nullable(p["hedef"]),
		"gunlukDersCalismaSuresi": nullable(p["gunlukDersCalismaSuresi"]), "gunlukOrtalamaDersCalismaSureniz": nullable(p["gunlukDersCalismaSuresi"]),
		"il": p["il"], "ilce": p["ilce"], "kaldigiYer": nullable(p["kaldigiYer"]), "adres": nullable(p["adres"]),
		"veliAd": p["veliAd"], "veliSoyad": p["veliSoyad"], "veliAdSoyad": strings.TrimSpace(p["veliAd"] + " " + p["veliSoyad"]),
		"veliTelefon": normalizePhone(p["veliTelefon"]), "duyumKaynagi": nullable(p["duyumKaynagi"]),
		"buProgramdanKimVasitasiIleHaberdarOldunuz": nullable(p["duyumKaynagi"]), "ekNot": nullable(p["ekNot"]),
		"eklemekIstedikleriniz": nullable(p["ekNot"]), "kvkkOnay": true,
	}
}

func coachRemotePayload(p map[string]string) map[string]any {
	studentCount := any(nil)
	if p["ogrenciSayisi"] != "" {
		if n, err := strconv.Atoi(p["ogrenciSayisi"]); err == nil {
			studentCount = n
		}
	}
	return map[string]any{
		"ad": p["ad"], "soyad": p["soyad"], "telefon": normalizePhone(p["telefon"]), "email": p["email"],
		"dogumTarih": p["dogumTarih"], "il": p["il"], "ilce": p["ilce"], "acikAdres": p["acikAdres"],
		"mezunBolum": p["mezunBolum"], "aktifCalisiyorMu": p["aktifCalisiyorMu"],
		"gonulluCalismalar": nullable(p["gonulluCalismalar"]), "sertifikalar": nullable(p["sertifikalar"]),
		"dahaOnceRehberlikYaptiMi": p["dahaOnceRehberlikYaptiMi"], "ogrenciSayisi": studentCount,
		"yasGruplari": splitCSV(p["yasGruplari"]), "destekAlanlari": splitCSV(p["destekAlanlari"]),
	}
}

func normalizePhone(phone string) string {
	replacer := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", "+90", "0")
	return replacer.Replace(strings.TrimSpace(phone))
}

func remoteBaseURL() string {
	if value := strings.TrimRight(os.Getenv("KARE_API_BASE"), "/"); value != "" {
		return value
	}
	return defaultKareAPI
}

func remoteRole(data map[string]any) string {
	switch {
	case truthy(data["admin"]):
		return "admin"
	case truthy(data["genelKoordinator"]):
		return "genelKoordinator"
	case truthy(data["koordinator"]):
		return "koordinator"
	case truthy(data["koc"]):
		return "koc"
	default:
		return "kullanici"
	}
}

func truthy(value any) bool {
	b, _ := value.(bool)
	return b
}

func nullable(value string) any {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return value
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func first(payload map[string]string, keys ...string) string {
	for _, key := range keys {
		if payload[key] != "" {
			return payload[key]
		}
	}
	return ""
}

func remoteSummary(payload map[string]any, err error) map[string]any {
	if err != nil {
		return map[string]any{"ok": false, "error": err.Error()}
	}
	return map[string]any{"ok": truthy(payload["durum"]), "message": payload["mesaj"]}
}

func fallbackCities() []LocationOption {
	return []LocationOption{{ID: 1, Name: "Adana"}, {ID: 6, Name: "Ankara"}, {ID: 16, Name: "Bursa"}, {ID: 34, Name: "İstanbul"}, {ID: 35, Name: "İzmir"}, {ID: 42, Name: "Konya"}}
}

func fallbackDistricts(ilID string) []LocationOption {
	if ilID == "16" {
		return []LocationOption{{ID: 923, Name: "Bursa Genel"}, {ID: 185, Name: "Gemlik"}, {ID: 186, Name: "İnegöl"}, {ID: 197, Name: "Nilüfer"}, {ID: 198, Name: "Osmangazi"}, {ID: 199, Name: "Yıldırım"}}
	}
	return []LocationOption{{ID: 0, Name: "Merkez"}}
}

func newToken() (string, error) {
	var b [24]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(body, dst)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"ok": false, "error": message})
}

func methodNotAllowed(w http.ResponseWriter) {
	writeError(w, http.StatusMethodNotAllowed, "Bu endpoint bu HTTP metodunu desteklemiyor.")
}
