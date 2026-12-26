package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrNotFound           = errors.New("account not found")
	ErrEmailExists        = errors.New("email already exists")
	ErrWeakPassword       = errors.New("password must be at least 8 characters")
	ErrInvalidCredentials = errors.New("invalid email or password")
)

type Store struct {
	db *sql.DB
}

func NewSQLiteStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}

	store := &Store{db: db}
	if err := store.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func (store *Store) Close() error {
	return store.db.Close()
}

func (store *Store) migrate(ctx context.Context) error {
	_, err := store.db.ExecContext(ctx, `
			CREATE TABLE IF NOT EXISTS accounts (
					id TEXT PRIMARY KEY,
					email TEXT NOT NULL UNIQUE COLLATE NOCASE,
					password_hash BLOB NOT NULL,
					role TEXT NOT NULL,
					resident_id TEXT NOT NULL DEFAULT '',
					created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
			)	
	`)
	return err
}

func (store *Store) CreateAccount(
	ctx context.Context,
	email string,
	password string,
	role Role,
	residentID string,
) (Account, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(password) < 8 {
		return Account{}, ErrWeakPassword
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return Account{}, err
	}

	account := Account{
		ID:           "acct_" + randomHex(8),
		Email:        email,
		PasswordHash: hash,
		Role:         role,
		ResidentID:   residentID,
	}

	_, err = store.db.ExecContext(ctx, `
			INSERT INTO accounts (id, email, password_hash, role, resident_id)
			VALUES (?, ?, ?, ?, ?)
	`, account.ID, account.Email, account.PasswordHash, string(account.Role), account.ResidentID)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return Account{}, ErrEmailExists
		}
		return Account{}, err
	}
	return account, nil
}

func (store *Store) GetByEmail(ctx context.Context, email string) (Account, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	var account Account
	var role string
	err := store.db.QueryRowContext(ctx, `
			SELECT id, email, password_hash, role, resident_id
			FROM accounts
			WHERE email = ?
	`, email).Scan(
		&account.ID,
		&account.Email,
		&account.PasswordHash,
		&role,
		&account.ResidentID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, ErrNotFound
	}
	if err != nil {
		return Account{}, err
	}
	account.Role = Role(role)
	return account, nil
}

func (store *Store) GetByID(ctx context.Context, id string) (Account, error) {
	var account Account
	var role string
	err := store.db.QueryRowContext(ctx, `
			SELECT id, email, password_hash, role, resident_id
			FROM accounts
			WHERE id = ?
	`, id).Scan(
		&account.ID,
		&account.Email,
		&account.PasswordHash,
		&role,
		&account.ResidentID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, ErrNotFound
	}
	if err != nil {
		return Account{}, err
	}
	account.Role = Role(role)
	return account, nil
}

func (store *Store) Authenticate(ctx context.Context, email, password string) (Account, error) {
	account, err := store.GetByEmail(ctx, email)
	if err != nil {
		return Account{}, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword(account.PasswordHash, []byte(password)); err != nil {
		return Account{}, ErrInvalidCredentials
	}
	return account, nil
}

func (store *Store) ListAccounts(ctx context.Context) ([]Account, error) {
	rows, err := store.db.QueryContext(ctx, `
			SELECT id, email, role, resident_id
			FROM accounts
			ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []Account
	for rows.Next() {
		var account Account
		var role string
		if err := rows.Scan(&account.ID, &account.Email, &role, &account.ResidentID); err != nil {
			return nil, err
		}
		account.Role = Role(role)
		accounts = append(accounts, account)
	}
	return accounts, rows.Err()
}

func (store *Store) BootstrapAdmin(ctx context.Context, email, password string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return nil
	}
	if len(password) < 8 {
		return ErrWeakPassword
	}

	var count int
	if err := store.db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM accounts WHERE role = ?
	`, string(RoleAdmin)).Scan(&count); err != nil {
		return fmt.Errorf("count admins: %w", err)
	}
	if count > 0 {
		return nil
	}

	_, err := store.CreateAccount(ctx, email, password, RoleAdmin, "")
	return err
}
