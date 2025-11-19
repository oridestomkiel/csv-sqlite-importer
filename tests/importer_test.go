package tests

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func TestDatabaseCreation(t *testing.T) {
	dbPath := "test.db"
	defer os.Remove(dbPath)

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("Falha ao abrir banco: %v", err)
	}
	defer db.Close()

	// Criar tabela de teste
	_, err = db.Exec(`CREATE TABLE test_table (id INTEGER PRIMARY KEY, name TEXT, age INTEGER)`)
	if err != nil {
		t.Fatalf("Falha ao criar tabela: %v", err)
	}

	// Inserir dados de teste
	_, err = db.Exec(`INSERT INTO test_table (name, age) VALUES (?, ?)`, "João", 30)
	if err != nil {
		t.Fatalf("Falha ao inserir dados: %v", err)
	}

	// Verificar dados
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM test_table").Scan(&count)
	if err != nil {
		t.Fatalf("Falha ao contar registros: %v", err)
	}

	if count != 1 {
		t.Errorf("Esperado 1 registro, obtido %d", count)
	}
}

func TestSQLiteQuery(t *testing.T) {
	dbPath := "test_query.db"
	defer os.Remove(dbPath)

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("Falha ao abrir banco: %v", err)
	}
	defer db.Close()

	// Criar e popular tabela
	_, err = db.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, email TEXT)`)
	if err != nil {
		t.Fatalf("Falha ao criar tabela: %v", err)
	}

	_, err = db.Exec(`INSERT INTO users (name, email) VALUES (?, ?), (?, ?)`,
		"Alice", "alice@example.com",
		"Bob", "bob@example.com")
	if err != nil {
		t.Fatalf("Falha ao inserir dados: %v", err)
	}

	// Executar query
	rows, err := db.Query("SELECT name, email FROM users ORDER BY name")
	if err != nil {
		t.Fatalf("Falha ao executar query: %v", err)
	}
	defer rows.Close()

	users := []struct {
		name  string
		email string
	}{}

	for rows.Next() {
		var name, email string
		if err := rows.Scan(&name, &email); err != nil {
			t.Fatalf("Falha ao ler linha: %v", err)
		}
		users = append(users, struct {
			name  string
			email string
		}{name, email})
	}

	if len(users) != 2 {
		t.Errorf("Esperado 2 usuários, obtido %d", len(users))
	}

	if users[0].name != "Alice" {
		t.Errorf("Esperado primeiro usuário 'Alice', obtido '%s'", users[0].name)
	}
}
