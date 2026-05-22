package main


import (
  "bytes"
  "database/sql"
  "encoding/json"
  "net/http"
  "net/http/httptest"
  "strings"
  "testing"
  "time"

  "github.com/DATA-DOG/go-sqlmock"
  "github.com/go-chi/chi/v5"
)

func TestCreateFruit_InvalidJSON(t *testing.T) {
  db, _, _ := sqlmock.New() 
  repo := NewFruitRepository(db)
  handler := NewFruitHandler(repo)

 
  req := httptest.NewRequest(http.MethodPost, "/fruits", strings.NewReader("invalid json"))
  rec := httptest.NewRecorder()
  handler.CreateFruit(rec, req)

  if rec.Code != http.StatusBadRequest {
    t.Errorf("Очікувався статус %d, отримано %d", http.StatusBadRequest, rec.Code)
  }
}

func TestCreateFruit_InvalidValidation(t *testing.T) {
  db, _, _ := sqlmock.New()
  defer db.Close()
  repo := NewFruitRepository(db)
  handler := NewFruitHandler(repo)

  fruit := Fruit{
    Name:       "",
    Brand:      "АТБ",
    PricePerKg: -10.0,
    StockKg:    100,
  }

  body, _ := json.Marshal(fruit)
  req := httptest.NewRequest(http.MethodPost, "/fruits", bytes.NewReader(body))
  rec := httptest.NewRecorder()
  handler.CreateFruit(rec, req)

  if rec.Code != http.StatusBadRequest {
    t.Errorf("Очікувався статус %d, отримано %d", http.StatusBadRequest, rec.Code)
  }
}

func TestGetFruitByID_Success(t *testing.T) {
  db, mock, err := sqlmock.New()
  if err != nil {
    t.Fatalf("помилка sqlmock: %s", err)
  }
  defer db.Close()

  repo := NewFruitRepository(db)
  handler := NewFruitHandler(repo)

  r := chi.NewRouter()
  r.Get("/fruits/{id}", handler.GetFruitByID)

  now := time.Now()
  rows := sqlmock.NewRows([]string{"id", "name", "brand", "price_per_kg", "stock_kg", "created_at"}).
    AddRow(1, "Яблуко", "АТБ", 60.0, 50.0, now)

  mock.ExpectQuery("SELECT (.+) FROM fruits WHERE id = \\$1").
    WithArgs(1).
    WillReturnRows(rows)

  req := httptest.NewRequest(http.MethodGet, "/fruits/1", nil)
  rec := httptest.NewRecorder()
  r.ServeHTTP(rec, req)

  if rec.Code != http.StatusOK {
    t.Fatalf("Очікувався статус %d, отримано %d", http.StatusOK, rec.Code)
  }
}

func TestGetFruitByID_NotFound(t *testing.T) {
  db, mock, _ := sqlmock.New()
  defer db.Close()

  repo := NewFruitRepository(db)
  handler := NewFruitHandler(repo)

  r := chi.NewRouter()
  r.Get("/fruits/{id}", handler.GetFruitByID)

  mock.ExpectQuery("SELECT (.+) FROM fruits WHERE id = \\$1").
    WithArgs(99).
    WillReturnError(sql.ErrNoRows)

  req := httptest.NewRequest(http.MethodGet, "/fruits/99", nil)
  rec := httptest.NewRecorder()
  r.ServeHTTP(rec, req)

  if rec.Code != http.StatusNotFound {
    t.Fatalf("Очікувався статус %d, отримано %d", http.StatusNotFound, rec.Code)
  }
}

