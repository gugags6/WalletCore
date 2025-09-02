package database

import (
	"database/sql"
	"testing"

	"github.com.br/devfullcycle/fc-ms-wallet/internal/entity"
	"github.com/stretchr/testify/suite"
	_ "github.com/mattn/go-sqlite3" // Import sqlite3 driver for testing
)

type ClientDBTestSuite struct {
	suite.Suite
	db       *sql.DB
	clientDB *ClientDB
}

func (suite *ClientDBTestSuite) SetupTest() {
	// Initialize the database connection and ClientDB instance
	db, err := sql.Open("sqlite3", ":memory:") // Use an in-memory database for testing
	suite.Nil(err)
	suite.db = db

	// Create the clients table for testing
	db.Exec("CREATE TABLE clients (id TEXT PRIMARY KEY, name TEXT, email TEXT, created_at DATETIME)")
	suite.clientDB = NewClientDB(db)
	
}

func (suite *ClientDBTestSuite) TearDownTest() {
	// Close the database connection
	defer suite.db.Close()
	suite.db.Exec("DROP TABLE clients")
}

func TestClientDBTestSuite(t *testing.T) {
	suite.Run(t, new(ClientDBTestSuite))
}

func (suite *ClientDBTestSuite) TestGetClient() {
	client, _ := entity.NewClient("John Doe", "j@j")
	suite.clientDB.Save(client)

	clientDB, err:= suite.clientDB.Get(client.ID)
	suite.Nil(err)
	suite.Equal(client.ID, clientDB.ID)
	suite.Equal(client.Name, clientDB.Name)
	suite.Equal(client.Email, clientDB.Email)

}

func (suite *ClientDBTestSuite) TestSaveClient() {	
	client := &entity.Client{
		ID:        "123",
		Name:      "Jane Doe",
		Email:     "j@j",
	}
	err:= suite.clientDB.Save(client)
	suite.Nil(err)

}