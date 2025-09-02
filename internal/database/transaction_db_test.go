package database

import (
	"database/sql"
	"testing"

	"github.com.br/devfullcycle/fc-ms-wallet/internal/entity"
	"github.com/stretchr/testify/suite"
)

type TransactionDBTestSuite struct {
	suite.Suite
	db            *sql.DB
	client        *entity.Client
	client2       *entity.Client
	accountFrom   *entity.Account
	accountTo     *entity.Account
	TransactionDB *TransactionDB
}

func (s *TransactionDBTestSuite) SetupTest() {
	// Initialize the database connection and TransactionDB instance
	db, err := sql.Open("sqlite3", ":memory:") // Use an in-memory database for testing
	s.Nil(err)
	s.db = db

	// Create the clients and accounts tables for testing
	db.Exec("CREATE TABLE clients (id TEXT PRIMARY KEY, name TEXT, email TEXT, created_at DATETIME)")
	db.Exec("CREATE TABLE accounts (id TEXT PRIMARY KEY, client_id TEXT, balance REAL, created_at DATETIME, FOREIGN KEY(client_id) REFERENCES clients(id))")
	db.Exec("CREATE TABLE transactions (id TEXT PRIMARY KEY, account_id_from TEXT, account_id_to TEXT, amount REAL, created_at DATETIME, FOREIGN KEY(account_id_from) REFERENCES accounts(id), FOREIGN KEY(account_id_to) REFERENCES accounts(id))")

	client,err := entity.NewClient("John Doe", "j@j")
	s.Nil(err)
	s.client = client

	client2,err := entity.NewClient("Jane Doe", "jane@jane")
	s.Nil(err)	
	s.client2 = client2

	// Create clients and accounts for testing


	accountFrom := entity.NewAccount(s.client)
	accountFrom.Balance = 1000
	s.accountFrom = accountFrom

	accountTo := entity.NewAccount(s.client2)
	accountTo.Balance = 500	
	s.accountTo = accountTo
	s.TransactionDB = NewTransactionDB(db)

}

func (s *TransactionDBTestSuite) TearDownTest() {
	// Close the database connection
	defer s.db.Close()
	s.db.Exec("DROP TABLE transactions")
	s.db.Exec("DROP TABLE accounts")
	s.db.Exec("DROP TABLE clients")
}

func TestTransactionDBTestSuite(t *testing.T) {
	suite.Run(t, new(TransactionDBTestSuite))
}

func (s *TransactionDBTestSuite) TestCreate() {
	transaction, err := entity.NewTransaction(s.accountFrom, s.accountTo, 100)
	s.Nil(err)
	err = s.TransactionDB.Create(transaction)
	s.Nil(err)
	
}