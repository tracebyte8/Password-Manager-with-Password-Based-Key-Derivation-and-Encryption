package main

import (
	"database/sql"
	"fmt"
)

/*
func check(password string, arr []account) (int, bool) {
	var i int

	for i = 0; i < len(arr); i++ {
		if arr[i].passacc == password {
			return i, true
		}
	}
	return -1, false
}*/

func display_password_menu(db *sql.DB, acc account, pass string) {
	for {

		fmt.Println()
		fmt.Println("──────────────────────────────────────")
		fmt.Println("              🔐 ACCOUNT")
		fmt.Println("──────────────────────────────────────")
		fmt.Println("1) ➕ Add password")
		fmt.Println("2) 🔑 Generate password")
		fmt.Println("3) 🔒 Get password")
		fmt.Println("4) 🚪 Sign out")

		fmt.Print("Choice : ")
		var choice2 int
		fmt.Scan(&choice2)
		fmt.Println("")

		switch choice2 {

		case 1:
			// add password :

			var plaintext string
			var service string

			fmt.Print("🔑 PASSWORD : ")
			fmt.Scan(&plaintext)
			fmt.Println("")

			fmt.Print("🌐 SERVICE : ")
			fmt.Scan(&service)
			fmt.Println("")

			err, salt := generatesalt(16)

			if err != nil {
				fmt.Println("❌ Error : ", err)
				continue
			}

			new_hash, err := encrypt(dervinkey(pass, salt), plaintext)

			if err != nil {
				fmt.Println("❌ Encrypt error : ", err)
				continue
			}

			errencrypt := addpassword(db, acc, new_hash, service, salt)

			if errencrypt != nil {
				fmt.Println("❌ Error : ", errencrypt)
				continue
			}

			fmt.Println("✅ Password added successfully")

		case 2:
			// generate password :

			masterpass := generate(16)

			fmt.Println("🌐 SERVICE :")
			var serv string
			fmt.Scan(&serv)

			err, salt := generatesalt(16)

			if err != nil {
				fmt.Println("❌ Error : ", err)
				continue
			}

			new_hash, err := encrypt(dervinkey(pass, salt), string(masterpass))

			if err != nil {
				fmt.Println("❌ Encrypt error : ", err)
				continue
			}

			errencrypt := addpassword(db, acc, new_hash, serv, salt)

			if errencrypt != nil {
				fmt.Println("❌ Error : ", errencrypt)
				continue
			}

			fmt.Println("🔑 Generated password : ", string(masterpass))

		case 3:
			// show specific password :

			fmt.Println("🌐 SERVICE : ")

			var serv string
			fmt.Scan(&serv)

			err, passentry := displaypassowrds(db, acc, serv)

			if err != nil {
				fmt.Println("❌ Error : ", err)
				continue
			}

			decryptpass, err := decrypt(dervinkey(pass, passentry.salt), passentry.password)

			if err != nil {
				fmt.Println("❌ Decrypt error : ", err)
				continue
			}

			fmt.Println("🔑 Password : ", decryptpass)
			fmt.Println("🌐 SERVICE : ", passentry.service)

		case 4:
			fmt.Println("👋 BYE !", acc)
			return
		}
	}
}

func insertaccount(db *sql.DB) (account, string, error) {

	fmt.Println("=== 👤 Create Account ===")
	var newuser account

	fmt.Println("👤 Your name : ")
	fmt.Scanln(&newuser.username)

	fmt.Println("🔒 Account password : ")
	fmt.Scan(&newuser.passwordaccount)

	fmt.Print("\n")

	err3 := createaccount(db, newuser.username, newuser.passwordaccount)

	if err3 != nil {
		fmt.Println("❌ Error : ", err3)
		return newuser, "", err3
	}

	fmt.Print("✅ Your account has been created  ", newuser.username)

	return newuser, newuser.passwordaccount, nil
}

func main() {

	var choice int

	db, err := opendb()
	if err != nil {
		fmt.Println("❌ Failed to open db ", err)
		return
	}
	defer db.Close()

	err2 := createtab(db)
	if err2 != nil {
		fmt.Println("❌ Failed to create db ", err2)
		return
	}

	// check if user exist
	// if yes show the menu
	// if no create new account

	for {

		fmt.Println()
		fmt.Println(`
╔══════════════════════════════════════════════════════════════╗
║                                                              ║
║   ██████╗  ██████╗ ██████╗  █████╗ ███████╗███████╗          ║
║  ██╔════╝ ██╔═══██╗██╔══██╗██╔══██╗██╔════╝██╔════╝          ║
║  ██║  ███╗██║   ██║██████╔╝███████║███████╗███████╗          ║
║  ██║   ██║██║   ██║██╔═══╝ ██╔══██║╚════██║╚════██║          ║
║  ╚██████╔╝╚██████╔╝██║     ██║  ██║███████║███████║          ║
║   ╚═════╝  ╚═════╝ ╚═╝     ╚═╝  ╚═╝╚══════╝╚══════╝          ║
║                                                              ║
║                  🔐 SECURE PASSWORD MANAGER                  ║
║                                                              ║
║                                                    tracer    ║
╚══════════════════════════════════════════════════════════════╝`)

		fmt.Println("1) 🔐 Login")
		fmt.Println("2) 📝 Sign in")
		fmt.Println("3) 🚪 Exit")

		fmt.Print("Choice: ")
		fmt.Scan(&choice)

		// LOGIN:
		if choice == 1 {

			var username string
			var pass string

			fmt.Print("👤 USERNAME : ")
			fmt.Println("")
			fmt.Scan(&username)

			fmt.Print("🔒 PASSWORD : ")
			fmt.Println("")
			fmt.Scan(&pass)

			err, acc := checklogin(db, username, pass)

			if err != nil {
				fmt.Print("❌ User not found ! ")
				continue
			}

			fmt.Println("👋 WELCOME ", acc.username)

			display_password_menu(db, *acc, pass)
		}

		// SIGN IN:
		if choice == 2 {

			fmt.Println("=== 📝 SIGN IN ===")

			acc, pass, err := insertaccount(db)

			if err != nil {
				fmt.Println("❌ Error : ", err)
				continue
			}

			fmt.Println()
			fmt.Println("👋 WELCOME ", acc.username)

			display_password_menu(db, acc, pass)
		}

		// EXIT:
		if choice == 3 {
			fmt.Println("👋 Goodbye!")
			break
		}
	}
}
