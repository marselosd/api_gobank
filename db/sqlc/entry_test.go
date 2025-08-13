package db

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func createEntryForTest(t *testing.T) Entry {
	var account = createAccountForTest(t)

	arg := CreateEntryParams{
		AccountID: account.ID,
		Amount:    100,
	}

	entry, err := testQueries.CreateEntry(context.Background(), arg)

	require.NoError(t, err)
	require.NotEmpty(t, entry)

	require.Equal(t, arg.Amount, entry.Amount)
	require.Equal(t, arg.AccountID, entry.AccountID)

	require.NotZero(t, entry.ID)
	require.NotZero(t, entry.CreatedAt)

	return entry
}

func TestCreateEntry(t *testing.T) {
	createEntryForTest(t)
}

func TestGetEntry(t *testing.T) {
	entry := createEntryForTest(t)

	entryGet, err := testQueries.GetEntry(context.Background(), entry.ID)

	require.NoError(t, err)
	require.NotEmpty(t, entryGet)
}

func TestListEntry(t *testing.T) {
	for i := 0; i < 10; i++ {
		createEntryForTest(t)
	}

	arg := ListEntriesParams{
		Limit:  5,
		Offset: 5,
	}

	entries, err := testQueries.ListEntries(context.Background(), arg)
	require.NoError(t, err)
	require.Len(t, entries, 5)

	for _, entry := range entries {
		require.NotEmpty(t, entry)
	}
}

func TestUpdateEntry(t *testing.T) {
	entry := createEntryForTest(t)

	argUpdate := UpdateEntryParams{
		ID:     entry.ID,
		Amount: entry.Amount,
	}

	entryUpdate, err := testQueries.UpdateEntry(context.Background(), argUpdate)

	require.NoError(t, err)
	require.NotEmpty(t, entryUpdate)

	require.Equal(t, entry.ID, entryUpdate.ID)
	require.Equal(t, entry.Amount, entryUpdate.Amount)
	require.Equal(t, entry.AccountID, entryUpdate.AccountID)
	require.WithinDuration(t, entry.CreatedAt, entry.CreatedAt, time.Second)
}

func TestDeleteEntry(t *testing.T) {
	entry := createEntryForTest(t)

	err := testQueries.DeleteEntry(context.Background(), entry.ID)
	require.NoError(t, err)

	testDelete, err := testQueries.GetEntry(context.Background(), entry.ID)
	require.Error(t, err)
	require.Empty(t, testDelete)
}
