package db

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestTransferTx(t *testing.T) {
	store := NewStore(testDB)

	account1 := createAccountForTest(t)
	account2 := createAccountForTest(t)

	thread := 5
	amountThread := int64(10)

	errChan := make(chan error)
	transferTxChan := make(chan TransferTxResult)

	for i := 0; i < thread; i++ {
		go func() {
			params := TransferTxParams{
				FromAccountID: account1.ID,
				ToAccountID:   account2.ID,
				Amount:        amountThread,
			}
			transfertx, err := store.TransferTx(context.Background(), params)

			errChan <- err
			transferTxChan <- transfertx
		}()
	}

	existmap := make(map[int]bool)
	for i := 0; i < thread; i++ {
		err := <-errChan
		require.NoError(t, err)

		transfertx := <-transferTxChan
		require.NotEmpty(t, transfertx)

		transfer := transfertx.Transfer
		require.NotEmpty(t, transfer)
		require.NotZero(t, transfer.ID)
		require.NotZero(t, transfer.CreatedAt)
		require.Equal(t, account1.ID, transfer.FromAccountID)
		require.Equal(t, account2.ID, transfer.ToAccountID)
		require.Equal(t, amountThread, transfer.Amount)

		_, err = store.GetTransfer(context.Background(), transfer.ID)
		require.NoError(t, err)

		//From Entry
		fromEntry := transfertx.FromEntry
		require.NotEmpty(t, fromEntry)
		require.Equal(t, account1.ID, fromEntry.AccountID)
		require.Equal(t, -amountThread, fromEntry.Amount)
		require.NotZero(t, fromEntry.ID)
		require.NotZero(t, fromEntry.CreatedAt)

		_, err = store.GetEntry(context.Background(), fromEntry.ID)
		require.NoError(t, err)

		//To Entry
		toEntry := transfertx.ToEntry
		require.NotEmpty(t, toEntry)
		require.Equal(t, account2.ID, toEntry.AccountID)
		require.Equal(t, amountThread, toEntry.Amount)
		require.NotZero(t, toEntry.ID)
		require.NotZero(t, toEntry.CreatedAt)

		_, err = store.GetEntry(context.Background(), toEntry.ID)
		require.NoError(t, err)

		//Account
		fromAccount := transfertx.FromAccount
		require.NotEmpty(t, fromAccount)
		require.Equal(t, account1.ID, fromAccount.ID)

		toAccount := transfertx.ToAccount
		require.NotEmpty(t, toAccount)
		require.Equal(t, account2.ID, toAccount.ID)

		//Balance
		diff1 := account1.Balance - fromAccount.Balance
		diff2 := toAccount.Balance - account2.Balance
		require.Equal(t, diff1, diff2)
		require.True(t, diff1 > 0)
		require.True(t, diff1%amountThread == 0)

		k := int(diff1 / amountThread)
		require.True(t, k >= 1 && k <= thread)
		require.NotContains(t, existmap, k)
		existmap[k] = true
	}

	attAccount1, err := testQueries.GetAccount(context.Background(), account1.ID)
	require.NoError(t, err)
	attAccount2, err := testQueries.GetAccount(context.Background(), account2.ID)
	require.NoError(t, err)

	require.Equal(t, account1.Balance-int64(thread)*int64(amountThread), attAccount1.Balance)
	require.Equal(t, account2.Balance+int64(thread)*int64(amountThread), attAccount2.Balance)
}

func TestTransferDeadlock(t *testing.T) {
	store := NewStore(testDB)

	account1 := createAccountForTest(t)
	account2 := createAccountForTest(t)

	txs := 10
	amount := int64(10)
	errs := make(chan error)

	for i := 0; i < txs; i++ {
		var fromAccountID int64
		var toAccountID int64

		if i%2 == 1 {
			fromAccountID = account2.ID
			toAccountID = account1.ID
		} else {
			fromAccountID = account1.ID
			toAccountID = account2.ID
		}
		go func() {
			params := TransferTxParams{
				FromAccountID: fromAccountID,
				ToAccountID:   toAccountID,
				Amount:        amount,
			}
			_, err := store.TransferTx(context.Background(), params)

			errs <- err
		}()
	}

	for i := 0; i < txs; i++ {
		err := <-errs
		require.NoError(t, err)
	}

	attAccount1, err := testQueries.GetAccount(context.Background(), account1.ID)
	require.NoError(t, err)
	attAccount2, err := testQueries.GetAccount(context.Background(), account2.ID)
	require.NoError(t, err)

	require.Equal(t, account1.Balance, attAccount1.Balance)
	require.Equal(t, account2.Balance, attAccount2.Balance)
}
