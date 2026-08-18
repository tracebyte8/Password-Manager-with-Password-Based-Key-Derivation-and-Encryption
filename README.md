# 🔐 GoPass

**Secure Password Manager written in Go**

GoPass protects your passwords using modern cryptography:

* 🐹 **Go**
* 🧂 **Argon2id** — Password-Based Key Derivation
* 🔒 **AES-GCM** — Authenticated Encryption
* 🎲 **Random Salt** — Unique salt for each password

## 🔐 How It Works

```text
Master Password
       │
       ▼
   🧂 Argon2id
       │
       ▼
   🔑 Encryption Key
       │
       ▼
   🔒 AES-GCM
       │
       ▼
Encrypted Password
```

## 🚀 Features

* 👤 Account management
* ➕ Add passwords
* 🔑 Generate passwords
* 🔒 Encrypt stored passwords
* 📥 Retrieve and decrypt passwords
* 🧂 Random salts
* 🔐 Save Accounts and Apssword in Data Base 

## 🛠️ Built With

🐹 Go · 🧂 Argon2id · 🔒 AES-GCM · 🗄️ SQLite

> ⚠️ GoPass is a learning/security project. Audit the implementation before using it to store real-world credentials.
