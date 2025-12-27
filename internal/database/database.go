package database

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// User представляет пользователя системы
type User struct {
	UserID   int
	Username string
	Role     string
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

// AuditLog фиксирует события безопасности
type AuditLog struct {
	AuditID   int
	UserID    *int
	Event     string
	Meta      string
	CreatedAt time.Time
}

// DB структура для работы с базой данных SQLite
type DB struct {
	conn   *sql.DB
	dbPath string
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

	db := &DB{conn: conn, dbPath: dbPath}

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
		PasswordHash TEXT NOT NULL,
		Role TEXT NOT NULL DEFAULT 'admin'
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

	CREATE TABLE IF NOT EXISTS AuditLogs (
		AuditID INTEGER PRIMARY KEY AUTOINCREMENT,
		UserID INTEGER,
		Event TEXT NOT NULL,
		Meta TEXT,
		CreatedAt DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (UserID) REFERENCES Users(UserID) ON DELETE SET NULL
	);

	CREATE INDEX IF NOT EXISTS idx_audit_user ON AuditLogs(UserID);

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

	if _, err := d.conn.Exec(schema); err != nil {
		return err
	}

	return d.ensureRoleColumn()
}

// initDefaultUser создаёт пользователя admin если его нет
func (d *DB) initDefaultUser() error {
	var count int
	err := d.conn.QueryRow("SELECT COUNT(*) FROM Users WHERE Username = ?", "admin").Scan(&count)
	if err != nil {
		return fmt.Errorf("ошибка проверки пользователя: %w", err)
	}

	if count == 0 {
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
	var role string

	err := d.conn.QueryRow(
		"SELECT UserID, PasswordHash, Role FROM Users WHERE Username = ?",
		username,
	).Scan(&userID, &storedHash, &role)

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
		Role:     role,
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

// LogAudit пишет событие в таблицу аудита
func (d *DB) LogAudit(userID *int, event, meta string) error {
	_, err := d.conn.Exec(
		"INSERT INTO AuditLogs (UserID, Event, Meta, CreatedAt) VALUES (?, ?, ?, CURRENT_TIMESTAMP)",
		userID,
		event,
		meta,
	)
	return err
}

// ListAudit возвращает последние N записей аудита
func (d *DB) ListAudit(limit int) ([]AuditLog, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := d.conn.Query(
		"SELECT AuditID, UserID, Event, Meta, CreatedAt FROM AuditLogs ORDER BY CreatedAt DESC LIMIT ?",
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []AuditLog
	for rows.Next() {
		var l AuditLog
		var uid sql.NullInt64
		if err := rows.Scan(&l.AuditID, &uid, &l.Event, &l.Meta, &l.CreatedAt); err != nil {
			return nil, err
		}
		if uid.Valid {
			id := int(uid.Int64)
			l.UserID = &id
		}
		logs = append(logs, l)
	}
	return logs, rows.Err()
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

// Backup creates a timestamped copy of the database file into destDir and verifies it can be opened.
func (d *DB) Backup(destDir string) (string, error) {
	if destDir == "" {
		return "", fmt.Errorf("empty backup dir")
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", fmt.Errorf("mkdir backup: %w", err)
	}

	stamp := time.Now().Format("20060102-150405")
	backupPath := filepath.Join(destDir, fmt.Sprintf("poultry-%s.db", stamp))

	if err := copyFile(d.dbPath, backupPath); err != nil {
		return "", fmt.Errorf("copy backup: %w", err)
	}

	if err := d.verifyBackup(backupPath); err != nil {
		return "", fmt.Errorf("verify backup: %w", err)
	}

	return backupPath, nil
}

func (d *DB) verifyBackup(path string) error {
	conn, err := sql.Open("sqlite3", path)
	if err != nil {
		return err
	}
	defer conn.Close()
	return conn.Ping()
}

func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return err
	}

	return dstFile.Sync()
}

// ensureRoleColumn гарантирует наличие столбца Role в Users для существующих БД.
func (d *DB) ensureRoleColumn() error {
	rows, err := d.conn.Query("PRAGMA table_info(Users)")
	if err != nil {
		return err
	}
	defer rows.Close()

	roleExists := false
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		if name == "Role" {
			roleExists = true
			break
		}
	}

	if roleExists {
		return nil
	}

	if _, err := d.conn.Exec("ALTER TABLE Users ADD COLUMN Role TEXT NOT NULL DEFAULT 'admin'"); err != nil {
		return fmt.Errorf("add role column: %w", err)
	}
	return nil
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
