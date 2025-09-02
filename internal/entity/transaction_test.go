package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateTransaction(t *testing.T) {

	client1, _ := NewClient("John Doe", "j@j.com")
	account1	:= NewAccount(client1)
	client2, _ := NewClient("Anne Doe", "anne@anne.com")
	account2 := NewAccount(client2)

	account1.Credit(1000)	
	account2.Credit(1000)

	transcation,err := NewTransaction(account1, account2, 100)
	assert.Nil(t, err)
	assert.NotNil(t, transcation)
	assert.Equal(t, 1100.0, account2.Balance)
	assert.Equal(t, 900.0, account1.Balance)

}

func TestCreateTransactionWithInsufficientFunds(t *testing.T) {
	client1, _ := NewClient("John Doe", "j@j.com")
	account1 := NewAccount(client1)
	client2, _ := NewClient("Anne Doe", "anne@anne.com")
	account2 := NewAccount(client2)

	account1.Credit(1000)
	account2.Credit(1000)

	transaction,err := NewTransaction(account1, account2, 1100)
	assert.NotNil(t, err)	
	assert.Error(t, err, "insufficient funds in the source account")
	assert.Nil(t, transaction)
	assert.Equal(t, 1000.0, account2.Balance)
	assert.Equal(t, 1000.0, account1.Balance)
}