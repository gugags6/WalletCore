package database

import (
	"database/sql"
	"testing"

	"github.com.br/devfullcycle/fc-ms-wallet/internal/entity"
	"github.com/stretchr/testify/suite"
)

type AccountDBTestSuite struct {
	suite.Suite
	db 	 *sql.DB
	accountDB *AccountDB
	client *entity.Client
}

func (s *AccountDBTestSuite) SetupTest() {
	// Initialize the database connection and AccountDB instance
	db, err := sql.Open("sqlite3", ":memory:") // Use an in-memory database for testing
	s.Nil(err)
	s.db = db

	// Create the accounts and clients tables for testing
	db.Exec("CREATE TABLE clients (id TEXT PRIMARY KEY, name TEXT, email TEXT, created_at DATETIME)")
	db.Exec("CREATE TABLE accounts (id TEXT PRIMARY KEY, client_id TEXT, balance REAL, created_at DATETIME, FOREIGN KEY(client_id) REFERENCES clients(id))")
	s.accountDB = NewAccountDB(db)

	// Create a client for testing
	s.client, _ = entity.NewClient("John Doe", "j@j")
	
}

func (s *AccountDBTestSuite) TearDownTest() {
	// Close the database connection
	defer s.db.Close()
	s.db.Exec("DROP TABLE accounts")
	s.db.Exec("DROP TABLE clients")
}

func TestAccountDBTestSuite(t *testing.T) {
	suite.Run(t, new(AccountDBTestSuite))
}

func (s *AccountDBTestSuite) TestSave() {
	account:= entity.NewAccount(s.client)
	err := s.accountDB.Save(account)
	s.Nil(err)
}

func (s *AccountDBTestSuite) TestFindByID() {
	s.db.Exec("INSERT INTO clients (id, name, email, created_at) VALUES (?, ?, ?, ?)", s.client.ID, s.client.Name, s.client.Email, s.client.CreatedAt)
	account := entity.NewAccount(s.client)
	err := s.accountDB.Save(account)
	s.Nil(err)
	accountDB, err := s.accountDB.FindByID(account.ID)
	s.Nil(err)
	s.Equal(account.ID, accountDB.ID)
	s.Equal(account.Client.ID, accountDB.Client.ID)
	s.Equal(account.Balance, accountDB.Balance)
	s.Equal(account.Client.ID, accountDB.Client.ID)
	s.Equal(s.client.Name, accountDB.Client.Name)
	s.Equal(s.client.Email, accountDB.Client.Email)
}