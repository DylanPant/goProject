package tools

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
	logrus "github.com/sirupsen/logrus"
)

type SQLiteDB struct {
	db *sql.DB
}

// Creates a connection to a SQLite DB and preps it
func NewSQLiteDatabase(dbPath string) (DataBaseInterface, error) {
	dbDir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return nil, err
	}

	// Open DB file
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	// Verify connection
	if err = db.Ping(); err != nil {
		return nil, err
	}

	log.Printf("Connected to database at %s", dbPath)
	sqliteDB := &SQLiteDB{db: db}

	// Set up schema
	if err = sqliteDB.SetupDatabase(); err != nil {
		return nil, err
	}

	return sqliteDB, nil
}

func (d *SQLiteDB) SetupDatabase() error {
	ctx := context.Background()
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer tx.Rollback() // Roll back if anything happens

	createLoginTable := `
	CREATE TABLE IF NOT EXISTS LoginDetails (
		Username TEXT PRIMARY KEY,
		AuthToken TEXT
		);`
	if _, err := tx.ExecContext(ctx, createLoginTable); err != nil {
		return fmt.Errorf("failed to create LoginDetails table: %w", err)
	}

	// Creates CoinDetails table
	createCoinTable := `
	CREATE TABLE IF NOT EXISTS CoinDetails (
		Username TEXT PRIMARY KEY,
		Coins INTEGER
		);`
	if _, err := tx.ExecContext(ctx, createCoinTable); err != nil {
		return fmt.Errorf("failed to create CoinDetails table: %w", err)
	}

	// Seeds data
	seedData := []string{
		`INSERT OR IGNORE INTO LoginDetails (Username, AuthToken) VALUES ('dylan', '123ABC');`,
		`INSERT OR IGNORE INTO LoginDetails (Username, AuthToken) VALUES ('behailu', '456DEF');`,
		`INSERT OR IGNORE INTO LoginDetails (Username, AuthToken) VALUES ('eman', '789GHI');`,
		`INSERT OR IGNORE INTO CoinDetails (Username, Coins) VALUES ('dylan', 100);`,
		`INSERT OR IGNORE INTO CoinDetails (Username, Coins) VALUES ('behailu', 200);`,
		`INSERT OR IGNORE INTO CoinDetails (Username, Coins) VALUES ('eman', 300);`,
	}

	for i, stmt := range seedData {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("failed to seed data (statement %d): %w", i, err)
		}
	}

	// If everything succeeds, commit to database
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit setup transaction: %w", err)

	}
	logrus.Info("database schema and seed data checked/applied.")
	return nil
}

// Retrieves data from the DB
func (d *SQLiteDB) GetUserLoginDetails(username string) *LoginDetails {
	query := `SELECT AuthToken, Username FROM LoginDetails WHERE Username = ?;`

	var details LoginDetails // results from d.db.QueryRow stored here
	err := d.db.QueryRow(query, username).Scan(&details.AuthToken, &details.Username)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil // No user found
		}

		logrus.Error(err)
		return nil
	}
	return &details
}

// Retrieves data from the real DB
func (d *SQLiteDB) GetUserCoins(username string) *CoinDetails {
	query := `SELECT Coins, Username FROM CoinDetails WHERE Username = ?;`

	var details CoinDetails
	err := d.db.QueryRow(query, username).Scan(&details.Coins, &details.Username)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		logrus.Error(err)
		return nil
	}

	return &details
}
