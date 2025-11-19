package main

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"

	_ "github.com/mattn/go-sqlite3"
	"github.com/spf13/cobra"
)

var (
	dbPath    string
	tableName string
	delimiter string
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "csv-importer",
		Short: "Importa CSV para SQLite e executa queries básicas",
		Long:  `Ferramenta CLI para importar arquivos CSV para banco SQLite e executar consultas SQL básicas.`,
	}

	var importCmd = &cobra.Command{
		Use:   "import [arquivo.csv]",
		Short: "Importa um arquivo CSV para SQLite",
		Args:  cobra.ExactArgs(1),
		RunE:  runImport,
	}

	var queryCmd = &cobra.Command{
		Use:   "query [SQL]",
		Short: "Executa uma query SELECT no banco SQLite",
		Args:  cobra.ExactArgs(1),
		RunE:  runQuery,
	}

	var listCmd = &cobra.Command{
		Use:   "list",
		Short: "Lista todas as tabelas no banco SQLite",
		RunE:  runList,
	}

	importCmd.Flags().StringVarP(&tableName, "table", "t", "", "Nome da tabela (obrigatório)")
	importCmd.Flags().StringVarP(&delimiter, "delimiter", "d", ",", "Delimitador do CSV")
	importCmd.MarkFlagRequired("table")

	rootCmd.PersistentFlags().StringVarP(&dbPath, "database", "b", "data.db", "Caminho do banco SQLite")

	rootCmd.AddCommand(importCmd, queryCmd, listCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Erro: %v\n", err)
		os.Exit(1)
	}
}

func runImport(cmd *cobra.Command, args []string) error {
	csvFile := args[0]

	// Abrir arquivo CSV
	file, err := os.Open(csvFile)
	if err != nil {
		return fmt.Errorf("não foi possível abrir arquivo CSV: %w", err)
	}
	defer file.Close()

	// Ler CSV
	reader := csv.NewReader(file)
	reader.Comma = rune(delimiter[0])

	// Ler cabeçalho
	headers, err := reader.Read()
	if err != nil {
		return fmt.Errorf("não foi possível ler cabeçalho do CSV: %w", err)
	}

	// Abrir banco SQLite
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("não foi possível abrir banco SQLite: %w", err)
	}
	defer db.Close()

	// Criar tabela
	if err := createTable(db, tableName, headers); err != nil {
		return err
	}

	// Inserir dados
	rowCount := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("erro ao ler linha do CSV: %w", err)
		}

		if err := insertRow(db, tableName, headers, record); err != nil {
			return err
		}
		rowCount++
	}

	fmt.Printf("✅ Importação concluída: %d linhas inseridas na tabela '%s'\n", rowCount, tableName)
	fmt.Printf("📊 Banco: %s\n", dbPath)
	return nil
}

func createTable(db *sql.DB, table string, headers []string) error {
	columns := make([]string, len(headers))
	for i, header := range headers {
		columns[i] = fmt.Sprintf("%s TEXT", sanitizeColumnName(header))
	}

	query := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (id INTEGER PRIMARY KEY AUTOINCREMENT, %s)",
		table, strings.Join(columns, ", "))

	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("não foi possível criar tabela: %w", err)
	}

	return nil
}

func insertRow(db *sql.DB, table string, headers []string, values []string) error {
	sanitizedHeaders := make([]string, len(headers))
	for i, h := range headers {
		sanitizedHeaders[i] = sanitizeColumnName(h)
	}

	placeholders := make([]string, len(values))
	for i := range values {
		placeholders[i] = "?"
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		table,
		strings.Join(sanitizedHeaders, ", "),
		strings.Join(placeholders, ", "))

	valuesInterface := make([]interface{}, len(values))
	for i, v := range values {
		valuesInterface[i] = v
	}

	_, err := db.Exec(query, valuesInterface...)
	if err != nil {
		return fmt.Errorf("erro ao inserir linha: %w", err)
	}

	return nil
}

func runQuery(cmd *cobra.Command, args []string) error {
	query := args[0]

	// Validar que é um SELECT
	if !strings.HasPrefix(strings.ToUpper(strings.TrimSpace(query)), "SELECT") {
		return fmt.Errorf("apenas queries SELECT são permitidas")
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("não foi possível abrir banco SQLite: %w", err)
	}
	defer db.Close()

	rows, err := db.Query(query)
	if err != nil {
		return fmt.Errorf("erro ao executar query: %w", err)
	}
	defer rows.Close()

	// Obter colunas
	columns, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("erro ao obter colunas: %w", err)
	}

	// Imprimir cabeçalho
	fmt.Println(strings.Join(columns, " | "))
	fmt.Println(strings.Repeat("-", len(strings.Join(columns, " | "))))

	// Imprimir linhas
	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range columns {
		valuePtrs[i] = &values[i]
	}

	rowCount := 0
	for rows.Next() {
		if err := rows.Scan(valuePtrs...); err != nil {
			return fmt.Errorf("erro ao ler linha: %w", err)
		}

		strValues := make([]string, len(columns))
		for i, val := range values {
			if val == nil {
				strValues[i] = "NULL"
			} else {
				strValues[i] = fmt.Sprintf("%v", val)
			}
		}
		fmt.Println(strings.Join(strValues, " | "))
		rowCount++
	}

	fmt.Printf("\n📊 Total: %d linhas\n", rowCount)
	return nil
}

func runList(cmd *cobra.Command, args []string) error {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("não foi possível abrir banco SQLite: %w", err)
	}
	defer db.Close()

	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")
	if err != nil {
		return fmt.Errorf("erro ao listar tabelas: %w", err)
	}
	defer rows.Close()

	fmt.Println("📋 Tabelas disponíveis:")
	fmt.Println(strings.Repeat("-", 40))

	count := 0
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			return fmt.Errorf("erro ao ler nome da tabela: %w", err)
		}
		fmt.Printf("  • %s\n", tableName)
		count++
	}

	if count == 0 {
		fmt.Println("  (nenhuma tabela encontrada)")
	}

	return nil
}

func sanitizeColumnName(name string) string {
	// Remove espaços e caracteres especiais, substitui por underscore
	name = strings.TrimSpace(name)
	name = strings.ReplaceAll(name, " ", "_")
	name = strings.ReplaceAll(name, "-", "_")
	name = strings.ToLower(name)
	return name
}
