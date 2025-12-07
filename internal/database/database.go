package database

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// User представляет пользователя системы
type User struct {
	UserID   int
	Username string
}

// Session представляет сессию работы приложения
type Session struct {
	SessionID int
	UserID    int
	StartTime time.Time
	EndTime   *time.Time
}

// Classification представляет результат классификации
type Classification struct {
	ClassificationID int
	SessionID        int
	Gender           string
	Probability      float64
	Timestamp        time.Time
}

// DB структура для работы с базой данных SQLite
type DB struct {
	conn *sql.DB
}

// NewDB создаёт новую базу данных или подключается к существующей
func NewDB(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("ошибка открытия БД: %w", err)
	}

	// Проверяем соединение
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("ошибка проверки соединения с БД: %w", err)
	}

	db := &DB{conn: conn}

	// Инициализируем схему БД
	if err := db.initSchema(); err != nil {
		return nil, fmt.Errorf("ошибка инициализации схемы БД: %w", err)
	}

	// Инициализируем пользователя admin (если его нет)
	if err := db.initDefaultUser(); err != nil {
		log.Printf("Ошибка инициализации пользователя по умолчанию: %v", err)
	}

	return db, nil
}

// initSchema инициализирует схему базы данных
func (d *DB) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS Users (
		UserID INTEGER PRIMARY KEY AUTOINCREMENT,
		Username TEXT NOT NULL UNIQUE,
		PasswordHash TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS Sessions (
		SessionID INTEGER PRIMARY KEY AUTOINCREMENT,
		UserID INTEGER NOT NULL,
		StartTime DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		EndTime DATETIME,
		FOREIGN KEY (UserID) REFERENCES Users(UserID) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS Images (
		ImageID INTEGER PRIMARY KEY AUTOINCREMENT,
		Path TEXT NOT NULL,
		UploadDate DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS Classifications (
		ClassificationID INTEGER PRIMARY KEY AUTOINCREMENT,
		SessionID INTEGER NOT NULL,
		ImageID INTEGER,
		Gender TEXT NOT NULL CHECK (Gender IN ('male', 'female')),
		Probability REAL NOT NULL CHECK (Probability BETWEEN 0.0 AND 1.0),
		Timestamp DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (SessionID) REFERENCES Sessions(SessionID) ON DELETE CASCADE,
		FOREIGN KEY (ImageID) REFERENCES Images(ImageID) ON DELETE SET NULL
	);

	CREATE INDEX IF NOT EXISTS idx_session_id ON Classifications(SessionID);
	CREATE INDEX IF NOT EXISTS idx_timestamp ON Classifications(Timestamp);
	CREATE INDEX IF NOT EXISTS idx_gender ON Classifications(Gender);

	CREATE TRIGGER IF NOT EXISTS UpdateSessionEndTime
	AFTER INSERT ON Classifications
	FOR EACH ROW
	BEGIN
		UPDATE Sessions
		SET EndTime = CURRENT_TIMESTAMP
		WHERE SessionID = NEW.SessionID AND EndTime IS NULL;
	END;
	`

	_, err := d.conn.Exec(schema)
	return err
}

// initDefaultUser создаёт пользователя admin если его нет
func (d *DB) initDefaultUser() error {
	// Проверяем, есть ли пользователь admin
	var count int
	err := d.conn.QueryRow("SELECT COUNT(*) FROM Users WHERE Username = ?", "admin").Scan(&count)
	if err != nil {
		return fmt.Errorf("ошибка проверки пользователя: %w", err)
	}

	if count == 0 {
		// Создаём пользователя admin с паролем admin
		passwordHash := hashPassword("admin")
		_, err := d.conn.Exec(
			"INSERT INTO Users (Username, PasswordHash) VALUES (?, ?)",
			"admin",
			passwordHash,
		)
		if err != nil {
			return fmt.Errorf("ошибка создания пользователя: %w", err)
		}
		log.Println("Создан пользователь admin по умолчанию")
	}

	return nil
}

// GetUser получает пользователя по username и паролю
func (d *DB) GetUser(username, password string) (*User, error) {
	var userID int
	var storedHash string

	err := d.conn.QueryRow(
		"SELECT UserID, PasswordHash FROM Users WHERE Username = ?",
		username,
	).Scan(&userID, &storedHash)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("пользователь не найден")
	}
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса к БД: %w", err)
	}

	if !verifyPassword(password, storedHash) {
		return nil, fmt.Errorf("неверный пароль")
	}

	return &User{
		UserID:   userID,
		Username: username,
	}, nil
}

// ChangePassword изменяет пароль пользователя
func (d *DB) ChangePassword(userID int, oldPassword, newPassword string) error {
	var storedHash string
	err := d.conn.QueryRow("SELECT PasswordHash FROM Users WHERE UserID = ?", userID).Scan(&storedHash)
	if err != nil {
		return fmt.Errorf("ошибка получения пользователя: %w", err)
	}

	if !verifyPassword(oldPassword, storedHash) {
		return fmt.Errorf("старый пароль неверен")
	}

	newHash := hashPassword(newPassword)
	_, err = d.conn.Exec("UPDATE Users SET PasswordHash = ? WHERE UserID = ?", newHash, userID)
	return err
}

// CreateSession создаёт новую сессию
func (d *DB) CreateSession(userID int) (int, error) {
	result, err := d.conn.Exec(
		"INSERT INTO Sessions (UserID, StartTime) VALUES (?, CURRENT_TIMESTAMP)",
		userID,
	)
	if err != nil {
		return 0, fmt.Errorf("ошибка создания сессии: %w", err)
	}

	id, err := result.LastInsertId()
	return int(id), err
}

// EndSession завершает сессию
func (d *DB) EndSession(sessionID int) error {
	_, err := d.conn.Exec(
		"UPDATE Sessions SET EndTime = CURRENT_TIMESTAMP WHERE SessionID = ?",
		sessionID,
	)
	return err
}

// InsertClassification вставляет результат классификации
func (d *DB) InsertClassification(sessionID int, gender string, probability float64) error {
	_, err := d.conn.Exec(
		"INSERT INTO Classifications (SessionID, Gender, Probability, Timestamp) VALUES (?, ?, ?, CURRENT_TIMESTAMP)",
		sessionID,
		gender,
		probability,
	)
	return err
}

// GetClassifications получает классификации по фильтрам
func (d *DB) GetClassifications(gender *string, startDate, endDate *time.Time, minProb, maxProb *float64) ([]Classification, error) {
	query := "SELECT ClassificationID, SessionID, Gender, Probability, Timestamp FROM Classifications WHERE 1=1"
	var args []interface{}

	if gender != nil {
		query += " AND Gender = ?"
		args = append(args, *gender)
	}
	if startDate != nil {
		query += " AND Timestamp >= ?"
		args = append(args, startDate)
	}
	if endDate != nil {
		query += " AND Timestamp <= ?"
		args = append(args, endDate)
	}
	if minProb != nil {
		query += " AND Probability >= ?"
		args = append(args, *minProb)
	}
	if maxProb != nil {
		query += " AND Probability <= ?"
		args = append(args, *maxProb)
	}

	query += " ORDER BY Timestamp DESC"

	rows, err := d.conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса: %w", err)
	}
	defer rows.Close()

	var classifications []Classification
	for rows.Next() {
		var c Classification
		if err := rows.Scan(&c.ClassificationID, &c.SessionID, &c.Gender, &c.Probability, &c.Timestamp); err != nil {
			return nil, fmt.Errorf("ошибка сканирования: %w", err)
		}
		classifications = append(classifications, c)
	}

	return classifications, rows.Err()
}

// GetSessionStats получает статистику по сессии
func (d *DB) GetSessionStats(sessionID int) (map[string]int, error) {
	rows, err := d.conn.Query(
		"SELECT Gender, COUNT(*) FROM Classifications WHERE SessionID = ? GROUP BY Gender",
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса статистики: %w", err)
	}
	defer rows.Close()

	stats := make(map[string]int)
	for rows.Next() {
		var gender string
		var count int
		if err := rows.Scan(&gender, &count); err != nil {
			return nil, fmt.Errorf("ошибка сканирования: %w", err)
		}
		stats[gender] = count
	}

	return stats, rows.Err()
}

// Close закрывает соединение с БД
func (d *DB) Close() error {
	return d.conn.Close()
}

// hashPassword хеширует пароль
func hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return fmt.Sprintf("%x", hash)
}

// verifyPassword проверяет пароль
func verifyPassword(password, hash string) bool {
	return hashPassword(password) == hash
}
