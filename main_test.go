package main

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/stretchr/testify/assert"
)

func setupDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", "demo.db")
	assert.NoError(t, err)
	return db
}
func Test_SelectClient_WhenOk(t *testing.T) {
	// настройте подключение к БД
	db := setupDB(t)
	defer db.Close()

	clientID := 1

	// напиши тест здесь
	client, err := selectClient(db, clientID)
	assert.NoError(t, err)

	assert.Equal(t, clientID, client.ID)
	assert.NotEmpty(t, client.FIO)
	assert.NotEmpty(t, client.Login)
	assert.NotEmpty(t, client.Birthday)
	assert.NotEmpty(t, client.Email)
}

func Test_SelectClient_WhenNoClient(t *testing.T) {
	// настройте подключение к БД
	db := setupDB(t)
	defer db.Close()

	clientID := -1

	// напиши тест здесь
	client, err := selectClient(db, clientID)
	assert.Error(t, err)
	assert.Equal(t, sql.ErrNoRows, err)

	assert.Empty(t, client.ID)
	assert.Empty(t, client.FIO)
	assert.Empty(t, client.Login)
	assert.Empty(t, client.Birthday)
	assert.Empty(t, client.Email)
}

func Test_InsertClient_ThenSelectAndCheck(t *testing.T) {
	// настройте подключение к БД
	db := setupDB(t)
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	// напиши тест здесь
	id, err := insertClient(db, cl)
	assert.NoError(t, err)
	assert.Greater(t, id, 0)

	cl.ID = id
	retrievedClient, err := selectClient(db, id)
	assert.NoError(t, err)

	assert.Equal(t, cl.ID, retrievedClient.ID)
	assert.Equal(t, cl.FIO, retrievedClient.FIO)
	assert.Equal(t, cl.Login, retrievedClient.Login)
	assert.Equal(t, cl.Birthday, retrievedClient.Birthday)
	assert.Equal(t, cl.Email, retrievedClient.Email)
}

func Test_InsertClient_DeleteClient_ThenCheck(t *testing.T) {
	// настройте подключение к БД
	db := setupDB(t)
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	// напиши тест здесь
	id, err := insertClient(db, cl)
	assert.NoError(t, err)
	assert.Greater(t, id, 0)

	retrievedClient, err := selectClient(db, id)
	assert.NoError(t, err)
	assert.Equal(t, id, retrievedClient.ID)

	err = deleteClient(db, id)
	assert.NoError(t, err)

	_, err = selectClient(db, id)
	assert.Error(t, err)
	assert.Equal(t, sql.ErrNoRows, err)
}
