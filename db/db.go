package db

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

func createDatabaseIfNotExists(db *sql.DB) error {
	tables := []string{
		`CREATE TABLE IF NOT EXISTS produtos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			plu INTEGER UNIQUE CHECK(plu <= 200),
			descricao TEXT CHECK(length(descricao) <= 15),
			venda INTEGER CHECK(venda <= 10),
			validade INTEGER CHECK(validade <= 200),
			preco DOUBLE CHECK(preco < 1000)
		);`,
		`CREATE TABLE IF NOT EXISTS balancas (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ip TEXT UNIQUE,
			nome TEXT CHECK(length(nome) <= 35),
			setores TEXT,
			nomeDosSetores TEXT
		);`,
		`CREATE TABLE IF NOT EXISTS setor (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			codigo INTEGER UNIQUE,
			nome TEXT CHECK(length(nome) <= 35)
		);`,
		`CREATE TABLE IF NOT EXISTS setor_ip (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			codigo_setor INTEGER,
			ip TEXT
		);`,
	}
	for _, stmt := range tables {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func init() {
	// Abre a conexão com o banco de dados
	db, err := sql.Open("sqlite3", "import-br.db")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()

	err = createDatabaseIfNotExists(db)
	if err != nil {
		fmt.Println(err)
		return
	}
}

func ConectDb() *sql.DB {
	db, err := sql.Open("sqlite3", "import-br.db")
	if err != nil {
		fmt.Println(err)
		return nil
	}
	return db
}

func Existe(tabela, campo string, codigo int) (bool, error) {
	db := ConectDb()
	defer db.Close()

	query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s = ?", tabela, campo)
	var count int
	err := db.QueryRow(query, codigo).Scan(&count)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
