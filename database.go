package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// open data base :
func opendb() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "vault.db")

	if err != nil {
		return nil, err
	}

	// verify if the db is connected
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	fmt.Println("DATA BASE connected  ! ")
	return db, nil
}

// create tables :

func createtab(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS accounts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL,
		passwordaccount TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS passwords (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		account_id INTEGER NOT NULL,
		service TEXT NOT NULL,
		password BLOB NOT NULL,
		salt BLOB NOT NULL,

		FOREIGN KEY (account_id)
			REFERENCES accounts(id)
			ON DELETE CASCADE
	);
	`

	_, err := db.Exec(query)
	return err
}

// create account :

func createaccount(db *sql.DB, username string, password string) error {

	query := `
		INSERT INTO accounts (username,passwordaccount)
		VALUES(?,?)`

	_, err := db.Exec(query, username, password)
	return err
}

// check if the user exist :

func checklogin(db *sql.DB, username string, passwordaccount string) (error, *account) {

	var acc account
	err := db.QueryRow(
		`SELECT id ,username,passwordaccount 
	     FROM accounts 
	     WHERE username = ? AND passwordaccount = ?`,

		username,
		passwordaccount).Scan(&acc.id, &acc.username, &acc.passwordaccount)

	if err != nil {
		fmt.Println(" error : ", err)
		return err, nil
	}

	return err, &acc
}

// insert service and password :

func addpassword(db *sql.DB, acc account, password []byte, service string, salt []byte) error {
	query := `INSERT INTO passwords (account_id,service,password,salt) 
	VALUES(?,?,?,?)`

	_, err := db.Exec(query, acc.id, service, password, salt)
	return err
}

// display specific password :

func displaypassowrds(db *sql.DB, acc account, service string) (error, *pass) {

	var pass pass
	err := db.QueryRow(`
	         SELECT service, password, salt
			 FROM passwords
			 WHERE account_id = ? AND service = ?
	`, acc.id, service).Scan(&pass.service, &pass.password, &pass.salt)

	if err != nil {
		return err, nil
	}

	return err, &pass
}
