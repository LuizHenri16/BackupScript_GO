package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Falha ao carregar arquivo .env que define as variáveis: %v", err)
	}

	container := os.Getenv("DB_CONTAINER")
	dbname := os.Getenv("DB_NAME")
	dbuser := os.Getenv("DB_USER")
	dbpassword := os.Getenv("DB_PASSWORD")
	backupPath := os.Getenv("BACKUP_PATH")

	// cria o caminho do backup caso não exista
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		err := os.MkdirAll(backupPath, 0755)
		
		if err != nil {
			log.Fatalf("Falha ao criar caminho de backup: %v", err)
		}
	}

	// Comando para executar o pg_dump
	cmd := exec.Command("docker", "exec", "-e", "PGPASSWORD=" + dbpassword, container, "pg_dump", "-U", dbuser, "-d", dbname)

	// Executar o comando
	output, err := cmd.Output()

	// Se houver um erro, vai parar e exibir o erro
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			log.Fatalf("Falha ao gerar backup: %s", exitErr.Stderr)
		}
		log.Fatalf("Falha ao gerar backup: %v", err)
	}

	// data do backup com formato definido
	now := time.Now().Format("2006-01-02_15-04-05")
	filename := backupPath + "/backup" + now + ".sql"

	// cria o arquivo
	err = os.WriteFile(filename, output, 0644)
	if err != nil {
		log.Fatalf("Falha ao criar arquivo de backup: %v", err)
	}

	fmt.Printf("Backup criado com sucesso: %s\n", filename)
}