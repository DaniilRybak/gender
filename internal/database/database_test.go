package database

import (
	"path/filepath"
	"testing"
	"time"
)

// newTestDB создаёт временную БД для тестов.
func newTestDB(t *testing.T) *DB {
	t.Helper()
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test.db")

	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("NewDB error: %v", err)
	}
	return db
}

func TestNewDBCreatesAdmin(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()

	user, err := db.GetUser("admin", "admin")
	if err != nil {
		t.Fatalf("admin user missing: %v", err)
	}
	if user.Username != "admin" {
		t.Fatalf("unexpected username: %s", user.Username)
	}
}

func TestChangePassword(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()

	user, err := db.GetUser("admin", "admin")
	if err != nil {
		t.Fatalf("get admin failed: %v", err)
	}

	if err := db.ChangePassword(user.UserID, "admin", "newpass"); err != nil {
		t.Fatalf("change password failed: %v", err)
	}

	if _, err := db.GetUser("admin", "admin"); err == nil {
		t.Fatalf("old password should fail")
	}
	if _, err := db.GetUser("admin", "newpass"); err != nil {
		t.Fatalf("new password should work: %v", err)
	}
}

func TestSessionLifecycle(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()

	user, err := db.GetUser("admin", "admin")
	if err != nil {
		t.Fatalf("get admin failed: %v", err)
	}

	sid, err := db.CreateSession(user.UserID)
	if err != nil {
		t.Fatalf("create session failed: %v", err)
	}

	if err := db.EndSession(sid); err != nil {
		t.Fatalf("end session failed: %v", err)
	}
}

func TestClassificationsAndStats(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()

	user, err := db.GetUser("admin", "admin")
	if err != nil {
		t.Fatalf("get admin failed: %v", err)
	}
	sid, err := db.CreateSession(user.UserID)
	if err != nil {
		t.Fatalf("create session failed: %v", err)
	}

	if err := db.InsertClassification(sid, "male", 0.9); err != nil {
		t.Fatalf("insert classification failed: %v", err)
	}
	if err := db.InsertClassification(sid, "female", 0.8); err != nil {
		t.Fatalf("insert classification failed: %v", err)
	}

	gender := "male"
	minProb := 0.5
	results, err := db.GetClassifications(&gender, nil, nil, &minProb, nil)
	if err != nil {
		t.Fatalf("get classifications failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 male result, got %d", len(results))
	}

	stats, err := db.GetSessionStats(sid)
	if err != nil {
		t.Fatalf("get session stats failed: %v", err)
	}
	if stats["male"] != 1 || stats["female"] != 1 {
		t.Fatalf("unexpected stats: %#v", stats)
	}
}

func TestGetClassificationsDateFilter(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()

	user, err := db.GetUser("admin", "admin")
	if err != nil {
		t.Fatalf("get admin failed: %v", err)
	}
	sid, err := db.CreateSession(user.UserID)
	if err != nil {
		t.Fatalf("create session failed: %v", err)
	}

	if err := db.InsertClassification(sid, "male", 0.7); err != nil {
		t.Fatalf("insert classification failed: %v", err)
	}

	start := time.Now().UTC().Add(-time.Hour)
	end := time.Now().UTC().Add(time.Hour)
	results, err := db.GetClassifications(nil, &start, &end, nil, nil)
	if err != nil {
		t.Fatalf("get classifications failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
}

// Тест ошибок аутентификации
func TestGetUser_Errors(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()

	// Несуществующий пользователь
	_, err := db.GetUser("nonexistent", "password")
	if err == nil {
		t.Fatal("expected error for non-existent user")
	}

	// Неверный пароль
	_, err = db.GetUser("admin", "wrongpassword")
	if err == nil {
		t.Fatal("expected error for wrong password")
	}
}

// Тест ошибок смены пароля
func TestChangePassword_Errors(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()

	user, err := db.GetUser("admin", "admin")
	if err != nil {
		t.Fatalf("get admin failed: %v", err)
	}

	// Неверный старый пароль
	err = db.ChangePassword(user.UserID, "wrongold", "newpass")
	if err == nil {
		t.Fatal("expected error for wrong old password")
	}

	// Несуществующий пользователь
	err = db.ChangePassword(99999, "admin", "newpass")
	if err == nil {
		t.Fatal("expected error for non-existent user")
	}
}

// Тест фильтрации классификаций по вероятности
func TestGetClassifications_ProbabilityFilter(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()

	user, _ := db.GetUser("admin", "admin")
	sid, _ := db.CreateSession(user.UserID)

	// Добавляем классификации с разной вероятностью
	db.InsertClassification(sid, "male", 0.5)
	db.InsertClassification(sid, "female", 0.7)
	db.InsertClassification(sid, "male", 0.9)

	// Фильтр: вероятность >= 0.6 и <= 0.8
	minProb := 0.6
	maxProb := 0.8
	results, err := db.GetClassifications(nil, nil, nil, &minProb, &maxProb)
	if err != nil {
		t.Fatalf("get classifications failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result (0.7), got %d", len(results))
	}
	if results[0].Probability != 0.7 {
		t.Fatalf("expected probability 0.7, got %f", results[0].Probability)
	}
}

// Тест комбинированных фильтров
func TestGetClassifications_CombinedFilters(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()

	user, _ := db.GetUser("admin", "admin")
	sid, _ := db.CreateSession(user.UserID)

	// Добавляем классификации
	db.InsertClassification(sid, "male", 0.6)
	db.InsertClassification(sid, "female", 0.8)
	db.InsertClassification(sid, "male", 0.9)

	// Фильтр: пол=male И вероятность >= 0.7
	gender := "male"
	minProb := 0.7
	results, err := db.GetClassifications(&gender, nil, nil, &minProb, nil)
	if err != nil {
		t.Fatalf("get classifications failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 male result with prob>=0.7, got %d", len(results))
	}
	if results[0].Gender != "male" || results[0].Probability < 0.7 {
		t.Fatalf("unexpected result: %+v", results[0])
	}
}

// Тест пустых результатов
func TestGetClassifications_EmptyResults(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()

	user, _ := db.GetUser("admin", "admin")
	_, _ = db.CreateSession(user.UserID)

	// Ничего не добавляем
	results, err := db.GetClassifications(nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("get classifications failed: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("expected 0 results, got %d", len(results))
	}
}

// Тест статистики пустой сессии
func TestGetSessionStats_EmptySession(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()

	user, _ := db.GetUser("admin", "admin")
	sid, _ := db.CreateSession(user.UserID)

	stats, err := db.GetSessionStats(sid)
	if err != nil {
		t.Fatalf("get session stats failed: %v", err)
	}
	if len(stats) != 0 {
		t.Fatalf("expected empty stats, got %#v", stats)
	}
}

// Тест закрытия БД
func TestClose(t *testing.T) {
	db := newTestDB(t)

	err := db.Close()
	if err != nil {
		t.Fatalf("close failed: %v", err)
	}

	// После закрытия операции должны падать
	_, err = db.GetUser("admin", "admin")
	if err == nil {
		t.Fatal("expected error after close")
	}
}

// Тест несуществующей сессии
func TestEndSession_NonExistent(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()

	// Завершение несуществующей сессии не должно вызывать ошибку
	err := db.EndSession(99999)
	if err != nil {
		t.Fatalf("end non-existent session failed: %v", err)
	}
}

// Тест добавления классификации с невалидными данными
func TestInsertClassification_InvalidData(t *testing.T) {
	db := newTestDB(t)
	defer db.Close()

	user, _ := db.GetUser("admin", "admin")
	sid, _ := db.CreateSession(user.UserID)

	// Невалидный пол (должен быть только male/female)
	err := db.InsertClassification(sid, "invalid", 0.5)
	if err == nil {
		t.Fatal("expected error for invalid gender")
	}

	// Вероятность за пределами [0, 1]
	err = db.InsertClassification(sid, "male", 1.5)
	if err == nil {
		t.Fatal("expected error for probability > 1")
	}

	err = db.InsertClassification(sid, "male", -0.1)
	if err == nil {
		t.Fatal("expected error for probability < 0")
	}
}
