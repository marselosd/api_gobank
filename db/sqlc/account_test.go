package db

import (
	"GoBank/db/util"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func createAccountForTest(t *testing.T) Account {
	arg := CreateAccountParams{
		Owner:    util.RandomOwner(),
		Balance:  util.RandomBalance(),
		Currency: util.RandomCurrency(),
	}

	account, err := testQueries.CreateAccount(context.Background(), arg)

	require.NoError(t, err)
	require.NotEmpty(t, account)

	require.Equal(t, arg.Owner, account.Owner)
	require.Equal(t, arg.Balance, account.Balance)
	require.Equal(t, arg.Currency, account.Currency)

	require.NotZero(t, account.ID)
	require.NotZero(t, account.CreatedAt)

	return account
}

func TestCreateAccount(t *testing.T) {
	createAccountForTest(t)
}

func TestGetAccount(t *testing.T) {
	// Create Account
	account := createAccountForTest(t)

	// Get
	accountGet, err := testQueries.GetAccount(context.Background(), account.ID)

	require.NoError(t, err)
	require.NotEmpty(t, accountGet)

	require.Equal(t, account.ID, accountGet.ID)
	require.Equal(t, account.Owner, accountGet.Owner)
	require.Equal(t, account.Balance, accountGet.Balance)
	require.Equal(t, account.Currency, accountGet.Currency)
	require.WithinDuration(t, account.CreatedAt, accountGet.CreatedAt, time.Second)
}

func TestListAccounts(t *testing.T) {
	for i := 0; i < 10; i++ {
		createAccountForTest(t)
	}

	arg := ListAccountsParams{
		Limit:  5,
		Offset: 5,
	}

	accounts, err := testQueries.ListAccounts(context.Background(), arg)
	require.NoError(t, err)
	require.Len(t, accounts, 5)

	for _, account := range accounts {
		require.NotEmpty(t, account)
	}
}

func TestUpdateAccount(t *testing.T) {
	// Create Account
	account := createAccountForTest(t)

	argUpdate := UpdateAccountParams{
		ID:      account.ID,
		Balance: util.RandomBalance(),
	}

	accountUpdate, err := testQueries.UpdateAccount(context.Background(), argUpdate)

	require.NoError(t, err)
	require.NotEmpty(t, accountUpdate)

	require.Equal(t, account.ID, accountUpdate.ID)
	require.Equal(t, account.Owner, accountUpdate.Owner)
	require.Equal(t, argUpdate.Balance, accountUpdate.Balance)
	require.Equal(t, account.Currency, accountUpdate.Currency)
	require.WithinDuration(t, account.CreatedAt, accountUpdate.CreatedAt, time.Second)
}

func TestDeleteAccount(t *testing.T) {
	// Create Account
	account := createAccountForTest(t)

	err := testQueries.DeleteAccount(context.Background(), account.ID)
	require.NoError(t, err)

	testdelete, err := testQueries.GetAccount(context.Background(), account.ID)
	require.Error(t, err)
	require.Empty(t, testdelete)
}
