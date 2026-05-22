package main

import (
  "encoding/json"
  "net/http"
  "strconv"

  "github.com/go-chi/chi/v5"
)

type FruitHandler struct {
  repo *FruitRepository
}

func NewFruitHandler(repo *FruitRepository) *FruitHandler {
  return &FruitHandler{repo: repo}
}

func (h *FruitHandler) CreateFruit(w http.ResponseWriter, r *http.Request) {
  var fruit Fruit
  if err := json.NewDecoder(r.Body).Decode(&fruit); err != nil {
    http.Error(w, "Некоректний JSON", http.StatusBadRequest)
    return
  }

  if fruit.Name == "" || fruit.Brand == "" || fruit.PricePerKg <= 0 || fruit.StockKg < 0 {
    http.Error(w, "Валідація не пройдена: перевірте поля", http.StatusBadRequest)
    return
  }

  id, err := h.repo.Create(r.Context(), fruit)
  if err != nil {
    http.Error(w, "Помилка БД", http.StatusInternalServerError)
    return
  }

  fruit.ID = id
  w.Header().Set("Content-Type", "application/json")
  w.WriteHeader(http.StatusCreated)
  json.NewEncoder(w).Encode(fruit)
}

func (h *FruitHandler) GetAllFruits(w http.ResponseWriter, r *http.Request) {
  fruits, err := h.repo.GetAll(r.Context())
  if err != nil {
    http.Error(w, "Помилка БД", http.StatusInternalServerError)
    return
  }
  w.Header().Set("Content-Type", "application/json")
  json.NewEncoder(w).Encode(fruits)
}

func (h *FruitHandler) GetFruitByID(w http.ResponseWriter, r *http.Request) {
  id, err := strconv.Atoi(chi.URLParam(r, "id"))
  if err != nil {
    http.Error(w, "Некоректний ID", http.StatusBadRequest)
    return
  }

  fruit, err := h.repo.GetByID(r.Context(), id)
  if err != nil {
    http.Error(w, "Фрукт не знайдено", http.StatusNotFound)
    return
  }
  w.Header().Set("Content-Type", "application/json")
  json.NewEncoder(w).Encode(fruit)
}

func (h *FruitHandler) UpdateFruit(w http.ResponseWriter, r *http.Request) {
  id, err := strconv.Atoi(chi.URLParam(r, "id"))
  if err != nil {
    http.Error(w, "Некоректний ID", http.StatusBadRequest)
    return
  }

  var fruit Fruit
  if err := json.NewDecoder(r.Body).Decode(&fruit); err != nil {
    http.Error(w, "Некоректний JSON", http.StatusBadRequest)
    return
  }

  if fruit.Name == "" || fruit.Brand == "" || fruit.PricePerKg <= 0 || fruit.StockKg < 0 {
    http.Error(w, "Валідація не пройдена", http.StatusBadRequest)
    return
  }

  if err := h.repo.Update(r.Context(), id, fruit); err != nil {
    http.Error(w, "Помилка оновлення", http.StatusInternalServerError)
    return
  }
  w.WriteHeader(http.StatusOK)
}

func (h *FruitHandler) UpdateFruitPrice(w http.ResponseWriter, r *http.Request) {
  id, _ := strconv.Atoi(chi.URLParam(r, "id"))
  var req struct {
    PricePerKg float64 `json:"price_per_kg"`
  }
  if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.PricePerKg <= 0 {
    http.Error(w, "Некоректна ціна", http.StatusBadRequest)
    return
  }
  h.repo.UpdatePrice(r.Context(), id, req.PricePerKg)
  w.WriteHeader(http.StatusOK)
}

func (h *FruitHandler) UpdateFruitStock(w http.ResponseWriter, r *http.Request) {
  id, _ := strconv.Atoi(chi.URLParam(r, "id"))
  var req struct {
    StockKg float64 `json:"stock_kg"`
  }
  if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.StockKg < 0 {
    http.Error(w, "Некоректний залишок", http.StatusBadRequest)
    return
  }
  h.repo.UpdateStock(r.Context(), id, req.StockKg)
  w.WriteHeader(http.StatusOK)
}

func (h *FruitHandler) DeleteFruit(w http.ResponseWriter, r *http.Request) {
  id, _ := strconv.Atoi(chi.URLParam(r, "id"))
  h.repo.Delete(r.Context(), id)
  w.WriteHeader(http.StatusOK)
}
