package db

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func createTransferForTest(t *testing.T) Transfer {
	var account1 = createAccountForTest(t)
	var account2 = createAccountForTest(t)

	arg := CreateTransferParams{
		FromAccountID: account1.ID,
		ToAccountID:   account2.ID,
		Amount:        account1.Balance,
	}

	transfer, err := testQueries.CreateTransfer(context.Background(), arg)

	require.NoError(t, err)
	require.NotEmpty(t, transfer)

	require.Equal(t, arg.FromAccountID, transfer.FromAccountID)
	require.Equal(t, arg.ToAccountID, transfer.ToAccountID)
	require.Equal(t, arg.Amount, transfer.Amount)

	require.NotZero(t, transfer.ID)
	require.NotZero(t, transfer.CreatedAt)

	return transfer
}

func TestCreateTransfer(t *testing.T) {
	createTransferForTest(t)
}

func TestGetTransfer(t *testing.T) {
	transfer := createTransferForTest(t)

	transferGet, err := testQueries.GetTransfer(context.Background(), transfer.ID)

	require.NoError(t, err)
	require.NotEmpty(t, transferGet)
}

func TestListTransfer(t *testing.T) {
	for i := 0; i < 10; i++ {
		createTransferForTest(t)
	}

	arg := ListTransfersParams{
		Limit:  5,
		Offset: 5,
	}

	transfers, err := testQueries.ListTransfers(context.Background(), arg)
	require.NoError(t, err)
	require.Len(t, transfers, 5)

	for _, transfer := range transfers {
		require.NotEmpty(t, transfer)
	}
}

func TestUpdateTransfer(t *testing.T) {
	transfer := createTransferForTest(t)

	argUpdate := UpdateTransferParams{
		ID:     transfer.ID,
		Amount: transfer.Amount,
	}

	transferUpdate, err := testQueries.UpdateTransfer(context.Background(), argUpdate)

	require.NoError(t, err)
	require.NotEmpty(t, transferUpdate)

	require.Equal(t, transfer.ID, transferUpdate.ID)
	require.Equal(t, transfer.Amount, transferUpdate.Amount)
	require.Equal(t, transfer.ToAccountID, transferUpdate.ToAccountID)
	require.Equal(t, transfer.FromAccountID, transferUpdate.FromAccountID)
	require.WithinDuration(t, transfer.CreatedAt, transferUpdate.CreatedAt, time.Second)
}

func TestDeleteTransfer(t *testing.T) {
	transfer := createTransferForTest(t)

	err := testQueries.DeleteTransfer(context.Background(), transfer.ID)
	require.NoError(t, err)

	testDelete, err := testQueries.GetAccount(context.Background(), transfer.ID)
	require.Error(t, err)
	require.Empty(t, testDelete)
}
